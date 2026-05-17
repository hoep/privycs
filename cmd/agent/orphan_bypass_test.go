package main

import (
	"reflect"
	"testing"
)

// TestOrphanBypassSources verifies that only priority-500 lookup-50
// bypass rules whose source is absent from the authoritative valid set
// are reported, de-duplicated, with the CIDR suffix stripped, and that
// unrelated rules (other priorities, other tables, "from all") are
// ignored. This is the safety-critical decision behind orphan pruning.
func TestOrphanBypassSources(t *testing.T) {
	valid := map[string]struct{}{
		"10.101.114.1":   {},
		"fd55:43:45::1":  {},
		"10.101.114.254": {},
	}

	lines := []string{
		// stale v4 (clone left-over) -> orphan, appears twice -> once
		"500:\tfrom 10.100.114.1 to 10.10.10.0/24 lookup 50",
		"500:\tfrom 10.100.114.1 to 192.168.9.0/24 lookup 50",
		// stale v6 -> orphan
		"500:\tfrom fd45:43:45::1 to 2001:db8:a:1c61::/64 lookup 50",
		// valid current client -> NOT orphan
		"500:\tfrom 10.101.114.1 to 10.10.10.0/24 lookup 50",
		// priority 1000 overlay_client -> ignored
		"1000:\tfrom 10.100.114.1 lookup overlay_client_2237925",
		// priority 500 but different table -> ignored
		"500:\tfrom 10.100.114.9 to 10.0.0.0/8 lookup main",
		// from all -> ignored
		"500:\tfrom all to 10.10.10.0/24 lookup 50",
		// CIDR suffix on source must be stripped
		"500:\tfrom 10.100.114.7/32 to 10.20.10.0/24 lookup 50",
		"",
	}

	got := orphanBypassSources(lines, valid)
	want := []string{"10.100.114.1", "fd45:43:45::1", "10.100.114.7"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("orphanBypassSources() = %v, want %v", got, want)
	}
}

// TestOrphanBypassSources_NoneWhenAllValid ensures a fully-aligned rule
// set produces zero orphans (steady-state no-op).
func TestOrphanBypassSources_NoneWhenAllValid(t *testing.T) {
	valid := map[string]struct{}{"10.101.114.1": {}, "10.101.114.2": {}}
	lines := []string{
		"500:\tfrom 10.101.114.1 to 10.10.10.0/24 lookup 50",
		"500:\tfrom 10.101.114.2 to 10.10.10.0/24 lookup 50",
	}
	if got := orphanBypassSources(lines, valid); len(got) != 0 {
		t.Fatalf("orphanBypassSources() = %v, want []", got)
	}
}
