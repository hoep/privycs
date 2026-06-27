package main

import (
	"sync"
	"testing"
)

func TestInterfaceRegistry_UpsertAndResolve(t *testing.T) {
	r := NewInterfaceRegistry()

	if _, ok := r.Resolve("wg0"); ok {
		t.Fatal("empty registry should not resolve wg0")
	}

	r.Upsert(InterfaceMeta{Name: "wg0", Protocol: "wireguard", Role: "server", MTU: 1420})
	m, ok := r.Resolve("wg0")
	if !ok {
		t.Fatal("wg0 should resolve after Upsert")
	}
	if m.Protocol != "wireguard" || m.Role != "server" || m.MTU != 1420 {
		t.Fatalf("unexpected meta: %+v", m)
	}
}

func TestInterfaceRegistry_UpsertMergesPartial(t *testing.T) {
	r := NewInterfaceRegistry()
	// First command carries role+protocol but no MTU.
	r.Upsert(InterfaceMeta{Name: "wgRouter1", Protocol: "wireguard", Role: "routing"})
	// A later command carries only the MTU -- must NOT clobber role/protocol.
	r.Upsert(InterfaceMeta{Name: "wgRouter1", MTU: 1400})

	m, _ := r.Resolve("wgRouter1")
	if m.Protocol != "wireguard" {
		t.Errorf("protocol clobbered: %q", m.Protocol)
	}
	if m.Role != "routing" {
		t.Errorf("role clobbered: %q", m.Role)
	}
	if m.MTU != 1400 {
		t.Errorf("mtu not merged: %d", m.MTU)
	}

	// A non-zero field DOES overwrite (role change is honoured).
	r.Upsert(InterfaceMeta{Name: "wgRouter1", Role: "server"})
	m, _ = r.Resolve("wgRouter1")
	if m.Role != "server" {
		t.Errorf("role update not applied: %q", m.Role)
	}
	if m.MTU != 1400 || m.Protocol != "wireguard" {
		t.Errorf("unrelated fields disturbed: %+v", m)
	}
}

func TestInterfaceRegistry_EmptyNameIgnored(t *testing.T) {
	r := NewInterfaceRegistry()
	r.Upsert(InterfaceMeta{Name: "", Protocol: "wireguard"})
	if r.Len() != 0 {
		t.Fatalf("empty-name upsert should be ignored, len=%d", r.Len())
	}
}

func TestInterfaceRegistry_Remove(t *testing.T) {
	r := NewInterfaceRegistry()
	r.Upsert(InterfaceMeta{Name: "tun1", Protocol: "openvpn", Role: "overlay_clients"})
	r.Remove("tun1")
	if _, ok := r.Resolve("tun1"); ok {
		t.Fatal("tun1 should be gone after Remove")
	}
	// Removing an unknown name is a no-op (must not panic).
	r.Remove("does-not-exist")
}

func TestInterfaceRegistry_FilterByRoleByProtocol(t *testing.T) {
	r := NewInterfaceRegistry()
	r.Upsert(InterfaceMeta{Name: "wgRouter1", Protocol: "wireguard", Role: "routing"})
	r.Upsert(InterfaceMeta{Name: "wgRouter2", Protocol: "wireguard", Role: "routing"})
	r.Upsert(InterfaceMeta{Name: "wgShield1", Protocol: "wireguard", Role: "overlay_clients"})
	r.Upsert(InterfaceMeta{Name: "tun1", Protocol: "openvpn", Role: "overlay_clients"})

	if got := len(r.ByRole("routing")); got != 2 {
		t.Errorf("ByRole(routing) = %d, want 2", got)
	}
	if got := len(r.ByProtocol("wireguard")); got != 3 {
		t.Errorf("ByProtocol(wireguard) = %d, want 3", got)
	}
	if got := len(r.ByRole("overlay_clients")); got != 2 {
		t.Errorf("ByRole(overlay_clients) = %d, want 2", got)
	}
	// Filter with a compound predicate (the kind a real consumer uses instead
	// of a name prefix): WireGuard routing interfaces == s2s router egress.
	s2s := r.Filter(func(m InterfaceMeta) bool {
		return m.Protocol == "wireguard" && m.Role == "routing"
	})
	if len(s2s) != 2 {
		t.Errorf("s2s filter = %d, want 2 (both wgRouter*, not just wgRouter1)", len(s2s))
	}
}

func TestInterfaceRegistry_NilSafe(t *testing.T) {
	var r *InterfaceRegistry // nil
	r.Upsert(InterfaceMeta{Name: "wg0"})
	r.Remove("wg0")
	if _, ok := r.Resolve("wg0"); ok {
		t.Fatal("nil registry must resolve nothing")
	}
	if r.Len() != 0 || r.ByRole("x") != nil || r.Filter(nil) != nil {
		t.Fatal("nil registry methods must be safe and empty")
	}
}

func TestInterfaceRegistry_ConcurrentAccess(t *testing.T) {
	r := NewInterfaceRegistry()
	var wg sync.WaitGroup
	for i := 0; i < 50; i++ {
		wg.Add(3)
		go func() {
			defer wg.Done()
			r.Upsert(InterfaceMeta{Name: "wgRouter1", Protocol: "wireguard", Role: "routing", MTU: 1400})
		}()
		go func() { defer wg.Done(); _, _ = r.Resolve("wgRouter1") }()
		go func() { defer wg.Done(); _ = r.ByRole("routing") }()
	}
	wg.Wait()
	if _, ok := r.Resolve("wgRouter1"); !ok {
		t.Fatal("wgRouter1 should exist after concurrent upserts")
	}
}
