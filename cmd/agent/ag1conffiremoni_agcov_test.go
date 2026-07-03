package main

import "testing"

// ---------------------------------------------------------------------------
// checkFirewallDrift -- with no baseline state recorded yet (the default,
// zero-value w.lastFirewallAppliedState), the function calls
// ensureCrowdSecInfrastructure() (a quick no-op when CrowdSec is not
// installed -- checked first thing via `which cscli`) and then returns
// immediately on the "no baseline" branch. Deterministic and fast.
// ---------------------------------------------------------------------------

func TestAG1ConfFireMoniCheckFirewallDriftNoBaseline(t *testing.T) {
	w := &WebSocketAgent{}
	// Must not panic; with no baseline this returns after a quick, real
	// CrowdSec-installed check.
	w.checkFirewallDrift()
}

// ---------------------------------------------------------------------------
// getCurrentFirewallState -- reads real `iptables -S` / `ip6tables -S`
// output via the swappable execCommand var (auto-sudo), builds and returns
// the state map. Requires the host to actually have iptables/ip6tables
// available; skip gracefully if not (this file only asserts the parsing/
// building contract, not host firewall availability).
// ---------------------------------------------------------------------------

func TestAG1ConfFireMoniGetCurrentFirewallState(t *testing.T) {
	w := &WebSocketAgent{}

	state, err := w.getCurrentFirewallState()
	if err != nil {
		t.Skipf("iptables/ip6tables not usable on this host: %v", err)
	}
	if state["mode"] != "iptables" {
		t.Errorf("expected mode=iptables, got %v", state["mode"])
	}
	iptablesSection, ok := state["iptables"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected iptables section to be a map, got %T", state["iptables"])
	}
	if _, ok := iptablesSection["ipv4_rules"].([]interface{}); !ok {
		t.Errorf("expected ipv4_rules to be []interface{}, got %T", iptablesSection["ipv4_rules"])
	}
	if _, ok := iptablesSection["ipv6_rules"].([]interface{}); !ok {
		t.Errorf("expected ipv6_rules to be []interface{}, got %T", iptablesSection["ipv6_rules"])
	}
}

// ---------------------------------------------------------------------------
// logAndReportDrift / reportFirewallDrift -- both are pure message-building +
// send. w.sendMessage() enqueues onto w.prioritySendCh (nil on a zero-value
// WebSocketAgent{}), whose send-with-default select never blocks.
// ---------------------------------------------------------------------------

func TestAG1ConfFireMoniLogAndReportDriftEmpty(t *testing.T) {
	w := &WebSocketAgent{}
	w.logAndReportDrift(nil)
}

func TestAG1ConfFireMoniLogAndReportDriftNonEmpty(t *testing.T) {
	w := &WebSocketAgent{}
	items := []DriftItem{
		{DriftType: "added", ResourceType: "iptables_rule", ResourcePath: "firewall_config.iptables.ipv4_rules"},
	}
	w.logAndReportDrift(items)
}

func TestAG1ConfFireMoniReportFirewallDrift(t *testing.T) {
	w := &WebSocketAgent{}
	items := []DriftItem{
		{DriftType: "removed", ResourceType: "iptables_rule", ResourcePath: "firewall_config.iptables.ipv6_rules"},
	}
	// Must not panic and must not block even though prioritySendCh is nil.
	w.reportFirewallDrift(items)
	w.reportFirewallDrift(nil)
}
