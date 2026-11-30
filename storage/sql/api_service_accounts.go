package sql

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/kubex/rubix-storage/rubix"
)

// apiKeyPrefix starts every service account API key.
const apiKeyPrefix = "rsa_"

func apiCertificateValid(c *x509.Certificate) bool {
	now := time.Now()
	return !c.IsCA && !now.Before(c.NotBefore) && now.Before(c.NotAfter) && len(c.UnhandledCriticalExtensions) == 0 &&
		(c.KeyUsage == 0 || c.KeyUsage&x509.KeyUsageDigitalSignature != 0) &&
		(len(c.ExtKeyUsage)+len(c.UnknownExtKeyUsage) == 0 || slices.Contains(c.ExtKeyUsage, x509.ExtKeyUsageClientAuth) || slices.Contains(c.ExtKeyUsage, x509.ExtKeyUsageAny))
}

func apiCredentialDigest(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func oneChanged(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	changed, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if changed != 1 {
		return rubix.ErrAPIServiceAccountChanged
	}
	return nil
}

// SaveAPIServiceAccount creates the account when it has no ID, and otherwise
// replaces the account whose stored revision is account.Revision. It returns
// the account's ID.
func (p *Provider) SaveAPIServiceAccount(account rubix.APIServiceAccount) (string, error) {
	account.Name = strings.TrimSpace(account.Name)
	if account.Workspace == "" || account.Name == "" || len(account.Name) > 150 {
		return "", rubix.ErrAPIServiceAccountInput("enter an account name of up to 150 characters")
	}
	create := account.ID == ""
	if create {
		raw := make([]byte, 16)
		if _, err := rand.Read(raw); err != nil {
			return "", err
		}
		account.ID = hex.EncodeToString(raw)
	}
	read := account.Revision
	account.Revision++
	policy, err := json.Marshal(account)
	if err != nil {
		return "", err
	}
	if create {
		_, err = p.primaryConnection.Exec("INSERT INTO `api_accounts` (`id`,`workspace`,`name`,`revision`,`policy`) VALUES (?,?,?,?,?)", account.ID, account.Workspace, account.Name, account.Revision, string(policy))
	} else {
		err = oneChanged(p.primaryConnection.Exec("UPDATE `api_accounts` SET `name`=?,`policy`=?,`revision`=? WHERE `workspace`=? AND `id`=? AND `revision`=?", account.Name, string(policy), account.Revision, account.Workspace, account.ID, read))
	}
	if err != nil {
		return "", err
	}
	p.update()
	return account.ID, nil
}

// GetAPIServiceAccount returns rubix.ErrNoResultFound when the workspace has
// no such account.
func (p *Provider) GetAPIServiceAccount(workspace, id string) (rubix.APIServiceAccount, error) {
	var policy string
	var account rubix.APIServiceAccount
	err := p.queryRow("SELECT `policy` FROM `api_accounts` WHERE `workspace`=? AND `id`=?", workspace, id).Scan(&policy)
	if errors.Is(err, sql.ErrNoRows) {
		return account, rubix.ErrNoResultFound
	}
	if err != nil {
		return account, err
	}
	return account, json.Unmarshal([]byte(policy), &account)
}

// GetAPIServiceAccounts lists a workspace's accounts by name.
func (p *Provider) GetAPIServiceAccounts(workspace string) ([]rubix.APIServiceAccount, error) {
	rows, err := p.query("SELECT `policy` FROM `api_accounts` WHERE `workspace`=? ORDER BY LOWER(`name`),`id`", workspace)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rubix.APIServiceAccount
	for rows.Next() {
		var policy string
		var account rubix.APIServiceAccount
		if err := rows.Scan(&policy); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(policy), &account); err != nil {
			return nil, err
		}
		out = append(out, account)
	}
	return out, rows.Err()
}

// GetAPIServiceCredentials lists an account's credentials that are not revoked.
func (p *Provider) GetAPIServiceCredentials(workspace, accountID string) ([]rubix.APIServiceCredential, error) {
	rows, err := p.query("SELECT c.`id`,c.`name`,c.`kind`,c.`sandbox` FROM `api_credentials` c JOIN `api_accounts` a ON c.`account_id`=a.`id` WHERE a.`workspace`=? AND a.`id`=? AND c.`revoked`=0 ORDER BY c.`name`,c.`id`", workspace, accountID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []rubix.APIServiceCredential
	for rows.Next() {
		var c rubix.APIServiceCredential
		if err := rows.Scan(&c.ID, &c.Name, &c.Kind, &c.Sandbox); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

// AddAPIServiceCredential gives an account an API key or registers a client
// certificate for it. A new key's secret is returned once, here, and is not
// stored. certificate is the PEM of the public client certificate. A sandbox
// credential marks every call made with it as a test call.
func (p *Provider) AddAPIServiceCredential(workspace, accountID, name, kind, certificate string, sandbox bool) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 150 {
		return "", rubix.ErrAPIServiceAccountInput("enter a credential name of up to 150 characters")
	}
	var secret, digest string
	switch kind {
	case rubix.APICredentialKey:
		raw := make([]byte, 32)
		if _, err := rand.Read(raw); err != nil {
			return "", err
		}
		secret = apiKeyPrefix + base64.RawURLEncoding.EncodeToString(raw)
		digest = apiCredentialDigest([]byte(secret))
	case rubix.APICredentialCertificate:
		certificate = strings.TrimSpace(certificate)
		block, rest := pem.Decode([]byte(certificate))
		if !strings.HasPrefix(certificate, "-----BEGIN CERTIFICATE-----") || block == nil || block.Type != "CERTIFICATE" || len(strings.TrimSpace(string(rest))) > 0 {
			return "", rubix.ErrAPIServiceAccountInput("enter one public PEM client certificate")
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil || !apiCertificateValid(cert) {
			return "", rubix.ErrAPIServiceAccountInput("enter a currently valid TLS client certificate")
		}
		digest = apiCredentialDigest(cert.Raw)
	default:
		return "", rubix.ErrAPIServiceAccountInput("unknown credential type")
	}
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	res, err := p.primaryConnection.Exec("INSERT INTO `api_credentials` (`id`,`name`,`kind`,`digest`,`sandbox`,`account_id`) SELECT ?,?,?,?,?,`id` FROM `api_accounts` WHERE `workspace`=? AND `id`=?", hex.EncodeToString(raw), name, kind, digest, sandbox, workspace, accountID)
	if p.isDuplicateConflict(err) {
		return "", rubix.ErrAPIServiceAccountInput("this certificate is already registered")
	}
	if err = oneChanged(res, err); err != nil {
		return "", err
	}
	return secret, nil
}

func (p *Provider) RevokeAPIServiceCredential(workspace, accountID, id string) error {
	return oneChanged(p.primaryConnection.Exec("UPDATE `api_credentials` SET `revoked`=1 WHERE `id`=? AND `account_id`=? AND `revoked`=0 AND `account_id` IN (SELECT `id` FROM `api_accounts` WHERE `workspace`=?)", id, accountID, workspace))
}

// AuthenticateAPIServiceAccount finds the enabled account an API key or a
// client certificate belongs to. Exactly one of key and cert is given. It
// returns rubix.ErrNoResultFound for a credential that does not authenticate.
func (p *Provider) AuthenticateAPIServiceAccount(key string, cert *x509.Certificate) (rubix.AuthenticatedAPIServiceAccount, error) {
	var out rubix.AuthenticatedAPIServiceAccount
	var digest string
	kind := rubix.APICredentialKey
	switch {
	case key != "" && cert == nil && strings.HasPrefix(key, apiKeyPrefix):
		digest = apiCredentialDigest([]byte(key))
	case key == "" && cert != nil && apiCertificateValid(cert):
		kind = rubix.APICredentialCertificate
		digest = apiCredentialDigest(cert.Raw)
	default:
		return out, rubix.ErrNoResultFound
	}
	var policy string
	err := p.queryRow("SELECT a.`policy`,c.`id`,c.`name`,c.`kind`,c.`sandbox` FROM `api_accounts` a JOIN `api_credentials` c ON c.`account_id`=a.`id` WHERE c.`kind`=? AND c.`digest`=? AND c.`revoked`=0", kind, digest).Scan(&policy, &out.Credential.ID, &out.Credential.Name, &out.Credential.Kind, &out.Credential.Sandbox)
	if errors.Is(err, sql.ErrNoRows) {
		return out, rubix.ErrNoResultFound
	}
	if err != nil {
		return out, err
	}
	if err := json.Unmarshal([]byte(policy), &out.APIServiceAccount); err != nil {
		return out, err
	}
	if out.Disabled {
		return rubix.AuthenticatedAPIServiceAccount{}, rubix.ErrNoResultFound
	}
	return out, nil
}
