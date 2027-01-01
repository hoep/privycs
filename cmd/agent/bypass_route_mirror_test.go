package main

import (
	"net"
	"os"
	"os/exec"
	"sort"
	"strings"
	"testing"
)

// Runs the mirror with the real ip command in a network namespace of its own:
// what "replace" does to a route with another metric or protocol is decided by
// the kernel, and differently for IPv4 and IPv6.
func TestBypassRouteMirrorInNamespace(t *testing.T) {
	const marker = "PRIVYCS_TEST_IN_NETNS"
	if os.Getenv(marker) == "" {
		if exec.Command("unshare", "-rn", "ip", "link", "set", "lo", "up").Run() != nil {
			t.Skip("no unprivileged network namespaces here")
		}
		cmd := exec.Command("unshare", "-rn", os.Args[0], "-test.run", "^TestBypassRouteMirrorInNamespace$", "-test.v") // #nosec G204 G702
		cmd.Env = append(os.Environ(), marker+"=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	if ifs, err := net.Interfaces(); err != nil || len(ifs) != 1 {
		t.Fatalf("not in an empty namespace: %v %v", ifs, err)
	}
	old := execCommand
	t.Cleanup(func() { execCommand = old })
	execCommand = exec.Command

	ip := func(args string) {
		t.Helper()
		if out, err := exec.Command("ip", strings.Fields(args)...).CombinedOutput(); err != nil { // #nosec G204
			t.Fatalf("ip %s: %v %s", args, err, out)
		}
	}
	table := func(family string) string {
		out, _ := exec.Command("ip", family, "route", "show", "table", "50").Output() // #nosec G204
		var lines []string
		for _, l := range strings.Split(string(out), "\n") {
			if l = strings.Join(strings.Fields(l), " "); l != "" {
				lines = append(lines, l)
			}
		}
		sort.Strings(lines)
		return strings.Join(lines, "\n")
	}
	expect := func(step, family string, want ...string) {
		t.Helper()
		sort.Strings(want)
		if got := table(family); got != strings.Join(want, "\n") {
			t.Fatalf("%s:\n%s\nwant:\n%s", step, got, strings.Join(want, "\n"))
		}
	}
	w := &WebSocketAgent{}
	sync := func(family string, want int) {
		t.Helper()
		if n, failures := w.syncRoutingInterfaceRoutesFamily(family); n != want || len(failures) != 0 {
			t.Fatalf("IPv%s: %d routes written, want %d, failures %v", family, n, want, failures)
		}
	}

	for _, dev := range []string{"d1", "d2"} {
		ip("link add " + dev + " type dummy")
		ip("link set " + dev + " addrgenmode none")
		ip("link set " + dev + " up")
	}
	ip("route add default dev d1")
	ip("route add 10.1.0.0/24 dev d1")
	ip("route add 10.2.0.0/24 dev d1 metric 50")
	ip("route add unreachable 10.9.0.0/24")
	// From before the mark, one of them with a former way, and one made by others.
	ip("route add 10.1.0.0/24 dev d2 table 50")
	ip("route add 192.0.2.0/24 dev d1 table 50")
	sync("4", 3)
	const foreign, dead = "192.0.2.0/24 dev d1 scope link", "unreachable 10.9.0.0/24 proto 220"
	expect("first run", "-4", foreign, dead, "10.1.0.0/24 dev d1 proto 220 scope link", "10.2.0.0/24 dev d1 proto 220 scope link metric 50")
	sync("4", 0)

	ip("route del 10.1.0.0/24")
	ip("route del 10.2.0.0/24")
	ip("route add 10.2.0.0/24 dev d2 metric 70")
	ip("route del unreachable 10.9.0.0/24")
	sync("4", 1)
	expect("changed", "-4", foreign, "10.2.0.0/24 dev d2 proto 220 scope link metric 70")

	ip("route flush table main")
	sync("4", 0)
	expect("empty main table", "-4", foreign, "10.2.0.0/24 dev d2 proto 220 scope link metric 70")

	ip("-6 route add fd01::/64 dev d1")
	ip("-6 route add fd02::/64 dev d1 metric 50")
	ip("-6 route add 2001:db8::/64 dev d1 table 50")
	sync("6", 2)
	const foreign6 = "2001:db8::/64 dev d1 metric 1024 pref medium"
	expect("IPv6", "-6", foreign6, "fd01::/64 dev d1 proto 220 metric 1024 pref medium", "fd02::/64 dev d1 proto 220 metric 50 pref medium")
	sync("6", 0)
	ip("-6 route del fd01::/64")
	ip("-6 route del fd02::/64")
	ip("-6 route add fd02::/64 dev d2 metric 70")
	sync("6", 1)
	expect("IPv6 changed", "-6", foreign6, "fd02::/64 dev d2 proto 220 metric 70 pref medium")
}
