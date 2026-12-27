//go:build integration

package main

import (
	"context"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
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

// Starting an exit says nothing about its health. When it was stored as healthy,
// the first real answer changed nothing and no device was given the exit.
func TestActivatedExitIsNotHealthyYet_Integration(t *testing.T) {
	_, db := newIntegrationGateway(t)
	if _, err := db.Exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
		(901,'site-9','wgExits9','client','overlay_providers','10.91.0.1/24','K-S9')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, allowed_ips, is_connected, health_status) VALUES
		(9100,901,'NEW','K-F','vpn_exit','10.91.0.2/32',false,'offline'), (9101,901,'RUNNING','K-G','vpn_exit','10.91.0.3/32',true,'healthy')`); err != nil {
		t.Fatal(err)
	}
	for id, want := range map[int]string{9100: "unknown", 9101: "healthy"} {
		if err := repository.NewWireGuardSQL(db).SetPeerNamespaceActive(context.Background(), "ns-X", id); err != nil {
			t.Fatal(err)
		}
		var status string
		if _ = db.QueryRow(`SELECT health_status FROM wireguard_peers WHERE id=$1`, id).Scan(&status); status != want {
			t.Errorf("exit %d: %q, want %q", id, status, want)
		}
	}
}

// When an exit goes offline, the OpenVPN and IPSec devices on it get another one
// at once, like WireGuard devices, also when the exit was chosen by hand. The worker
// moves them to a better exit.
func TestAssignMissingExits_ExitGoesOffline_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	g.pendingCommands = map[string]chan *GatewayMessage{}
	g.missingExits = make(chan struct{}, 1)
	g.addressCountry = map[string]string{"198.51.100.7": "AT"}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
		(901,'site-9','wgExits9','client','overlay_providers','10.91.0.1/24','K-S9')`)
	exec(`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, is_connected, health_status, latency_ms, wg_interface_ip, allowed_ips, network_namespace, overlay_veth_subnet) VALUES
		(9100,901,'FIRST','K-F','vpn_exit',true,'healthy',10,'10.91.0.2/32','10.91.0.2/32','ns-FIRST','10.200.1.0/28'),
		(9101,901,'SECOND','K-G','vpn_exit',true,'healthy',20,'10.91.0.3/32','10.91.0.3/32','ns-SECOND','10.200.1.16/28')`)
	exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, overlay_provider_interface_id, overlay_provider_vpn_type) VALUES
		(910,'site-9','ipsShield9','overlay_clients','overlay_clients',901,'wireguard')`)
	exec(`INSERT INTO ipsec_connections (id, interface_id, connection_name, is_connected, virtual_ip) VALUES
		(9200,910,'phone',true,'10.93.0.2'), (9201,910,'by-hand',true,'10.93.0.3'), (9202,910,'away',false,'10.93.0.4')`)
	exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_type, interface_role, server_network, overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy) VALUES
		(920,'site-9','ovnShield9','server','overlay_clients','10.94.0.0/24',901,'wireguard','lowest_latency')`)
	exec(`INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn, is_connected, virtual_address) VALUES
		(9300,920,'tablet','tablet',true,'10.94.0.2')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, openvpn_client_id, routing_policy, client_protocol, exit_protocol, routing_provider_peer_id, enabled) VALUES
		(901,9200,NULL,'latency','ipsec','wireguard',9100,true),
		(901,9201,NULL,'manual','ipsec','wireguard',9100,true),
		(901,9202,NULL,'lowest_latency','ipsec','wireguard',9100,true),
		(901,NULL,9300,'lowest_latency','openvpn','wireguard',9100,true)`)
	exitOf := func(column string, id int) (exit int) {
		_ = db.QueryRow(`SELECT routing_provider_peer_id FROM peer_routing_rules WHERE `+column+`=$1`, id).Scan(&exit)
		return exit
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	site := connectOVPNTestSite(t, g, "site-9", nil, nil)
	g.assignMissingExits(ctx) // both exits work, nobody is moved
	if a, b := exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300); a != 9100 || b != 9100 {
		t.Fatalf("devices moved off a working exit: %d, %d", a, b)
	}

	go g.assignMissingExitsLoop(ctx, time.Hour)
	g.handlePeerHealthReport(g.GetAgentByID("site-9"), GatewayMessage{Data: map[string]interface{}{"peers": []interface{}{
		map[string]interface{}{"peer_name": "FIRST", "exit_type": "wireguard", "health_status": "offline", "is_connected": false, "latency_ms": 0.0, "peer_id": 9100.0},
	}}})
	sent := func(name string) bool {
		site.mu.Lock()
		defer site.mu.Unlock()
		for _, c := range site.commands {
			if c.name == name {
				return true
			}
		}
		return false
	}
	for i := 0; i < 100 && !(sent("setup_ipsec_overlay_client_routing") && sent("apply_cross_protocol_routing")); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	if !sent("setup_ipsec_overlay_client_routing") || !sent("apply_cross_protocol_routing") {
		t.Errorf("the site was not told: %v", site.commands)
	}
	for name, got := range map[string][2]int{
		"IPSec":        {exitOf("ipsec_connection_id", 9200), 9101},
		"OpenVPN":      {exitOf("openvpn_client_id", 9300), 9101},
		"by hand":      {exitOf("ipsec_connection_id", 9201), 9101},
		"disconnected": {exitOf("ipsec_connection_id", 9202), 9100},
	} {
		if got[0] != got[1] {
			t.Errorf("%s device: exit %d, want %d", name, got[0], got[1])
		}
	}
	var policy string
	_ = db.QueryRow(`SELECT routing_policy FROM peer_routing_rules WHERE ipsec_connection_id = 9201`).Scan(&policy)
	if policy != "manual" {
		t.Errorf("policy of the device with an exit chosen by hand: %q", policy)
	}

	// The first exit is back and faster. Lowest latency moves, by hand stays.
	exec(`UPDATE wireguard_peers SET health_status='healthy', is_connected=true, latency_ms=10 WHERE id=9100`)
	g.moveTunnelDevices(ctx, false)
	if a, b, c := exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300), exitOf("ipsec_connection_id", 9201); a != 9100 || b != 9100 || c != 9101 {
		t.Errorf("faster exit: IPSec %d, OpenVPN %d, by hand %d", a, b, c)
	}
	// Less than 5 ms are not worth an interruption.
	exec(`UPDATE wireguard_peers SET latency_ms=7 WHERE id=9101`)
	g.moveTunnelDevices(ctx, false)
	if a, b := exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300); a != 9100 || b != 9100 {
		t.Errorf("moved for 3 ms: %d, %d", a, b)
	}

	// Geo prefers the country of the device, although another exit is faster.
	exec(`UPDATE wireguard_peers SET latency_ms=80, provider_country_code='DE' WHERE id=9100`)
	exec(`UPDATE wireguard_peers SET latency_ms=30, provider_country_code='AT' WHERE id=9101`)
	exec(`UPDATE ipsec_connections SET remote_address='198.51.100.7' WHERE id=9200`)
	exec(`UPDATE openvpn_clients SET client_country_code='AT' WHERE id=9300`)
	exec(`UPDATE peer_routing_rules SET routing_policy='geo_nearest' WHERE ipsec_connection_id=9200 OR openvpn_client_id=9300`)
	g.moveTunnelDevices(ctx, false)
	if a, b := exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300); a != 9101 || b != 9101 {
		t.Errorf("geo: %d, %d", a, b)
	}

	// Round robin takes turns, once per interval.
	exec(`UPDATE peer_routing_rules SET routing_policy='round_robin', round_robin_last_rotation=NULL WHERE ipsec_connection_id=9200 OR openvpn_client_id=9300`)
	first := [2]int{exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300)}
	for i := 0; i < 2; i++ {
		exec(`UPDATE peer_routing_rules SET round_robin_last_rotation = NOW() - INTERVAL '10 minutes'`)
		g.moveTunnelDevices(ctx, false)
	}
	second := [2]int{exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300)}
	g.moveTunnelDevices(ctx, false) // the interval has not passed
	if third := [2]int{exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300)}; third != second {
		t.Errorf("rotated before the interval passed: %v -> %v", second, third)
	}
	exec(`UPDATE peer_routing_rules SET round_robin_last_rotation = NOW() - INTERVAL '10 minutes'`)
	g.moveTunnelDevices(ctx, false)
	if fourth := [2]int{exitOf("ipsec_connection_id", 9200), exitOf("openvpn_client_id", 9300)}; fourth[0] == second[0] || fourth[1] == second[1] {
		t.Errorf("not rotated: %v -> %v -> %v", first, second, fourth)
	}

	// A site that refuses keeps the device on its exit, in the rule as well.
	site.mu.Lock()
	site.refuse = "apply_cross_protocol_routing"
	site.mu.Unlock()
	exec(`UPDATE peer_routing_rules SET routing_policy='lowest_latency', routing_provider_peer_id=9100 WHERE openvpn_client_id=9300`)
	g.moveTunnelDevices(ctx, false)
	if b := exitOf("openvpn_client_id", 9300); b != 9100 {
		t.Errorf("refused by the site, but the rule says %d", b)
	}
}
