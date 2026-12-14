package main

import (
	"reflect"
	"testing"
)

// Traffic from a client network that no per-client rule matched used to reach
// the final RETURN and the FORWARD policy (ACCEPT). The client-subnet DROPs sit
// between the per-client rules and that RETURN.
func TestWithClientSubnetDropsInsertsBeforeReturn(t *testing.T) {
	lines := []string{
		"-A PRIVYCS-ACCESS -m state --state ESTABLISHED,RELATED -j ACCEPT",
		"-A PRIVYCS-ACCESS -s 10.8.0.2/32 -j DROP",
		"-A PRIVYCS-ACCESS -j RETURN",
	}
	got := withClientSubnetDrops(lines, []string{"10.8.0.0/24", "fd42:8::/64", "10.9.0.0/24"}, false)
	want := []string{
		lines[0], lines[1],
		"-A PRIVYCS-ACCESS -s 10.8.0.0/24 -j DROP",
		"-A PRIVYCS-ACCESS -s 10.9.0.0/24 -j DROP",
		"-A PRIVYCS-ACCESS -j RETURN",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("IPv4 chain:\n got %q\nwant %q", got, want)
	}

	got6 := withClientSubnetDrops(lines, []string{"10.8.0.0/24", "fd42:8::/64"}, true)
	if got6[2] != "-A PRIVYCS-ACCESS -s fd42:8::/64 -j DROP" || len(got6) != 4 {
		t.Fatalf("IPv6 chain must get only the IPv6 network: %q", got6)
	}
}

func TestWithClientSubnetDropsWithoutSubnetsKeepsTheChain(t *testing.T) {
	lines := []string{"-A PRIVYCS-ACCESS -j RETURN"}
	if got := withClientSubnetDrops(lines, nil, false); !reflect.DeepEqual(got, lines) {
		t.Fatalf("an older gateway sends no list; the chain must stay as built: %q", got)
	}
}

func TestParseClientSubnets(t *testing.T) {
	got := parseClientSubnets([]interface{}{"10.8.0.0/24", "not-a-cidr", 7, "fd42:8::/64"})
	want := []string{"10.8.0.0/24", "fd42:8::/64"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if parseClientSubnets(nil) != nil || parseClientSubnets("10.8.0.0/24") != nil {
		t.Fatal("a missing or malformed field must yield no subnets")
	}
}
