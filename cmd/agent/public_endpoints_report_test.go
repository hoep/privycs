package main

import (
	"net"
	"os/exec"
	"strings"
	"testing"
)

func TestParsePublicAddresses(t *testing.T) {
	out := strings.Join([]string{
		"2: eth0    inet 10.10.10.93/24 brd 10.10.10.255 scope global eth0\\       valid_lft forever preferred_lft forever",
		"2: eth0    inet 203.0.113.7/24 brd 203.0.113.255 scope global secondary eth0\\       valid_lft forever preferred_lft forever",
		"2: eth0    inet6 2001:db8:1::abcd/64 scope global temporary dynamic \\       valid_lft 600sec preferred_lft 300sec",
		"2: eth0    inet6 fd42:8::1/64 scope global \\       valid_lft forever preferred_lft forever",
		"2: eth0    inet6 2001:db8:1::5/64 scope global dynamic mngtmpaddr \\       valid_lft 86000sec preferred_lft 14000sec",
	}, "\n")
	v4, v6 := parsePublicAddresses(out)
	if v4 != "203.0.113.7" {
		t.Errorf("ipv4 = %q, want the public 203.0.113.7 (not the private 10.10.10.93)", v4)
	}
	if v6 != "2001:db8:1::5" {
		t.Errorf("ipv6 = %q, want the stable 2001:db8:1::5 (not temporary, not ULA)", v6)
	}
}

func TestParsePublicAddresses_OnlyPrivate(t *testing.T) {
	v4, v6 := parsePublicAddresses("2: eth0    inet 192.168.1.5/24 scope global eth0\n2: eth0    inet6 fd00::5/64 scope global\n")
	if v4 != "" || v6 != "" {
		t.Fatalf("got %q / %q, want nothing for private addresses", v4, v6)
	}
}

func TestIsPublicAddress(t *testing.T) {
	cases := map[string]bool{
		"203.0.113.7": true, "8.8.8.8": true, "2a01:4f8::1": true,
		"10.0.0.1": false, "172.16.5.4": false, "192.168.0.1": false,
		"100.64.0.1": false, "100.127.255.254": false, "127.0.0.1": false,
		"169.254.1.1": false, "fd42::1": false, "fe80::1": false, "::1": false,
	}
	for s, want := range cases {
		if got := isPublicAddress(net.ParseIP(s)); got != want {
			t.Errorf("isPublicAddress(%s) = %v, want %v", s, got, want)
		}
	}
	if isPublicAddress(nil) {
		t.Error("nil must not be public")
	}
}

// Addresses come only from the uplink devices, so a public address on a VPN
// interface is never reported as the server endpoint.
func TestLocalPublicAddresses_UsesUplinkDevicesOnly(t *testing.T) {
	var asked []string
	uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
		switch {
		case name == "ip" && len(args) > 1 && args[0] == "-4" && args[1] == "route":
			return exec.Command("printf", "default via 192.0.2.1 dev eth0\n")
		case name == "ip" && len(args) > 1 && args[0] == "-6" && args[1] == "route":
			return exec.Command("printf", "")
		case name == "ip" && len(args) > 3 && args[0] == "-o" && args[1] == "addr":
			asked = append(asked, args[4])
			return exec.Command("printf", "2: eth0    inet 198.51.100.9/24 scope global eth0\n2: eth0    inet6 2001:db8::9/64 scope global\n")
		}
		return uc3WgHandlersTrue()
	})
	v4, v6 := localPublicAddresses()
	if v4 != "198.51.100.9" || v6 != "2001:db8::9" {
		t.Fatalf("got %q / %q", v4, v6)
	}
	if strings.Join(asked, ",") != "eth0" {
		t.Fatalf("asked devices %v, want only eth0", asked)
	}
}
