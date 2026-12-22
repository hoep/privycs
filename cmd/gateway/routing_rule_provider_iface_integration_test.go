//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// A WireGuard client rule written in 2026-05/06 points at the provider
// interface instead of the client's own. The provider must still be found
// through the peer's interface; before, the lookup went through the rule's
// interface, got NULL, and geo re-selection failed on every connect.
func TestRoutingPolicyProvider_ReadFromPeerInterface(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	if _, err := db.Exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('agent-it', 'it-host')`); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	iface := func(name, role string, provider interface{}) int {
		var id int
		if err := db.QueryRow(`INSERT INTO wireguard_interfaces
			(agent_id, interface_name, interface_type, interface_role, interface_mode, listen_port, public_key, address, status, overlay_provider_interface_id)
			VALUES ('agent-it', $1, 'wireguard', $2, 'server', 0, $1, '10.9.9.1/24', 'active', $3) RETURNING id`,
			name, role, provider).Scan(&id); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
		return id
	}
	providerID := iface("wgProvIT", "overlay_providers", nil)
	clientID := iface("wgShieldIT", "overlay_clients", providerID)

	var peerID int
	if err := db.QueryRow(`INSERT INTO wireguard_peers (interface_id, public_key, peer_name, allowed_ips, peer_type)
		VALUES ($1, 'pk-it', 'it-phone', '10.9.9.2/32', 'client') RETURNING id`, clientID).Scan(&peerID); err != nil {
		t.Fatalf("seed peer: %v", err)
	}
	// The broken shape: the rule sits on the provider interface.
	if _, err := db.Exec(`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, enabled)
		VALUES ($1, $2, 'geo_nearest', true)`, providerID, peerID); err != nil {
		t.Fatalf("seed rule: %v", err)
	}

	var policy string
	var provider sql.NullInt64
	if err := repository.NewWireGuardSQL(db).GetRoutingPolicyAndProviderRow(ctx, peerID).Scan(&policy, &provider); err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if policy != "geo_nearest" || !provider.Valid || int(provider.Int64) != providerID {
		t.Fatalf("policy %q provider %v, want geo_nearest and %d", policy, provider, providerID)
	}
}
