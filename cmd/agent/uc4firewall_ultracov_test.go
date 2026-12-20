package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage tests for cmd/agent/config_firewall.go
//
// config_firewall.go shells out exclusively through the swappable package-level
// var execCommand (returns *exec.Cmd). These tests swap that var to canned
// commands so exec/parse paths run without touching the real iptables binary.
//
// CRITICAL: execCommand is a process-global. NONE of these tests call
// t.Parallel(); every swap is restored via t.Cleanup so -race stays clean.
// The success path of handleRemoveFirewallRule spawns an async drift-check
// goroutine that also reads execCommand, so it is deliberately NOT exercised
// (only its early-return validation branches are), avoiding a swap/restore race.
// ============================================================================

// uc4FirewallOKCmd returns a *exec.Cmd that exits 0 and prints out verbatim.
func uc4FirewallOKCmd(out string) *exec.Cmd { return exec.Command("printf", "%s", out) }

// uc4FirewallErrCmd returns a *exec.Cmd that exits non-zero.
func uc4FirewallErrCmd() *exec.Cmd { return exec.Command("false") }

// uc4FirewallSwapExec installs handler as execCommand and restores it on cleanup.
func uc4FirewallSwapExec(t *testing.T, handler func(name string, args []string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(name string, args ...string) *exec.Cmd { return handler(name, args) }
}

// uc4FirewallAgent builds a minimal agent with a buffered priority channel so
// sendMessage takes its success branch.
func uc4FirewallAgent(buffer int) *WebSocketAgent {
	return &WebSocketAgent{prioritySendCh: make(chan []byte, buffer)}
}

// Canned "-S" save-format output covering append/policy/comment/empty lines.
const uc4FirewallSaveOutput = "" +
	"-P INPUT ACCEPT\n" +
	"# a comment line\n" +
	"\n" +
	"-A INPUT -i eth0 -p tcp --dport 22 -s 10.0.0.0/8 -d 10.0.0.1 --sport 1000 -j ACCEPT\n" +
	"-N CUSTOMCHAIN\n" +
	"-A FORWARD -o wg0 -j DROP\n"

func TestUc4FirewallFilterDynamicRules(t *testing.T) {
	rules := []IptablesRule{
		{Chain: "FORWARD", InInterface: "wg0", Action: "ACCEPT"},                                     // WireGuard in
		{Chain: "FORWARD", OutInterface: "wg1", Action: "ACCEPT"},                                    // WireGuard out
		{Chain: "INPUT", Rule: "-i eth0 -j ACCEPT wg", Action: "ACCEPT"},                             // WireGuard via raw rule
		{Chain: "POSTROUTING", Action: "MASQUERADE"},                                                 // NAT chain
		{Chain: "INPUT", Action: "SNAT"},                                                             // NAT action
		{Chain: "INPUT", Action: "DNAT"},                                                             // NAT action
		{Chain: "INPUT", Rule: "-m set --match-set crowdsec-blacklists"},                             // CrowdSec
		{Chain: "INPUT", Rule: "-m set --match-set foo match-set"},                                   // match-set token
		{Chain: "DOCKER-USER", Action: "ACCEPT"},                                                     // Docker chain
		{Chain: "INPUT", Rule: "docker0 accept"},                                                     // Docker raw
		{Chain: "INPUT", Comment: "systemd generated"},                                               // system comment
		{Chain: "INPUT", Comment: "auto-generated"},                                                  // auto comment
		{Chain: "INPUT", InInterface: "eth0", Protocol: "tcp", Action: "ACCEPT", Comment: "keep me"}, // safe
	}

	got := filterDynamicFirewallRules(rules)
	if len(got) != 1 {
		t.Fatalf("expected exactly 1 safe rule kept, got %d: %+v", len(got), got)
	}
	if got[0].Comment != "keep me" {
		t.Fatalf("wrong rule kept: %+v", got[0])
	}

	// Empty input returns empty (non-nil) slice, no filtering log path.
	if out := filterDynamicFirewallRules(nil); out == nil || len(out) != 0 {
		t.Fatalf("expected empty non-nil slice for nil input, got %#v", out)
	}
}

func TestUc4FirewallParseIptablesRule(t *testing.T) {
	w := &WebSocketAgent{}

	line := "-A INPUT -i eth0 -o wg0 -p tcp -s 10.0.0.0/8 -d 10.0.0.1 --sport 1000 --dport 22 -j ACCEPT -m comment --comment \"hello\""
	rule := w.parseIptablesRule(line)
	if rule == nil {
		t.Fatal("expected non-nil rule")
	}
	if rule.Chain != "INPUT" || rule.InInterface != "eth0" || rule.OutInterface != "wg0" ||
		rule.Protocol != "tcp" || rule.Source != "10.0.0.0/8" || rule.Destination != "10.0.0.1" ||
		rule.SourcePort != "1000" || rule.DestinationPort != "22" || rule.Action != "ACCEPT" {
		t.Fatalf("unexpected parse: %+v", rule)
	}
	if rule.Comment != "hello" {
		t.Fatalf("expected comment stripped of quotes, got %q", rule.Comment)
	}

	// Too-short line yields nil.
	if r := w.parseIptablesRule("-A X"); r != nil {
		t.Fatalf("expected nil for short line, got %+v", r)
	}
}

func TestUc4FirewallGetActiveIptablesRules(t *testing.T) {
	w := &WebSocketAgent{}

	// Success: parse canned save output.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallOKCmd(uc4FirewallSaveOutput)
	})
	rules, err := w.getActiveIptablesRules("iptables")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Only the two "-A " lines are parsed.
	if len(rules) != 2 {
		t.Fatalf("expected 2 append rules parsed, got %d: %+v", len(rules), rules)
	}

	// Error branch.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallErrCmd()
	})
	if _, err := w.getActiveIptablesRules("iptables"); err == nil {
		t.Fatal("expected error when command fails")
	}
}

func TestUc4FirewallGetCurrentFirewallRules(t *testing.T) {
	w := &WebSocketAgent{}

	// Success on both families.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallOKCmd(uc4FirewallSaveOutput)
	})
	v4, v6 := w.getCurrentFirewallRules()
	if len(v4) != 2 || len(v6) != 2 {
		t.Fatalf("expected 2/2 rules, got %d/%d", len(v4), len(v6))
	}

	// Error on both -> empty (non-nil) slices.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallErrCmd()
	})
	v4, v6 = w.getCurrentFirewallRules()
	if v4 == nil || v6 == nil || len(v4) != 0 || len(v6) != 0 {
		t.Fatalf("expected empty non-nil slices on error, got %#v / %#v", v4, v6)
	}
}

func TestUc4FirewallApplyIptablesRules(t *testing.T) {
	w := &WebSocketAgent{}

	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallOKCmd("ok")
	})

	rules := []IptablesRule{
		{Chain: "INPUT", Rule: "-p tcp --dport 22 -j ACCEPT"}, // raw-rule path
		{ // structured path, every optional field set
			Chain:           "FORWARD",
			InInterface:     "eth0",
			OutInterface:    "eth1",
			Protocol:        "tcp",
			Source:          "10.0.0.0/8",
			Destination:     "10.0.0.1",
			SourcePort:      "1000",
			DestinationPort: "22",
			Action:          "accept",
			Comment:         "structured",
		},
	}
	applied, err := w.applyIptablesRules("iptables", rules)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(applied) != 2 {
		t.Fatalf("expected 2 applied rules, got %d: %+v", len(applied), applied)
	}

	// Invalid command -> ValidateCommand failure.
	if _, err := w.applyIptablesRules("evilcmd", rules); err == nil {
		t.Fatal("expected command validation failure")
	}

	// Argument validation failure via a raw rule containing a shell metachar.
	if _, err := w.applyIptablesRules("iptables", []IptablesRule{{Chain: "INPUT", Rule: "-j $EVIL"}}); err == nil {
		t.Fatal("expected argument validation failure for raw rule")
	}

	// exec failure on a structured rule.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallErrCmd()
	})
	if _, err := w.applyIptablesRules("iptables", []IptablesRule{{Chain: "INPUT", Action: "ACCEPT"}}); err == nil {
		t.Fatal("expected exec failure to surface")
	}
	// exec failure on a raw rule.
	if _, err := w.applyIptablesRules("iptables", []IptablesRule{{Chain: "INPUT", Rule: "-j ACCEPT"}}); err == nil {
		t.Fatal("expected exec failure to surface for raw rule")
	}
}

func TestUc4FirewallReplaceIptablesRules(t *testing.T) {
	w := &WebSocketAgent{}

	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallOKCmd("ok")
	})
	applied, err := w.replaceIptablesRules("iptables", []IptablesRule{
		{Chain: "INPUT", Action: "ACCEPT"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(applied) != 1 {
		t.Fatalf("expected 1 applied rule, got %d", len(applied))
	}

	// The page's own chain cannot be prepared: abort before writing any rule.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallErrCmd()
	})
	if _, err := w.replaceIptablesRules("iptables", nil); err == nil {
		t.Fatal("a chain that cannot be prepared must abort the save")
	}

	// Invalid command aborts early.
	if _, err := w.replaceIptablesRules("evilcmd", nil); err == nil {
		t.Fatal("expected command validation failure")
	}
}

func TestUc4FirewallMakeIptablesPersistent(t *testing.T) {
	w := &WebSocketAgent{}

	// iptables-save based path: everything succeeds.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallOKCmd("*filter\n:INPUT ACCEPT\n")
	})
	if err := w.makeIptablesPersistent(""); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := w.makeIptablesPersistent("iptables-persistent"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// netfilter-persistent path.
	if err := w.makeIptablesPersistent("netfilter-persistent"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Failure branches only log warnings; still returns nil.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallErrCmd()
	})
	if err := w.makeIptablesPersistent(""); err != nil {
		t.Fatalf("save failures should be tolerated, got %v", err)
	}
	if err := w.makeIptablesPersistent("netfilter-persistent"); err != nil {
		t.Fatalf("netfilter failure should be tolerated, got %v", err)
	}
}

func TestUc4FirewallApplyIptablesConfig(t *testing.T) {
	w := &WebSocketAgent{}

	// One handler that: parses -S reads, succeeds on everything else.
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		for _, a := range args {
			if a == "-S" {
				return uc4FirewallOKCmd(uc4FirewallSaveOutput)
			}
		}
		return uc4FirewallOKCmd("ok")
	})

	cfg := &IptablesConfig{
		IPv4Rules: []IptablesRule{{Chain: "INPUT", Action: "ACCEPT"}},
		IPv6Rules: []IptablesRule{{Chain: "INPUT", Action: "DROP"}},
		Persist:   IptablesPersist{Enabled: true, Method: ""},
	}
	changes, err := w.applyIptablesConfig(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := changes["ipv4_rules_active"]; !ok {
		t.Fatalf("expected ipv4_rules_active in changes: %+v", changes)
	}
	if changes["persistence"] != "success" {
		t.Fatalf("expected persistence success, got %v", changes["persistence"])
	}

	// IPv4 apply failure aborts (invalid command surfaced via replace).
	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallErrCmd()
	})
	badCfg := &IptablesConfig{
		IPv4Rules: []IptablesRule{{Chain: "INPUT", Action: "ACCEPT"}},
	}
	// Flush/policy tolerate errors; apply of the rule itself fails -> error.
	if _, err := w.applyIptablesConfig(badCfg); err == nil {
		t.Fatal("expected IPv4 apply failure to surface")
	}
}

func TestUc4FirewallApplyFirewallConfig(t *testing.T) {
	w := &WebSocketAgent{}

	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		for _, a := range args {
			if a == "-S" {
				return uc4FirewallOKCmd(uc4FirewallSaveOutput)
			}
		}
		return uc4FirewallOKCmd("ok")
	})

	cfg := FirewallConfig{
		Mode: "iptables",
		Iptables: &IptablesConfig{
			IPv4Rules: []IptablesRule{{Chain: "INPUT", Action: "ACCEPT"}},
			IPv6Rules: []IptablesRule{},
		},
	}
	raw, _ := json.Marshal(cfg)
	changes, err := w.applyFirewallConfig(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, ok := changes["iptables"]; !ok {
		t.Fatalf("expected iptables key in changes: %+v", changes)
	}
	if len(w.lastFirewallAppliedState) == 0 {
		t.Fatal("expected lastFirewallAppliedState to be populated")
	}

	// No iptables block -> warning branch, empty changes, no error.
	noIptables, _ := json.Marshal(FirewallConfig{Mode: "iptables"})
	changes, err = w.applyFirewallConfig(noIptables)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(changes) != 0 {
		t.Fatalf("expected empty changes with no iptables config, got %+v", changes)
	}

	// Invalid JSON -> parse error.
	if _, err := w.applyFirewallConfig(json.RawMessage("{not json")); err == nil {
		t.Fatal("expected JSON parse error")
	}
}

func TestUc4FirewallHandleGetActiveFirewallRules(t *testing.T) {
	w := uc4FirewallAgent(4)

	uc4FirewallSwapExec(t, func(name string, args []string) *exec.Cmd {
		return uc4FirewallOKCmd(uc4FirewallSaveOutput)
	})

	w.handleGetActiveFirewallRules(GatewayMessage{
		Type: "get_active_firewall_rules",
		Data: map[string]interface{}{"request_id": "req-1"},
	})

	select {
	case data := <-w.prioritySendCh:
		if !strings.Contains(string(data), "active_firewall_rules_response") {
			t.Fatalf("unexpected response payload: %s", string(data))
		}
		if !strings.Contains(string(data), "req-1") {
			t.Fatalf("response missing request_id: %s", string(data))
		}
	default:
		t.Fatal("expected a response message to be enqueued")
	}
}

func TestUc4FirewallHandleRemoveFirewallRule_ValidationPaths(t *testing.T) {
	// No exec swap needed: both branches return before executing the command.

	// (1) Invalid command -> command validation failure response.
	w := uc4FirewallAgent(4)
	w.handleRemoveFirewallRule(GatewayMessage{
		Type: "remove_firewall_rule",
		Data: map[string]interface{}{
			"request_id": "rm-1",
			"command":    "evilcmd",
			"rule": map[string]interface{}{
				"chain":            "INPUT",
				"in_interface":     "eth0",
				"out_interface":    "eth1",
				"protocol":         "tcp",
				"source":           "10.0.0.0/8",
				"destination":      "10.0.0.1",
				"source_port":      "1000",
				"destination_port": "22",
				"action":           "accept",
				"comment":          "some comment",
			},
		},
	})
	select {
	case data := <-w.prioritySendCh:
		if !strings.Contains(string(data), "remove_firewall_rule_response") ||
			!strings.Contains(string(data), "\"success\":false") {
			t.Fatalf("expected failure response, got: %s", string(data))
		}
	default:
		t.Fatal("expected a validation-failure response")
	}

	// (2) Valid command but an argument with a shell metachar -> argument
	// validation failure response. Also exercises the default-chain branch
	// (empty chain -> INPUT).
	w2 := uc4FirewallAgent(4)
	w2.handleRemoveFirewallRule(GatewayMessage{
		Type: "remove_firewall_rule",
		Data: map[string]interface{}{
			"request_id": "rm-2",
			"command":    "iptables",
			"rule": map[string]interface{}{
				"comment": "bad$comment",
			},
		},
	})
	select {
	case data := <-w2.prioritySendCh:
		if !strings.Contains(string(data), "remove_firewall_rule_response") ||
			!strings.Contains(string(data), "\"success\":false") {
			t.Fatalf("expected argument-validation failure response, got: %s", string(data))
		}
	default:
		t.Fatal("expected an argument-validation failure response")
	}
}
