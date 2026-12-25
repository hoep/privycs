//go:build integration

package main

// The connection list deletes WireGuard clients and exits. Each is removed on
// its site first; a row the last sync did not find in the configuration was
// deleted without asking the site, and an exit kept its namespace.

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

func TestUnifiedPeerDelete_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agents = map[string]*AgentConnection{}
	g.unifiedVPNRepo = NewUnifiedVPNRepository(db)
	ca, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-1", ca, caKey)
	for _, q := range []string{
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-1','site-1')`,
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(701,'site-1','wgExits1','client','overlay_providers','10.71.0.1/24','K-I1'),
			(702,'site-1','wgClients1','server','overlay_clients','10.72.0.1/24','K-I2')`,
		`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, peer_type, wg_interface_ip, allowed_ips, in_config_file) VALUES
			(7101,701,'EXIT-1','K-E1','vpn_exit','10.71.0.2/32','10.71.0.2/32',true),
			(7102,701,'EXIT-2','K-E2','vpn_exit','10.71.0.3/32','10.71.0.3/32',true),
			(7201,702,'phone','K-P1','client','10.72.0.2/32','10.72.0.2/32',false),
			(7202,702,'laptop','K-P2','client','10.72.0.3/32','10.72.0.3/32',true),
			(7203,702,'tablet','K-P3','client','10.72.0.4/32','10.72.0.4/32',false)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	left := func() (names string) {
		t.Helper()
		if err := db.QueryRow(`SELECT COALESCE(string_agg(peer_name, ',' ORDER BY id), '') FROM wireguard_peers WHERE NOT COALESCE(pending_deletion, false)`).Scan(&names); err != nil {
			t.Fatal(err)
		}
		return names
	}
	several := func(body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		g.HandleBulkDeleteUnifiedConnections(w, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		return w
	}
	one := func(id string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		g.HandleDeleteUnifiedConnection(w, mux.SetURLVars(httptest.NewRequest(http.MethodDelete, "/", nil),
			map[string]string{"protocol": "wireguard", "id": id}))
		return w
	}

	// Deleting renews the reverse proxy of this host, which a test must not do.
	if err := g.rebuildWebPKINginx(); !errors.Is(err, errHostCommandInTest) {
		t.Fatalf("rebuild in a test: %v", err)
	}

	// The site refuses: nothing goes.
	site.reset("remove_wireguard_peer")
	if w := several(`{"connection_ids":[{"protocol":"wireguard","id":7201}]}`); !strings.Contains(w.Body.String(), `"failed":1`) {
		t.Errorf("refused: %s", w.Body)
	}
	if w := one("7203"); w.Code != http.StatusBadGateway {
		t.Errorf("refused: %d %s", w.Code, w.Body)
	}
	if got := left(); got != "EXIT-1,EXIT-2,phone,laptop,tablet" {
		t.Fatalf("left after a refusal: %s", got)
	}

	site.reset("")
	if w := several(`{"connection_ids":[{"protocol":"wireguard","id":7201},{"protocol":"wireguard","id":7101}]}`); !strings.Contains(w.Body.String(), `"success":2`) {
		t.Errorf("several: %s", w.Body)
	}
	for _, id := range []string{"7202", "7102"} {
		if w := one(id); w.Code != http.StatusAccepted {
			t.Errorf("%s: %d %s", id, w.Code, w.Body)
		}
	}
	if got := left(); got != "tablet" {
		t.Errorf("left: %s", got)
	}
	peers, exits := site.take("remove_wireguard_peer"), site.take("delete_overlay_namespace")
	if len(peers) != 2 || peers[0]["public_key"] != "K-P1" || peers[1]["public_key"] != "K-P2" ||
		len(exits) != 2 || exits[0]["peer_name"] != "EXIT-1" || exits[1]["peer_name"] != "EXIT-2" {
		t.Errorf("the site was asked for %v and %v", peers, exits)
	}

	g.agents = map[string]*AgentConnection{}
	if w := one("7203"); w.Code != http.StatusConflict || left() != "tablet" {
		t.Errorf("offline: %d %s", w.Code, w.Body)
	}
}

func TestIsOverlayExitName_Integration(t *testing.T) {
	_, db := newIntegrationGateway(t)
	for _, q := range []string{
		`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-1','site-1')`,
		`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, public_key) VALUES
			(701,'site-1','wgExits1','client','overlay_providers','10.71.0.1/24','K-I1'),
			(702,'site-1','wgClients1','server','overlay_clients','10.72.0.1/24','K-I2')`,
		`INSERT INTO wireguard_peers (interface_id, peer_name, public_key, peer_type, wg_interface_ip, allowed_ips) VALUES
			(701,'EXIT-1','K-E1','vpn_exit','10.71.0.2/32','10.71.0.2/32'), (702,'phone','K-P1','client','10.72.0.2/32','10.72.0.2/32')`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	for _, c := range []struct {
		site, name string
		want       bool
	}{{"site-1", "EXIT-1", true}, {"site-2", "EXIT-1", false}, {"site-1", "phone", false}, {"site-1", "wgClients1", false}} {
		if got, err := repository.NewWireGuardSQL(db).IsOverlayExitName(t.Context(), c.site, c.name); err != nil || got != c.want {
			t.Errorf("%v: %v %v", c, got, err)
		}
	}
}
