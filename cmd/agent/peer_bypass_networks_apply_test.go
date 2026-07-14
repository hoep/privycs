package main

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"
)

// Proof tests for update_peer_bypass_networks.
//
// This command carries a bypass-network change from the gateway TO THE AGENT. It
// is the command whose absence caused "bypass networks are missing on twin
// clients": the database side can be perfect, but if the agent never installs the
// ip rules -- or installs none of them and says it did -- the client still sends
// bypass traffic through the tunnel.
//
// So there are two properties to pin, and the second one is the one that bites:
//
//  1. The handler APPLIES what the payload asks for: one `ip rule` per network,
//     from the client's address, into the bypass table, at the bypass priority --
//     and it matches address families (an IPv6 destination needs an IPv6 source;
//     the kernel silently drops a mismatched rule).
//
//  2. When a rule does NOT go in, the handler REPORTS FAILURE. A bypass rule that
//     failed to install is not a cosmetic problem: that traffic keeps flowing
//     through the VPN exit, which is exactly what the operator switched off.
//
// The sibling handler updateOverlayClientBypassNetworksCommand -- same file, same
// job, same helper (addBypassNetworkRule) -- already gets (2) right: it collects
// failedNetworks and returns `Success: len(failedNetworks) == 0`. That is the
// contract this codebase has already written down for itself, so the peer handler
// is held to it here.
//
// NONE of these tests may call t.Parallel(): they swap the process-global
// execCommand. All top-level identifiers are prefixed PeerBypass.

// PeerBypassHarness records every command the handler shells out to and can make
// selected `ip rule add` calls fail.
type PeerBypassHarness struct {
	Cmds []string
	// FailAddTo makes `ip rule add ... to <dst>` exit non-zero for any dst in
	// this set. An empty set means every rule installs cleanly.
	FailAddTo map[string]bool
}

// PeerBypassInstall swaps execCommand for the duration of the test.
//
// Everything the handler runs besides `ip rule add` (the bypass-table probe, the
// `ip rule list` sweep in removeBypassRulesForClient) succeeds with empty output,
// which is the "nothing there yet" state.
func PeerBypassInstall(t *testing.T, h *PeerBypassHarness) {
	t.Helper()

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		h.Cmds = append(h.Cmds, line)

		if strings.Contains(line, "rule add") {
			for dst := range h.FailAddTo {
				if strings.Contains(line, " to "+dst+" ") {
					// #nosec G204 -- constant, no external input
					return exec.Command("false")
				}
			}
		}
		// #nosec G204 -- constant, no external input
		return exec.Command("true")
	}
}

// PeerBypassRuleFor returns the `ip rule add` command line that installed a rule
// for the given destination network, or "" if no such rule was ever executed.
func PeerBypassRuleFor(h *PeerBypassHarness, network string) string {
	for _, c := range h.Cmds {
		if strings.Contains(c, "rule add") && strings.Contains(c, " to "+network+" ") {
			return c
		}
	}
	return ""
}

// PeerBypassArgs builds a payload for the handler.
func PeerBypassArgs(peerID int, allowedIP string, networks ...string) map[string]interface{} {
	raw := make([]interface{}, 0, len(networks))
	for _, n := range networks {
		raw = append(raw, n)
	}
	return map[string]interface{}{
		"peer_id":         float64(peerID), // JSON numbers arrive as float64
		"interface_name":  "wg0",
		"peer_allowed_ip": allowedIP,
		"networks":        raw,
	}
}

// PeerBypassResultNetworks returns the bypass_networks list from the result.
func PeerBypassResultNetworks(t *testing.T, res *CommandResult) []string {
	t.Helper()
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatalf("result is not a map: %#v", res.Result)
	}
	out := []string{}
	for _, n := range m["bypass_networks"].([]string) {
		out = append(out, n)
	}
	return out
}

// ---------------------------------------------------------------------------
// 1. the handler applies what the payload asks for
// ---------------------------------------------------------------------------

// Every network in the payload becomes an ip rule from the client's address into
// the bypass table at the bypass priority.
func TestPeerBypassAppliesEveryNetworkInThePayload(t *testing.T) {
	h := &PeerBypassHarness{}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updatePeerBypassNetworksCommand(
		PeerBypassArgs(7, "10.100.121.5/32", "192.168.1.0/24", "192.168.2.0/24"))

	if !res.Success {
		t.Fatalf("expected success when every rule installs, got %q", res.Error)
	}

	for _, network := range []string{"192.168.1.0/24", "192.168.2.0/24"} {
		rule := PeerBypassRuleFor(h, network)
		if rule == "" {
			t.Fatalf("no ip rule was installed for %s -- the bypass was never applied. commands: %v",
				network, h.Cmds)
		}
		// The rule must come FROM the client and go INTO the bypass table (which
		// holds only local routes, no default), at the bypass priority.
		for _, want := range []string{
			"from 10.100.121.5/32",
			fmt.Sprintf("lookup %d", bypassRoutingTable),
			fmt.Sprintf("priority %d", bypassNetworkRulePriority),
		} {
			if !strings.Contains(rule, want) {
				t.Errorf("rule for %s is missing %q: %s", network, want, rule)
			}
		}
	}

	if got := PeerBypassResultNetworks(t, res); len(got) != 2 {
		t.Errorf("result should report both networks as applied, got %v", got)
	}
}

// An IPv6 destination must be installed with the client's IPv6 source via
// `ip -6 rule`. A v4 source against a v6 destination is silently dropped by the
// kernel, so getting this wrong looks like success and does nothing.
func TestPeerBypassMatchesAddressFamilyPerNetwork(t *testing.T) {
	h := &PeerBypassHarness{}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updatePeerBypassNetworksCommand(
		PeerBypassArgs(7, "10.100.121.5/32, fd00:dead::5/128", "192.168.1.0/24", "fd00:beef::/64"))

	if !res.Success {
		t.Fatalf("expected success, got %q", res.Error)
	}

	v4 := PeerBypassRuleFor(h, "192.168.1.0/24")
	if !strings.Contains(v4, "from 10.100.121.5/32") {
		t.Errorf("IPv4 network must use the IPv4 source: %s", v4)
	}
	if strings.Contains(v4, "-6") {
		t.Errorf("IPv4 network must not be installed with `ip -6 rule`: %s", v4)
	}

	v6 := PeerBypassRuleFor(h, "fd00:beef::/64")
	if v6 == "" {
		t.Fatalf("no rule installed for the IPv6 bypass network. commands: %v", h.Cmds)
	}
	if !strings.Contains(v6, "-6 rule add") {
		t.Errorf("IPv6 network must be installed with `ip -6 rule`: %s", v6)
	}
	if !strings.Contains(v6, "from fd00:dead::5/128") {
		t.Errorf("IPv6 network must use the client's IPv6 source, not the v4 one: %s", v6)
	}
}

// An IPv6 network for a client that has no IPv6 address cannot be installed. It
// must NOT be counted among the networks that were applied.
func TestPeerBypassIPv6NetworkWithoutIPv6ClientIsNotCountedAsApplied(t *testing.T) {
	h := &PeerBypassHarness{}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updatePeerBypassNetworksCommand(
		PeerBypassArgs(7, "10.100.121.5/32", "fd00:beef::/64"))

	for _, n := range PeerBypassResultNetworks(t, res) {
		if n == "fd00:beef::/64" {
			t.Error("an IPv6 network that could not be installed must not be reported as applied")
		}
	}
}

func TestPeerBypassRequiresPeerID(t *testing.T) {
	h := &PeerBypassHarness{}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updatePeerBypassNetworksCommand(map[string]interface{}{
		"interface_name":  "wg0",
		"peer_allowed_ip": "10.100.121.5/32",
	})
	if res.Success {
		t.Error("a payload with no peer_id must be rejected, not accepted")
	}
}

// ---------------------------------------------------------------------------
// 2. a rule that did not go in must be reported as a FAILURE
// ---------------------------------------------------------------------------

// One of two bypass rules fails to install. The client keeps routing that network
// through the VPN exit -- the exact opposite of what was asked. The handler must
// not call that success.
func TestPeerBypassPartialFailureIsReportedAsFailure(t *testing.T) {
	h := &PeerBypassHarness{FailAddTo: map[string]bool{"192.168.2.0/24": true}}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updatePeerBypassNetworksCommand(
		PeerBypassArgs(7, "10.100.121.5/32", "192.168.1.0/24", "192.168.2.0/24"))

	if res.Success {
		t.Fatal("a bypass network that failed to install must be reported as a FAILURE: " +
			"the gateway records the bypass as applied while that traffic still goes through the tunnel")
	}
	if !strings.Contains(res.Error, "192.168.2.0/24") {
		t.Errorf("the failure must name the network that did not go in, got %q", res.Error)
	}
	// The rule that DID install is still reported as applied.
	if got := PeerBypassResultNetworks(t, res); len(got) != 1 || got[0] != "192.168.1.0/24" {
		t.Errorf("the successfully applied network should still be reported, got %v", got)
	}
}

// Nothing at all could be installed. This is the case that must never look like
// success.
func TestPeerBypassTotalFailureIsNeverSuccess(t *testing.T) {
	h := &PeerBypassHarness{FailAddTo: map[string]bool{
		"192.168.1.0/24": true,
		"192.168.2.0/24": true,
	}}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updatePeerBypassNetworksCommand(
		PeerBypassArgs(7, "10.100.121.5/32", "192.168.1.0/24", "192.168.2.0/24"))

	if res.Success {
		t.Fatal("every bypass rule failed to install and the handler still reported success -- " +
			"this is the lie the whole change exists to remove")
	}
	if len(PeerBypassResultNetworks(t, res)) != 0 {
		t.Error("no network was applied, so none may be reported as applied")
	}
}

// The unified sibling handler does the identical job for OpenVPN/WireGuard overlay
// clients and already reports a failed rule as a failure. Pinning it here keeps
// the two handlers honest about the SAME contract: if the rules did not go in,
// the command failed.
func TestPeerBypassUnifiedSiblingAlsoFailsOnUninstallableRule(t *testing.T) {
	h := &PeerBypassHarness{FailAddTo: map[string]bool{"192.168.9.0/24": true}}
	PeerBypassInstall(t, h)

	res := (&WebSocketAgent{}).updateOverlayClientBypassNetworksCommand(map[string]interface{}{
		"client_id":       float64(3),
		"client_protocol": "wireguard",
		"interface_name":  "wg0",
		"client_ip":       "10.100.121.9",
		"networks":        []interface{}{"192.168.9.0/24"},
	})
	if res.Success {
		t.Fatal("the unified bypass handler must report a rule that failed to install as a failure")
	}
}

// ---------------------------------------------------------------------------
// 3. the command actually reaches the handler
// ---------------------------------------------------------------------------

// The gateway dispatches "update_peer_bypass_networks". Before the fix there was
// no case for it: it fell through to the default branch and came back as
// "Unknown command", so a bypass change never reached the interface at all.
// Both the current name and the legacy alias must route to the real handler.
func TestPeerBypassCommandIsRoutedNotUnknown(t *testing.T) {
	h := &PeerBypassHarness{}
	PeerBypassInstall(t, h)

	w := &WebSocketAgent{}
	for _, command := range []string{"update_peer_bypass_networks", "update_bypass_networks"} {
		res := w.executeCommand(command, PeerBypassArgs(7, "10.100.121.5/32", "192.168.1.0/24"))
		if res == nil {
			t.Fatalf("%s: nil result", command)
		}
		if strings.Contains(res.Error, "Unknown command") {
			t.Fatalf("%s has no handler -- a bypass change sent by the gateway is dropped on the floor", command)
		}
		if PeerBypassRuleFor(h, "192.168.1.0/24") == "" {
			t.Errorf("%s did not reach the real handler: no ip rule was installed", command)
		}
		h.Cmds = nil
	}
}

// A command type with no implementation must be REJECTED, never faked.
func TestPeerBypassUnimplementedCommandIsRejected(t *testing.T) {
	res := (&WebSocketAgent{}).executeCommand("definitely_not_a_real_command", nil)
	if res.Success {
		t.Fatal("an unimplemented command type must be rejected, not reported as success")
	}
	if !strings.Contains(res.Error, "Unknown command") {
		t.Errorf("the rejection must say the command is unknown, got %q", res.Error)
	}
}
