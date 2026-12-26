//go:build integration

package main

// Clients created and changed through /api/v1/vpn/... are stored and reach the
// site. Creating used to leave no row, changing a WireGuard client always failed.

import (
	"bytes"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestUnifiedConnectionCreateAndUpdate_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "unified-client-test")
	g.agents = map[string]*AgentConnection{}
	g.unifiedVPNRepo = NewUnifiedVPNRepository(db)
	g.commandTracker = NewCommandTracker(db)
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-a", caCert, caKey)
	keyDER, err := x509.MarshalECPrivateKey(caKey)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := g.agentKeyManager.EncryptKey(string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})))
	if err != nil {
		t.Fatal(err)
	}
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%v: %s", err, q)
		}
	}
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-a','site-a')`)
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, listen_port, public_key) VALUES
		(300,'site-a','wgA','server','server','10.30.0.1/24,fd00:30::1/64',51820,'ifA')`)
	exec(`INSERT INTO openvpn_certificate_authorities (id, name, agent_id, ca_cert, ca_key_encrypted, common_name) VALUES (50,'ca','site-a',$1,$2,'ca')`,
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCert.Raw})), sealed)
	exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, ca_id) VALUES
		(200,'site-a','ovA','server',1194,'10.200.0.1/24',50)`)

	call := func(h http.HandlerFunc, protocol string, id int, body string) (int, map[string]interface{}) {
		t.Helper()
		r := withClaims(httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)), &JWTClaims{UserID: "admin-1", Email: "admin@example.test"})
		w := httptest.NewRecorder()
		h(w, mux.SetURLVars(r, map[string]string{"protocol": protocol, "id": fmt.Sprint(id)}))
		out := map[string]interface{}{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	t.Run("wireguard", func(t *testing.T) {
		_, pub := testWGKeyPair(t)
		code, out := call(g.HandleCreateUnifiedConnection, "wireguard", 300,
			`{"connection_name":"phone","public_key":"`+pub+`","allowed_ips":"10.30.0.5/32,192.168.7.0/24","persistent_keepalive":25}`)
		if code >= 300 {
			t.Fatalf("create: %d %v", code, out)
		}
		id := int(out["peer_id"].(float64))
		var name, allowed, networks string
		var keepalive int
		read := func() {
			t.Helper()
			if err := db.QueryRow(`SELECT peer_name, allowed_ips, COALESCE(peer_networks,''), persistent_keepalive FROM wireguard_peers WHERE id=$1`, id).
				Scan(&name, &allowed, &networks, &keepalive); err != nil {
				t.Fatal(err)
			}
		}
		if read(); name != "phone" || !sameWGEntries(splitCommaList(allowed), []string{"10.30.0.5/32", "192.168.7.0/24"}) || keepalive != 25 {
			t.Errorf("stored %s %s %d", name, allowed, keepalive)
		}
		// The tracked command queue delivers it; no worker runs here.
		var queued int
		if err := db.QueryRow(`SELECT count(*) FROM commands WHERE agent_id='site-a' AND command_type='peer.add' AND command_payload::text LIKE '%' || $1 || '%'`, pub).Scan(&queued); err != nil || queued != 1 {
			t.Errorf("%d commands queued for the new client, %v", queued, err)
		}

		site.reset("")
		if code, out := call(g.HandleUpdateUnifiedConnection, "wireguard", id, `{"allowed_ips":"10.30.0.6/32"}`); code >= 300 {
			t.Fatalf("update: %d %v", code, out)
		}
		if read(); name != "phone" || allowed != "10.30.0.6/32" || networks != "" || keepalive != 25 {
			t.Errorf("after the update: %s %s %q %d", name, allowed, networks, keepalive)
		}
		if len(site.take("update_wireguard_peer")) != 1 {
			t.Error("the change did not reach the site")
		}
	})

	t.Run("openvpn", func(t *testing.T) {
		site.reset("")
		code, out := call(g.HandleCreateUnifiedConnection, "openvpn", 200,
			`{"connection_name":"laptop","protocol_config":{"static_ip":"10.200.0.9"}}`)
		if code >= 300 {
			t.Fatalf("create: %d %v", code, out)
		}
		id := int(out["id"].(float64))
		read := func() (ip string, hasCert bool) {
			t.Helper()
			if err := db.QueryRow(`SELECT host(assigned_ip::inet), certificate_pem IS NOT NULL FROM openvpn_clients WHERE id=$1 AND client_name='laptop'`, id).
				Scan(&ip, &hasCert); err != nil {
				t.Fatal(err)
			}
			return ip, hasCert
		}
		if ip, cert := read(); ip != "10.200.0.9" || !cert {
			t.Errorf("stored %s, certificate %v", ip, cert)
		}
		if code, out := call(g.HandleUpdateUnifiedConnection, "openvpn", id, `{"protocol_config":{"static_ip":"10.200.0.10"}}`); code >= 300 {
			t.Fatalf("update: %d %v", code, out)
		}
		if ip, _ := read(); ip != "10.200.0.10" {
			t.Errorf("after the update: %s", ip)
		}
	})
}
