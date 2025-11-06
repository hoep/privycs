package config

import (
	"strings"
	"testing"
)

// ============================================================================
// TEST HELPER FUNCTIONS
// ============================================================================

func createTestPeerIPv4() *PeerInfo {
	return &PeerInfo{
		ID:        "peer-test-1",
		VPNIPv4:   "10.8.0.5",
		VPNIPv6:   "",
		UserID:    "user-123",
		PublicKey: "test-public-key",
	}
}

func createTestPeerIPv6() *PeerInfo {
	return &PeerInfo{
		ID:        "peer-test-2",
		VPNIPv4:   "",
		VPNIPv6:   "fd00::5",
		UserID:    "user-456",
		PublicKey: "test-public-key-ipv6",
	}
}

func createTestPeerDualStack() *PeerInfo {
	return &PeerInfo{
		ID:        "peer-test-3",
		VPNIPv4:   "10.8.0.10",
		VPNIPv6:   "fd00::10",
		UserID:    "user-789",
		PublicKey: "test-public-key-dual",
	}
}

func createTestNetwork(id, cidr, name string) Network {
	return Network{
		ID:          id,
		NetworkCIDR: cidr,
		Name:        name,
	}
}

// ============================================================================
// DENY RULES TESTS
// ============================================================================

func TestGenerateDenyRules_SingleNetworkIPv4(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "192.168.100.0/24", "Production Network"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	if len(rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(rules))
	}

	expectedRule := "iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT --reject-with icmp-net-prohibited"
	if rules[0] != expectedRule {
		t.Errorf("Rule mismatch.\nExpected: %s\nGot:      %s", expectedRule, rules[0])
	}
}

func TestGenerateDenyRules_SingleNetworkIPv6(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv6()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "2001:db8:100::/48", "Production Network IPv6"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	if len(rules) != 1 {
		t.Errorf("Expected 1 rule, got %d", len(rules))
	}

	expectedRule := "ip6tables -I FORWARD 1 -s fd00::5 -d 2001:db8:100::/48 -j REJECT --reject-with icmp6-adm-prohibited"
	if rules[0] != expectedRule {
		t.Errorf("Rule mismatch.\nExpected: %s\nGot:      %s", expectedRule, rules[0])
	}
}

func TestGenerateDenyRules_MultipleNetworks(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "192.168.100.0/24", "Production"),
		createTestNetwork("net-2", "192.168.200.0/24", "Staging"),
		createTestNetwork("net-3", "10.20.0.0/16", "Internal"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	if len(rules) != 3 {
		t.Errorf("Expected 3 rules, got %d", len(rules))
	}

	// Verify all networks are covered
	for i, network := range deniedNetworks {
		if !strings.Contains(rules[i], network.NetworkCIDR) {
			t.Errorf("Rule %d missing network %s", i, network.NetworkCIDR)
		}
	}
}

func TestGenerateDenyRules_DualStackPeer(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerDualStack()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "192.168.100.0/24", "IPv4 Network"),
		createTestNetwork("net-2", "2001:db8:100::/48", "IPv6 Network"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	if len(rules) != 2 {
		t.Errorf("Expected 2 rules (1 IPv4 + 1 IPv6), got %d", len(rules))
	}

	// Check for IPv4 rule
	hasIPv4Rule := false
	for _, rule := range rules {
		if strings.Contains(rule, "iptables") && strings.Contains(rule, "192.168.100.0/24") {
			hasIPv4Rule = true
		}
	}
	if !hasIPv4Rule {
		t.Error("Missing IPv4 DENY rule")
	}

	// Check for IPv6 rule
	hasIPv6Rule := false
	for _, rule := range rules {
		if strings.Contains(rule, "ip6tables") && strings.Contains(rule, "2001:db8:100::/48") {
			hasIPv6Rule = true
		}
	}
	if !hasIPv6Rule {
		t.Error("Missing IPv6 DENY rule")
	}
}

func TestGenerateDenyRules_EmptyNetworkList(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()
	deniedNetworks := []Network{}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for empty network list, got %d", len(rules))
	}
}

func TestGenerateDenyRules_NilPeer(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "192.168.100.0/24", "Test"),
	}

	rules := gen.GenerateDenyRules(nil, deniedNetworks)

	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for nil peer, got %d", len(rules))
	}
}

func TestGenerateDenyRules_InvalidCIDR(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "invalid-cidr", "Invalid"),
		createTestNetwork("net-2", "192.168.100.0/24", "Valid"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	// Should skip invalid CIDR and only create rule for valid one
	if len(rules) != 1 {
		t.Errorf("Expected 1 rule (skipping invalid CIDR), got %d", len(rules))
	}

	if !strings.Contains(rules[0], "192.168.100.0/24") {
		t.Error("Valid network rule not generated")
	}
}

// ============================================================================
// PROTOCOL RESTRICTION RULES TESTS
// ============================================================================

func TestGenerateProtocolRestrictionRules_SSHOnly(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "ssh_only",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "SSH Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Should have 2 rules: ACCEPT tcp/22, REJECT all others
	if len(rules) != 2 {
		t.Errorf("Expected 2 rules for ssh_only, got %d", len(rules))
	}

	// Check for ACCEPT rule
	hasAcceptRule := false
	for _, rule := range rules {
		if strings.Contains(rule, "ACCEPT") && strings.Contains(rule, "--dport 22") {
			hasAcceptRule = true
		}
	}
	if !hasAcceptRule {
		t.Error("Missing SSH ACCEPT rule")
	}

	// Check for REJECT rule
	hasRejectRule := false
	for _, rule := range rules {
		if strings.Contains(rule, "REJECT") && strings.Contains(rule, "192.168.50.0/24") {
			hasRejectRule = true
		}
	}
	if !hasRejectRule {
		t.Error("Missing default REJECT rule")
	}
}

func TestGenerateProtocolRestrictionRules_WebOnly(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "web_only",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "Web Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Should have 3 rules: ACCEPT tcp/80, ACCEPT tcp/443, REJECT all others
	if len(rules) != 3 {
		t.Errorf("Expected 3 rules for web_only, got %d", len(rules))
	}

	// Check for HTTP ACCEPT rule
	hasHTTPRule := false
	for _, rule := range rules {
		if strings.Contains(rule, "ACCEPT") && strings.Contains(rule, "--dport 80") {
			hasHTTPRule = true
		}
	}
	if !hasHTTPRule {
		t.Error("Missing HTTP ACCEPT rule")
	}

	// Check for HTTPS ACCEPT rule
	hasHTTPSRule := false
	for _, rule := range rules {
		if strings.Contains(rule, "ACCEPT") && strings.Contains(rule, "--dport 443") {
			hasHTTPSRule = true
		}
	}
	if !hasHTTPSRule {
		t.Error("Missing HTTPS ACCEPT rule")
	}
}

func TestGenerateProtocolRestrictionRules_RDPOnly(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "rdp_only",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "RDP Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Should have 2 rules: ACCEPT tcp/3389, REJECT all others
	if len(rules) != 2 {
		t.Errorf("Expected 2 rules for rdp_only, got %d", len(rules))
	}

	// Check for RDP ACCEPT rule
	hasRDPRule := false
	for _, rule := range rules {
		if strings.Contains(rule, "ACCEPT") && strings.Contains(rule, "--dport 3389") {
			hasRDPRule = true
		}
	}
	if !hasRDPRule {
		t.Error("Missing RDP ACCEPT rule")
	}
}

func TestGenerateProtocolRestrictionRules_CustomPorts(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "custom",
			AllowedProtocols: []string{"tcp", "udp"},
			AllowedPorts:     []int{8080, 8443, 9090},
			DeniedPorts:      []int{23, 3389},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "Custom Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Should have:
	// - 2 DENY rules (23, 3389)
	// - 6 ACCEPT rules (3 ports × 2 protocols)
	// - 1 default REJECT
	expectedRuleCount := 2 + 6 + 1
	if len(rules) != expectedRuleCount {
		t.Errorf("Expected %d rules for custom, got %d", expectedRuleCount, len(rules))
	}

	// Check for denied port rules (should use -I FORWARD 1)
	deniedPortsFound := 0
	for _, rule := range rules {
		if strings.Contains(rule, "-I FORWARD 1") && strings.Contains(rule, "REJECT") {
			if strings.Contains(rule, "--dport 23") || strings.Contains(rule, "--dport 3389") {
				deniedPortsFound++
			}
		}
	}
	if deniedPortsFound != 2 {
		t.Errorf("Expected 2 denied port rules, found %d", deniedPortsFound)
	}

	// Check for allowed port rules
	allowedPortsFound := 0
	for _, rule := range rules {
		if strings.Contains(rule, "ACCEPT") {
			if strings.Contains(rule, "--dport 8080") ||
				strings.Contains(rule, "--dport 8443") ||
				strings.Contains(rule, "--dport 9090") {
				allowedPortsFound++
			}
		}
	}
	if allowedPortsFound != 6 { // 3 ports × 2 protocols
		t.Errorf("Expected 6 allowed port rules, found %d", allowedPortsFound)
	}
}

func TestGenerateProtocolRestrictionRules_FullAccess(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "full",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "Full Access Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Full access should generate no rules (relies on general ACCEPT)
	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for full access, got %d", len(rules))
	}
}

func TestGenerateProtocolRestrictionRules_EmptyRestrictions(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()
	restrictions := []AccessRestriction{}
	networks := map[string]Network{}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for empty restrictions, got %d", len(rules))
	}
}

func TestGenerateProtocolRestrictionRules_IPv6(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv6()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "ssh_only",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "2001:db8:50::/48", "IPv6 SSH Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Should generate ip6tables rules
	hasIPv6Rule := false
	for _, rule := range rules {
		if strings.Contains(rule, "ip6tables") {
			hasIPv6Rule = true
		}
	}
	if !hasIPv6Rule {
		t.Error("Missing IPv6 protocol restriction rules")
	}
}

// ============================================================================
// INTEGRATE WITH POSTUP TESTS
// ============================================================================

func TestIntegrateWithPostUp_ProperOrdering(t *testing.T) {
	gen := NewFirewallRuleGenerator()

	basePostUp := []string{
		"sysctl -w net.ipv4.ip_forward=1",
		"iptables -A FORWARD -i wg0 -j ACCEPT",
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
	}

	denyRules := []string{
		"iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT --reject-with icmp-net-prohibited",
	}

	protocolRules := []string{
		"iptables -A FORWARD -s 10.8.0.5 -d 192.168.50.0/24 -p tcp --dport 22 -j ACCEPT",
		"iptables -A FORWARD -s 10.8.0.5 -d 192.168.50.0/24 -j REJECT --reject-with icmp-net-prohibited",
	}

	integrated := gen.IntegrateWithPostUp(basePostUp, denyRules, protocolRules)

	// Verify ordering:
	// 1. sysctl
	// 2. DENY rules
	// 3. Protocol restriction rules
	// 4. General FORWARD
	// 5. NAT

	if len(integrated) < 5 {
		t.Fatalf("Expected at least 5 commands, got %d", len(integrated))
	}

	// Check sysctl comes first
	if !strings.Contains(integrated[0], "sysctl") {
		t.Error("sysctl should be first command")
	}

	// Check DENY rule comes before general FORWARD
	denyIndex := -1
	forwardIndex := -1
	natIndex := -1

	for i, cmd := range integrated {
		if strings.Contains(cmd, "REJECT") && strings.Contains(cmd, "192.168.100.0/24") {
			denyIndex = i
		}
		if strings.Contains(cmd, "FORWARD") && strings.Contains(cmd, "ACCEPT") && strings.Contains(cmd, "wg0") {
			forwardIndex = i
		}
		if strings.Contains(cmd, "POSTROUTING") {
			natIndex = i
		}
	}

	if denyIndex == -1 || forwardIndex == -1 || natIndex == -1 {
		t.Fatal("Could not find expected rules in integrated commands")
	}

	if denyIndex >= forwardIndex {
		t.Error("DENY rules should come before general FORWARD rules")
	}

	if forwardIndex >= natIndex {
		t.Error("FORWARD rules should come before NAT rules")
	}
}

func TestIntegrateWithPostUp_EmptyRules(t *testing.T) {
	gen := NewFirewallRuleGenerator()

	basePostUp := []string{
		"sysctl -w net.ipv4.ip_forward=1",
		"iptables -A FORWARD -i wg0 -j ACCEPT",
	}

	integrated := gen.IntegrateWithPostUp(basePostUp, []string{}, []string{})

	// Should return base commands unchanged
	if len(integrated) != len(basePostUp) {
		t.Errorf("Expected %d commands, got %d", len(basePostUp), len(integrated))
	}
}

// ============================================================================
// POSTDOWN CLEANUP TESTS
// ============================================================================

func TestGeneratePostDownCleanup_DenyRules(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()
	deniedNetworks := []Network{
		createTestNetwork("net-1", "192.168.100.0/24", "Production"),
	}

	cleanup := gen.GeneratePostDownCleanup(peer, deniedNetworks, []AccessRestriction{}, map[string]Network{})

	if len(cleanup) != 1 {
		t.Errorf("Expected 1 cleanup command, got %d", len(cleanup))
	}

	// Check for -D (delete) instead of -I (insert)
	if !strings.Contains(cleanup[0], "-D FORWARD") {
		t.Error("Cleanup should use -D FORWARD to delete rules")
	}

	// Check for error suppression
	if !strings.Contains(cleanup[0], "2>/dev/null || true") {
		t.Error("Cleanup should include error suppression")
	}
}

func TestGeneratePostDownCleanup_ProtocolRestrictions(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-1",
			AccessType:       "ssh_only",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "SSH Network"),
	}

	cleanup := gen.GeneratePostDownCleanup(peer, []Network{}, restrictions, networks)

	// Should generate cleanup for both ACCEPT and REJECT rules
	if len(cleanup) < 2 {
		t.Errorf("Expected at least 2 cleanup commands, got %d", len(cleanup))
	}

	// All commands should use -D
	for _, cmd := range cleanup {
		if !strings.Contains(cmd, "-D FORWARD") {
			t.Errorf("Cleanup command should use -D: %s", cmd)
		}
	}
}

// ============================================================================
// VALIDATION TESTS
// ============================================================================

func TestValidateFirewallRules_ValidRules(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	rules := []string{
		"iptables -I FORWARD 1 -s 10.8.0.5 -d 192.168.100.0/24 -j REJECT --reject-with icmp-net-prohibited",
		"iptables -A FORWARD -s 10.8.0.5 -p tcp --dport 22 -j ACCEPT",
		"ip6tables -I FORWARD 1 -s fd00::5 -d 2001:db8::/32 -j REJECT --reject-with icmp6-adm-prohibited",
	}

	errors := gen.ValidateFirewallRules(rules)

	if len(errors) > 0 {
		t.Errorf("Expected no validation errors for valid rules, got %d errors", len(errors))
		for _, err := range errors {
			t.Logf("  - %v", err)
		}
	}
}

func TestValidateFirewallRules_EmptyRule(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	rules := []string{
		"iptables -A FORWARD -j ACCEPT",
		"",
		"iptables -A FORWARD -j REJECT",
	}

	errors := gen.ValidateFirewallRules(rules)

	if len(errors) == 0 {
		t.Error("Expected validation error for empty rule")
	}
}

func TestValidateFirewallRules_InvalidCommand(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	rules := []string{
		"echo 'test'",
		"iptables -A FORWARD -j ACCEPT",
	}

	errors := gen.ValidateFirewallRules(rules)

	if len(errors) == 0 {
		t.Error("Expected validation error for non-iptables command")
	}
}

func TestValidateFirewallRules_DangerousDROP(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	rules := []string{
		"iptables -A INPUT -j DROP", // DROP on INPUT chain (dangerous!)
		"iptables -A FORWARD -j DROP",
	}

	errors := gen.ValidateFirewallRules(rules)

	// Should warn about DROP on INPUT chain
	hasInputWarning := false
	for _, err := range errors {
		if strings.Contains(err.Error(), "INPUT") || strings.Contains(err.Error(), "DROP") {
			hasInputWarning = true
		}
	}

	if !hasInputWarning {
		t.Error("Expected warning about DROP outside FORWARD chain")
	}
}

// ============================================================================
// EDGE CASE TESTS
// ============================================================================

func TestGenerateDenyRules_PeerWithoutIPv4(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := &PeerInfo{
		ID:        "peer-ipv6-only",
		VPNIPv4:   "", // No IPv4
		VPNIPv6:   "fd00::5",
		UserID:    "user-123",
		PublicKey: "test-key",
	}

	deniedNetworks := []Network{
		createTestNetwork("net-1", "192.168.100.0/24", "IPv4 Network"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	// Should skip IPv4 network since peer has no IPv4 address
	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for IPv4 network with IPv6-only peer, got %d", len(rules))
	}
}

func TestGenerateDenyRules_PeerWithoutIPv6(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := &PeerInfo{
		ID:        "peer-ipv4-only",
		VPNIPv4:   "10.8.0.5",
		VPNIPv6:   "", // No IPv6
		UserID:    "user-123",
		PublicKey: "test-key",
	}

	deniedNetworks := []Network{
		createTestNetwork("net-1", "2001:db8::/32", "IPv6 Network"),
	}

	rules := gen.GenerateDenyRules(peer, deniedNetworks)

	// Should skip IPv6 network since peer has no IPv6 address
	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for IPv6 network with IPv4-only peer, got %d", len(rules))
	}
}

func TestGenerateProtocolRestrictionRules_NetworkNotInMap(t *testing.T) {
	gen := NewFirewallRuleGenerator()
	peer := createTestPeerIPv4()

	restrictions := []AccessRestriction{
		{
			NetworkID:        "net-missing",
			AccessType:       "ssh_only",
			AllowedProtocols: []string{},
			AllowedPorts:     []int{},
			DeniedPorts:      []int{},
		},
	}

	networks := map[string]Network{
		"net-1": createTestNetwork("net-1", "192.168.50.0/24", "Different Network"),
	}

	rules := gen.GenerateProtocolRestrictionRules(peer, restrictions, networks)

	// Should skip restriction since network not in map
	if len(rules) != 0 {
		t.Errorf("Expected 0 rules for missing network, got %d", len(rules))
	}
}
