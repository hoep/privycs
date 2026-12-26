//go:build integration

package main

import (
	"context"
	"testing"
	"time"
)

// A device that connected while its shield had no healthy exit gets one as soon
// as an exit is healthy. Devices that have an exit, disabled rules and shields
// with manual selection stay as they are.
func TestAssignMissingExits_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	g.pendingCommands = map[string]chan *GatewayMessage{}
	g.missingExits = make(chan struct{}, 1)
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
		(801,'site-1','wgExits1','client','overlay_providers','10.81.0.1/24','K-S1')`)
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key, overlay_provider_interface_id, overlay_routing_policy) VALUES
		(800,'site-1','wgShield1','server','overlay_clients','10.80.0.1/24','K-S2',801,'lowest_latency'),
		(802,'site-1','wgShield2','server','overlay_clients','10.82.0.1/24','K-S3',801,'manual')`)
	exec(`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, is_connected, health_status, wg_interface_ip, allowed_ips, network_namespace) VALUES
		(8000,800,'new','K-1','client',true,'healthy','10.80.0.2/32','10.80.0.2/32',NULL),
		(8001,800,'away','K-2','client',false,'offline','10.80.0.3/32','10.80.0.3/32',NULL),
		(8002,800,'switched-off','K-3','client',true,'healthy','10.80.0.4/32','10.80.0.4/32',NULL),
		(8004,800,'exit-deleted','K-5','client',true,'healthy','10.80.0.5/32','10.80.0.5/32',NULL),
		(8005,800,'chosen','K-6','client',true,'healthy','10.80.0.6/32','10.80.0.6/32',NULL),
		(8003,802,'by-hand','K-4','client',true,'healthy','10.82.0.2/32','10.82.0.2/32',NULL),
		(8100,801,'EXIT-1','K-E1','vpn_exit',false,'offline','10.81.0.2/32','10.81.0.2/32','ns-EXIT-1')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, client_protocol, exit_protocol, enabled) VALUES
		(800,8002,'lowest_latency','wireguard','wireguard',false),
		(800,8004,'lowest_latency','wireguard','wireguard',true),
		(800,8005,'manual','wireguard','wireguard',true)`)
	exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, overlay_provider_interface_id, overlay_provider_vpn_type) VALUES
		(810,'site-1','ipsShield1','overlay_clients','overlay_clients',801,'wireguard')`)
	exec(`INSERT INTO ipsec_connections (id, interface_id, connection_name, is_connected, virtual_ip) VALUES (8200,810,'phone',true,'10.83.0.2')`)

	rules := func() (n int) {
		t.Helper()
		if err := db.QueryRow(`SELECT COUNT(*) FROM peer_routing_rules WHERE enabled AND routing_provider_peer_id IS NOT NULL`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	exitOf := func(column string, id int) (exit int) {
		_ = db.QueryRow(`SELECT routing_provider_peer_id FROM peer_routing_rules WHERE enabled AND `+column+`=$1`, id).Scan(&exit)
		return exit
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	g.assignMissingExits(ctx) // the site is offline
	connectOVPNTestSite(t, g, "site-1", nil, nil)
	g.assignMissingExits(ctx) // no healthy exit yet
	if n := rules(); n != 0 {
		t.Fatalf("%d rules without a healthy exit", n)
	}

	// The exit's first healthy report starts the pass, long before the interval.
	go g.assignMissingExitsLoop(ctx, time.Hour)
	g.handlePeerHealthReport(g.GetAgentByID("site-1"), GatewayMessage{Data: map[string]interface{}{"peers": []interface{}{
		map[string]interface{}{"peer_name": "EXIT-1", "exit_type": "wireguard", "health_status": "healthy", "is_connected": true, "latency_ms": 20.0, "peer_id": 8100.0},
	}}})
	for i := 0; i < 100 && (exitOf("peer_id", 8000) == 0 || exitOf("ipsec_connection_id", 8200) == 0 || exitOf("peer_id", 8004) == 0); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if got := exitOf("peer_id", 8000); got != 8100 {
		t.Errorf("WireGuard device: exit %d", got)
	}
	if got := exitOf("ipsec_connection_id", 8200); got != 8100 {
		t.Errorf("IPSec device: exit %d", got)
	}
	if got := exitOf("peer_id", 8004); got != 8100 {
		t.Errorf("device whose exit was deleted: exit %d", got)
	}
	if n := rules(); n != 3 {
		t.Errorf("%d devices with an exit, want 3", n)
	}
}
