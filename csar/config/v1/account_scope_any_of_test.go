package configv1

import (
	"slices"
	"testing"

	"google.golang.org/protobuf/proto"
)

func TestAccountScopePolicyWireRetainsVersionOrderAndPresence(t *testing.T) {
	for _, policy := range []*AccountScopeAnyOf{{PolicyVersion: 1, Scopes: []string{"a:read", "b:read"}}, {PolicyVersion: 1}, {PolicyVersion: 2, Scopes: []string{"b:read"}}} {
		raw, err := proto.Marshal(policy)
		if err != nil {
			t.Fatal(err)
		}
		var got AccountScopeAnyOf
		if err := proto.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if got.GetPolicyVersion() != policy.GetPolicyVersion() || !slices.Equal(got.GetScopes(), policy.GetScopes()) {
			t.Fatal("policy changed in protobuf transport")
		}
	}
}
