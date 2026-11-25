package sql

import (
	"testing"

	"github.com/kubex/rubix-storage/rubix"
)

func TestResolvedMembersUseWorkspaceOIDCUsers(t *testing.T) {
	p := newTestProvider(t)
	defer p.Close()
	for _, user := range []string{"native", "oidc_a", "oidc_b", "oidc_missing"} {
		if err := p.AddUserToWorkspace("ws", user, rubix.MembershipTypeMember, ""); err != nil {
			t.Fatal(err)
		}
	}
	for ws, user := range map[string]rubix.WorkspaceUser{
		"ws":    {UserID: "oidc_a", Name: "Alice", Email: "a@example.com", OIDCProvider: "idp-1"},
		"other": {UserID: "oidc_b", Name: "Other workspace", OIDCProvider: "idp-2"},
	} {
		if err := p.CreateWorkspaceUser(ws, user); err != nil {
			t.Fatal(err)
		}
	}
	members, err := p.GetResolvedMembers("ws", rubix.MemberFilter{})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]rubix.ResolvedMember{}
	for _, m := range members {
		got[m.UserID] = m
	}
	if a := got["oidc_a"]; a.Source != "oidc" || a.ProviderID != "idp-1" || a.Name != "Alice" || a.Email != "a@example.com" {
		t.Errorf("oidc_a: %+v", a)
	}
	if b := got["oidc_b"]; b.Source != "oidc" || b.ProviderID != "" || b.Name == "Other workspace" {
		t.Errorf("oidc_b resolved from another workspace: %+v", b)
	}
	if got["oidc_missing"].Source != "oidc" || got["native"].Source != "native" || len(got) != 4 {
		t.Errorf("sources: %+v", got)
	}

	one, err := p.GetResolvedMembers("ws", rubix.MemberFilter{UserIDs: []string{"oidc_a"}})
	if err != nil || len(one) != 1 || one[0].Name != "Alice" || one[0].ProviderID != "idp-1" {
		t.Errorf("single user: %+v, %v", one, err)
	}
}
