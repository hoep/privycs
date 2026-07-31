package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Verification exists so the agent stops reporting what it attempted and starts
// reporting what the kernel actually holds. These tests pin the three answers
// that matter: everything present, something missing, and unable to check --
// the last of which must never be reported as success.
//
// Not parallel where execCommand is stubbed: it is a package-level DI seam.

// rvFakeIPRoute makes execCommand answer `ip route show` with the supplied
// lines, and anything else with empty output.
func rvFakeIPRoute(t *testing.T, routeLines string) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })

	execCommand = func(name string, args ...string) *exec.Cmd {
		if name == "ip" && strings.Contains(strings.Join(args, " "), "route") {
			return exec.Command("printf", "%s", routeLines)
		}
		return exec.Command("true")
	}
}

func rvRoute(cidr string, table int) AgentRouteExpanded {
	gw := "10.0.0.1"
	return AgentRouteExpanded{DestinationCIDR: cidr, Gateway: &gw, RoutingTableID: table}
}

func TestVerifyRoutesInKernel_AllPresent(t *testing.T) {
	rvFakeIPRoute(t, "10.20.0.0/24 via 10.0.0.1 dev eth0\n10.30.0.0/24 via 10.0.0.1 dev eth0\n")

	w := &WebSocketAgent{}
	res := w.verifyRoutesInKernel([]AgentRouteExpanded{
		rvRoute("10.20.0.0/24", 254),
		rvRoute("10.30.0.0/24", 254),
	})

	if !res.Success {
		t.Fatalf("all routes present but verification failed: missing=%v err=%q", res.Missing, res.Error)
	}
	if len(res.VerifiedOK) != 2 {
		t.Errorf("verified %d routes, want 2", len(res.VerifiedOK))
	}
	if len(res.Missing) != 0 {
		t.Errorf("nothing should be missing, got %v", res.Missing)
	}
}

func TestVerifyRoutesInKernel_MissingRouteIsReported(t *testing.T) {
	// The kernel holds only one of the two. Reporting success here is exactly the
	// failure this function exists to prevent: the gateway would believe routing
	// is in place while traffic takes another path.
	rvFakeIPRoute(t, "10.20.0.0/24 via 10.0.0.1 dev eth0\n")

	w := &WebSocketAgent{}
	res := w.verifyRoutesInKernel([]AgentRouteExpanded{
		rvRoute("10.20.0.0/24", 254),
		rvRoute("10.30.0.0/24", 254),
	})

	if res.Success {
		t.Fatal("a route absent from the kernel must fail verification")
	}
	if len(res.Missing) != 1 || res.Missing[0] != "10.30.0.0/24" {
		t.Errorf("missing = %v, want [10.30.0.0/24]", res.Missing)
	}
	// The routes that DID land are still reported as verified: they are correct
	// and still wanted, which is why nothing is rolled back.
	if len(res.VerifiedOK) != 1 || res.VerifiedOK[0] != "10.20.0.0/24" {
		t.Errorf("verified = %v, want [10.20.0.0/24]", res.VerifiedOK)
	}
}

func TestVerifyRoutesInKernel_UnreadableTableIsNotSuccess(t *testing.T) {
	// Being unable to check is not the same as having checked and found
	// everything. Answering success here would be the precise lie the whole
	// mechanism is meant to remove.
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = func(string, ...string) *exec.Cmd {
		return exec.Command("false")
	}

	w := &WebSocketAgent{}
	res := w.verifyRoutesInKernel([]AgentRouteExpanded{rvRoute("10.20.0.0/24", 254)})

	if res.Success {
		t.Error("an unreadable routing table must not verify as success")
	}
	if res.Error == "" {
		t.Error("the reason the check could not run must reach the gateway")
	}
}

func TestVerifyRoutesInKernel_NothingToVerifyIsSuccess(t *testing.T) {
	t.Parallel()
	// A sync that adds no routes has nothing to prove, and must not be turned
	// into a failure by an empty expectation set.
	w := &WebSocketAgent{}
	res := w.verifyRoutesInKernel(nil)
	if !res.Success || len(res.Missing) != 0 {
		t.Errorf("an empty expectation set must verify as success, got %+v", res)
	}
}

func TestVerifyRoutesInKernel_NoRollbackSurfaceRemains(t *testing.T) {
	t.Parallel()
	// A guard against reintroducing the snapshot rollback. It removed routes that
	// were absent from its own desired view, which destroys live routing whenever
	// that view is incomplete -- the failure mode that took this system down once
	// already. Verification reports; it does not delete.
	src, err := os.ReadFile("routing_verification.go")
	if err != nil {
		t.Skipf("cannot read source: %v", err)
	}
	for _, banned := range []string{"rollbackToSnapshot", "RouteRollbackSnapshot", "removeRoute("} {
		if strings.Contains(string(src), banned) {
			t.Errorf("%q is back in the verification path -- verification must never delete routes", banned)
		}
	}
}
