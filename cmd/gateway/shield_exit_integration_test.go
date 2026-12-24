//go:build integration

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// "Change Exit Point" acts on the chosen client only, and offers and accepts
// only exits of the client's own site.
func TestChangeShieldExit_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	for _, q := range []string{
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(700,'site-1','wgShield1','server','overlay_clients','10.70.0.1/24','K-S1'),
			(701,'site-1','wgExits1','client','overlay_providers','10.71.0.1/24','K-S2'),
			(702,'site-2','wgExits2','client','overlay_providers','10.72.0.1/24','K-S3')`,
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, is_connected, health_status, wg_interface_ip, allowed_ips) VALUES
			(7000,700,'phone','K-PHONE','smartphone',true,'healthy','10.70.0.2/32','10.70.0.2/32'),
			(7101,701,'EXIT-1','K-E1','vpn_exit',true,'healthy','10.71.0.2/32','10.71.0.2/32'),
			(7201,702,'EXIT-2','K-E2','vpn_exit',true,'healthy','10.72.0.2/32','10.72.0.2/32')`,
		`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network) VALUES (710,'site-1','ovnShield1','overlay_clients',1194,'10.73.0.0/24')`,
		`INSERT INTO openvpn_clients (id, interface_id, client_name) VALUES (7000,710,'same-number')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	change := func(client, protocol, exit string) int {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/?client_protocol="+protocol, bytes.NewBufferString(`{"new_exit_peer_id":`+exit+`,"reason":"manual"}`))
		w := httptest.NewRecorder()
		g.HandleChangeShieldExit(w, mux.SetURLVars(r, map[string]string{"peer_id": client}))
		return w.Code
	}
	for _, c := range []struct {
		name, client, protocol, exit string
		want                         int
	}{
		{"OpenVPN client", "7000", "openvpn", "7101", 400},
		{"unknown client", "7999", "wireguard", "7101", 404},
		{"exit of another site", "7000", "wireguard", "7201", 400},
		{"a client is no exit", "7000", "wireguard", "7000", 400},
	} {
		if got := change(c.client, c.protocol, c.exit); got != c.want {
			t.Errorf("%s: %d, want %d", c.name, got, c.want)
		}
	}
	var rules int
	if err := db.QueryRow(`SELECT COUNT(*) FROM peer_routing_rules`).Scan(&rules); err != nil || rules != 0 {
		t.Fatalf("refused changes stored %d rules (%v)", rules, err)
	}
	if got := change("7000", "wireguard", "7101"); got != 200 {
		t.Fatalf("own exit: %d", got)
	}
	var iface, exit int
	var policy string
	if err := db.QueryRow(`SELECT server_interface_id, routing_provider_peer_id, routing_policy FROM peer_routing_rules WHERE peer_id=7000 AND enabled`).Scan(&iface, &exit, &policy); err != nil {
		t.Fatal(err)
	}
	if iface != 700 || exit != 7101 || policy != "manual" {
		t.Errorf("rule: interface %d, exit %d, policy %s", iface, exit, policy)
	}

	exits := func(query string) (int, []int) {
		t.Helper()
		w := httptest.NewRecorder()
		g.HandleGetExitPoints(w, httptest.NewRequest(http.MethodGet, "/"+query, nil))
		var out struct {
			ExitPoints []struct {
				ID int `json:"id"`
			} `json:"exit_points"`
		}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		ids := []int{}
		for _, e := range out.ExitPoints {
			ids = append(ids, e.ID)
		}
		return w.Code, ids
	}
	if code, ids := exits("?peer_id=7000"); code != 200 || len(ids) != 1 || ids[0] != 7101 {
		t.Errorf("exits of the client: %d %v", code, ids)
	}
	if code, ids := exits(""); code != 200 || len(ids) != 2 {
		t.Errorf("all exits: %d %v", code, ids)
	}
	if code, _ := exits("?peer_id=7999"); code != 404 {
		t.Errorf("unknown client: %d", code)
	}
}
