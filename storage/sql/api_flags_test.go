package sql

import (
	"errors"
	"testing"
	"time"

	"github.com/kubex/rubix-storage/rubix"
)

func TestAPIFlagIsActiveUntilItEndsOrIsLifted(t *testing.T) {
	p := newTestProvider(t)
	t.Cleanup(func() { _ = p.Close() })
	now := time.Now().UTC().Truncate(time.Second)

	blocked, err := p.AddAPIFlag(rubix.APIFlag{VendorID: "acme", AppID: "orders", Kind: rubix.APIFlagIP, Value: "203.0.113.9", Level: rubix.APIFlagBlocked, Reason: "probing", Created: now, Until: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	throttled, err := p.AddAPIFlag(rubix.APIFlag{VendorID: "acme", AppID: "orders", Kind: rubix.APIFlagCredential, Value: "cred-1", Workspace: "ws", Account: "acct", Level: rubix.APIFlagThrottled, Created: now.Add(time.Second), Until: now.Add(10 * time.Minute)})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := p.AddAPIFlag(rubix.APIFlag{VendorID: "acme", AppID: "orders", Kind: rubix.APIFlagIP, Value: "198.51.100.1", Level: rubix.APIFlagBlocked, Created: now.Add(-2 * time.Hour), Until: now.Add(-time.Hour)}); err != nil {
		t.Fatal(err)
	}
	if _, err := p.AddAPIFlag(rubix.APIFlag{VendorID: "acme", AppID: "other", Kind: rubix.APIFlagIP, Value: "203.0.113.9", Level: rubix.APIFlagBlocked, Created: now, Until: now.Add(time.Hour)}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []rubix.APIFlag{
		{VendorID: "acme", AppID: "orders", Kind: "user", Value: "x", Level: rubix.APIFlagBlocked, Created: now, Until: now.Add(time.Hour)},
		{VendorID: "acme", AppID: "orders", Kind: rubix.APIFlagIP, Value: "x", Level: "warned", Created: now, Until: now.Add(time.Hour)},
		{VendorID: "acme", AppID: "orders", Kind: rubix.APIFlagIP, Value: "x", Level: rubix.APIFlagBlocked, Created: now, Until: now},
		{Kind: rubix.APIFlagIP, Value: "x", Level: rubix.APIFlagBlocked, Created: now, Until: now.Add(time.Hour)},
	} {
		if _, err := p.AddAPIFlag(bad); err == nil {
			t.Fatalf("stored %+v", bad)
		}
	}

	active, err := p.GetActiveAPIFlags("acme", "orders", "", time.Now())
	if err != nil || len(active) != 2 || active[0].ID != throttled || active[1].ID != blocked {
		t.Fatalf("active: %+v %v", active, err)
	}
	if got := active[0]; got.Workspace != "ws" || got.Account != "acct" || got.Kind != rubix.APIFlagCredential || !got.Until.Equal(now.Add(10*time.Minute)) {
		t.Fatalf("read back: %+v", got)
	}
	if mine, err := p.GetActiveAPIFlags("", "", "ws", time.Now()); err != nil || len(mine) != 1 || mine[0].ID != throttled {
		t.Fatalf("workspace: %+v %v", mine, err)
	}
	if all, err := p.GetActiveAPIFlags("", "", "", time.Now()); err != nil || len(all) != 3 {
		t.Fatalf("all: %+v %v", all, err)
	}

	if later, err := p.GetActiveAPIFlags("acme", "orders", "", now.Add(2*time.Hour)); err != nil || len(later) != 0 {
		t.Fatalf("flags past their end: %+v %v", later, err)
	}
	if err := p.LiftAPIFlag("acme", "orders", blocked, "dev@acme", now.Add(2*time.Hour)); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("lifted a flag past its end: %v", err)
	}

	if err := p.LiftAPIFlag("acme", "other", blocked, "dev@acme", time.Now()); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("lifted another app's flag: %v", err)
	}
	if err := p.LiftAPIFlag("acme", "orders", blocked, "dev@acme", time.Now()); err != nil {
		t.Fatal(err)
	}
	if err := p.LiftAPIFlag("acme", "orders", blocked, "dev@acme", time.Now()); !errors.Is(err, rubix.ErrNoResultFound) {
		t.Fatalf("lifted twice: %v", err)
	}
	if active, _ := p.GetActiveAPIFlags("acme", "orders", "", time.Now()); len(active) != 1 || active[0].ID != throttled {
		t.Fatalf("still active after lifting: %+v", active)
	}

	recent, err := p.GetAPIFlags("acme", "orders", now.Add(-30*time.Minute))
	if err != nil || len(recent) != 2 {
		t.Fatalf("recent: %+v %v", recent, err)
	}
	lifted := recent[1]
	if lifted.ID != blocked || lifted.LiftedBy != "dev@acme" || lifted.LiftedAt.IsZero() || lifted.Active(time.Now()) {
		t.Fatalf("lifted flag: %+v", lifted)
	}
	if older, _ := p.GetAPIFlags("acme", "orders", now.Add(-90*time.Minute)); len(older) != 3 {
		t.Fatalf("a flag that ended within the window is missing: %+v", older)
	}
}
