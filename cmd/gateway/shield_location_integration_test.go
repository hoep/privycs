//go:build integration

package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// An exit that could not be located is shown at the place entered for it, and
// a missing country is empty, not the two blanks of a CHAR(2) column. After a
// change of the exit only the new one is shown.
func TestShieldLocation_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	for _, q := range []string{
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(700,'site-1','wgShield1','server','overlay_clients','10.70.0.1/24','K-S1'),
			(701,'site-1','wgExits1','client','overlay_providers','10.71.0.1/24','K-S2')`,
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, allowed_ips, provider_country_code, provider_city) VALUES
			(7000,700,'phone','K-PHONE','smartphone','10.70.0.2/32',NULL,NULL),
			(7001,700,'tablet','K-TABLET','smartphone','10.70.0.3/32',NULL,NULL),
			(7101,701,'EXIT-1','K-E1','vpn_exit','10.71.0.2/32','AT','Vienna')`,
		`INSERT INTO overlay_shield_connections (peer_id, interface_id, agent_id, peer_name, peer_public_key, client_ip, client_country_code, client_country_name, client_city,
			exit_peer_id, exit_peer_name, exit_country_code, exit_country_name, exit_city, last_handshake, updated_at) VALUES
			(7000,700,'site-1','phone','K-PHONE','192.168.7.7','','','',NULL,'DELETED','','','',NOW(),NOW() - INTERVAL '1 minute'),
			(7000,700,'site-1','phone','K-PHONE','192.168.7.7','','','',7101,'EXIT-1','','','',NOW(),NOW()),
			(7001,700,'site-1','tablet','K-TABLET','192.168.7.8','','','',7101,'EXIT-1','DE','Germany','Berlin',NOW(),NOW())`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	w := httptest.NewRecorder()
	g.HandleGetActiveShields(w, httptest.NewRequest(http.MethodGet, "/", nil))
	var out struct {
		Shields []ShieldConnection `json:"shields"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || len(out.Shields) != 2 {
		t.Fatalf("%v: %s", err, w.Body.String())
	}
	for _, s := range out.Shields {
		if s.ClientCountryCode != "" {
			t.Errorf("%s: country %q of a private address", s.PeerName, s.ClientCountryCode)
		}
		want := "AT/Vienna"
		if s.PeerName == "tablet" {
			want = "DE/Berlin"
		}
		if got := s.ExitCountryCode + "/" + s.ExitCity; got != want {
			t.Errorf("%s: exit in %s, want %s", s.PeerName, got, want)
		}
	}
	links, err := loadLiveShieldLinks(context.Background(), db)
	if err != nil || links[7000].Country != "AT" || links[7001].Country != "DE" {
		t.Errorf("live funnel: %v %v", links, err)
	}

	// A new assignment is shown before the site reports it, and an older one
	// does not hide what the site reports.
	for _, q := range []string{
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, allowed_ips, provider_country_code, provider_city, latency_ms) VALUES
			(7102,701,'EXIT-2','K-E2','vpn_exit','10.71.0.3/32','CH','Zurich',12)`,
		`INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, enabled, updated_at) VALUES
			(700,7000,7102,'manual',true,NOW() + INTERVAL '1 second'),
			(700,7001,7102,'manual',true,NOW() - INTERVAL '10 minutes')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	w = httptest.NewRecorder()
	g.HandleGetActiveShields(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil || len(out.Shields) != 2 {
		t.Fatalf("%v: %s", err, w.Body.String())
	}
	for _, s := range out.Shields {
		want := "EXIT-2/CH/Zurich/manual"
		if s.PeerName == "tablet" {
			want = "EXIT-1/DE/Berlin/"
		}
		if got := s.ExitPeerName + "/" + s.ExitCountryCode + "/" + s.ExitCity + "/" + s.RoutingPolicy; got != want {
			t.Errorf("%s: %s, want %s", s.PeerName, got, want)
		}
	}
}
