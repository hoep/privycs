package config

import (
	"strings"
	"testing"
)

// TestWS5_GenerateTimeBasedRules_PlaceholderEmpty documents the current
// placeholder behaviour: time-based access grants are not yet supported, so
// the generator returns an empty (non-nil) slice regardless of inputs.
func TestWS5_GenerateTimeBasedRules_PlaceholderEmpty(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := &PeerInfo{ID: "p1", VPNIPv4: "10.8.0.5"}

	rules := gen.GenerateTimeBasedRules(peer, []interface{}{"grant-a", "grant-b"})
	if rules == nil {
		t.Fatal("GenerateTimeBasedRules should return a non-nil slice")
	}
	if len(rules) != 0 {
		t.Errorf("placeholder must return no rules, got %d: %v", len(rules), rules)
	}

	// Nil peer / nil grants must also be safe.
	if got := gen.GenerateTimeBasedRules(nil, nil); len(got) != 0 {
		t.Errorf("expected empty result for nil inputs, got %v", got)
	}
}

// TestWS5_PostDownCleanup_CustomAccessType exercises the "custom" branch of
// GeneratePostDownCleanup, which the existing tests skip.
func TestWS5_PostDownCleanup_CustomAccessType(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := &PeerInfo{ID: "p1", VPNIPv4: "10.8.0.5"}

	restrictions := []AccessRestriction{
		{
			NetworkID:        "n1",
			AccessType:       "custom",
			AllowedProtocols: []string{"tcp"},
			AllowedPorts:     []int{8080},
			DeniedPorts:      []int{23},
		},
	}
	networks := map[string]Network{
		"n1": {ID: "n1", NetworkCIDR: "192.168.50.0/24", Name: "custom"},
	}

	cleanup := gen.GeneratePostDownCleanup(peer, nil, restrictions, networks)
	if len(cleanup) == 0 {
		t.Fatal("expected cleanup commands for custom restriction")
	}

	joined := strings.Join(cleanup, "\n")
	// Final REJECT removal.
	if !strings.Contains(joined, "-D FORWARD -s 10.8.0.5 -d 192.168.50.0/24 -j REJECT") {
		t.Error("missing default REJECT cleanup for custom restriction")
	}
	// Denied-port REJECT removal.
	if !strings.Contains(joined, "--dport 23 -j REJECT") {
		t.Error("missing denied-port (23) cleanup for custom restriction")
	}
	// Allowed protocol+port ACCEPT removal.
	if !strings.Contains(joined, "-p tcp --dport 8080 -j ACCEPT") {
		t.Error("missing allowed-port (8080) cleanup for custom restriction")
	}
	// Every command must be a delete with error suppression.
	for _, c := range cleanup {
		if !strings.Contains(c, "-D FORWARD") {
			t.Errorf("cleanup command should use -D FORWARD: %s", c)
		}
		if !strings.Contains(c, "2>/dev/null || true") {
			t.Errorf("cleanup command should suppress errors: %s", c)
		}
	}
}

// TestWS5_PostDownCleanup_IPv6Peer ensures the IPv6 cleanup branch runs.
func TestWS5_PostDownCleanup_IPv6Peer(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := &PeerInfo{ID: "p1", VPNIPv6: "fd00::5"}

	denied := []Network{{ID: "n1", NetworkCIDR: "2001:db8:100::/48", Name: "v6"}}
	cleanup := gen.GeneratePostDownCleanup(peer, denied, nil, nil)

	if len(cleanup) != 1 {
		t.Fatalf("expected 1 IPv6 cleanup command, got %d: %v", len(cleanup), cleanup)
	}
	if !strings.Contains(cleanup[0], "ip6tables -D FORWARD -s fd00::5") {
		t.Errorf("expected ip6tables delete rule, got: %s", cleanup[0])
	}
	if !strings.Contains(cleanup[0], "icmp6-adm-prohibited") {
		t.Errorf("IPv6 cleanup must use icmp6 reject message, got: %s", cleanup[0])
	}
}

// TestWS5_PostDownCleanup_InvalidCIDRSkipped covers the ParseCIDR error path.
func TestWS5_PostDownCleanup_InvalidCIDRSkipped(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := &PeerInfo{ID: "p1", VPNIPv4: "10.8.0.5"}

	denied := []Network{
		{ID: "bad", NetworkCIDR: "not-a-cidr"},
		{ID: "ok", NetworkCIDR: "192.168.9.0/24"},
	}
	cleanup := gen.GeneratePostDownCleanup(peer, denied, nil, nil)
	if len(cleanup) != 1 {
		t.Fatalf("expected only the valid CIDR to produce cleanup, got %d", len(cleanup))
	}
	if !strings.Contains(cleanup[0], "192.168.9.0/24") {
		t.Errorf("expected cleanup for valid CIDR, got: %s", cleanup[0])
	}
}
