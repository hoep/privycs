//go:build integration

package main

import (
	"context"
	"strings"
	"testing"
)

// TestOverlaySubnetAllocatorOverlapAndBase pins two allocator rules against a
// REAL PostgreSQL (the cidr && operator):
//   - after a site's subnet size changed, a new exit never gets a subnet that
//     overlaps an existing exit's (a /29 must not contain an existing /30);
//   - allocation stays inside the configured base range.
func TestOverlaySubnetAllocatorOverlapAndBase(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "overlay-alloc-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "overlay-alloc-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	var ifaceID int
	if err := db.QueryRowContext(ctx, `
		INSERT INTO wireguard_interfaces (agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, address, status)
		VALUES ($1, 'wgprov0', 'wireguard', 'overlay_providers', 'server', 51900, 'pubkey-prov-0', '10.78.0.1/24', 'active') RETURNING id`, agentID).Scan(&ifaceID); err != nil {
		t.Fatalf("seed interface: %v", err)
	}
	// An existing exit allocated with the old size /30.
	if _, err := db.ExecContext(ctx, `
		INSERT INTO wireguard_peers (interface_id, public_key, peer_name, allowed_ips, peer_type, overlay_veth_subnet)
		VALUES ($1, 'pubkey-exit-0', 'exit-old', '0.0.0.0/0', 'client', '10.200.5.8/30')`, ifaceID); err != nil {
		t.Fatalf("seed exit: %v", err)
	}

	// New size /29, starting exactly at the slot that contains the old /30
	// (third octet 5, /29 index 1 -> 10.200.5.8/29).
	cfg := OverlayNetworkConfig{BaseSubnet: "10.200.0.0/16", PrefixLength: 29, FirstOctet: 10, SecondOctet: 200, ThirdStart: 0, ThirdCount: 256}
	subnet, _ := findFreeSubnetWithConfig(ctx, db, 5*32+1, cfg)
	if subnet == "10.200.5.8/29" {
		t.Fatalf("allocated %s, which contains the existing exit 10.200.5.8/30", subnet)
	}
	if subnet != "10.200.5.16/29" {
		t.Errorf("want the next free /29 10.200.5.16/29, got %s", subnet)
	}

	// A /24 base keeps every allocation inside it.
	start, count := baseThirdOctetRange("10.200.50.0/24")
	cfg24 := OverlayNetworkConfig{BaseSubnet: "10.200.50.0/24", PrefixLength: 30, FirstOctet: 10, SecondOctet: 200, ThirdStart: start, ThirdCount: count}
	for _, idx := range []int{0, 17, 63, 64, 9000} {
		got, _ := findFreeSubnetWithConfig(ctx, db, idx, cfg24)
		if !strings.HasPrefix(got, "10.200.50.") {
			t.Errorf("start %d: %s is outside the base 10.200.50.0/24", idx, got)
		}
	}
}
