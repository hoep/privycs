//go:build integration

package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// TestSelfServiceIntegration runs the queries of the portal against the real
// schema: the device list of all protocols, the sessions and the own address.
func TestSelfServiceIntegration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = &ConnectionPoolManager{currentDB: db}
	g.authManager = NewAuthManager(func() *sql.DB { return db })
	ctx := context.Background()
	must := func(query string, args ...interface{}) {
		t.Helper()
		if _, err := db.ExecContext(ctx, query, args...); err != nil {
			t.Fatalf("%v\n%s", err, query)
		}
	}
	for _, id := range []string{"self-1", "self-2"} {
		must(`INSERT INTO users (id, email, role, is_active) VALUES ($1, $2, 'user', true)`, id, id+"@example.com")
	}
	must(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, listen_port, public_key, private_key_encrypted, address, status, obfuscation_enabled)
	      VALUES (901, 'a1', 'awg901', 'wireguard', 51901, 'PK', 'x', '10.1.0.1/24', 'active', true)`)
	must(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name) VALUES (902, 'a1', 'tun902')`)
	must(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name) VALUES (903, 'a1', 'ipsec903')`)
	must(`INSERT INTO wireguard_peers (interface_id, peer_name, public_key, allowed_ips, user_id, pending_deletion)
	      VALUES (901, 'laptop', 'K1', '10.1.0.2/32', 'self-1', false), (901, 'going', 'K2', '10.1.0.3/32', 'self-1', true),
	             (901, 'foreign', 'K3', '10.1.0.4/32', 'self-2', false)`)
	must(`INSERT INTO openvpn_clients (interface_id, client_name, user_id, assigned_ip, certificate_revoked)
	      VALUES (902, 'tablet', 'self-1', '10.8.0.4', false), (902, 'revoked', 'self-1', NULL, true)`)
	must(`INSERT INTO ipsec_connections (interface_id, connection_name, user_id) VALUES (903, 'phone', 'self-1')`)

	get := func(h http.HandlerFunc, token string) map[string]interface{} {
		t.Helper()
		r := authedReq(http.MethodGet, "/", nil, "self-1")
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h(w, r)
		if w.Code != http.StatusOK {
			t.Fatalf("got %d: %s", w.Code, w.Body.String())
		}
		var m map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	names := ""
	for _, d := range get(g.HandleSelfDevices, "")["devices"].([]interface{}) {
		d := d.(map[string]interface{})
		names += d["type"].(string) + "/" + d["name"].(string) + "/" + d["address"].(string) + " "
	}
	if want := "wireguard/laptop/10.1.0.2/32 ipsec/phone/ openvpn/tablet/10.8.0.4 "; names != want {
		t.Errorf("devices: got %q, want %q", names, want)
	}

	must(`INSERT INTO user_sessions (user_id, session_token, refresh_token, expires_at, refresh_expires_at, last_activity) VALUES
	      ('self-1', 'tok-now', 'r1', now() + interval '1 hour', now() + interval '7 days', now()),
	      ('self-1', 'tok-other', 'r2', now() + interval '1 hour', now() + interval '7 days', now() - interval '1 hour'),
	      ('self-1', 'tok-old', 'r3', now() - interval '1 hour', now() + interval '6 days', now() - interval '2 hours')`)
	sessions := get(g.HandleSelfSessions, "tok-now")["sessions"].([]interface{})
	if len(sessions) != 2 || sessions[0].(map[string]interface{})["current"] != true || sessions[1].(map[string]interface{})["current"] != false {
		t.Errorf("sessions: %v", sessions)
	}
	if err := repository.NewAuthSQL(db).RevokeOtherUserSessions(ctx, "self-1", "tok-now"); err != nil {
		t.Fatal(err)
	}
	if n := len(get(g.HandleSelfSessions, "tok-now")["sessions"].([]interface{})); n != 1 {
		t.Errorf("%d sessions left after a password change, want the current one", n)
	}

	if _, err := db.Exec(`UPDATE users SET password_hash = $1 WHERE id = 'self-1'`, ownerTestHash(t)); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		email, password string
		ok              bool
	}{{"", "", true}, {"self-1@example.com", "", true}, {"new@example.com", "right", true}, {"new@example.com", "", false},
		{"new@example.com", "wrong", false}, {"no address", "right", false}} {
		if _, err := checkOwnEmail(ctx, db, "self-1", tc.email, tc.password); (err == nil) != tc.ok {
			t.Errorf("address %q, password %q: %v", tc.email, tc.password, err)
		}
	}
	put := func(email string) int {
		body, _ := json.Marshal(map[string]string{"email": email, "current_password": "right"})
		w := httptest.NewRecorder()
		g.HandleSelfUpdateProfile(w, authedReq(http.MethodPut, "/", body, "self-1"))
		return w.Code
	}
	if code := put("self-2@example.com"); code != http.StatusConflict {
		t.Errorf("address of someone else: got %d", code)
	}
	must(`UPDATE users SET ldap_source = true WHERE id = 'self-1'`)
	if code := put("new@example.com"); code != http.StatusBadRequest {
		t.Errorf("address of a directory account: got %d", code)
	}
	get(g.HandleSelfActivity, "")
}
