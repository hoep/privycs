package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Regression guard for the stale-bypass-rule family probe.
//
// update_peer_bypass_networks now reports Success:false when a stale rule could
// not be removed, and the gateway escalates that into a critical
// "routing command not applied" alert. That makes the removal probe's error
// reporting load-bearing in a way it never was before, and it cuts both ways:
//
//   - A probe that fails for a reason that has NOTHING to do with this client
//     turns a perfectly applied bypass set into a false alarm. That trains the
//     operator to ignore the alert, which costs us the real ones.
//   - A probe that genuinely could not verify the client's own family must still
//     fail loudly, because a stale rule left behind keeps bypassing the VPN for a
//     network the operator just removed.
//
// removeBypassRulesForClient therefore probes ONLY the family of the address it
// is given. These tests pin both halves.
//
// Neither test may call t.Parallel(): they swap the process-global execCommand.

// bypassProbeExec swaps execCommand so that `ip -6 rule list` fails exactly the
// way it does on a host booted with ipv6.disable=1 (IPv6 module absent), while
// the IPv4 listing reports no stale rules and every `ip rule add` succeeds.
// It returns a pointer to a flag recording whether the v6 listing was attempted.
func bypassProbeExec(t *testing.T) *bool {
	t.Helper()

	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	v6Probed := false
	execCommand = func(name string, args ...string) *exec.Cmd {
		if strings.HasPrefix(name+" "+strings.Join(args, " "), "ip -6 rule list") {
			v6Probed = true
			return exec.Command("sh", "-c",
				"echo 'RTNETLINK answers: Address family not supported by protocol' >&2; exit 2")
		}
		return exec.Command("true")
	}
	return &v6Probed
}

// An IPv4-only client must not be dragged down by an unavailable IPv6 stack: its
// bypass rules all went in, so the command succeeds and no alert is raised.
func TestBypassStaleProbeSkipsIPv6ForIPv4OnlyClient(t *testing.T) {
	v6Probed := bypassProbeExec(t)

	w := &WebSocketAgent{}
	res := w.updatePeerBypassNetworksCommand(map[string]interface{}{
		"peer_id":         float64(42),
		"interface_name":  "wg0",
		"peer_allowed_ip": "10.100.113.6/32",
		"networks":        []interface{}{"192.168.1.0/24", "10.0.0.0/8"},
	})

	if *v6Probed {
		t.Error("`ip -6 rule list` was run for an IPv4-only client: a v4 source can never " +
			"appear in the IPv6 rule table, so the probe can only produce false failures")
	}
	if !res.Success {
		t.Errorf("FALSE FAILURE: every requested bypass network was installed, yet the command "+
			"reports failure: %q", res.Error)
	}
}

// The mirror image: a client that DOES have an IPv6 address, whose IPv6 rule
// table cannot be read, must still fail. Whether a stale v6 bypass rule survives
// is genuinely unknown here, and an unverified claim of a clean removal is the
// exact lie this reporting exists to prevent.
func TestBypassStaleProbeStillFailsForIPv6Client(t *testing.T) {
	bypassProbeExec(t)

	w := &WebSocketAgent{}
	res := w.updatePeerBypassNetworksCommand(map[string]interface{}{
		"peer_id":         float64(43),
		"interface_name":  "wg0",
		"peer_allowed_ip": "10.100.113.7/32, fd43:43:45::7/128",
		"networks":        []interface{}{"192.168.1.0/24"},
	})

	if res.Success {
		t.Error("the IPv6 rule table of a dual-stack client could not be read, so a stale IPv6 " +
			"bypass rule may survive -- this must not report success")
	}
	if !strings.Contains(res.Error, "IPv6") {
		t.Errorf("the error must name the family that could not be verified, got: %q", res.Error)
	}
}
