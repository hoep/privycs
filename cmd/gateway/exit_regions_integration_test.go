//go:build integration

package main

import (
	"context"
	"os"
	"testing"
)

// A new installation knows the exit regions, and each country is in one of them.
// "All Regions" and a rule without a region take turns through all exits.
func TestExitRegions_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	var regions, countries, distinct int
	if err := db.QueryRow(`SELECT count(DISTINCT r.region_code), count(*), count(DISTINCT c) FROM overlay_exit_regions r, unnest(r.country_codes) c`).
		Scan(&regions, &countries, &distinct); err != nil {
		t.Fatal(err)
	}
	if regions != 5 || countries != distinct || countries < 240 {
		t.Errorf("%d regions, %d countries, %d of them different", regions, countries, distinct)
	}

	// An installation that has the older, shorter lists: they are completed.
	migration, err := os.ReadFile("../../migrations/20261227110000_exit_regions.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM overlay_exit_regions WHERE region_code <> 'europe';
		UPDATE overlay_exit_regions SET region_name='Europa', country_codes=ARRAY['DE','AT','TR'];` + string(migration)); err != nil {
		t.Fatal(err)
	}
	var kept bool
	if err := db.QueryRow(`SELECT count(*), count(DISTINCT c), bool_or(r.region_name='Europa' AND c='TR') FROM overlay_exit_regions r, unnest(r.country_codes) c`).
		Scan(&countries, &distinct, &kept); err != nil {
		t.Fatal(err)
	}
	if countries != distinct || countries < 240 || !kept {
		t.Errorf("after the update: %d countries, %d different, old values kept: %v", countries, distinct, kept)
	}

	for _, stmt := range []string{
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(901,'site-9','wgExits9','client','overlay_providers','10.91.0.1/24','K-S9'),
			(902,'site-9','wgShield9','server','overlay_clients','10.92.0.1/24','K-S8')`,
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, allowed_ips, is_connected, health_status, latency_ms, provider_country_code) VALUES
			(9100,901,'VIENNA','K-V','vpn_exit','10.91.0.2/32',true,'healthy',10,'AT'),
			(9101,901,'NEWYORK','K-N','vpn_exit','10.91.0.3/32',true,'healthy',90,'US'),
			(9102,902,'phone','K-P','client','10.92.0.2/32',true,'healthy',1,NULL)`,
		`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_policy, enabled) VALUES (902,9102,'round_robin',true)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			t.Fatal(err)
		}
	}
	manager, engine := NewOverlayClientRoutingManager(g), NewUnifiedRoutingEngine(g.dbManager.GetDB)
	for _, tc := range []struct {
		region interface{}
		exits  int
	}{{nil, 2}, {"all", 2}, {"americas", 1}} {
		seen, engineSeen := map[int]bool{}, map[int]bool{}
		for i := 0; i < 4; i++ {
			// The index is beyond the exits of a region with fewer of them.
			if _, err := db.Exec(`UPDATE peer_routing_rules SET round_robin_region=$1, round_robin_current_index=round_robin_current_index+4,
				round_robin_last_rotation=CASE WHEN $2 THEN NOW() END`, tc.region, i == 3); err != nil {
				t.Fatal(err)
			}
			exit, err := manager.selectRoundRobinExit(ctx, 9102, 901)
			if err != nil {
				t.Fatalf("region %v: %v", tc.region, err)
			}
			seen[exit.ExitPeerID] = true
			other, err := engine.selectRoundRobinExit(ctx, 9102, "site-9", PreferWireGuard)
			if err != nil {
				t.Fatalf("region %v, engine: %v", tc.region, err)
			}
			engineSeen[other.ExitID] = true
		}
		if len(seen) != tc.exits || len(engineSeen) != tc.exits {
			t.Errorf("region %v: exits %v and %v, want %d", tc.region, seen, engineSeen, tc.exits)
		}
	}
}
