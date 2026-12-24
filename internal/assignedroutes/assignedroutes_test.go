package assignedroutes

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
)

const childEnv = "ASSIGNEDROUTES_NETNS"

func realIP(args ...string) (string, error) {
	out, err := exec.Command("ip", args...).CombinedOutput() // #nosec G204 -- test, inside a private namespace
	if err != nil {
		return string(out), fmt.Errorf("ip %s: %w: %s", strings.Join(args, " "), err, out)
	}
	return string(out), nil
}

// TestReconcileAgainstKernel runs the reconciler against the real kernel in a
// private network namespace, so it never touches the host's routes.
func TestReconcileAgainstKernel(t *testing.T) {
	if os.Getenv(childEnv) == "" {
		if err := exec.Command("unshare", "-rn", "ip", "link", "set", "lo", "up").Run(); err != nil {
			t.Skipf("no private network namespace available: %v", err)
		}
		cmd := exec.Command("unshare", "-rn", os.Args[0], "-test.run=^TestReconcileAgainstKernel$", "-test.v") // #nosec G204 -- re-runs this test binary
		cmd.Env = append(os.Environ(), childEnv+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("in the namespace: %v\n%s", err, out)
		}
		return
	}

	must := func(args ...string) string {
		t.Helper()
		out, err := realIP(args...)
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	must("link", "add", "lan0", "type", "dummy")
	must("addr", "add", "10.9.0.1/24", "dev", "lan0")
	must("-6", "addr", "add", "fd09::1/64", "dev", "lan0", "nodad")
	must("link", "set", "lan0", "up")
	must("route", "add", "10.60.0.0/24", "via", "10.9.0.9") // the site's own
	must("route", "add", "10.61.0.0/24", "via", "10.9.0.2") // the site's own

	run := func(want int, routes ...Route) []string {
		t.Helper()
		res, removed, err := Reconcile(realIP, AgentProto, routes)
		if err != nil {
			t.Fatal(err)
		}
		if removed != want {
			t.Errorf("removed = %d, want %d", removed, want)
		}
		var states []string
		for _, r := range res {
			states = append(states, r.Destination+"="+r.State)
		}
		return states
	}
	expect := func(got []string, want ...string) {
		t.Helper()
		if strings.Join(got, " ") != strings.Join(want, " ") {
			t.Fatalf("got  %v\nwant %v", got, want)
		}
	}

	all := []Route{
		{AssignmentID: "a", Destination: "10.50.0.0/24", Gateway: "10.9.0.2"},
		{AssignmentID: "b", Destination: "fd50::/64", Gateway: "fd09::2"},
		{AssignmentID: "c", Destination: "10.51.0.0/24", Interface: "lan0", Metric: 5, Table: 77},
		{AssignmentID: "d", Destination: "10.60.0.0/24", Gateway: "10.9.0.2"},             // other next hop
		{AssignmentID: "e", Destination: "10.61.0.0/24", Gateway: "10.9.0.2"},             // the very same
		{AssignmentID: "f", Destination: "10.9.0.0/24", Gateway: "10.9.0.2"},              // the site's LAN
		{AssignmentID: "g", Destination: "10.52.0.0/24", Gateway: "192.0.2.1"},            // unreachable
		{AssignmentID: "h", Destination: "10.50.0.0/24", Gateway: "10.9.0.3", Metric: 10}, // taken
	}
	want := []string{"10.50.0.0/24=active", "fd50::/64=active", "10.51.0.0/24=active", "10.60.0.0/24=kept",
		"10.61.0.0/24=present", "10.9.0.0/24=kept", "10.52.0.0/24=failed", "10.50.0.0/24=failed"}
	expect(run(0, all...), want...)
	expect(run(0, all...), want...) // nothing changes the second time

	// A changed next hop replaces the route, a changed metric leaves no twin.
	expect(run(1, Route{Destination: "10.50.0.0/24", Gateway: "10.9.0.3", Metric: 7},
		all[1], all[2]), "10.50.0.0/24=active", "fd50::/64=active", "10.51.0.0/24=active")
	if out := must("route", "show", "exact", "10.50.0.0/24"); strings.Count(out, "10.50.0.0/24") != 1 || !strings.Contains(out, "10.9.0.3") {
		t.Errorf("after the change:\n%s", out)
	}

	// A new version that cannot be installed does not cost the working one.
	expect(run(2, Route{Destination: "10.50.0.0/24", Gateway: "192.0.2.1"}), "10.50.0.0/24=failed")
	if out := must("route", "show", "exact", "10.50.0.0/24"); !strings.Contains(out, "10.9.0.3") {
		t.Errorf("the working route is gone:\n%s", out)
	}

	// Without assignments only the site's own routes are left.
	expect(run(1))
	if out := must("route", "show"); strings.Contains(out, "proto 202") || !strings.Contains(out, "10.60.0.0/24 via 10.9.0.9") || !strings.Contains(out, "10.61.0.0/24") {
		t.Errorf("after removing everything:\n%s", out)
	}
}

func TestReconcileRejectsBadRoutes(t *testing.T) {
	run := func(args ...string) (string, error) {
		if args[2] != "show" {
			t.Errorf("unexpected change: %v", args)
		}
		return "", nil
	}
	res, _, err := Reconcile(run, AgentProto, []Route{
		{Destination: "nonsense", Gateway: "10.0.0.1"},
		{Destination: "10.0.0.0/24"},
		{Destination: "10.0.0.0/24", Gateway: "10.0.0.0/8"},
		{Destination: "10.0.0.0/24", Gateway: "fd00::1"},
		{Destination: "10.0.0.0/24", Interface: "-x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range res {
		if r.State != StateFailed || r.Detail == "" {
			t.Errorf("%+v", r)
		}
	}
}

func TestReconcileReportsErrors(t *testing.T) {
	boom := errors.New("boom")
	if _, _, err := Reconcile(func(...string) (string, error) { return "", boom }, AgentProto, nil); !errors.Is(err, boom) {
		t.Errorf("unreadable routes: %v", err)
	}

	route := Route{Destination: "10.0.0.0/24", Gateway: "10.1.0.1"}
	state := func(run Run) Result {
		t.Helper()
		res, _, err := Reconcile(run, GatewayProto, []Route{route})
		if err != nil {
			t.Fatal(err)
		}
		return res[0]
	}
	// The route cannot be read.
	got := state(func(args ...string) (string, error) {
		if args[len(args)-2] == "exact" {
			return "", boom
		}
		return "", nil
	})
	if got.State != StateFailed {
		t.Errorf("unreadable: %+v", got)
	}
	// Accepted, but not there afterwards.
	if got = state(func(...string) (string, error) { return "", nil }); got.State != StateFailed || !strings.Contains(got.Detail, "not in the routing table") {
		t.Errorf("vanished: %+v", got)
	}

	// The route to remove cannot be removed.
	_, _, err := Reconcile(func(args ...string) (string, error) {
		switch {
		case args[2] == "del":
			return "", boom
		case args[0] == "-4":
			return "default via 10.1.0.1 dev eth0\n\tnexthop via 10.1.0.2 dev eth0 weight 1\n", nil
		}
		return "", nil
	}, GatewayProto, nil)
	if !errors.Is(err, boom) || !strings.Contains(err.Error(), "0.0.0.0/0") {
		t.Errorf("remove: %v", err)
	}
	if !IsOwnerProto(AgentProto) || !IsOwnerProto(GatewayProto) || IsOwnerProto("static") {
		t.Error("IsOwnerProto")
	}
}
