package main

// Proof for the exit-rotation path (websocket_agent_round_robin.go).
//
// A round-robin rotation moves a client to a new exit and, in doing so, WIPES and
// rebuilds that client's bypass rules. The remove practically always succeeds; the
// re-add can fail. The old code logged each failed `ip rule add` and returned
// Success anyway, so the gateway persisted "client is now on exit N" for a client
// that had just LOST bypass networks: its LAN/site/DNS traffic -- the traffic the
// operator explicitly configured to stay off the VPN -- was now going through the
// exit, and nothing anywhere said so.
//
// These tests pin that such a rotation is reported as a FAILURE and that the error
// NAMES the networks that are not in effect.

import (
	"os/exec"
	"strings"
	"testing"
)

// rrbSwapExec swaps the package-level execCommand var and restores it.
func rrbSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// rrbHappyExec makes every system step of the rotation succeed: the veth lookup
// resolves to a gateway IP, and the routing-table/rule commands return cleanly.
//
// It does not make the bypass step fail; rrbFailRuleFor does that for one network.
func rrbHappyExec(_ string, args ...string) *exec.Cmd {
	joined := strings.Join(args, " ")
	// `ip link show v0-<exit>` -> the veth exists and is UP, which setupClientRoutingTable
	// insists on before it will route anything (it refuses to route into a down
	// veth rather than leak the traffic). No "link-netns" here, so getVethGatewayIP
	// falls through to the host-side address lookup below.
	if strings.Contains(joined, "link show") {
		return exec.Command("printf", "%s",
			"9: v0-7@v1-7: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 state UP mode DEFAULT\n")
	}
	// `ip addr show v0-<exit>` -> host-side veth address, converted to the
	// namespace side by getVethGatewayIP.
	if strings.Contains(joined, "addr show") {
		return exec.Command("printf", "%s", "    inet 10.200.0.1/30 scope global v0-7\n")
	}
	// Any other read (route show table ...) returns a non-empty listing so the
	// routing table reads as initialized.
	return exec.Command("printf", "%s", "default via 10.200.0.2 dev v0-7\n")
}

// rrbFailRuleFor is rrbHappyExec with `ip rule add` failing for one network.
func rrbFailRuleFor(network string) func(string, ...string) *exec.Cmd {
	return func(name string, args ...string) *exec.Cmd {
		joined := strings.Join(args, " ")
		if strings.Contains(joined, "rule add") && strings.Contains(joined, network) {
			return exec.Command("false")
		}
		return rrbHappyExec(name, args...)
	}
}

func rrbRotateArgs(serverNetworks string) map[string]interface{} {
	return map[string]interface{}{
		"client_peer_id":    float64(12),
		"old_exit_peer_id":  float64(6),
		"exit_peer_id":      float64(7),
		"exit_namespace":    "ns-exit-7",
		"client_interface":  "wg0",
		"client_allowed_ip": "10.100.50.12", // IPv4 client
		"region":            "eu",
		"next_index":        float64(1),
		"server_networks":   serverNetworks,
	}
}

// The rotation moved the client, but one of its bypass networks did not make it
// back into the kernel. The client is now sending traffic through the exit that
// the operator configured to bypass it. That is a failed rotation.
//
// If this ever reports Success again, the gateway will persist the new exit and
// stop retrying -- and the client silently keeps the wrong routing forever.
func TestRoundRobinRotationFailsWhenABypassNetworkIsNotReapplied(t *testing.T) {
	rrbSwapExec(t, rrbFailRuleFor("192.168.77.0/24"))
	w := &WebSocketAgent{}

	res := w.rotateRoundRobinExitCommand(rrbRotateArgs("10.10.10.0/24, 192.168.77.0/24"))

	if res.Success {
		t.Fatal("rotation re-applied only some of the client's bypass networks and reported success: " +
			"the gateway will now persist the new exit for a client whose bypassed traffic goes through the exit")
	}
	// The operator can only act on a network the error names.
	if !strings.Contains(res.Error, "192.168.77.0/24") {
		t.Fatalf("error must name the bypass network that is not in effect, got: %s", res.Error)
	}

	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected a result payload even on failure, so the caller can see what DID happen")
	}
	failed, ok := m["failed_networks"].([]string)
	if !ok || len(failed) != 1 || failed[0] != "192.168.77.0/24" {
		t.Fatalf("failed_networks = %v, want [192.168.77.0/24]", m["failed_networks"])
	}
	// The network that COULD be applied must still have been applied: one bad
	// entry must not cost the client the rules that can be built.
	applied, ok := m["bypass_networks"].([]string)
	if !ok || len(applied) != 1 || applied[0] != "10.10.10.0/24" {
		t.Fatalf("bypass_networks = %v, want [10.10.10.0/24]", m["bypass_networks"])
	}
	// The reason must travel with the network, not just the fact of failure.
	reasons, ok := m["failure_reasons"].([]string)
	if !ok || len(reasons) != 1 || !strings.Contains(reasons[0], "192.168.77.0/24") {
		t.Fatalf("failure_reasons = %v, want the reason for 192.168.77.0/24", m["failure_reasons"])
	}
}

// Success stays reachable: when every requested bypass network really is back in
// the kernel, the rotation reports success. Without this, the test above could be
// satisfied by a function that simply always fails.
func TestRoundRobinRotationSucceedsWhenEveryBypassNetworkIsReapplied(t *testing.T) {
	rrbSwapExec(t, rrbHappyExec)
	w := &WebSocketAgent{}

	res := w.rotateRoundRobinExitCommand(rrbRotateArgs("10.10.10.0/24, 192.168.30.0/24"))

	if !res.Success {
		t.Fatalf("every bypass network was appliable and every command succeeded, want success, got: %s", res.Error)
	}
	m, ok := res.Result.(map[string]interface{})
	if !ok {
		t.Fatal("expected map result")
	}
	applied, _ := m["bypass_networks"].([]string)
	if len(applied) != 2 {
		t.Errorf("bypass_networks = %v, want both networks applied", m["bypass_networks"])
	}
	if failed, _ := m["failed_networks"].([]string); len(failed) != 0 {
		t.Errorf("failed_networks = %v, want empty on a clean rotation", failed)
	}
}

// updateBypassNetworksForClient is the function the rotation depends on. It used
// to swallow add failures and return nothing the caller could act on. It must
// report, network by network, what actually reached the kernel.
func TestUpdateBypassNetworksForClientReportsPerNetworkOutcome(t *testing.T) {
	rrbSwapExec(t, rrbFailRuleFor("192.168.77.0/24"))
	w := &WebSocketAgent{}

	rep, _ := w.updateBypassNetworksForClient("10.100.50.12", "", 12,
		[]string{"10.10.10.0/24", "192.168.77.0/24", "fd00:beef::/64"})

	if len(rep.applied) != 1 || rep.applied[0] != "10.10.10.0/24" {
		t.Errorf("applied = %v, want [10.10.10.0/24]", rep.applied)
	}
	if len(rep.failed) != 1 || rep.failed[0] != "192.168.77.0/24" {
		t.Errorf("failed = %v, want [192.168.77.0/24]: a network with no rule in the kernel is not applied", rep.failed)
	}
	// This client has no IPv6 address, so it has no IPv6 traffic to exempt.
	if len(rep.skipped) != 1 || rep.skipped[0] != "fd00:beef::/64" {
		t.Errorf("skipped = %v, want [fd00:beef::/64]", rep.skipped)
	}
}

// A dual-stack client moves with both address families. The rotation used to
// know only the IPv4 address: IPv6 stayed on the old exit, and one IPv6 bypass
// network made the whole rotation fail after it had been carried out.
func TestRoundRobinRotationMovesIPv6WithIPv4(t *testing.T) {
	var calls []string
	rrbSwapExec(t, func(name string, args ...string) *exec.Cmd {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return rrbHappyExec(name, args...)
	})
	args := rrbRotateArgs("10.10.10.0/24, fd00:beef::/64")
	args["client_allowed_ips"] = "10.100.50.12/32,fd43:43:45::c/128"

	res := (&WebSocketAgent{}).rotateRoundRobinExitCommand(args)
	if !res.Success {
		t.Fatalf("dual-stack rotation failed: %s", res.Error)
	}
	m := res.Result.(map[string]interface{})
	if applied, _ := m["bypass_networks"].([]string); len(applied) != 2 {
		t.Errorf("bypass_networks = %v, want both", applied)
	}
	all := strings.Join(calls, "\n")
	for _, want := range []string{
		"ip -6 route replace default",
		"ip -6 rule add from fd43:43:45::c/128 table",
		"to fd00:beef::/64",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("no command containing %q was run", want)
		}
	}
}

// An older gateway sends no client_allowed_ips; the agent then looks the IPv6
// address up by the exact IPv4 address, not by a prefix of it.
func TestGetClientIPv6FromPeerMatchesWholeAddress(t *testing.T) {
	rrbSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "%s",
			"keyA\t10.100.113.13/32,fd43::d/128\nkeyB\t10.100.113.1/32,fd43::1/128\nkeyC\t10.100.113.2/32\n")
	})
	w := &WebSocketAgent{}
	for ip, want := range map[string]string{"10.100.113.1": "fd43::1", "10.100.113.13": "fd43::d", "10.100.113.2": "", "10.100.113.3": ""} {
		if got := w.getClientIPv6FromPeer("wgShield1", ip); got != want {
			t.Errorf("%s: got %q, want %q", ip, got, want)
		}
	}
}

// bypassFailureError renders the caller-visible text. It must stay silent only
// when there is genuinely nothing to report -- that is the whole contract.
func TestBypassFailureErrorNamesEveryUnappliedNetwork(t *testing.T) {
	rep := newBypassApplyReport()
	rep.markApplied("10.10.10.0/24")
	rep.markFailed("192.168.9.0/24", "ip rule add failed: exit status 2")

	msg := bypassFailureError(2, rep, nil)
	if msg == "" {
		t.Fatal("a bypass network that is not in the kernel must produce an error text, got empty")
	}
	if !strings.Contains(msg, "192.168.9.0/24") {
		t.Errorf("error text does not name the unapplied network: %q", msg)
	}
	if !strings.Contains(msg, "1 of 2") {
		t.Errorf("error text does not state how many of the requested networks are missing: %q", msg)
	}

	// A stale rule that could not be removed keeps bypassing a network the
	// operator has since switched OFF. That is a failure of this command too.
	clean := newBypassApplyReport()
	clean.markApplied("10.10.10.0/24")
	if msg := bypassFailureError(1, clean, []string{"stale IPv4 bypass rules for 10.0.0.1 not removed: exit status 2"}); msg == "" {
		t.Error("a stale bypass rule that could not be removed must be reported, got empty")
	}

	// Everything applied, nothing stale: no error.
	if msg := bypassFailureError(1, clean, nil); msg != "" {
		t.Errorf("every requested network is in the kernel, want no error text, got: %q", msg)
	}
}
