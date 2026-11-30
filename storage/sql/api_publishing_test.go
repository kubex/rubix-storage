package sql

import (
	"errors"
	"testing"

	"github.com/kubex/rubix-storage/rubix"
)

func TestAPIDefinitionSaveIsRefusedAfterAnotherWriter(t *testing.T) {
	p := newTestProvider(t)
	t.Cleanup(func() { _ = p.Close() })

	if _, err := p.GetAPIDefinition("acme", "orders"); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("missing definition: %v", err)
	}
	first := rubix.APIDefinition{VendorID: "acme", AppID: "orders", Digest: "d1", Versions: []rubix.APIVersion{{Version: "2026-11", Cut: "2026-11-01", Digest: "v1"}}}
	if err := p.SaveAPIDefinition(first); err != nil {
		t.Fatal(err)
	}
	if err := p.SaveAPIDefinition(first); !errors.Is(err, rubix.ErrAPIDefinitionChanged) {
		t.Fatalf("second first save: %v", err)
	}
	if err := p.SetAPIVersionRetirement("acme", "orders", "2026-11", "2026-12-01", "2027-06-01"); err != nil {
		t.Fatal(err)
	}
	if err := p.SetAPIVersionRetirement("acme", "orders", "2027-01", "2026-12-01", "2027-06-01"); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("unknown version: %v", err)
	}

	read, err := p.GetAPIDefinition("acme", "orders")
	if err != nil || read.Generation != 2 || read.Digest != "d1" {
		t.Fatalf("read: %+v %v", read, err)
	}
	read.Digest = "d2"
	read.Versions = []rubix.APIVersion{{Version: "2026-11", Cut: "2026-11-01", Digest: "v2"}, {Version: "2026-12", Cut: "2026-12-01", Digest: "v3"}}
	if err := p.SaveAPIDefinition(*read); err != nil {
		t.Fatal(err)
	}
	if err := p.SaveAPIDefinition(*read); !errors.Is(err, rubix.ErrAPIDefinitionChanged) {
		t.Fatalf("stale save: %v", err)
	}

	all, err := p.GetAPIDefinitions()
	if err != nil || len(all) != 1 || all[0].Generation != 3 || all[0].Digest != "d2" || len(all[0].Versions) != 2 {
		t.Fatalf("list: %+v %v", all, err)
	}
	kept := all[0].Versions[0]
	if kept.Digest != "v2" || kept.Announced != "2026-12-01" || kept.Retires != "2027-06-01" {
		t.Fatalf("a save changed the retirement or kept the old digest: %+v", kept)
	}
}

func TestAPIVersionPinIsSetOnceUntilMoved(t *testing.T) {
	p := newTestProvider(t)
	t.Cleanup(func() { _ = p.Close() })
	id, err := p.SaveAPIServiceAccount(rubix.APIServiceAccount{Workspace: "ws", Name: "Billing"})
	if err != nil {
		t.Fatal(err)
	}
	if pinned, err := p.PinAPIVersion(id, "acme", "orders", "2026-11"); err != nil || pinned != "2026-11" {
		t.Fatalf("first pin: %q %v", pinned, err)
	}
	if pinned, err := p.PinAPIVersion(id, "acme", "orders", "2026-12"); err != nil || pinned != "2026-11" {
		t.Fatalf("a later call moved the pin: %q %v", pinned, err)
	}
	if err := p.SetAPIVersionPin(id, "acme", "orders", "2026-12"); err != nil {
		t.Fatal(err)
	}
	own, err := p.GetAPIVersionPins(id)
	if err != nil || len(own) != 1 || own[0].Version != "2026-12" || own[0].Workspace != "ws" {
		t.Fatalf("account pins: %+v %v", own, err)
	}
	app, err := p.GetAppAPIVersionPins("acme", "orders")
	if err != nil || len(app) != 1 || app[0].AccountID != id {
		t.Fatalf("app pins: %+v %v", app, err)
	}
}

func TestAPITransformerWaitsForADecision(t *testing.T) {
	p := newTestProvider(t)
	t.Cleanup(func() { _ = p.Close() })
	if err := p.SubmitAPITransformer("acme", "orders", "abc", 10); err != nil {
		t.Fatal(err)
	}
	if err := p.DecideAPITransformer("acme", "orders", "abc", rubix.APITransformerApproved, "admin"); err != nil {
		t.Fatal(err)
	}
	if err := p.SubmitAPITransformer("acme", "orders", "abc", 10); err != nil {
		t.Fatal(err)
	}
	files, err := p.GetAPITransformers("acme", "orders")
	if err != nil || len(files) != 1 || files[0].State != rubix.APITransformerApproved || files[0].DecidedBy != "admin" || files[0].DecidedAt.IsZero() {
		t.Fatalf("resubmitting changed the decision: %+v %v", files, err)
	}
	if pending, err := p.GetAPITransformersInState(rubix.APITransformerPending); err != nil || len(pending) != 0 {
		t.Fatalf("pending: %+v %v", pending, err)
	}
	if err := p.DecideAPITransformer("acme", "orders", "missing", rubix.APITransformerRejected, "admin"); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("unknown file: %v", err)
	}
}

func TestAPIServiceAccountCredentials(t *testing.T) {
	p := newTestProvider(t)
	t.Cleanup(func() { _ = p.Close() })
	id, err := p.SaveAPIServiceAccount(rubix.APIServiceAccount{Workspace: "ws", Name: " Billing "})
	if err != nil {
		t.Fatal(err)
	}
	account, err := p.GetAPIServiceAccount("ws", id)
	if err != nil || account.Name != "Billing" || account.Revision != 1 {
		t.Fatalf("account: %+v %v", account, err)
	}
	if _, err := p.GetAPIServiceAccount("other", id); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("another workspace read the account: %v", err)
	}
	stale := account
	account.Roles = []string{"reader"}
	if _, err := p.SaveAPIServiceAccount(account); err != nil {
		t.Fatal(err)
	}
	if _, err := p.SaveAPIServiceAccount(stale); !errors.Is(err, rubix.ErrAPIServiceAccountChanged) {
		t.Fatalf("stale save: %v", err)
	}

	secret, err := p.AddAPIServiceCredential("ws", id, "Production", rubix.APICredentialKey, "", false)
	if err != nil || secret == "" {
		t.Fatalf("add key: %q %v", secret, err)
	}
	if _, err := p.AddAPIServiceCredential("other", id, "Production", rubix.APICredentialKey, "", false); !errors.Is(err, rubix.ErrAPIServiceAccountChanged) {
		t.Fatalf("another workspace added a key: %v", err)
	}
	authenticated, err := p.AuthenticateAPIServiceAccount(secret, nil)
	if err != nil || authenticated.ID != id || authenticated.Credential.Name != "Production" || authenticated.Credential.Sandbox || len(authenticated.Roles) != 1 {
		t.Fatalf("authenticate: %+v %v", authenticated, err)
	}
	if _, err := p.AuthenticateAPIServiceAccount(secret+"x", nil); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("wrong key: %v", err)
	}
	var stored string
	if err := p.primaryConnection.QueryRow("SELECT `digest` FROM `api_credentials`").Scan(&stored); err != nil || stored == secret || len(stored) != 64 {
		t.Fatalf("stored digest: %q %v", stored, err)
	}

	credentials, err := p.GetAPIServiceCredentials("ws", id)
	if err != nil || len(credentials) != 1 {
		t.Fatalf("credentials: %+v %v", credentials, err)
	}
	if err := p.RevokeAPIServiceCredential("ws", id, credentials[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := p.AuthenticateAPIServiceAccount(secret, nil); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("revoked key: %v", err)
	}

	secret, err = p.AddAPIServiceCredential("ws", id, "Second", rubix.APICredentialKey, "", true)
	if err != nil {
		t.Fatal(err)
	}
	authenticated, err = p.AuthenticateAPIServiceAccount(secret, nil)
	if err != nil || !authenticated.Credential.Sandbox {
		t.Fatalf("authenticate sandbox: %+v %v", authenticated.Credential, err)
	}
	credentials, err = p.GetAPIServiceCredentials("ws", id)
	if err != nil || len(credentials) != 1 || !credentials[0].Sandbox {
		t.Fatalf("sandbox credentials: %+v %v", credentials, err)
	}
	account, _ = p.GetAPIServiceAccount("ws", id)
	account.Disabled = true
	if _, err := p.SaveAPIServiceAccount(account); err != nil {
		t.Fatal(err)
	}
	if _, err := p.AuthenticateAPIServiceAccount(secret, nil); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("disabled account: %v", err)
	}
}
