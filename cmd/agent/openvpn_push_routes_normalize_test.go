package main

import (
	"reflect"
	"testing"
)

func TestNormalizeOpenVPNPushRoutes(t *testing.T) {
	dns := []string{"10.100.10.150", "fd00::53"}
	routes := []string{
		"10.100.10.150 255.255.255.255 vpn_gateway", // pin, written by the template
		"10.100.10.150 255.255.255.255 vpn_gateway", // stored duplicate
		"fd00::53/128 vpn_gateway",                  // v6 pin
		"192.168.1.0/24",                            // CIDR from the form
		"192.168.1.0 255.255.255.0",                 // same route, already converted
		"10.0.0.0 255.0.0.0 net_gateway",            // user route in OpenVPN form
		"fd10::/64",                                 // IPv6 stays CIDR
		"",
	}
	got := normalizeOpenVPNPushRoutes(routes, dns)
	want := []string{"192.168.1.0 255.255.255.0", "10.0.0.0 255.0.0.0 net_gateway", "fd10::/64"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
