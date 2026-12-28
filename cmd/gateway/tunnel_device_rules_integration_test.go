//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// OpenVPN and IPSec devices can have a fixed exit and round robin, and keep both
// when they connect again, whatever the rule of their shield is.
func TestTunnelDeviceRules_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	g.pendingCommands = map[string]chan *GatewayMessage{}
	g.addressCountry = map[string]string{}
	exec := func(q string) {
		t.Helper()
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%v\n%s", err, q)
		}
	}
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
		(901,'site-9','wgExits9','client','overlay_providers','10.91.0.1/24','K-S9'),
		(902,'site-8','wgExits8','client','overlay_providers','10.92.0.1/24','K-S8')`)
	exec(`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, is_connected, health_status, latency_ms, provider_country_code, wg_interface_ip, allowed_ips, network_namespace, overlay_veth_subnet) VALUES
		(9100,901,'FIRST','K-F','vpn_exit',true,'healthy',10,'AT','10.91.0.2/32','10.91.0.2/32','ns-FIRST','10.200.1.0/28'),
		(9101,901,'SECOND','K-G','vpn_exit',true,'healthy',90,'DE','10.91.0.3/32','10.91.0.3/32','ns-SECOND','10.200.1.16/28'),
		(9102,901,'FAR','K-H','vpn_exit',true,'healthy',20,'JP','10.91.0.4/32','10.91.0.4/32','ns-FAR','10.200.1.32/28'),
		(9103,902,'ELSEWHERE','K-I','vpn_exit',true,'healthy',20,'AT','10.92.0.4/32','10.92.0.4/32','ns-ELSEWHERE','10.200.1.48/28')`)
	exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy) VALUES
		(910,'site-9','ipsShield9','overlay_clients','overlay_clients',901,'wireguard','latency')`)
	exec(`INSERT INTO ipsec_connections (id, interface_id, connection_name, is_connected, virtual_ip) VALUES (9200,910,'phone',true,'10.93.0.2'), (9201,910,'later',true,'10.93.0.3')`)
	exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_type, interface_role, server_network, overlay_provider_interface_id, overlay_provider_vpn_type, overlay_routing_policy) VALUES
		(920,'site-9','ovnShield9','server','overlay_clients','10.94.0.0/24',901,'wireguard','lowest_latency')`)
	exec(`INSERT INTO openvpn_clients (id, interface_id, client_name, certificate_cn, is_connected, virtual_address) VALUES (9300,920,'tablet','tablet',true,'10.94.0.2'), (9301,920,'later','later',true,'10.94.0.3')`)
	exec(`INSERT INTO peer_routing_rules (server_interface_id, ipsec_connection_id, openvpn_client_id, routing_policy, client_protocol, exit_protocol, routing_provider_peer_id, enabled) VALUES
		(901,9200,NULL,'lowest_latency','ipsec','wireguard',9100,true), (901,NULL,9300,'lowest_latency','openvpn','wireguard',9100,true)`)
	columns := map[string]string{"ipsec": "ipsec_connection_id", "openvpn": "openvpn_client_id"}
	ruleOf := func(protocol string, id int) (s string) {
		_ = db.QueryRow(`SELECT routing_policy || ' ' || COALESCE(routing_provider_peer_id, 0) || ' ' || COALESCE(round_robin_region, '-') FROM peer_routing_rules WHERE enabled AND `+columns[protocol]+`=$1`, id).Scan(&s)
		return s
	}
	call := func(h http.HandlerFunc, protocol string, id int, body string) *httptest.ResponseRecorder {
		req := mux.SetURLVars(httptest.NewRequest("PUT", "/x?client_protocol="+protocol, bytes.NewBufferString(body)),
			map[string]string{"peerId": fmt.Sprint(id), "peer_id": fmt.Sprint(id)})
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec
	}
	ctx := context.Background()
	site := connectOVPNTestSite(t, g, "site-9", nil, nil)
	told := func(command string) (n int) {
		site.mu.Lock()
		defer site.mu.Unlock()
		for _, c := range site.commands {
			if c.name == command {
				n++
			}
		}
		return n
	}
	reconnect := func() {
		globalOverlayAppliedState.invalidate("ovpn:9300")
		globalOverlayAppliedState.invalidate("ipsec:9200")
		g.processOpenVPNAutoRouting("site-9", "ovnShield9", "tablet", "198.51.100.7:1194", "10.94.0.2")
		g.processIPSecAutoRouting(ctx, "site-9", 9200, "10.93.0.2", "", "phone")
	}
	commands := map[string]string{"ipsec": "setup_ipsec_overlay_client_routing", "openvpn": "apply_cross_protocol_routing"}
	devices := map[string]int{"ipsec": 9200, "openvpn": 9300}

	// Other tests use the same numbers.
	for _, key := range []string{"ovpn:9300", "ipsec:9200", "ovpn:9301", "ipsec:9201"} {
		globalOverlayAppliedState.invalidate(key)
	}

	// A fixed exit, slower than the one the shield would choose.
	for protocol, id := range devices {
		if rec := call(g.HandleSetPeerExit, protocol, id, `{"exit_peer_id":9103,"server_interface_id":1}`); rec.Code != 400 {
			t.Errorf("%s: exit of another site: %d %s", protocol, rec.Code, rec.Body)
		}
		if rec := call(g.HandleSetPeerExit, protocol, id, `{"exit_peer_id":9101,"server_interface_id":1}`); rec.Code != 200 {
			t.Fatalf("%s: %d %s", protocol, rec.Code, rec.Body)
		}
		for i := 0; i < 100 && told(commands[protocol]) == 0; i++ {
			time.Sleep(50 * time.Millisecond)
		}
		if told(commands[protocol]) == 0 {
			t.Errorf("%s: the site was not told", protocol)
		}
	}
	reconnect()
	g.moveTunnelDevices(ctx, false)
	for protocol, id := range devices {
		if got := ruleOf(protocol, id); got != "manual 9101 -" {
			t.Errorf("%s: fixed exit after connecting again: %s", protocol, got)
		}
	}

	// Round robin in Europe: two of the three exits, one turn per interval.
	for protocol, id := range devices {
		if rec := call(g.HandleSetRoundRobin, protocol, id, `{"server_interface_id":1,"region":"europe","interval_seconds":600}`); rec.Code != 200 {
			t.Fatalf("%s: %d %s", protocol, rec.Code, rec.Body)
		}
	}
	seen := map[string]map[string]bool{"ipsec": {}, "openvpn": {}}
	for i := 0; i < 4; i++ {
		exec(`UPDATE peer_routing_rules SET round_robin_last_rotation = NULL`)
		g.moveTunnelDevices(ctx, false)
		before := map[string]string{}
		for protocol, id := range devices {
			before[protocol] = ruleOf(protocol, id)
			seen[protocol][before[protocol]] = true
		}
		reconnect()
		for protocol, id := range devices {
			if got := ruleOf(protocol, id); got != before[protocol] {
				t.Errorf("%s: connecting again changed %s to %s", protocol, before[protocol], got)
			}
		}
	}
	for protocol := range devices {
		if s := seen[protocol]; len(s) != 2 || !s["round_robin 9100 europe"] || !s["round_robin 9101 europe"] {
			t.Errorf("%s: turns %v", protocol, s)
		}
	}

	// Devices that had no exit when the rule was made start in the region.
	for protocol, id := range map[string]int{"ipsec": 9201, "openvpn": 9301} {
		if rec := call(g.HandleSetRoundRobin, protocol, id, `{"server_interface_id":1,"region":"asia"}`); rec.Code != 200 {
			t.Fatalf("%s: %d %s", protocol, rec.Code, rec.Body)
		}
	}
	g.processOpenVPNAutoRouting("site-9", "ovnShield9", "later", "198.51.100.8:1194", "10.94.0.3")
	g.processIPSecAutoRouting(ctx, "site-9", 9201, "10.93.0.3", "", "later")
	for protocol, id := range map[string]int{"ipsec": 9201, "openvpn": 9301} {
		if got := ruleOf(protocol, id); got != "round_robin 9102 asia" {
			t.Errorf("%s: first exit: %s", protocol, got)
		}
	}

	// The dialog learns whose exits to offer; Active Shields offers those of the site.
	for protocol, id := range devices {
		var answer struct {
			Provider int `json:"provider_interface_id"`
		}
		if rec := call(g.HandleGetPeerRouting, protocol, id, ""); json.Unmarshal(rec.Body.Bytes(), &answer) != nil || answer.Provider != 901 {
			t.Errorf("%s: provider %d", protocol, answer.Provider)
		}
		var list struct {
			Count int `json:"count"`
		}
		rec := httptest.NewRecorder()
		g.HandleGetExitPoints(rec, httptest.NewRequest("GET", fmt.Sprintf("/x?peer_id=%d&client_protocol=%s", id, protocol), nil))
		if json.Unmarshal(rec.Body.Bytes(), &list) != nil || list.Count != 3 {
			t.Errorf("%s: %d exits: %s", protocol, list.Count, rec.Body)
		}
		before := told(commands[protocol])
		if rec := call(g.HandleChangeShieldExit, protocol, id, `{"new_exit_peer_id":9102}`); rec.Code != 200 || ruleOf(protocol, id)[:11] != "manual 9102" {
			t.Errorf("%s: change exit: %d %s", protocol, rec.Code, ruleOf(protocol, id))
		}
		// The background work stores the exit again before it tells the site; it
		// must not overtake the write below.
		for i := 0; i < 100 && told(commands[protocol]) == before; i++ {
			time.Sleep(50 * time.Millisecond)
		}
	}

	// A move that began before the rule was changed leaves the new rule alone.
	if ok, err := repository.SetOpenVPNClientExit(ctx, db, 9300, 9100, "wireguard"); !ok || err != nil {
		t.Fatal(ok, err)
	}
	if got := ruleOf("openvpn", 9300); got[:11] != "manual 9100" {
		t.Errorf("rule after a move: %s", got)
	}
	g.tunnelMoves.Lock() // the background work above is done
	defer g.tunnelMoves.Unlock()
}
