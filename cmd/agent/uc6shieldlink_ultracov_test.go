package main

import (
	"os/exec"
	"testing"
)

// ============================================================================
// Test helpers (all prefixed Uc6ShieldLink to avoid collisions)
// ============================================================================

// Uc6ShieldLinkOKCmd returns an *exec.Cmd that exits 0 with empty output.
func Uc6ShieldLinkOKCmd(_ string, _ ...string) *exec.Cmd {
	return exec.Command("printf", "%s", "")
}

// Uc6ShieldLinkFailCmd returns an *exec.Cmd that exits non-zero with empty output.
func Uc6ShieldLinkFailCmd(_ string, _ ...string) *exec.Cmd {
	return exec.Command("false")
}

// Uc6ShieldLinkSwapExec swaps the package-level execCommand var and restores it.
func Uc6ShieldLinkSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// ============================================================================
// parseShieldProviderLinkParams
// ============================================================================

func TestUc6ShieldLinkParseMinimalValid(t *testing.T) {
	args := map[string]interface{}{
		"shield_client_subnet":  "10.100.113.0/24",
		"provider_namespace":    "ns-prov",
		"provider_veth_host_ip": "10.200.0.1/30",
	}
	p, err := parseShieldProviderLinkParams(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.RoutingTableBase != 6000 {
		t.Errorf("default RoutingTableBase = %d, want 6000", p.RoutingTableBase)
	}
	if p.RoutingPriority != 100 {
		t.Errorf("default RoutingPriority = %d, want 100", p.RoutingPriority)
	}
}

func TestUc6ShieldLinkParseFullFields(t *testing.T) {
	args := map[string]interface{}{
		"link_id":                float64(42),
		"request_id":             "req-1",
		"shield_interface_id":    float64(7),
		"shield_interface_type":  "wireguard",
		"shield_interface_name":  "wg-shield",
		"shield_client_subnet":   "10.100.113.0/24",
		"provider_type":          "openvpn",
		"provider_namespace":     "ns-ovpn-prov",
		"provider_veth_host":     "v0-ovpn-3",
		"provider_veth_ns":       "v1-ovpn-3",
		"provider_veth_host_ip":  "10.201.0.1/30",
		"provider_veth_ns_ip":    "10.201.0.2/30",
		"provider_tunnel_device": "tun0",
		"routing_table_base":     float64(6100),
		"routing_priority":       float64(120),
		"bypass_networks":        []interface{}{"10.10.10.0/24", "fd00::/64", "", "192.168.5.0/24"},
	}
	p, err := parseShieldProviderLinkParams(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.LinkID != 42 || p.RequestID != "req-1" {
		t.Errorf("link identity wrong: %+v", p)
	}
	if p.ShieldInterfaceID != 7 || p.ShieldInterfaceType != "wireguard" {
		t.Errorf("shield fields wrong: %+v", p)
	}
	if p.ProviderTunnelDev != "tun0" || p.ProviderVethNsIP != "10.201.0.2/30" {
		t.Errorf("provider fields wrong: %+v", p)
	}
	if p.RoutingTableBase != 6100 || p.RoutingPriority != 120 {
		t.Errorf("routing overrides wrong: %+v", p)
	}
	// IPv6 (fd00::/64) and empty must be filtered out -> only 2 IPv4 nets
	if len(p.BypassNetworks) != 2 {
		t.Errorf("BypassNetworks = %v, want 2 IPv4 entries", p.BypassNetworks)
	}
}

func TestUc6ShieldLinkParseBypassCommaString(t *testing.T) {
	args := map[string]interface{}{
		"shield_client_subnet":  "10.100.113.0/24",
		"provider_namespace":    "ns-prov",
		"provider_veth_host_ip": "10.200.0.1/30",
		"bypass_networks":       " 10.1.0.0/24 , fe80::/64 , 10.2.0.0/24 ",
	}
	p, err := parseShieldProviderLinkParams(args)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(p.BypassNetworks) != 2 {
		t.Errorf("comma-string bypass = %v, want 2 IPv4", p.BypassNetworks)
	}
}

func TestUc6ShieldLinkParseMissingShieldSubnet(t *testing.T) {
	_, err := parseShieldProviderLinkParams(map[string]interface{}{
		"provider_namespace":    "ns-prov",
		"provider_veth_host_ip": "10.200.0.1/30",
	})
	if err == nil {
		t.Fatal("expected error for missing shield_client_subnet")
	}
}

func TestUc6ShieldLinkParseMissingNamespace(t *testing.T) {
	_, err := parseShieldProviderLinkParams(map[string]interface{}{
		"shield_client_subnet":  "10.100.113.0/24",
		"provider_veth_host_ip": "10.200.0.1/30",
	})
	if err == nil {
		t.Fatal("expected error for missing provider_namespace")
	}
}

func TestUc6ShieldLinkParseMissingVethHostIP(t *testing.T) {
	_, err := parseShieldProviderLinkParams(map[string]interface{}{
		"shield_client_subnet": "10.100.113.0/24",
		"provider_namespace":   "ns-prov",
	})
	if err == nil {
		t.Fatal("expected error for missing provider_veth_host_ip")
	}
}

// ============================================================================
// shieldNamespaceExists (uses real `ip netns list`; assert false for unknown)
// ============================================================================

func TestUc6ShieldLinkNamespaceExistsUnknown(t *testing.T) {
	w := &WebSocketAgent{}
	if w.shieldNamespaceExists("uc6-shield-nonexistent-namespace-xyz") {
		t.Error("expected false for a namespace that does not exist")
	}
}

// ============================================================================
// addShieldRoutingTable
// ============================================================================

func TestUc6ShieldLinkAddRoutingTableOK(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderVethNsIP: "10.200.0.2/30",
		ProviderVethHost: "v0-3",
		RoutingTableBase: 6000,
	}
	if err := w.addShieldRoutingTable(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkAddRoutingTableFallbackHostIP(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	// NS IP empty -> falls back to host IP; veth host empty -> fallback dev name
	p := &ShieldProviderLinkParams{
		ProviderVethHostIP: "10.200.0.1/30",
		RoutingTableBase:   6000,
	}
	if err := w.addShieldRoutingTable(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkAddRoutingTableError(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderVethNsIP: "10.200.0.2/30",
		ProviderVethHost: "v0-3",
		RoutingTableBase: 6000,
	}
	if err := w.addShieldRoutingTable(p); err == nil {
		t.Fatal("expected error from failing command")
	}
}

// ============================================================================
// addShieldIPRule
// ============================================================================

func TestUc6ShieldLinkAddIPRuleOK(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ShieldClientSubnet: "10.100.113.0/24",
		RoutingTableBase:   6000,
		RoutingPriority:    100,
	}
	if err := w.addShieldIPRule(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkAddIPRuleError(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ShieldClientSubnet: "10.100.113.0/24",
		RoutingTableBase:   6000,
		RoutingPriority:    100,
	}
	if err := w.addShieldIPRule(p); err == nil {
		t.Fatal("expected error from failing command")
	}
}

// ============================================================================
// addShieldNATMasquerade
// ============================================================================

func TestUc6ShieldLinkAddNATAlreadyExists(t *testing.T) {
	// OK command -> checkCmd.Run() == nil -> early return "already exists"
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderNamespace:  "ns-prov",
		ShieldClientSubnet: "10.100.113.0/24",
		ProviderTunnelDev:  "wg0",
	}
	if err := w.addShieldNATMasquerade(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkAddNATError(t *testing.T) {
	// Fail command -> checkCmd.Run() != nil -> proceed to add -> add fails
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderNamespace:  "ns-prov",
		ShieldClientSubnet: "10.100.113.0/24",
		ProviderTunnelDev:  "wg0",
	}
	if err := w.addShieldNATMasquerade(p); err == nil {
		t.Fatal("expected error from failing add command")
	}
}

func TestUc6ShieldLinkAddNATCheckFailsAddSucceeds(t *testing.T) {
	// First call (check) fails, second call (add) succeeds -> nil error.
	call := 0
	Uc6ShieldLinkSwapExec(t, func(name string, args ...string) *exec.Cmd {
		call++
		if call == 1 {
			return exec.Command("false")
		}
		return exec.Command("printf", "%s", "")
	})
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderNamespace:  "ns-prov",
		ShieldClientSubnet: "10.100.113.0/24",
		ProviderTunnelDev:  "wg0",
	}
	if err := w.addShieldNATMasquerade(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

// ============================================================================
// addShieldReturnRoute
// ============================================================================

func TestUc6ShieldLinkAddReturnRouteOK(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderNamespace:  "ns-prov",
		ShieldClientSubnet: "10.100.113.0/24",
		ProviderVethHostIP: "10.200.0.1/30",
	}
	if err := w.addShieldReturnRoute(p); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkAddReturnRouteError(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	p := &ShieldProviderLinkParams{
		ProviderNamespace:  "ns-prov",
		ShieldClientSubnet: "10.100.113.0/24",
		ProviderVethHostIP: "10.200.0.1/30",
	}
	if err := w.addShieldReturnRoute(p); err == nil {
		t.Fatal("expected error from failing command")
	}
}

// ============================================================================
// removeShieldIPRule / flushShieldRoutingTable / removeShieldNATMasquerade / removeShieldReturnRoute
// ============================================================================

func TestUc6ShieldLinkRemoveIPRule(t *testing.T) {
	w := &WebSocketAgent{}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	if err := w.removeShieldIPRule("10.100.113.0/24", 6000); err != nil {
		t.Fatalf("OK: unexpected error: %v", err)
	}

	// Error branch: "false" gives empty output which is not a benign message.
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	if err := w.removeShieldIPRule("10.100.113.0/24", 6000); err == nil {
		t.Fatal("error: expected error from failing command")
	}
}

func TestUc6ShieldLinkRemoveIPRuleBenignIgnored(t *testing.T) {
	// Command prints a benign "No such file" message but still exits non-zero.
	Uc6ShieldLinkSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'RTNETLINK answers: No such file or directory' >&2; exit 2")
	})
	w := &WebSocketAgent{}
	if err := w.removeShieldIPRule("10.100.113.0/24", 6000); err != nil {
		t.Fatalf("benign message should be ignored, got: %v", err)
	}
}

func TestUc6ShieldLinkFlushRoutingTable(t *testing.T) {
	w := &WebSocketAgent{}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	if err := w.flushShieldRoutingTable(6000); err != nil {
		t.Fatalf("OK: unexpected error: %v", err)
	}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	if err := w.flushShieldRoutingTable(6000); err == nil {
		t.Fatal("error: expected error from failing command")
	}
}

func TestUc6ShieldLinkRemoveNATMasquerade(t *testing.T) {
	w := &WebSocketAgent{}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	if err := w.removeShieldNATMasquerade("ns-prov", "10.100.113.0/24", "wg0"); err != nil {
		t.Fatalf("OK: unexpected error: %v", err)
	}

	Uc6ShieldLinkSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "echo 'iptables: does not exist' >&2; exit 1")
	})
	if err := w.removeShieldNATMasquerade("ns-prov", "10.100.113.0/24", "wg0"); err != nil {
		t.Fatalf("benign message should be ignored, got: %v", err)
	}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	if err := w.removeShieldNATMasquerade("ns-prov", "10.100.113.0/24", "wg0"); err == nil {
		t.Fatal("error: expected error from failing command")
	}
}

func TestUc6ShieldLinkRemoveReturnRoute(t *testing.T) {
	w := &WebSocketAgent{}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	if err := w.removeShieldReturnRoute("ns-prov", "10.100.113.0/24"); err != nil {
		t.Fatalf("OK: unexpected error: %v", err)
	}

	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	if err := w.removeShieldReturnRoute("ns-prov", "10.100.113.0/24"); err == nil {
		t.Fatal("error: expected error from failing command")
	}
}

// ============================================================================
// addShieldBypassRule
// ============================================================================

func TestUc6ShieldLinkBypassRuleIPv4OK(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	if err := w.addShieldBypassRule("10.100.121.0/24", "10.10.10.0/24"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkBypassRuleIPv6OK(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	if err := w.addShieldBypassRule("fd00:1::/64", "fd00:2::/64"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestUc6ShieldLinkBypassRuleVersionMismatchSkipped(t *testing.T) {
	// Mixed families -> silently skipped, exec must NOT run. Use a failing mock
	// to prove it is never invoked (would return error if it were).
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	if err := w.addShieldBypassRule("10.100.121.0/24", "fd00:2::/64"); err != nil {
		t.Fatalf("mismatch must be a silent skip, got: %v", err)
	}
}

func TestUc6ShieldLinkBypassRuleError(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	if err := w.addShieldBypassRule("10.100.121.0/24", "10.10.10.0/24"); err == nil {
		t.Fatal("expected error from failing command")
	}
}

// ============================================================================
// removeShieldBypassRules (uses real `ip rule show`; unknown subnet -> 0)
// ============================================================================

func TestUc6ShieldLinkRemoveBypassRulesNoMatch(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	if n := w.removeShieldBypassRules("10.199.199.0/24"); n != 0 {
		t.Errorf("expected 0 removed for unknown subnet, got %d", n)
	}
}

// ============================================================================
// shieldProviderLinkActivateCommand
// ============================================================================

func TestUc6ShieldLinkActivateParseError(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.shieldProviderLinkActivateCommand(map[string]interface{}{})
	if res.Success {
		t.Fatal("expected failure on missing params")
	}
}

func TestUc6ShieldLinkActivateNamespaceMissing(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.shieldProviderLinkActivateCommand(map[string]interface{}{
		"shield_client_subnet":  "10.100.113.0/24",
		"provider_namespace":    "uc6-shield-nonexistent-namespace-xyz",
		"provider_veth_host_ip": "10.200.0.1/30",
	})
	if res.Success {
		t.Fatal("expected failure when provider namespace does not exist")
	}
}

// ============================================================================
// shieldProviderLinkDeactivateCommand
// ============================================================================

func TestUc6ShieldLinkDeactivateValidationError(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.shieldProviderLinkDeactivateCommand(map[string]interface{}{})
	if res.Success {
		t.Fatal("expected failure on missing shield_client_subnet/provider_namespace")
	}
}

func TestUc6ShieldLinkDeactivateSuccess(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	res := w.shieldProviderLinkDeactivateCommand(map[string]interface{}{
		"link_id":                float64(5),
		"request_id":             "req-9",
		"shield_client_subnet":   "10.100.113.0/24",
		"provider_namespace":     "ns-prov",
		"provider_tunnel_device": "wg0",
		"routing_table_base":     float64(6000),
	})
	if !res.Success {
		t.Fatalf("expected success, got error: %s", res.Error)
	}
}

func TestUc6ShieldLinkDeactivateDefaultTable(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	// routing_table_base omitted -> defaults to 6000; tunnel device omitted -> NAT skipped
	res := w.shieldProviderLinkDeactivateCommand(map[string]interface{}{
		"shield_client_subnet": "10.100.113.0/24",
		"provider_namespace":   "ns-prov",
	})
	if !res.Success {
		t.Fatalf("expected success, got error: %s", res.Error)
	}
}

// ============================================================================
// shieldUpdateBypassNetworksCommand
// ============================================================================

func TestUc6ShieldLinkUpdateBypassValidationError(t *testing.T) {
	w := &WebSocketAgent{}
	res := w.shieldUpdateBypassNetworksCommand(map[string]interface{}{})
	if res.Success {
		t.Fatal("expected failure on missing shield_client_subnet")
	}
}

func TestUc6ShieldLinkUpdateBypassArraySuccess(t *testing.T) {
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkOKCmd)
	w := &WebSocketAgent{}
	res := w.shieldUpdateBypassNetworksCommand(map[string]interface{}{
		"link_id":              float64(3),
		"request_id":           "req-2",
		"shield_client_subnet": "10.100.121.0/24",
		"bypass_networks":      []interface{}{"10.10.10.0/24", "fd00::/64", "192.168.1.0/24"},
	})
	if !res.Success {
		t.Fatalf("expected success, got error: %s", res.Error)
	}
}

func TestUc6ShieldLinkUpdateBypassStringWithFailures(t *testing.T) {
	// Failing exec -> add rules fail -> failed_networks populated, but command still succeeds.
	Uc6ShieldLinkSwapExec(t, Uc6ShieldLinkFailCmd)
	w := &WebSocketAgent{}
	res := w.shieldUpdateBypassNetworksCommand(map[string]interface{}{
		"shield_client_subnet": "10.100.121.0/24",
		"bypass_networks":      "10.10.10.0/24, 10.20.20.0/24",
	})
	if !res.Success {
		t.Fatalf("expected success even with failed adds, got error: %s", res.Error)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected map result")
	}
	if _, present := m["failed_networks"]; !present {
		t.Error("expected failed_networks key when adds fail")
	}
}
