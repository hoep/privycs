//go:build integration

package main

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// An EAP user and its client entry come and go together, and the site learns
// of it at once.
func TestIPSecEAPClients_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	ctx := context.Background()
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "ipsec-eap-test")
	g.commandTracker = NewCommandTracker(db)
	g.agents = map[string]*AgentConnection{}
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-eap", caCert, caKey)
	for id, name := range map[int]string{500: "source", 501: "clone"} {
		if _, err := db.Exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, auth_method, eap_enabled, is_running, ike_proposals, esp_proposals)
			VALUES ($1, 'site-eap', $2, 'server', 'server', 'pubkey', true, true, '{aes256-sha256-ecp256}', '{aes256-sha256}')`, id, name); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(`INSERT INTO ipsec_eap_users (interface_id, username, password_encrypted) VALUES ($1, 'old', 'x')`, id); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := db.Exec(`INSERT INTO interface_twins (source_interface_id, clone_interface_id, protocol) VALUES (500, 501, 'ipsec')`); err != nil {
		t.Fatal(err)
	}
	clients := func(iface int) string {
		t.Helper()
		var names sql.NullString
		if err := db.QueryRow(`SELECT string_agg(connection_name || '=' || remote_id, ',' ORDER BY connection_name) FROM ipsec_connections WHERE interface_id = $1`, iface).Scan(&names); err != nil {
			t.Fatal(err)
		}
		return names.String
	}
	users := func() (n int) {
		t.Helper()
		if err := db.QueryRow(`SELECT count(*) FROM ipsec_eap_users WHERE interface_id = 500`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	call := func(h http.HandlerFunc, id int, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		h(w, mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)), map[string]string{"id": strconv.Itoa(id)}))
		return w
	}

	// Existing users: one entry, also after a second start, none on the clone.
	g.ensureEAPClients(ctx, 0)
	g.ensureEAPClients(ctx, 0)
	if got := clients(500); got != "old=old" {
		t.Fatalf("clients of the source: %q", got)
	}
	if got := clients(501); got != "" {
		t.Fatalf("clients of the clone: %q", got)
	}

	// A new user gets its entry and reaches the site.
	site.reset("")
	if w := call(g.HandleCreateIPSecEAPUser, 500, `{"username":"laptop","password":"long-enough-1"}`); w.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", w.Code, w.Body)
	}
	if got := clients(500); got != "laptop=laptop,old=old" {
		t.Fatalf("clients: %q", got)
	}
	if n := len(site.take("ipsec_start_interface")); n != 1 {
		t.Errorf("the site was told of the new user %d times", n)
	}

	// Deleting the user takes the client with it and ends its session.
	var userID, connID int
	if err := db.QueryRow(`SELECT id FROM ipsec_eap_users WHERE interface_id = 500 AND username = 'laptop'`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	site.reset("")
	if w := call(g.HandleDeleteIPSecEAPUser, userID, ""); w.Code != http.StatusNoContent {
		t.Fatalf("delete user: %d %s", w.Code, w.Body)
	}
	if got := clients(500); got != "old=old" || users() != 1 {
		t.Fatalf("after deleting the user: clients %q, %d users", got, users())
	}
	started, removed := site.take("ipsec_start_interface"), site.take("ipsec_remove_connection")
	if len(started) != 1 || len(removed) != 1 || fmt.Sprint(removed[0]["identities"]) != "[laptop]" {
		t.Fatalf("site got %d deploys and %v", len(started), removed)
	}
	if strings.Contains(fmt.Sprint(started[0]["eap_users"]), "laptop") {
		t.Error("the site still gets the deleted user")
	}

	// Deleting the client takes the user with it.
	if err := db.QueryRow(`SELECT id FROM ipsec_connections WHERE interface_id = 500`).Scan(&connID); err != nil {
		t.Fatal(err)
	}
	if err := g.removeIPSecClient(ctx, connID); err != nil {
		t.Fatal(err)
	}
	if n := users(); n != 0 {
		t.Errorf("%d EAP users left after deleting the client", n)
	}
}
