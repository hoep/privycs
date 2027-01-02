//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// Against a REAL PostgreSQL: a shield interface whose exit list holds only
// OpenVPN exits (wgShield1 in production: 25 OpenVPN, no WireGuard) must
// still give a WireGuard client a WireGuard exit of its provider interface
// when one fits (owner policy: cross-protocol allowed, WireGuard preferred).
func TestSelectExitPrefersProviderWireGuardOverOpenVPNPool(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "wg-pref-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "wg-pref-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	provider := shieldFlowSeedInterface(t, db, agentID, "wgProvPref", "overlay_providers", 51991, "prefProvPubKey00000000000000000000000000000=")
	shield := shieldFlowSeedInterface(t, db, agentID, "wgShieldPref", "overlay_clients", 51992, "prefShieldPubKey000000000000000000000000000=")
	if _, err := db.ExecContext(ctx, `UPDATE wireguard_interfaces SET overlay_provider_interface_id=$1 WHERE id=$2`, provider, shield); err != nil {
		t.Fatalf("link shield to provider: %v", err)
	}
	wgExit := shieldFlowSeedPeer(t, db, provider, "prefWGExit000000000000000000000000000000000=", "AT-VIE-MV-101", "10.67.0.2/32", "AT")
	if _, err := db.ExecContext(ctx, `UPDATE wireguard_peers SET is_connected=true, health_status='healthy', latency_ms=40 WHERE id=$1`, wgExit); err != nil {
		t.Fatalf("prepare WG exit: %v", err)
	}
	client := shieldFlowSeedPeer(t, db, shield, "prefClient0000000000000000000000000000000000=", "Example iPad", "10.68.0.3/32", "")
	if _, err := db.ExecContext(ctx, `UPDATE wireguard_peers SET client_country_code='AT' WHERE id=$1`, client); err != nil {
		t.Fatalf("prepare client: %v", err)
	}

	// The shield's exit list: one healthy, faster OpenVPN exit in AT only.
	var ovProvider, ovExit int
	if err := db.QueryRowContext(ctx, `INSERT INTO openvpn_overlay_providers (agent_id, name, ca_certificate) VALUES ($1, 'pref-ovpn', 'test-ca') RETURNING id`, agentID).Scan(&ovProvider); err != nil {
		t.Fatalf("seed openvpn provider: %v", err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO openvpn_overlay_exits (provider_id, exit_name, server_hostname, port, country_code, is_active, health_status, latency_ms)
		VALUES ($1, 'AT-PR-OVN-41', 'ovpn.example.test', 1194, 'AT', true, 'healthy', 5) RETURNING id`, ovProvider).Scan(&ovExit); err != nil {
		t.Fatalf("seed openvpn exit: %v", err)
	}
	if _, err := db.ExecContext(ctx, `INSERT INTO overlay_provider_interface_exits (interface_id, interface_vpn_type, exit_id, exit_vpn_type, enabled)
		VALUES ($1, 'wireguard', $2, 'openvpn', true)`, shield, ovExit); err != nil {
		t.Fatalf("seed shield exit list: %v", err)
	}

	m := NewOverlayClientRoutingManager(g)
	exit, err := m.SelectExitForPeerWithPool(ctx, client, RoutingPolicyGeo, provider, shield, "wireguard")
	if err != nil {
		t.Fatalf("select: %v", err)
	}
	if exit == nil || exit.ExitPeerID != wgExit || (exit.ExitProtocol != "" && exit.ExitProtocol != "wireguard") {
		t.Fatalf("selected %+v, want the provider's WireGuard exit %d over the OpenVPN pool exit %d", exit, wgExit, ovExit)
	}
}

// OpenVPN exits are matched by their geolocated country too: an OpenVPN exit
// labelled AT but geolocated RO is not chosen for AT by the routing engine's
// OpenVPN geo pick, and is chosen for RO.
func TestOpenVPNExitSelectionUsesGeoCountry(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "ovpn-geo-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "ovpn-geo-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	var prov, exitID int
	if err := db.QueryRowContext(ctx, `INSERT INTO openvpn_overlay_providers (agent_id, name, ca_certificate) VALUES ($1, 'geo-ovpn', 'test-ca') RETURNING id`, agentID).Scan(&prov); err != nil {
		t.Fatalf("seed provider: %v", err)
	}
	if err := db.QueryRowContext(ctx, `INSERT INTO openvpn_overlay_exits (provider_id, exit_name, server_hostname, server_ip, port, country_code, is_active, health_status, latency_ms)
		VALUES ($1, 'AT-PR-OVN-41', '203.0.113.139', '203.0.113.139', 1194, 'AT', true, 'healthy', 5) RETURNING id`, prov).Scan(&exitID); err != nil {
		t.Fatalf("seed exit: %v", err)
	}
	if _, err := refreshExitGeoCountries(ctx, db, func(string) (string, error) { return "RO", nil }); err != nil {
		t.Fatalf("refresh: %v", err)
	}
	repo := repository.NewOpenVPNSQL(db)
	pick := func(country string) int {
		var id int
		var name, cc, city, health, ns, vh, vns, vsub, tip sql.NullString
		var lat sql.NullFloat64
		var provID sql.NullInt64
		err := repo.HealthyOverlayExitByCountryRow(ctx, agentID, country).Scan(&id, &name, &cc, &city, &lat, &health, &provID, &ns, &vh, &vns, &vsub, &tip)
		if err != nil && err != sql.ErrNoRows {
			t.Fatalf("pick %s: %v", country, err)
		}
		return id
	}
	if got := pick("AT"); got != 0 {
		t.Fatalf("AT picked OpenVPN exit %d, but it is geolocated RO", got)
	}
	if got := pick("RO"); got != exitID {
		t.Fatalf("RO picked %d, want %d", got, exitID)
	}
}
