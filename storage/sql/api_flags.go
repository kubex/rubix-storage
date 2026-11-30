package sql

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/kubex/rubix-storage/rubix"
)

const apiFlagColumns = "`id`,`vendor_id`,`app_id`,`kind`,`value`,`workspace`,`account`,`level`,`reason`,`created`,`until`,`lifted_by`,`lifted_at`"

func (p *Provider) apiFlags(where string, args ...any) ([]rubix.APIFlag, error) {
	rows, err := p.query("SELECT "+apiFlagColumns+" FROM `api_flags` "+where+" ORDER BY `created` DESC,`id`", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rubix.APIFlag
	for rows.Next() {
		var f rubix.APIFlag
		var created, until, lifted int64
		if err := rows.Scan(&f.ID, &f.VendorID, &f.AppID, &f.Kind, &f.Value, &f.Workspace, &f.Account, &f.Level, &f.Reason, &created, &until, &f.LiftedBy, &lifted); err != nil {
			return nil, err
		}
		f.Created, f.Until = time.Unix(created, 0).UTC(), time.Unix(until, 0).UTC()
		if lifted != 0 {
			f.LiftedAt = time.Unix(lifted, 0).UTC()
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AddAPIFlag stores a new flag and returns its ID.
func (p *Provider) AddAPIFlag(flag rubix.APIFlag) (string, error) {
	switch {
	case flag.VendorID == "" || flag.AppID == "":
		return "", errors.New("a flag belongs to an app")
	case flag.Kind != rubix.APIFlagCredential && flag.Kind != rubix.APIFlagIP:
		return "", errors.New("a flag is raised against a credential or an ip")
	case flag.Level != rubix.APIFlagThrottled && flag.Level != rubix.APIFlagBlocked:
		return "", errors.New("a flag throttles or blocks")
	case flag.Value == "" || len(flag.Value) > 64:
		return "", errors.New("a flag names a credential or an ip of up to 64 characters")
	case !flag.Until.After(flag.Created):
		return "", errors.New("a flag ends after it is created")
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	flag.ID = hex.EncodeToString(raw)
	if len(flag.Reason) > 255 {
		flag.Reason = flag.Reason[:255]
	}
	_, err := p.primaryConnection.Exec("INSERT INTO `api_flags` ("+apiFlagColumns+") VALUES (?,?,?,?,?,?,?,?,?,?,?,'',0)",
		flag.ID, flag.VendorID, flag.AppID, flag.Kind, flag.Value, flag.Workspace, flag.Account, flag.Level, flag.Reason, flag.Created.Unix(), flag.Until.Unix())
	if err != nil {
		return "", err
	}
	p.update()
	return flag.ID, nil
}

// GetActiveAPIFlags lists the flags in force at at, newest first: of one
// app, or of every app when vendorID and appID are empty, and of one
// workspace when workspace is set.
func (p *Provider) GetActiveAPIFlags(vendorID, appID, workspace string, at time.Time) ([]rubix.APIFlag, error) {
	where := []string{"`lifted_at`=0", "`until`>?"}
	args := []any{at.Unix()}
	if vendorID != "" || appID != "" {
		where = append(where, "`vendor_id`=?", "`app_id`=?")
		args = append(args, vendorID, appID)
	}
	if workspace != "" {
		where = append(where, "`workspace`=?")
		args = append(args, workspace)
	}
	return p.apiFlags("WHERE "+strings.Join(where, " AND "), args...)
}

// GetAPIFlags lists an app's flags that were in force at any time since
// since, newest first: those still in force and those that ended or were
// lifted after it.
func (p *Provider) GetAPIFlags(vendorID, appID string, since time.Time) ([]rubix.APIFlag, error) {
	return p.apiFlags("WHERE `vendor_id`=? AND `app_id`=? AND (`until`>? OR `lifted_at`>?)", vendorID, appID, since.Unix(), since.Unix())
}

// LiftAPIFlag ends one of an app's flags at at. It returns
// rubix.ErrNoResultFound for a flag the app does not have or that is not in
// force at at.
func (p *Provider) LiftAPIFlag(vendorID, appID, id, actor string, at time.Time) error {
	now := at.Unix()
	res, err := p.primaryConnection.Exec("UPDATE `api_flags` SET `lifted_by`=?,`lifted_at`=? WHERE `vendor_id`=? AND `app_id`=? AND `id`=? AND `lifted_at`=0 AND `until`>?", actor, now, vendorID, appID, id, now)
	if err != nil {
		return err
	}
	if changed, err := res.RowsAffected(); err != nil || changed == 0 {
		if err == nil {
			err = rubix.ErrNoResultFound
		}
		return err
	}
	p.update()
	return nil
}
