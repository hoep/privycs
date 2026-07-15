package main

import (
	"encoding/json"
	"os/exec"
	"strings"
	"testing"
)

// ============================================================================
// Coverage for cmd/agent/websocket_agent_killswitch.go
//
// These tests exercise the kill-switch iptables enforcement functions by
// swapping the package-level `execCommand` var so the code hits real
// success/failure branches without touching the host firewall. Because the
// swap mutates global state, NONE of these tests use t.Parallel(); each
// restores the original via t.Cleanup.
// ============================================================================

// uc2KillswNewAgent builds a WebSocketAgent whose priority send channel is a
// plain buffered channel, so sendMessage/sendKillSwitchResponse can enqueue
// without a live WebSocket connection.
func uc2KillswNewAgent() *WebSocketAgent {
	return &WebSocketAgent{
		prioritySendCh: make(chan []byte, 16),
	}
}

// uc2KillswSwapExec swaps execCommand for the duration of the test.
func uc2KillswSwapExec(t *testing.T, fn func(name string, args ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// uc2KillswTrue returns a *exec.Cmd that exits 0 with no output.
func uc2KillswTrue() *exec.Cmd { return exec.Command("true") }

// uc2KillswFalse returns a *exec.Cmd that exits 1 with no output.
func uc2KillswFalse() *exec.Cmd { return exec.Command("false") }

// uc2KillswStderr returns a *exec.Cmd that writes msg to stderr and exits 1,
// so CombinedOutput() captures the message on the error branch.
func uc2KillswStderr(msg string) *exec.Cmd {
	return exec.Command("sh", "-c", "printf '%s' \"$0\" >&2; exit 1", msg)
}

// uc2KillswDrainStatus reads the last killswitch_status message off the priority
// channel and returns its status field.
func uc2KillswDrainStatus(t *testing.T, w *WebSocketAgent) string {
	t.Helper()
	select {
	case raw := <-w.prioritySendCh:
		var msg GatewayMessage
		if err := json.Unmarshal(raw, &msg); err != nil {
			t.Fatalf("unmarshal killswitch message: %v", err)
		}
		if msg.Type != "killswitch_status" {
			t.Fatalf("expected killswitch_status, got %q", msg.Type)
		}
		status, _ := msg.Data["status"].(string)
		return status
	default:
		t.Fatalf("no message enqueued on priority channel")
		return ""
	}
}

// --- handleKillSwitchEnable ------------------------------------------------

func TestUc2KillswEnableSuccess(t *testing.T) {
	// Every iptables/iptables-restore invocation succeeds => "enabled".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchEnable(map[string]interface{}{
		// exercises allowed_ips parsing (valid string, empty string, non-string)
		"allowed_ips": []interface{}{"203.0.113.10", "", 42},
		// exercises server_ip append + IP:port stripping downstream
		"server_ip": "198.51.100.5:51820",
	})

	if got := uc2KillswDrainStatus(t, w); got != "enabled" {
		t.Fatalf("status = %q, want enabled", got)
	}
}

func TestUc2KillswEnableErrorWhenChainCreationFails(t *testing.T) {
	// iptables -N fails with empty output (no "Chain already exists") =>
	// ensureKillSwitchChain returns an error => "error".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2KillswFalse()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchEnable(map[string]interface{}{"server_ip": "203.0.113.1"})

	if got := uc2KillswDrainStatus(t, w); got != "error" {
		t.Fatalf("status = %q, want error", got)
	}
}

func TestUc2KillswEnableFallbackPath(t *testing.T) {
	// ensureKillSwitchChain succeeds (iptables ...), but iptables-restore FAILS,
	// forcing applyKillSwitchRulesFallback, whose iptables commands all succeed
	// => overall success => "enabled".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if name == "iptables-restore" {
			return uc2KillswFalse()
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchEnable(map[string]interface{}{
		"allowed_ips": []interface{}{"10.0.0.1", "  ", "192.0.2.7:443"},
	})

	if got := uc2KillswDrainStatus(t, w); got != "enabled" {
		t.Fatalf("status = %q, want enabled", got)
	}
}

// --- ensureKillSwitchChain -------------------------------------------------

func TestUc2KillswEnsureChainAlreadyExistsAndReinserts(t *testing.T) {
	var insertedIntoOutput bool
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case len(args) > 0 && args[0] == "-N":
			// Chain already exists: exit 1 but with the tolerated message.
			return uc2KillswStderr("iptables: Chain already exists.")
		case len(args) >= 3 && args[0] == "-C":
			// Not referenced yet -> triggers the -I insert branch.
			return uc2KillswFalse()
		case len(args) >= 2 && args[0] == "-I":
			insertedIntoOutput = true
			return uc2KillswTrue()
		default:
			return uc2KillswTrue()
		}
	})

	w := uc2KillswNewAgent()
	if err := w.ensureKillSwitchChainFamily(killSwitchV4); err != nil {
		t.Fatalf("ensureKillSwitchChainFamily returned error: %v", err)
	}
	if !insertedIntoOutput {
		t.Fatalf("expected chain to be inserted into OUTPUT")
	}
}

func TestUc2KillswEnsureChainInsertFails(t *testing.T) {
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case len(args) > 0 && args[0] == "-N":
			return uc2KillswTrue() // chain created cleanly
		case len(args) > 0 && args[0] == "-C":
			return uc2KillswFalse() // not referenced
		case len(args) > 0 && args[0] == "-I":
			return uc2KillswStderr("iptables: insert failed") // insert error
		default:
			return uc2KillswTrue()
		}
	})

	w := uc2KillswNewAgent()
	if err := w.ensureKillSwitchChainFamily(killSwitchV4); err == nil {
		t.Fatalf("expected error when OUTPUT insert fails")
	}
}

// --- classifyKillSwitchIP / family split -----------------------------------

func TestUc2KillswClassifyIP(t *testing.T) {
	cases := []struct {
		in       string
		wantAddr string
		wantFam  int
	}{
		{"203.0.113.10", "203.0.113.10", 4},
		{"198.51.100.5:51820", "198.51.100.5", 4},
		{"10.0.0.0/24", "10.0.0.0/24", 4},
		{"fd52:52::4", "fd52:52::4", 6},
		{"[fd52:52::4]:51820", "fd52:52::4", 6},
		{"2001:db8::/48", "2001:db8::/48", 6},
		{"", "", 0},
		{"not-an-ip", "", 0},
	}
	for _, c := range cases {
		addr, fam := classifyKillSwitchIP(c.in)
		if addr != c.wantAddr || fam != c.wantFam {
			t.Errorf("classifyKillSwitchIP(%q) = (%q,%d), want (%q,%d)", c.in, addr, fam, c.wantAddr, c.wantFam)
		}
	}
}

func TestUc2KillswSplitByFamily(t *testing.T) {
	v4, v6 := splitAllowedIPsByFamily([]string{"203.0.113.10", "fd52::4", "198.51.100.5:1194", "[2001:db8::1]:443", "junk"})
	if len(v4) != 2 || v4[0] != "203.0.113.10" || v4[1] != "198.51.100.5" {
		t.Errorf("v4 = %v, want [203.0.113.10 198.51.100.5]", v4)
	}
	if len(v6) != 2 || v6[0] != "fd52::4" || v6[1] != "2001:db8::1" {
		t.Errorf("v6 = %v, want [fd52::4 2001:db8::1]", v6)
	}
}

// TestUc2KillswBuildRulesFamilyDifferences pins the v4/v6 rule divergence: v6 MUST
// allow ICMPv6 (else IPv6 cannot function at all) and DHCPv6, v4 uses DHCPv4, and an
// IPv6 endpoint must appear intact (not truncated at the first colon as the old
// single-stack path did).
func TestUc2KillswBuildRulesFamilyDifferences(t *testing.T) {
	w := uc2KillswNewAgent()

	v4 := w.buildKillSwitchRules(killSwitchV4, []string{"203.0.113.10"})
	if strings.Contains(v4, "ipv6-icmp") {
		t.Errorf("v4 rules must not contain ipv6-icmp:\n%s", v4)
	}
	if !strings.Contains(v4, "--dport 67:68") || strings.Contains(v4, "546:547") {
		t.Errorf("v4 rules must use DHCPv4 67:68, not DHCPv6:\n%s", v4)
	}

	v6 := w.buildKillSwitchRules(killSwitchV6, []string{"fd52:52::4"})
	if !strings.Contains(v6, "-p ipv6-icmp -j RETURN") {
		t.Errorf("v6 rules must allow ICMPv6:\n%s", v6)
	}
	if !strings.Contains(v6, "--dport 546:547") {
		t.Errorf("v6 rules must allow DHCPv6 546:547:\n%s", v6)
	}
	if !strings.Contains(v6, "-d fd52:52::4 -j RETURN") {
		t.Errorf("v6 endpoint must appear intact (not colon-truncated):\n%s", v6)
	}
}

// --- applyKillSwitchFamilyFallback -----------------------------------------

func TestUc2KillswFallbackLoopbackRuleFails(t *testing.T) {
	// The loopback ("-o lo") rule is the first CombinedOutput-checked command;
	// making it fail must surface an error.
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc2KillswArgsContain(args, "lo") {
			return uc2KillswFalse()
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	if err := w.applyKillSwitchFamilyFallback(killSwitchV4, []string{"203.0.113.9"}); err == nil {
		t.Fatalf("expected error when loopback rule fails")
	}
}

func TestUc2KillswFallbackConntrackRuleFails(t *testing.T) {
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc2KillswArgsContain(args, "conntrack") {
			return uc2KillswFalse()
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	if err := w.applyKillSwitchFamilyFallback(killSwitchV4, nil); err == nil {
		t.Fatalf("expected error when conntrack rule fails")
	}
}

func TestUc2KillswFallbackDropRuleFails(t *testing.T) {
	// The final DROP rule is CombinedOutput-checked; the IP:port entry also
	// exercises the host-extraction branch.
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if uc2KillswArgsContain(args, "DROP") {
			return uc2KillswFalse()
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	err := w.applyKillSwitchFamilyFallback(killSwitchV4, []string{"198.51.100.4:1194", "", "  "})
	if err == nil {
		t.Fatalf("expected error when DROP rule fails")
	}
}

func TestUc2KillswFallbackSuccess(t *testing.T) {
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	if err := w.applyKillSwitchFamilyFallback(killSwitchV4, []string{"192.0.2.1", "192.0.2.2:500"}); err != nil {
		t.Fatalf("fallback returned unexpected error: %v", err)
	}
}

// --- handleKillSwitchDisable / removeKillSwitchRules ------------------------

func TestUc2KillswDisableSuccess(t *testing.T) {
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchDisable(map[string]interface{}{})

	if got := uc2KillswDrainStatus(t, w); got != "disabled" {
		t.Fatalf("status = %q, want disabled", got)
	}
}

func TestUc2KillswDisableToleratesNoChain(t *testing.T) {
	// Delete-chain fails but with the tolerated "No chain" text => treated as
	// success => "disabled".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "-X" {
			return uc2KillswStderr("iptables: No chain/target/match by that name.")
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchDisable(map[string]interface{}{})

	if got := uc2KillswDrainStatus(t, w); got != "disabled" {
		t.Fatalf("status = %q, want disabled", got)
	}
}

func TestUc2KillswDisableErrorOnDeleteFailure(t *testing.T) {
	// Delete-chain fails with an untolerated message => removeKillSwitchRules
	// returns an error => "error".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "-X" {
			return uc2KillswStderr("iptables: some fatal unexpected failure")
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchDisable(map[string]interface{}{})

	if got := uc2KillswDrainStatus(t, w); got != "error" {
		t.Fatalf("status = %q, want error", got)
	}
}

// --- handleKillSwitchUpdate ------------------------------------------------

func TestUc2KillswUpdateNotActive(t *testing.T) {
	// iptables -L <chain> fails => chain absent => "not_active".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		if len(args) > 0 && args[0] == "-L" {
			return uc2KillswFalse()
		}
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchUpdate(map[string]interface{}{"server_ip": "203.0.113.2"})

	if got := uc2KillswDrainStatus(t, w); got != "not_active" {
		t.Fatalf("status = %q, want not_active", got)
	}
}

func TestUc2KillswUpdateActiveReapplies(t *testing.T) {
	// iptables -L succeeds (chain exists) and every subsequent command succeeds
	// => re-applies via handleKillSwitchEnable => "enabled".
	uc2KillswSwapExec(t, func(name string, args ...string) *exec.Cmd {
		return uc2KillswTrue()
	})

	w := uc2KillswNewAgent()
	w.handleKillSwitchUpdate(map[string]interface{}{
		"allowed_ips": []interface{}{"203.0.113.3"},
	})

	if got := uc2KillswDrainStatus(t, w); got != "enabled" {
		t.Fatalf("status = %q, want enabled", got)
	}
}

// --- sendKillSwitchResponse ------------------------------------------------

func TestUc2KillswSendResponsePayload(t *testing.T) {
	w := uc2KillswNewAgent()
	w.sendKillSwitchResponse("custom", "hello world")

	raw := <-w.prioritySendCh
	var msg GatewayMessage
	if err := json.Unmarshal(raw, &msg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if msg.Type != "killswitch_status" {
		t.Fatalf("type = %q, want killswitch_status", msg.Type)
	}
	if got, _ := msg.Data["status"].(string); got != "custom" {
		t.Fatalf("status = %q, want custom", got)
	}
	if got, _ := msg.Data["message"].(string); got != "hello world" {
		t.Fatalf("message = %q, want hello world", got)
	}
}

// uc2KillswArgsContain reports whether target appears as any element of args.
func uc2KillswArgsContain(args []string, target string) bool {
	for _, a := range args {
		if a == target || strings.Contains(a, target) {
			return true
		}
	}
	return false
}
