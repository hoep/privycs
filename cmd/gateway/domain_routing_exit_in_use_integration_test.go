//go:build integration

package main

// An exit that domain routing uses must not disappear: its rules would point to
// nothing, and an exit created again under the same name has another number.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestDomainRoutingExitInUse_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	g.unifiedVPNRepo = NewUnifiedVPNRepository(db)
	ca, caKey := testOpenVPNCA(t)
	connectOVPNTestSite(t, g, "site-1", ca, caKey)
	for _, q := range []string{
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-1','site-1')`,
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(701,'site-1','wgExits1','client','overlay_providers','10.71.0.1/24','K-S2')`,
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, wg_interface_ip, allowed_ips) VALUES
			(7101,701,'EXIT-1','K-E1','vpn_exit','10.71.0.2/32','10.71.0.2/32')`,
		`INSERT INTO openvpn_overlay_providers (id, agent_id, name, ca_certificate) VALUES (71,'site-1','Provider','x')`,
		`INSERT INTO openvpn_overlay_exits (id, provider_id, exit_name, server_hostname, port) VALUES (7101,71,'EXIT-O','192.0.2.1',1194)`,
		`INSERT INTO domain_routing_groups (id, agent_id, group_name, exit_protocol, exit_id) VALUES
			(1,'site-1','Films','wireguard',7101),(2,'site-1','Mail','openvpn',7101)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	count := func(table string) (n int) {
		t.Helper()
		if err := db.QueryRow(`SELECT count(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Force is about a site that is offline and does not get around this.
	for name, c := range map[string]struct {
		h    http.HandlerFunc
		vars map[string]string
		body string
		want string
		code int
	}{
		"exit":               {g.HandleDeletePeer, map[string]string{"id": "7101"}, "", "Films", 409},
		"exit, new list":     {g.HandleDeleteUnifiedConnection, map[string]string{"protocol": "wireguard", "id": "7101"}, "", "Films", 409},
		"several exits":      {g.HandleBulkDeleteUnifiedConnections, nil, `{"connection_ids":[{"protocol":"wireguard","id":7101}]}`, "Films", 200},
		"exits of interface": {g.HandleBulkPeerOperation, map[string]string{"id": "701"}, `{"type":"remove","peers":[{"id":7101}]}`, "Films", 200},
		"interface":          {g.HandleDeleteInterface, map[string]string{"id": "701"}, "", "Films", 409},
		"interface, new":     {g.HandleDeleteUnifiedInterface, map[string]string{"protocol": "wireguard", "id": "701"}, "", "Films", 409},
		"OpenVPN exit":       {g.HandleDeleteOpenVPNOverlayExit, map[string]string{"id": "7101"}, "", "Mail", 409},
		"OpenVPN exits":      {g.HandleMultiDeleteOpenVPNOverlayExits, nil, `{"exit_ids":[7101]}`, "Mail", 200},
		"OpenVPN provider":   {g.HandleDeleteOpenVPNOverlayProvider, map[string]string{"id": "71"}, "", "Mail", 409},
	} {
		w := httptest.NewRecorder()
		c.h(w, mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/?force=true", strings.NewReader(c.body)), c.vars))
		if w.Code != c.code || !strings.Contains(w.Body.String(), c.want) || !strings.Contains(w.Body.String(), "still used by domain routing") {
			t.Errorf("%s: %d %s", name, w.Code, w.Body)
		}
	}
	if count("wireguard_peers") != 1 || count("openvpn_overlay_exits") != 1 || count("wireguard_interfaces") != 1 {
		t.Fatal("something was deleted")
	}

	// Without its rules the exit can go.
	if _, err := db.Exec(`DELETE FROM domain_routing_groups`); err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNOverlayProvider(w, mux.SetURLVars(httptest.NewRequest(http.MethodDelete, "/", nil), map[string]string{"id": "71"}))
	if w.Code != 200 || count("openvpn_overlay_exits") != 0 {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
}
