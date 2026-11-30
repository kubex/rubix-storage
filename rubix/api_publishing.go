package rubix

import (
	"errors"
	"time"
)

// ErrAPIDefinitionChanged is returned when an app's API definition was saved
// by another writer after the caller read it.
var ErrAPIDefinitionChanged = errors.New("the api definition changed since it was read")

// ErrAPIServiceAccountChanged is returned when a service account or one of its
// credentials was changed by someone else, or does not exist.
var ErrAPIServiceAccountChanged = errors.New("account or credential changed or is unavailable. Reopen it and try again")

// ErrAPIServiceAccountInput is returned for account or credential details
// that cannot be stored. Its message is written for the person entering them.
type ErrAPIServiceAccountInput string

func (e ErrAPIServiceAccountInput) Error() string { return string(e) }

// APIDefinition is where an app's published API is kept. The definition and
// each version's operations are large documents held outside this store, named
// here by the SHA-256 of their content.
type APIDefinition struct {
	VendorID string
	AppID    string
	// Generation counts saves. A save names the generation it read.
	Generation int64
	// Digest names the stored definition document.
	Digest    string
	UpdatedAt time.Time
	Versions  []APIVersion
}

// APIVersion is one public, locked version of an app's API.
type APIVersion struct {
	Version string // YYYY-MM
	Cut     string // YYYY-MM-DD, the day it became public
	// Digest names the stored operations of this version.
	Digest string
	// Announced is the day the retirement date was set, and Retires the last
	// day the version answers calls. Both are empty for a version with no
	// retirement date.
	Announced string
	Retires   string
}

// APIVersionPin is the version of an app's API a service account receives
// when a call does not name one.
type APIVersionPin struct {
	AccountID string
	Workspace string
	VendorID  string
	AppID     string
	Version   string
	PinnedAt  time.Time
}

// APITransformerState is how far a WASM transformer file is through vetting.
type APITransformerState string

const (
	// APITransformerPending files passed the automatic checks and wait for a
	// platform administrator.
	APITransformerPending APITransformerState = "pending"
	// APITransformerApproved files may serve calls.
	APITransformerApproved APITransformerState = "approved"
	APITransformerRejected APITransformerState = "rejected"
)

// APITransformer is the vetting record of one WASM file an app's API
// definition names. The file itself is held outside this store.
type APITransformer struct {
	VendorID    string
	AppID       string
	SHA256      string
	Size        int64
	State       APITransformerState
	SubmittedAt time.Time
	DecidedBy   string
	DecidedAt   time.Time
}

// API credential kinds.
const (
	APICredentialKey         = "API key"
	APICredentialCertificate = "Certificate"
)

// APIServiceAccount is a workspace's machine identity for calling published
// APIs. Its roles decide which operations it may call.
type APIServiceAccount struct {
	ID, Workspace, Name string
	Roles, Groups       []string
	// AnyIP lets the account call from any address. Otherwise the caller's
	// address must be in one of Groups.
	AnyIP bool `json:",omitempty"`
	// Preview lets the account call the latest, unreleased shape of an API
	// by asking for the version "latest".
	Preview  bool `json:",omitempty"`
	Disabled bool
	// Revision counts saves. A save names the revision it read.
	Revision int
}

// APIServiceCredential is an API key or client certificate of an account.
// Neither the secret nor its digest is exposed.
type APIServiceCredential struct {
	ID, Name, Kind string
	// Sandbox marks every call made with the credential as a test call. Apps
	// decide what a sandbox call does; the platform labels and records it.
	Sandbox bool `json:",omitempty"`
}

// AuthenticatedAPIServiceAccount is an account with the credential a call
// presented.
type AuthenticatedAPIServiceAccount struct {
	APIServiceAccount
	Credential APIServiceCredential
}

// APIFlagKind is what an APIFlag is raised against.
type APIFlagKind string

const (
	// APIFlagCredential flags one service account credential, by its ID.
	APIFlagCredential APIFlagKind = "credential"
	// APIFlagIP flags one source IP address.
	APIFlagIP APIFlagKind = "ip"
)

// APIFlagLevel is what a flag does to the calls of its subject.
type APIFlagLevel string

const (
	// APIFlagThrottled lets the subject make few calls.
	APIFlagThrottled APIFlagLevel = "throttled"
	// APIFlagBlocked refuses every call of the subject.
	APIFlagBlocked APIFlagLevel = "blocked"
)

// APIFlag is an automatic restriction on the calls one credential or source
// IP makes to an app's API. It is in force from Created until Until, unless
// it is lifted first.
type APIFlag struct {
	ID       string
	VendorID string
	AppID    string
	Kind     APIFlagKind
	// Value is the credential ID or the IP address.
	Value string
	// Workspace and Account are the workspace and service account the subject
	// was seen calling as, when known.
	Workspace string
	Account   string
	Level     APIFlagLevel
	Reason    string
	Created   time.Time
	Until     time.Time
	LiftedBy  string
	LiftedAt  time.Time
}

// Active reports whether the flag is in force at t.
func (f APIFlag) Active(t time.Time) bool { return f.LiftedAt.IsZero() && t.Before(f.Until) }
