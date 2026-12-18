//go:build integration

package main

import (
	"context"
	"database/sql"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// Against a REAL PostgreSQL (geo_country_code is character(2)): geo routing
// selects exits by their geolocated country before the provider's label. The
// lower-latency exit labelled AT but geolocated RO must not be chosen for AT,
// and must be chosen for RO (owner decision: an exit counts as its geo country).
func TestExitSelectionUsesGeoCountry(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	const agentID = "exit-geo-agent-01"
	if _, err := db.ExecContext(ctx, `INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ($1, $2)`, agentID, "exit-geo-host"); err != nil {
		t.Fatalf("seed agent: %v", err)
	}
	iface := shieldFlowSeedInterface(t, db, agentID, "wgProvGeo", "overlay_providers", 51990, "geoIfacePubKey0000000000000000000000000000000=")
	mislabelled := shieldFlowSeedPeer(t, db, iface, "geoPeerRO000000000000000000000000000000000000=", "AT-VIE-MV-002", "10.66.0.2/32", "AT")
	vienna := shieldFlowSeedPeer(t, db, iface, "geoPeerAT000000000000000000000000000000000000=", "AT-VIE-MV-101", "10.66.0.3/32", "AT")
	for id, ep := range map[int]string{mislabelled: "135.136.51.2:51820", vienna: "185.24.11.130:51820"} {
		lat := 50
		if id == mislabelled {
			lat = 10 // the mislabelled exit is the faster one
		}
		if _, err := db.ExecContext(ctx, `UPDATE wireguard_peers SET endpoint=$1, is_connected=true, health_status='healthy', latency_ms=$2 WHERE id=$3`, ep, lat, id); err != nil {
			t.Fatalf("prepare exit %d: %v", id, err)
		}
	}

	// The refresher stores the geolocated countries (lookup stubbed).
	n, err := refreshExitGeoCountries(ctx, db, func(ip string) (string, error) {
		if ip == "135.136.51.2" {
			return "RO", nil
		}
		return "AT", nil
	})
	if err != nil || n != 2 {
		t.Fatalf("refresh: changed=%d err=%v, want 2", n, err)
	}

	repo := repository.NewWireGuardSQL(db)
	pick := func(country string) (int, int) {
		var id int
		var name, city sql.NullString
		var lat sql.NullFloat64
		if err := repo.ExitByCountryForInterfaceRow(ctx, iface, country).Scan(&id, &name, &city, &lat); err != nil && err != sql.ErrNoRows {
			t.Fatalf("interface geo pick %s: %v", country, err)
		}
		var id2, ifaceID, mtu int
		var name2, c2, city2, health sql.NullString
		var lat2 sql.NullFloat64
		if err := repo.HealthyOverlayProviderPeerByCountryRow(ctx, agentID, country).Scan(&id2, &name2, &c2, &city2, &lat2, &health, &ifaceID, &mtu); err != nil && err != sql.ErrNoRows {
			t.Fatalf("engine geo pick %s: %v", country, err)
		}
		return id, id2
	}
	if a, b := pick("AT"); a != vienna || b != vienna {
		t.Fatalf("AT picked %d/%d, want the geolocated Vienna exit %d (not %d)", a, b, vienna, mislabelled)
	}
	if a, b := pick("RO"); a != mislabelled || b != mislabelled {
		t.Fatalf("RO picked %d/%d, want the exit geolocated in RO %d", a, b, mislabelled)
	}
}
