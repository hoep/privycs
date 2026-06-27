package usecases

import (
	"context"
	"errors"
	"testing"
)

// TestValidateCIDRFormat covers both the valid and invalid branches of ValidateCIDRFormat.
func TestValidateCIDRFormat(t *testing.T) {
	calc := NewAllowedIPsCalculator(&MockAccessControlResolver{})

	tests := []struct {
		name    string
		cidr    string
		wantErr bool
	}{
		{"valid ipv4 cidr", "10.1.0.0/16", false},
		{"valid single host", "192.168.1.5/32", false},
		{"valid ipv6 cidr", "fd00::/64", false},
		{"missing mask", "10.1.0.0", true},
		{"garbage", "not-a-cidr", true},
		{"empty", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := calc.ValidateCIDRFormat(tt.cidr)
			if tt.wantErr && err == nil {
				t.Errorf("expected error for %q, got nil", tt.cidr)
			}
			if !tt.wantErr && err != nil {
				t.Errorf("expected no error for %q, got: %v", tt.cidr, err)
			}
		})
	}
}

// TestGetUserPermittedNetworkCIDRs_Success verifies deny entries are filtered out.
func TestGetUserPermittedNetworkCIDRs_Success(t *testing.T) {
	mock := &MockAccessControlResolver{
		permittedNetworks: []NetworkPermission{
			{NetworkCIDR: "10.1.0.0/16", AccessType: "full"},
			{NetworkCIDR: "10.2.0.0/16", AccessType: "restricted"},
			{NetworkCIDR: "10.9.0.0/16", AccessType: "deny"}, // must be excluded
		},
	}
	calc := NewAllowedIPsCalculator(mock)

	cidrs, err := calc.GetUserPermittedNetworkCIDRs(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(cidrs) != 2 {
		t.Fatalf("expected 2 CIDRs (deny filtered), got %d: %v", len(cidrs), cidrs)
	}
	for _, c := range cidrs {
		if c == "10.9.0.0/16" {
			t.Errorf("deny CIDR should have been excluded, got %v", cidrs)
		}
	}
}

// TestGetUserPermittedNetworkCIDRs_Empty exercises the no-permissions branch.
func TestGetUserPermittedNetworkCIDRs_Empty(t *testing.T) {
	calc := NewAllowedIPsCalculator(&MockAccessControlResolver{})
	cidrs, err := calc.GetUserPermittedNetworkCIDRs(context.Background(), "user-1")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(cidrs) != 0 {
		t.Errorf("expected empty result, got %v", cidrs)
	}
}

// TestGetUserPermittedNetworkCIDRs_RepoError exercises the error-propagation branch.
func TestGetUserPermittedNetworkCIDRs_RepoError(t *testing.T) {
	mock := &MockAccessControlResolver{returnError: errors.New("resolver down")}
	calc := NewAllowedIPsCalculator(mock)

	cidrs, err := calc.GetUserPermittedNetworkCIDRs(context.Background(), "user-1")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if cidrs != nil {
		t.Errorf("expected nil result on error, got %v", cidrs)
	}
}

// TestCalculateAllowedIPsForMultiplePeers_Mixed drives both the success and
// failure branches: one peer with valid access, one with empty inputs (error).
func TestCalculateAllowedIPsForMultiplePeers_Mixed(t *testing.T) {
	mock := &MockAccessControlResolver{
		permittedNetworks: []NetworkPermission{
			{NetworkCIDR: "10.1.0.0/16", AccessType: "full"},
		},
	}
	calc := NewAllowedIPsCalculator(mock)

	reqs := []PeerAllowedIPsRequest{
		{PeerID: "peer-ok", UserID: "user-1", RequestedIPs: []string{"10.1.5.0/24"}},
		{PeerID: "peer-bad", UserID: "", RequestedIPs: []string{"10.1.5.0/24"}}, // empty user -> error
	}

	results, err := calc.CalculateAllowedIPsForMultiplePeers(context.Background(), reqs)
	if err != nil {
		t.Fatalf("expected no top-level error, got: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	ok := results["peer-ok"]
	if ok == nil || len(ok.CalculatedIPs) != 1 || ok.CalculatedIPs[0] != "10.1.5.0/24" {
		t.Errorf("peer-ok: expected calculated [10.1.5.0/24], got %+v", ok)
	}

	bad := results["peer-bad"]
	if bad == nil || !bad.WasRestricted || bad.RestrictionReason == "" {
		t.Errorf("peer-bad: expected restricted result with reason, got %+v", bad)
	}
}

// TestCalculateAllowedIPsForMultiplePeers_Empty handles the no-requests case.
func TestCalculateAllowedIPsForMultiplePeers_Empty(t *testing.T) {
	calc := NewAllowedIPsCalculator(&MockAccessControlResolver{})
	results, err := calc.CalculateAllowedIPsForMultiplePeers(context.Background(), nil)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(results) != 0 {
		t.Errorf("expected empty results map, got %v", results)
	}
}
