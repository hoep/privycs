//go:build integration

package main

// The life of an IPSec client: every way to end its access must reach the site,
// as a revocation list and as an ended session of this client only.

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/gorilla/mux"
)

func TestIPSecClientLifecycle_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "ipsec-client-test")
	g.unifiedVPNRepo = NewUnifiedVPNRepository(db)
	g.commandTracker = NewCommandTracker(db)
	g.agents = map[string]*AgentConnection{}
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-ips", caCert, caKey)
	worker := NewPeerExpiryWorker(g)

	call := func(h http.HandlerFunc, id int, body string) (int, map[string]interface{}) {
		t.Helper()
		r := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)), map[string]string{"id": strconv.Itoa(id), "protocol": "ipsec"})
		w := httptest.NewRecorder()
		h(w, r)
		out := map[string]interface{}{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	if code, out := call(g.HandleCreateIPSecCA, 0, `{"agent_id":"site-ips","name":"ca1","common_name":"CA 1"}`); code != 201 {
		t.Fatalf("CA: %d %v", code, out)
	}
	if _, err := db.Exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, auth_method, local_id, rekey_time, ike_proposals, esp_proposals, ca_id)
		SELECT 400, 'site-ips', 'ips0', 'server', 'server', 'pubkey', 'vpn.example.org', 14400, '{aes256-sha256-ecp256}', '{aes256-sha256}', MAX(id) FROM ipsec_certificate_authorities`); err != nil {
		t.Fatal(err)
	}

	if _, err := g.getIPSecInterfaceByID(context.Background(), 400); err != nil {
		t.Fatal(err)
	}

	type client struct {
		id, certID       int
		remoteID, serial string
	}
	read := func(id int) (c client) {
		t.Helper()
		if err := db.QueryRow(`SELECT c.id, c.remote_id, COALESCE(cert.id,0), COALESCE(cert.certificate_pem,'')
			FROM ipsec_connections c LEFT JOIN ipsec_certificates cert ON cert.id=c.remote_cert_id WHERE c.id=$1`, id).
			Scan(&c.id, &c.remoteID, &c.certID, &c.serial); err != nil {
			t.Fatal(err)
		}
		serial := certificateSerial(c.serial)
		if serial == nil {
			t.Fatalf("client %d has no certificate", id)
		}
		c.serial = serial.String()
		return c
	}
	create := func(body string) client {
		t.Helper()
		code, out := call(g.HandleCreateIPSecConnection, 400, body)
		if code != 201 {
			t.Fatalf("create: %d %v", code, out)
		}
		return read(int(out["id"].(float64)))
	}
	// refused lists the serials of the last revocation list the site got.
	refused := func() map[string]bool {
		t.Helper()
		lists := site.take("ipsec_load_crl")
		if len(lists) == 0 {
			t.Fatal("the site got no revocation list")
		}
		out := map[string]bool{}
		for _, e := range parseTestCRL(t, lists[len(lists)-1]["crl_pem"].(string)).RevokedCertificateEntries {
			out[e.SerialNumber.String()] = true
		}
		return out
	}

	alice := create(`{"connection_name":"alice phone"}`)
	bob := create(`{"connection_name":"bob","remote_id":"bob@example.org"}`)
	if bob.remoteID != "bob@example.org" || alice.remoteID == "" || alice.serial == bob.serial {
		t.Fatalf("alice %+v, bob %+v", alice, bob)
	}

	t.Run("name and identity are unique on the interface", func(t *testing.T) {
		for _, body := range []string{`{"connection_name":"Bob"}`, `{"connection_name":"other","remote_id":"BOB@example.org"}`} {
			if code, out := call(g.HandleCreateIPSecConnection, 400, body); code != 409 {
				t.Errorf("%s: %d %v", body, code, out)
			}
		}
	})

	t.Run("a rename leaves the identity and the certificate alone", func(t *testing.T) {
		site.reset("")
		if code, out := call(g.HandleUpdateIPSecConnection, alice.id, `{"connection_name":"alice"}`); code != 200 || out["connection_name"] != "alice" {
			t.Fatalf("%d %v", code, out)
		}
		if now := read(alice.id); now != alice {
			t.Errorf("before %+v, after %+v", alice, now)
		}
		if len(site.take("ipsec_terminate"))+len(site.take("ipsec_load_crl")) != 0 {
			t.Error("the site was told something")
		}
	})

	t.Run("a new identity gets a new certificate and ends the old one", func(t *testing.T) {
		site.reset("")
		code, out := call(g.HandleUpdateIPSecConnection, alice.id, `{"remote_id":"alice@new.example.org"}`)
		if code != 200 || out["warning"] != nil && out["warning"] != "" {
			t.Fatalf("%d %v", code, out)
		}
		now := read(alice.id)
		if now.serial == alice.serial || now.remoteID != "alice@new.example.org" {
			t.Errorf("after %+v", now)
		}
		if r := refused(); !r[alice.serial] || r[now.serial] || r[bob.serial] {
			t.Errorf("refused %v", r)
		}
		ended := site.take("ipsec_terminate")
		if len(ended) != 1 || fmt.Sprint(ended[0]["identities"]) != "["+alice.remoteID+"]" {
			t.Errorf("ended %v", ended)
		}
		alice = now
	})

	t.Run("a renewed certificate names the identity the client signs in with", func(t *testing.T) {
		carol := create(`{"connection_name":"carol","remote_id":"carol@example.org"}`)
		// as issued by earlier versions: the certificate does not name the ID
		if _, err := db.Exec(`UPDATE ipsec_connections SET remote_id='carol' WHERE id=$1`, carol.id); err != nil {
			t.Fatal(err)
		}
		if code, out := call(g.HandleRegenerateIPSecCertificate, carol.certID, `{}`); code != 201 {
			t.Fatalf("%d %v", code, out)
		}
		var certPEM string
		if err := db.QueryRow(`SELECT certificate_pem FROM ipsec_certificates WHERE id=$1`, read(carol.id).certID).Scan(&certPEM); err != nil {
			t.Fatal(err)
		}
		if sans := certificateSANs(certPEM); !slices.Contains(sans, "carol") || !slices.Contains(sans, "carol@example.org") {
			t.Errorf("names %v", sans)
		}
	})

	t.Run("access that runs out is refused and works again when extended", func(t *testing.T) {
		site.reset("")
		if _, err := db.Exec(`UPDATE ipsec_connections SET expires_at=NOW()-interval '1 minute', is_connected=true WHERE id=$1`, bob.id); err != nil {
			t.Fatal(err)
		}
		worker.expireIPSecConnections()
		if r := refused(); !r[bob.serial] || r[alice.serial] {
			t.Errorf("refused %v", r)
		}
		if ended := site.take("ipsec_terminate"); len(ended) != 1 || fmt.Sprint(ended[0]["identities"]) != "[bob@example.org]" {
			t.Errorf("ended %v", ended)
		}
		site.reset("")
		if code, out := call(g.HandleUpdateIPSecConnection, bob.id, `{"expires_at":"`+time.Now().Add(48*time.Hour).UTC().Format(time.RFC3339)+`"}`); code != 200 {
			t.Fatalf("%d %v", code, out)
		}
		if r := refused(); r[bob.serial] {
			t.Error("still refused after the extension")
		}
		if len(site.take("ipsec_terminate")) != 0 {
			t.Error("an extension ended the session")
		}
	})

	t.Run("a deactivated user's client is refused and works again with the user", func(t *testing.T) {
		site.reset("")
		if _, err := db.Exec(`INSERT INTO users (id, email, role, is_active) VALUES ('leaver','leaver@example.test','user',false);
			UPDATE ipsec_connections SET is_connected=false WHERE id=` + strconv.Itoa(alice.id) + `;
			UPDATE ipsec_connections SET user_id='leaver', is_connected=true WHERE id=` + strconv.Itoa(bob.id)); err != nil {
			t.Fatal(err)
		}
		worker.sweep()
		if r := refused(); !r[bob.serial] || r[alice.serial] {
			t.Errorf("refused %v", r)
		}
		if ended := site.take("ipsec_terminate"); len(ended) != 1 || fmt.Sprint(ended[0]["identities"]) != "[bob@example.org]" {
			t.Errorf("ended %v", ended)
		}
		if _, err := db.Exec(`UPDATE users SET is_active=true WHERE id='leaver'`); err != nil {
			t.Fatal(err)
		}
		site.reset("")
		worker.sweep()
		if r := refused(); r[bob.serial] {
			t.Error("still refused after the user was activated again")
		}
	})

	t.Run("a connect of someone else is not taken for the only client", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, auth_method, local_id)
			VALUES (401,'site-ips','ips1','server','server','pubkey','vpn2.example.org');
			INSERT INTO ipsec_connections (id, interface_id, connection_name, remote_id) VALUES (9001,401,'carol','carol@example.org')`); err != nil {
			t.Fatal(err)
		}
		connect := func(identity string) {
			g.handleIPSecClientConnected(&AgentConnection{ID: "site-ips"}, GatewayMessage{Data: map[string]interface{}{
				"connection_name": "ips1", "remote_id": identity, "client_virtual_ip": "10.44.0.9", "remote_address": "203.0.113.9"}})
		}
		connected := func() (c bool) {
			if err := db.QueryRow(`SELECT COALESCE(is_connected,false) FROM ipsec_connections WHERE id=9001`).Scan(&c); err != nil {
				t.Fatal(err)
			}
			return c
		}
		connect("mallory@example.org")
		if connected() {
			t.Error("the connect of mallory marked carol as connected")
		}
		connect("carol@example.org")
		if !connected() {
			t.Error("carol's own connect was not recorded")
		}
	})

	t.Run("a deleted client that signs in once more is thrown out", func(t *testing.T) {
		site.reset("ipsec_remove_connection")
		if code, _ := call(g.HandleDeleteIPSecConnection, bob.id, ""); code < 400 {
			t.Errorf("the site refused, answered %d", code)
		}
		read(bob.id) // still there

		site.reset("")
		if code, out := call(g.HandleDeleteUnifiedConnection, bob.id, ""); code >= 400 {
			t.Fatalf("%d %v", code, out)
		}
		if r := refused(); !r[bob.serial] || r[alice.serial] {
			t.Errorf("refused %v", r)
		}
		if n := len(site.take("ipsec_remove_connection")); n != 1 {
			t.Errorf("%d remove commands", n)
		}
		var left int
		if err := db.QueryRow(`SELECT COUNT(*) FROM ipsec_connections WHERE id=$1`, bob.id).Scan(&left); err != nil || left != 0 {
			t.Errorf("left %d, %v", left, err)
		}
		site.reset("")
		g.handleIPSecClientConnected(&AgentConnection{ID: "site-ips"}, GatewayMessage{Data: map[string]interface{}{
			"connection_name": "ips0", "remote_id": "bob@example.org", "client_virtual_ip": "10.45.0.9", "remote_address": "203.0.113.9"}})
		if ended := site.take("ipsec_terminate"); len(ended) != 1 {
			t.Errorf("ended %v", ended)
		}
	})

	t.Run("deletion at an offline site is caught up with later", func(t *testing.T) {
		g.agentsMutex.Lock()
		conn := g.agents["site-ips"]
		delete(g.agents, "site-ips")
		g.agentsMutex.Unlock()
		if code, out := call(g.HandleDeleteIPSecConnection, alice.id, ""); code != 204 {
			t.Fatalf("%d %v", code, out)
		}
		g.agentsMutex.Lock()
		g.agents["site-ips"] = conn
		g.agentsMutex.Unlock()
		site.reset("")
		worker.syncIPSecCRLs()
		if r := refused(); !r[alice.serial] {
			t.Errorf("refused %v", r)
		}
		site.reset("")
		worker.syncIPSecCRLs()
		if n := len(site.take("ipsec_load_crl")); n != 0 {
			t.Errorf("an unchanged list was sent %d times", n)
		}
	})

	t.Run("the list shows and finds the virtual address", func(t *testing.T) {
		search := "10.44.0.9"
		res, err := g.unifiedVPNRepo.ListConnections(context.Background(), UnifiedConnectionFilter{Search: &search})
		if err != nil {
			t.Fatal(err)
		}
		if len(res.Connections) != 1 || res.Connections[0].ConnectionName != "carol" || res.Connections[0].TunnelAddress != search {
			t.Errorf("%+v", res.Connections)
		}
	})
}
