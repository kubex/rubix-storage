package sql

import (
	"database/sql"
	"errors"
	"time"

	"github.com/kubex/rubix-storage/rubix"
)

const apiVersionColumns = "`version`,`cut`,`digest`,`announced`,`retires`"

func (p *Provider) apiVersions(where string, args ...any) (map[[2]string][]rubix.APIVersion, error) {
	rows, err := p.query("SELECT `vendor_id`,`app_id`,"+apiVersionColumns+" FROM `api_versions` "+where+" ORDER BY `vendor_id`,`app_id`,`version`", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[[2]string][]rubix.APIVersion{}
	for rows.Next() {
		var app [2]string
		var v rubix.APIVersion
		if err := rows.Scan(&app[0], &app[1], &v.Version, &v.Cut, &v.Digest, &v.Announced, &v.Retires); err != nil {
			return nil, err
		}
		out[app] = append(out[app], v)
	}
	return out, rows.Err()
}

func (p *Provider) apiDefinitions(where string, args ...any) ([]rubix.APIDefinition, error) {
	rows, err := p.query("SELECT `vendor_id`,`app_id`,`generation`,`digest`,`updated_at` FROM `api_definitions` "+where+" ORDER BY `vendor_id`,`app_id`", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rubix.APIDefinition
	for rows.Next() {
		var d rubix.APIDefinition
		var updated int64
		if err := rows.Scan(&d.VendorID, &d.AppID, &d.Generation, &d.Digest, &updated); err != nil {
			return nil, err
		}
		d.UpdatedAt = time.Unix(updated, 0).UTC()
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	versions, err := p.apiVersions(where, args...)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Versions = versions[[2]string{out[i].VendorID, out[i].AppID}]
	}
	return out, nil
}

// GetAPIDefinition returns rubix.ErrNoResultFound for an app without one.
func (p *Provider) GetAPIDefinition(vendorID, appID string) (*rubix.APIDefinition, error) {
	found, err := p.apiDefinitions("WHERE `vendor_id`=? AND `app_id`=?", vendorID, appID)
	if err != nil {
		return nil, err
	}
	if len(found) == 0 {
		return nil, rubix.ErrNoResultFound
	}
	return &found[0], nil
}

func (p *Provider) GetAPIDefinitions() ([]rubix.APIDefinition, error) {
	return p.apiDefinitions("")
}

// SaveAPIDefinition stores the definition's digest and the cut day and digest
// of each listed version, as generation def.Generation+1. It is refused with
// rubix.ErrAPIDefinitionChanged unless the stored generation is def.Generation
// (zero for an app's first save). Retirement dates are left as they are.
func (p *Provider) SaveAPIDefinition(def rubix.APIDefinition) error {
	tx, err := p.primaryConnection.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	if def.Generation == 0 {
		_, err = tx.Exec("INSERT INTO `api_definitions` (`vendor_id`,`app_id`,`generation`,`digest`,`updated_at`) VALUES (?,?,1,?,?)", def.VendorID, def.AppID, def.Digest, now)
		if p.isDuplicateConflict(err) {
			return rubix.ErrAPIDefinitionChanged
		}
	} else {
		var res sql.Result
		res, err = tx.Exec("UPDATE `api_definitions` SET `generation`=`generation`+1,`digest`=?,`updated_at`=? WHERE `vendor_id`=? AND `app_id`=? AND `generation`=?", def.Digest, now, def.VendorID, def.AppID, def.Generation)
		if err == nil {
			var changed int64
			if changed, err = res.RowsAffected(); err == nil && changed != 1 {
				return rubix.ErrAPIDefinitionChanged
			}
		}
	}
	if err != nil {
		return err
	}
	upsert := "INSERT INTO `api_versions` (`vendor_id`,`app_id`,`version`,`cut`,`digest`) VALUES (?,?,?,?,?)"
	if p.SqlLite {
		upsert += " ON CONFLICT(`vendor_id`,`app_id`,`version`) DO UPDATE SET `cut`=excluded.`cut`,`digest`=excluded.`digest`"
	} else {
		upsert += " ON DUPLICATE KEY UPDATE `cut`=VALUES(`cut`),`digest`=VALUES(`digest`)"
	}
	for _, v := range def.Versions {
		if _, err = tx.Exec(upsert, def.VendorID, def.AppID, v.Version, v.Cut, v.Digest); err != nil {
			return err
		}
	}
	if err = tx.Commit(); err != nil {
		return err
	}
	p.update()
	return nil
}

// SetAPIVersionRetirement sets, or with empty dates clears, the retirement of
// one version, and moves the definition to its next generation. It returns
// rubix.ErrNoResultFound for an unknown version.
func (p *Provider) SetAPIVersionRetirement(vendorID, appID, version, announced, retires string) error {
	tx, err := p.primaryConnection.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var known int
	if err := tx.QueryRow("SELECT COUNT(*) FROM `api_versions` WHERE `vendor_id`=? AND `app_id`=? AND `version`=?", vendorID, appID, version).Scan(&known); err != nil {
		return err
	}
	if known == 0 {
		return rubix.ErrNoResultFound
	}
	if _, err := tx.Exec("UPDATE `api_versions` SET `announced`=?,`retires`=? WHERE `vendor_id`=? AND `app_id`=? AND `version`=?", announced, retires, vendorID, appID, version); err != nil {
		return err
	}
	if _, err := tx.Exec("UPDATE `api_definitions` SET `generation`=`generation`+1,`updated_at`=? WHERE `vendor_id`=? AND `app_id`=?", time.Now().Unix(), vendorID, appID); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	p.update()
	return nil
}

// PinAPIVersion pins the account to version for the app unless it already
// holds a pin, and returns the version it is pinned to.
func (p *Provider) PinAPIVersion(accountID, vendorID, appID, version string) (string, error) {
	held := func() (string, error) {
		var pinned string
		err := p.queryRow("SELECT `version` FROM `api_version_pins` WHERE `account_id`=? AND `vendor_id`=? AND `app_id`=?", accountID, vendorID, appID).Scan(&pinned)
		return pinned, err
	}
	pinned, err := held()
	if !errors.Is(err, sql.ErrNoRows) {
		return pinned, err
	}
	_, err = p.primaryConnection.Exec("INSERT INTO `api_version_pins` (`account_id`,`vendor_id`,`app_id`,`version`,`pinned_at`) VALUES (?,?,?,?,?)", accountID, vendorID, appID, version, time.Now().Unix())
	if err != nil && !p.isDuplicateConflict(err) {
		return "", err
	}
	return held()
}

// SetAPIVersionPin moves, or creates, the account's pin for the app.
func (p *Provider) SetAPIVersionPin(accountID, vendorID, appID, version string) error {
	query := "INSERT INTO `api_version_pins` (`account_id`,`vendor_id`,`app_id`,`version`,`pinned_at`) VALUES (?,?,?,?,?)"
	if p.SqlLite {
		query += " ON CONFLICT(`account_id`,`vendor_id`,`app_id`) DO UPDATE SET `version`=excluded.`version`,`pinned_at`=excluded.`pinned_at`"
	} else {
		query += " ON DUPLICATE KEY UPDATE `version`=VALUES(`version`),`pinned_at`=VALUES(`pinned_at`)"
	}
	_, err := p.primaryConnection.Exec(query, accountID, vendorID, appID, version, time.Now().Unix())
	return err
}

func (p *Provider) apiVersionPins(where string, args ...any) ([]rubix.APIVersionPin, error) {
	rows, err := p.query("SELECT p.`account_id`,a.`workspace`,p.`vendor_id`,p.`app_id`,p.`version`,p.`pinned_at` FROM `api_version_pins` p JOIN `api_accounts` a ON a.`id`=p.`account_id` "+where+" ORDER BY p.`vendor_id`,p.`app_id`,p.`account_id`", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rubix.APIVersionPin
	for rows.Next() {
		var pin rubix.APIVersionPin
		var pinned int64
		if err := rows.Scan(&pin.AccountID, &pin.Workspace, &pin.VendorID, &pin.AppID, &pin.Version, &pinned); err != nil {
			return nil, err
		}
		pin.PinnedAt = time.Unix(pinned, 0).UTC()
		out = append(out, pin)
	}
	return out, rows.Err()
}

// GetAPIVersionPins lists the pins of one service account.
func (p *Provider) GetAPIVersionPins(accountID string) ([]rubix.APIVersionPin, error) {
	return p.apiVersionPins("WHERE p.`account_id`=?", accountID)
}

// GetAppAPIVersionPins lists every account's pin to one app.
func (p *Provider) GetAppAPIVersionPins(vendorID, appID string) ([]rubix.APIVersionPin, error) {
	return p.apiVersionPins("WHERE p.`vendor_id`=? AND p.`app_id`=?", vendorID, appID)
}

const apiTransformerColumns = "`vendor_id`,`app_id`,`sha256`,`size`,`state`,`submitted_at`,`decided_by`,`decided_at`"

func (p *Provider) apiTransformers(where string, args ...any) ([]rubix.APITransformer, error) {
	rows, err := p.query("SELECT "+apiTransformerColumns+" FROM `api_transformers` "+where+" ORDER BY `submitted_at`,`vendor_id`,`app_id`,`sha256`", args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rubix.APITransformer
	for rows.Next() {
		var t rubix.APITransformer
		var submitted, decided int64
		if err := rows.Scan(&t.VendorID, &t.AppID, &t.SHA256, &t.Size, &t.State, &submitted, &t.DecidedBy, &decided); err != nil {
			return nil, err
		}
		t.SubmittedAt = time.Unix(submitted, 0).UTC()
		if decided != 0 {
			t.DecidedAt = time.Unix(decided, 0).UTC()
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// SubmitAPITransformer records a file as pending. A file the app has already
// submitted keeps its record and state.
func (p *Provider) SubmitAPITransformer(vendorID, appID, sha256 string, size int64) error {
	_, err := p.primaryConnection.Exec("INSERT INTO `api_transformers` ("+apiTransformerColumns+") VALUES (?,?,?,?,?,?,'',0)", vendorID, appID, sha256, size, rubix.APITransformerPending, time.Now().Unix())
	if p.isDuplicateConflict(err) {
		return nil
	}
	return err
}

// GetAPITransformers lists the files of one app.
func (p *Provider) GetAPITransformers(vendorID, appID string) ([]rubix.APITransformer, error) {
	return p.apiTransformers("WHERE `vendor_id`=? AND `app_id`=?", vendorID, appID)
}

// GetAPITransformersInState lists every app's files in one state.
func (p *Provider) GetAPITransformersInState(state rubix.APITransformerState) ([]rubix.APITransformer, error) {
	return p.apiTransformers("WHERE `state`=?", state)
}

// DecideAPITransformer approves or rejects a file. It returns
// rubix.ErrNoResultFound for a file the app has not submitted.
func (p *Provider) DecideAPITransformer(vendorID, appID, sha256 string, state rubix.APITransformerState, actor string) error {
	if state != rubix.APITransformerApproved && state != rubix.APITransformerRejected {
		return errors.New("a transformer is either approved or rejected")
	}
	res, err := p.primaryConnection.Exec("UPDATE `api_transformers` SET `state`=?,`decided_by`=?,`decided_at`=? WHERE `vendor_id`=? AND `app_id`=? AND `sha256`=?", state, actor, time.Now().Unix(), vendorID, appID, sha256)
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
