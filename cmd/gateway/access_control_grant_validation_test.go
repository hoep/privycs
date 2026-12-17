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
		{"custom is a valid type", func(r *GrantAccessFromMatrixRequest) { r.AccessType = "custom" }, ""},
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
