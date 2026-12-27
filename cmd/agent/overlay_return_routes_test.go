package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Three exits: one complete, one without the route to the network of wg0, and
// one of OpenVPN without any. The answers have the form of the real ip command;
// with -j it prints everything on a single line.
func TestRefreshAllNamespaceReturnRoutes_AddsOnlyWhatIsMissing(t *testing.T) {
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	var added []string
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		out := ""
		switch {
		case line == "ip netns list":
			out = "ns-VIENNA (id: 1)\nother\nns-FULL (id: 2)\nns-OVPN\n"
		case line == "ip -j netns list":
			out = `[{"name":"ns-VIENNA","id":1},{"name":"other"},{"name":"ns-FULL","id":2},{"name":"ns-OVPN"}]`
		case line == "ip -4 -o addr show":
			out = "4: wg0    inet 10.8.0.1/24 scope global wg0\n5: wgShield    inet 10.62.0.1/24 scope global wgShield\n"
		case strings.HasPrefix(line, "ip -4 -o addr show dev v0-"):
			out = "9: x    inet 10.200.109.197/30 scope global x\n"
		case line == "ip netns exec ns-VIENNA ip -o link show":
			out = "2: v1-3368@if7: <UP>\n"
		case line == "ip netns exec ns-FULL ip -o link show":
			out = "2: v1-3369@if8: <UP>\n"
		case line == "ip netns exec ns-OVPN ip -o link show":
			out = "2: v1-ovpn-8@if9: <UP>\n"
		case line == "ip netns exec ns-FULL ip -4 route show":
			out = "default dev FULL scope link\n10.8.0.0/24 via 10.200.109.197 dev v1-3369\n10.62.0.0/24 via 10.200.109.197 dev v1-3369\n"
		case line == "ip netns exec ns-VIENNA ip -4 route show",
			line == "ip netns exec ns-VIENNA ip route show 10.62.0.0/24":
			out = "10.62.0.0/24 via 10.200.109.197 dev v1-3368\n"
		case strings.Contains(line, "route replace"):
			added = append(added, strings.TrimPrefix(line, "ip netns exec "))
		}
		return exec.Command("printf", "%s", out)
	}

	agent := &WebSocketAgent{}
	m := &OverlayStartupManager{agent: agent}
	m.RefreshAllNamespaceReturnRoutes()

	want := []string{
		"ns-VIENNA ip route replace 10.8.0.0/24 via 10.200.109.197 dev v1-3368",
		"ns-OVPN ip route replace 10.8.0.0/24 via 10.200.109.197 dev v1-ovpn-8",
		"ns-OVPN ip route replace 10.62.0.0/24 via 10.200.109.197 dev v1-ovpn-8",
	}
	if strings.Join(added, "\n") != strings.Join(want, "\n") {
		t.Errorf("added routes:\n%s\nwant:\n%s", strings.Join(added, "\n"), strings.Join(want, "\n"))
	}
}

func TestNamespaceLacksRoute(t *testing.T) {
	uc3OvlEndpFakeExec(t, "default dev X\nfd42:8::1 via fe80::1 dev v1-1 metric 1024\nfd42:9::/64 dev X\n")
	for subnet, want := range map[string]bool{
		"fd42:8::1/128": false, // shown without its length
		"fd42:9::/64":   true,  // leads into the tunnel
		"fd42:7::/64":   true,
	} {
		if got := namespaceLacksRoute("ns-X", "-6", []string{subnet}, "via fe80::1 "); got != want {
			t.Errorf("%s: got %v, want %v", subnet, got, want)
		}
	}
	if namespaceLacksRoute("ns-X", "-6", nil, "via fe80::1 ") {
		t.Error("no networks: nothing can be missing")
	}
	uc3OvlEndpFailExec(t)
	if namespaceLacksRoute("ns-X", "-4", []string{"10.8.0.0/24"}, "dev v1-") {
		t.Error("an unreadable namespace must not be changed")
	}
}
