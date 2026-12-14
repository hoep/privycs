package main

import (
	"reflect"
	"testing"
)

func TestNormalizeClientSubnets(t *testing.T) {
	got := normalizeClientSubnets([]string{
		"10.100.110.254/24,fd42:42:42::ffff:ffff:ffff:ffff/64",
		"10.100.125.0/24",
		"",
		"10.100.255.4/31",
		"10.100.10.5/32",
		"10.100.110.1/24",
	})
	want := []string{"10.100.110.0/24", "fd42:42:42::/64", "10.100.125.0/24", "10.100.255.4/31"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestClientSubnetsForAgentWithoutDB(t *testing.T) {
	g := &Gateway{}
	if got := g.clientSubnetsForAgent(t.Context(), "agent-1"); got == nil || len(got) != 0 {
		t.Fatalf("no database must yield an empty list, got %v", got)
	}
}
