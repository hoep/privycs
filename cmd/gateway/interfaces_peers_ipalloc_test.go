package main

import (
	"net"
	"testing"
)

// findNextFreeIPv4 used to ignore the prefix length entirely: it split the
// address into octets and always scanned the third octet from .2 to .253. On a
// subnet narrower than /24 that hands out addresses past the broadcast, and on
// anything wider it can only ever see 252 addresses. These tests pin the fix and
//, just as importantly, pin that the /24 case did not move.

func TestFindNextFreeIPv4_Slash24BehaviourUnchanged(t *testing.T) {
	// The overwhelmingly common case: first free address is .2, the interface's
	// own .1 and the network address are skipped.
	if got := findNextFreeIPv4("10.100.110.1/24", map[string]bool{}); got != "10.100.110.2/32" {
		t.Errorf("got %q, want 10.100.110.2/32", got)
	}
	// Occupied addresses are skipped in order.
	used := map[string]bool{"10.100.110.2": true, "10.100.110.3": true}
	if got := findNextFreeIPv4("10.100.110.1/24", used); got != "10.100.110.4/32" {
		t.Errorf("got %q, want 10.100.110.4/32", got)
	}
	// No prefix at all keeps the historical /24 assumption.
	if got := findNextFreeIPv4("10.100.110.1", map[string]bool{}); got != "10.100.110.2/32" {
		t.Errorf("bare address: got %q, want 10.100.110.2/32", got)
	}
}

func TestFindNextFreeIPv4_NarrowSubnetStaysInsideItsRange(t *testing.T) {
	// 10.0.0.0/25 spans .0-.127. Fill everything the allocator may hand out and
	// it must report exhaustion rather than walking past the broadcast into the
	// neighbouring /25 -- the exact bug the old octet arithmetic produced.
	used := map[string]bool{}
	for i := 2; i <= 125; i++ {
		used[net.IPv4(10, 0, 0, byte(i)).String()] = true
	}
	if got := findNextFreeIPv4("10.0.0.1/25", used); got != "" {
		t.Errorf("allocated %q outside the /25 -- must report exhaustion", got)
	}

	// And with room left it stays below the broadcast.
	got := findNextFreeIPv4("10.0.0.1/25", map[string]bool{})
	if got != "10.0.0.2/32" {
		t.Fatalf("got %q, want 10.0.0.2/32", got)
	}
	_, ipnet, _ := net.ParseCIDR("10.0.0.1/25")
	if ip, _, _ := net.ParseCIDR(got); !ipnet.Contains(ip) {
		t.Errorf("%s is not inside %s", got, ipnet)
	}
}

func TestFindNextFreeIPv4_WideSubnetReachesBeyondTheThirdOctet(t *testing.T) {
	// On a /16 the old code could only ever return addresses in 10.1.0.x. With
	// the whole of 10.1.0.x taken, a correct allocator continues into 10.1.1.x.
	used := map[string]bool{}
	for i := 2; i <= 255; i++ {
		used[net.IPv4(10, 1, 0, byte(i)).String()] = true
	}
	got := findNextFreeIPv4("10.1.0.1/16", used)
	if got != "10.1.1.0/32" {
		t.Errorf("got %q, want 10.1.1.0/32 (allocator must cross the third octet on a /16)", got)
	}
}

func TestFindNextFreeIPv4_SkipsTheInterfaceAddressItself(t *testing.T) {
	// Interface sits at .5 rather than the customary .1; that address must never
	// be handed to a peer.
	for i := 0; i < 6; i++ {
		used := map[string]bool{}
		for j := 2; j < 5; j++ {
			used[net.IPv4(10, 2, 0, byte(j)).String()] = true
		}
		if got := findNextFreeIPv4("10.2.0.5/24", used); got == "10.2.0.5/32" {
			t.Fatal("allocator returned the interface's own address")
		}
	}
}

func TestFindNextFreeIPv4_RejectsUnusableInput(t *testing.T) {
	cases := map[string]string{
		"empty":            "",
		"not an address":   "not-an-ip/24",
		"ipv6":             "fd00::1/64",
		"no room in /30":   "10.3.0.1/30",
		"single host /32":  "10.3.0.1/32",
		"point-to-point31": "10.3.0.1/31",
	}
	for name, in := range cases {
		if got := findNextFreeIPv4(in, map[string]bool{}); got != "" {
			t.Errorf("%s: got %q, want empty", name, got)
		}
	}
}
