package main

import (
	"strings"
	"testing"
)

func strp(s string) *string { return &s }

func TestGrantRequestValidation(t *testing.T) {
	ok := func() GrantAccessFromMatrixRequest {
		return GrantAccessFromMatrixRequest{UserID: strp("anna"), NetworkID: strp("net-1"), AccessType: "full"}
	}
	cases := []struct {
		name    string
		mutate  func(r *GrantAccessFromMatrixRequest)
		wantErr string
	}{
		{"valid full grant", func(*GrantAccessFromMatrixRequest) {}, ""},
		// The console offered these, the database refused them (500).
		{"ssh_only is a valid type", func(r *GrantAccessFromMatrixRequest) { r.AccessType = "ssh_only" }, ""},
		{"custom with ports is a valid type", func(r *GrantAccessFromMatrixRequest) { r.AccessType = "custom"; r.AllowedPorts = []int{22} }, ""},
		// The agents open the whole network for custom without a list.
		{"custom without a list", func(r *GrantAccessFromMatrixRequest) { r.AccessType = "custom" }, "needs allowed_ports"},
		{"restricted without a list", func(r *GrantAccessFromMatrixRequest) { r.AccessType = "restricted" }, "needs allowed_ports"},
		{"restricted with protocols", func(r *GrantAccessFromMatrixRequest) {
			r.AccessType = "restricted"
			r.AllowedProtocols = []string{"icmp"}
		}, ""},
		// No agent enforces denied_ports.
		{"denied ports refused", func(r *GrantAccessFromMatrixRequest) { r.DeniedPorts = []int{25} }, "denied_ports is not supported"},
		{"unknown type", func(r *GrantAccessFromMatrixRequest) { r.AccessType = "banana" }, "unknown access type"},
		// The grant dialog sent an empty network id when the target type was lost.
		{"empty network id is no target", func(r *GrantAccessFromMatrixRequest) { r.NetworkID = strp("") }, "exactly one of: a network"},
		{"two targets", func(r *GrantAccessFromMatrixRequest) { r.AppliesToAllNetworks = true }, "exactly one of: a network"},
		{"no subject", func(r *GrantAccessFromMatrixRequest) { r.UserID = nil }, "exactly one of: a user"},
		{"all users instead of a user", func(r *GrantAccessFromMatrixRequest) { r.UserID = nil; r.AppliesToAllUsers = true }, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := ok()
			tc.mutate(&req)
			got := req.normalizeAndValidate()
			if tc.wantErr == "" && got != "" {
				t.Fatalf("want valid, got %q", got)
			}
			if tc.wantErr != "" && !strings.Contains(got, tc.wantErr) {
				t.Fatalf("want %q, got %q", tc.wantErr, got)
			}
		})
	}
}

// Empty IDs from the form are cleared, so they never reach the database.
func TestGrantRequestValidation_EmptyIDsCleared(t *testing.T) {
	req := GrantAccessFromMatrixRequest{UserID: strp("anna"), UserGroupID: strp(" "), NetworkID: strp("net-1"), NetworkGroupID: strp(""), AccessType: "full"}
	if msg := req.normalizeAndValidate(); msg != "" {
		t.Fatalf("want valid, got %q", msg)
	}
	if req.UserGroupID != nil || req.NetworkGroupID != nil {
		t.Fatal("empty group ids must be cleared")
	}
}
