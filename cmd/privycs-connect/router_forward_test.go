package main

import "testing"

// Pure-function tests for router_forward.go. The apply/remove paths run system
// commands and are exercised on real hosts; these pin the parsing helpers.

func TestSplitCIDRList(t *testing.T) {
	got := splitCIDRList(" 192.168.1.0/24 , , fd00::/64 ")
	want := []string{"192.168.1.0/24", "fd00::/64"}
	if len(got) != len(want) {
		t.Fatalf("splitCIDRList len = %d (%v)", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("splitCIDRList[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if len(splitCIDRList("")) != 0 {
		t.Errorf("empty input must yield no entries")
	}
}

func TestIptForCIDR(t *testing.T) {
	if iptForCIDR("192.168.1.0/24") != "iptables" {
		t.Error("IPv4 CIDR must select iptables")
	}
	if iptForCIDR("fd00:cafe::/64") != "ip6tables" {
		t.Error("IPv6 CIDR must select ip6tables")
	}
}
