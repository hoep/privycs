//go:build integration

package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

type ovpnSiteCommand struct {
	name string
	args map[string]interface{}
}

// ovpnTestSite answers like a site: it issues client certificates signed by
// the CA and accepts everything else. refuse names one command it rejects.
type ovpnTestSite struct {
	renewed  map[string]interface{} // the answer to openvpn_renew_server_cert
	mu       sync.Mutex
	serial   int64
	refuse   string
	commands []ovpnSiteCommand
}

func (s *ovpnTestSite) take(name string) []map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	var out []map[string]interface{}
	for _, c := range s.commands {
		if c.name == name {
			out = append(out, c.args)
		}
	}
	return out
}

func (s *ovpnTestSite) reset(refuse string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commands, s.refuse = nil, refuse
}

func connectOVPNTestSite(t *testing.T, g *Gateway, id string, ca *x509.Certificate, caKey *ecdsa.PrivateKey) *ovpnTestSite {
	t.Helper()
	site := &ovpnTestSite{serial: 1000}
	answer := func(name string, args map[string]interface{}) map[string]interface{} {
		site.mu.Lock()
		defer site.mu.Unlock()
		site.commands = append(site.commands, ovpnSiteCommand{name, args})
		if name == site.refuse {
			return map[string]interface{}{"success": false, "error": "refused"}
		}
		result := map[string]interface{}{}
		if name == "openvpn_create_client" {
			site.serial++
			key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
			cn, _ := args["client_name"].(string)
			tpl := &x509.Certificate{SerialNumber: big.NewInt(site.serial), Subject: pkix.Name{CommonName: cn},
				NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(24 * time.Hour)}
			der, _ := x509.CreateCertificate(rand.Reader, tpl, ca, &key.PublicKey, caKey)
			result["certificate_pem"] = string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
			result["private_key_pem"] = "key"
			result["serial_number"] = strconv.FormatInt(site.serial, 10)
			result["issued_at"] = float64(tpl.NotBefore.Unix())
			result["expires_at"] = float64(tpl.NotAfter.Unix())
		}
		if name == "openvpn_update_interface" {
			result["restarted"] = true
		}
		if name == "openvpn_renew_server_cert" && site.renewed != nil {
			result = site.renewed
		}
		return map[string]interface{}{"success": true, "result": result}
	}
	upgrader := websocket.Upgrader{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		for {
			var msg struct {
				Type      string                 `json:"type"`
				RequestID string                 `json:"request_id"`
				Data      map[string]interface{} `json:"data"`
			}
			if err := conn.ReadJSON(&msg); err != nil {
				return
			}
			name, args := msg.Type, msg.Data
			if c, ok := msg.Data["command"].(string); ok {
				name = c
				for _, k := range []string{"arguments", "args"} {
					if a, ok := msg.Data[k].(map[string]interface{}); ok {
						args = a
					}
				}
			}
			data := answer(name, args)
			g.pendingCommandsMutex.RLock()
			ch := g.pendingCommands[msg.RequestID]
			g.pendingCommandsMutex.RUnlock()
			if ch != nil {
				ch <- &GatewayMessage{Type: "command_response", RequestID: msg.RequestID, Data: data}
			}
		}
	}))
	t.Cleanup(srv.Close)
	conn, resp, err := websocket.DefaultDialer.Dial("ws"+strings.TrimPrefix(srv.URL, "http"), nil)
	if err != nil {
		t.Fatal(err)
	}
	_ = resp.Body.Close()
	t.Cleanup(func() { _ = conn.Close() })
	g.agentsMutex.Lock()
	g.agents[id] = &AgentConnection{ID: id, Conn: conn, Authenticated: true}
	g.agentsMutex.Unlock()
	return site
}

// The life of an OpenVPN client through the real handlers and database.
func TestOpenVPNClientLifecycle_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "ovpn-client-test")
	g.agents = map[string]*AgentConnection{}
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-a", caCert, caKey)

	keyDER, err := x509.MarshalECPrivateKey(caKey)
	if err != nil {
		t.Fatal(err)
	}
	caPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCert.Raw}))
	sealed, err := g.agentKeyManager.EncryptKey(string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO openvpn_certificate_authorities (id, name, agent_id, ca_cert, ca_key_encrypted, common_name) VALUES (50,'ca','site-a',$1,$2,'ca')`, caPEM, sealed); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, server_network_ipv6, ca_id) VALUES
		(200,'site-a','ovA','server',1194,'10.200.0.1/22','fd00:200::ffff/64',50),
		(201,'site-a','ovB','overlay_clients',1195,'10.201.0.254/24',NULL,50)`); err != nil {
		t.Fatal(err)
	}

	call := func(h http.HandlerFunc, id int, body string) (int, map[string]interface{}) {
		t.Helper()
		r := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)), map[string]string{"id": strconv.Itoa(id)})
		w := httptest.NewRecorder()
		h(w, r)
		out := map[string]interface{}{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	mustCall := func(h http.HandlerFunc, id int, body string) map[string]interface{} {
		t.Helper()
		code, out := call(h, id, body)
		if code >= 300 {
			t.Fatalf("%d %v for %s", code, out, body)
		}
		return out
	}
	lastCCD := func() map[string]interface{} {
		t.Helper()
		all := site.take("openvpn_update_client_ccd")
		if len(all) == 0 {
			t.Fatal("no CCD sent")
		}
		return all[len(all)-1]
	}
	onCRL := func(serial string) bool {
		var crl sql.NullString
		if err := db.QueryRow(`SELECT crl FROM openvpn_certificate_authorities WHERE id=50`).Scan(&crl); err != nil {
			t.Fatal(err)
		}
		return crl.String != "" && crlSerials(parseTestCRL(t, crl.String))[serial]
	}

	// Create: rejected input, then a limited client with its own IPv6.
	for _, bad := range []string{
		`{"client_name":"x1","static_ip":"10.9.9.9"}`,
		`{"client_name":"x1","static_ip":"10.200.0.1"}`,
		`{"client_name":"x1","static_ip":"10.200.0.5","push_routes":["10.1.0.0/33"]}`,
		`{"client_name":"x1","static_ip":"10.200.0.5","iroutes":["lan"]}`,
		`{"client_name":"x1","static_ip":"10.200.0.5","expires_at":"2020-01-01T00:00:00Z"}`,
	} {
		if code, out := call(g.HandleCreateOpenVPNClient, 200, bad); code != 400 {
			t.Errorf("%s: %d %v", bad, code, out)
		}
	}
	if len(site.take("openvpn_create_client")) != 0 {
		t.Error("a rejected request reached the site")
	}
	expiry := time.Now().Add(4 * time.Hour).UTC().Truncate(time.Second)
	created := mustCall(g.HandleCreateOpenVPNClient, 200, `{"client_name":"branch","static_ip":"10.200.2.5","static_ip_ipv6":"fd00:200::abcd",
		"push_routes":["route 10.1.0.0 255.255.0.0"],"iroutes":["192.168.10.0/24"],"user_id":"","expires_at":"`+expiry.Format(time.RFC3339)+`"}`)
	id := int(created["id"].(float64))
	if created["expires_at"] == nil || created["certificate_serial"] != "1001" || created["assigned_ip_ipv6"] != "fd00:200::abcd" {
		t.Errorf("created: %v", created)
	}
	ccd := lastCCD()
	for k, want := range map[string]interface{}{
		"assigned_ip": "10.200.2.5", "assigned_netmask": "255.255.252.0", "server_ipv4": "10.200.0.1",
		"assigned_ipv6": "fd00:200::abcd/64", "push_routes": "10.1.0.0 255.255.0.0", "iroutes": "192.168.10.0/24",
		"push_route_ipv6_default": "::/0", "disabled": nil,
	} {
		if ccd[k] != want {
			t.Errorf("ccd %s = %v, want %v", k, ccd[k], want)
		}
	}

	// Update: absent keeps, empty clears.
	site.reset("")
	kept := mustCall(g.HandleUpdateOpenVPNClient, id, `{"client_type":"router"}`)
	if len(kept["push_routes"].([]interface{})) != 1 || len(kept["iroutes"].([]interface{})) != 1 || kept["expires_at"] == nil {
		t.Errorf("an absent field was lost: %v", kept)
	}
	cleared := mustCall(g.HandleUpdateOpenVPNClient, id, `{"push_routes":[],"iroutes":[],"clear_expiry":true}`)
	if cleared["push_routes"] != nil || cleared["iroutes"] != nil || cleared["expires_at"] != nil {
		t.Errorf("an empty field was kept: %v", cleared)
	}
	moved := mustCall(g.HandleUpdateOpenVPNClient, id, `{"static_ip":"10.200.0.7"}`)
	if moved["assigned_ip_ipv6"] != "fd00:200::7" {
		t.Errorf("IPv6 did not follow the new IPv4: %v", moved["assigned_ip_ipv6"])
	}

	// Rename: name checks before anything is issued, then the old certificate
	// is blocked, its session ended and its files removed.
	mustCall(g.HandleCreateOpenVPNClient, 200, `{"client_name":"other","static_ip":"10.200.0.9"}`) // serial 1002
	site.reset("")
	if code, _ := call(g.HandleUpdateOpenVPNClient, id, `{"client_name":"other"}`); code != 409 {
		t.Errorf("duplicate name: %d", code)
	}
	if code, _ := call(g.HandleUpdateOpenVPNClient, id, `{"client_name":"My Laptop"}`); code != 400 {
		t.Errorf("unusable name: %d", code)
	}
	if len(site.take("openvpn_create_client")) != 0 {
		t.Error("a certificate was issued for a refused name")
	}
	renamed := mustCall(g.HandleUpdateOpenVPNClient, id, `{"client_name":"branch2"}`) // serial 1003
	if renamed["warning"] != nil || renamed["certificate_cn"] != "branch2" || !onCRL("1001") || onCRL("1003") || onCRL("1002") {
		t.Errorf("rename: %v, old revoked %v", renamed, onCRL("1001"))
	}
	if k := site.take("openvpn_disconnect_client"); len(k) != 1 || k[0]["common_name"] != "branch" {
		t.Errorf("old session: %v", k)
	}
	if d := site.take("openvpn_delete_client"); len(d) != 1 || d[0]["client_name"] != "branch" {
		t.Errorf("old files: %v", d)
	}

	// Renewing the certificate blocks the replaced one.
	site.reset("")
	if out := mustCall(g.HandleRegenerateOpenVPNClientCert, id, ``); out["warning"] != nil || !onCRL("1003") || onCRL("1004") {
		t.Errorf("regenerate: %v", out)
	}
	site.reset("openvpn_disconnect_client")
	if out := mustCall(g.HandleRegenerateOpenVPNClientCert, id, ``); out["warning"] == nil {
		t.Error("a session that stayed up was not reported")
	}

	// Disconnect tells the truth.
	if _, err := db.Exec(`UPDATE openvpn_clients SET is_connected=true WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	connected := func() (c bool) {
		_ = db.QueryRow(`SELECT is_connected FROM openvpn_clients WHERE id=$1`, id).Scan(&c)
		return c
	}
	if code, _ := call(g.HandleDisconnectOpenVPNClient, id, ``); code != 502 || !connected() {
		t.Errorf("failed disconnect: %d, connected %v", code, connected())
	}
	site.reset("")
	if mustCall(g.HandleDisconnectOpenVPNClient, id, ``); connected() {
		t.Error("still shown as connected")
	}

	// Expiry: the server refuses the client before its session is ended.
	if _, err := db.Exec(`UPDATE openvpn_clients SET is_connected=true, expires_at=NOW()-interval '1 minute' WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	(&PeerExpiryWorker{gateway: g}).expireOpenVPNClients()
	if lastCCD()["disabled"] != true || len(site.take("openvpn_kill_client")) != 1 || connected() {
		t.Errorf("expired client: disabled=%v connected=%v", lastCCD()["disabled"], connected())
	}
	mustCall(g.HandleUpdateOpenVPNClient, id, `{"clear_expiry":true}`)
	if lastCCD()["disabled"] != nil {
		t.Error("an extended client stays refused")
	}

	// A deactivated user's client is refused even while it is not connected,
	// and accepted again with the user.
	if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, role, is_active) VALUES ('leaver','leaver@example.test','x','user',false)`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`UPDATE openvpn_clients SET user_id='leaver', access_suspended=false WHERE id=$1`, id); err != nil {
		t.Fatal(err)
	}
	sweeper := &PeerExpiryWorker{gateway: g}
	site.reset("")
	sweeper.sweep()
	if lastCCD()["disabled"] != true || len(site.take("openvpn_kill_client")) != 1 {
		t.Error("the deactivated user's client is still accepted")
	}
	site.reset("")
	sweeper.sweep()
	if len(site.take("openvpn_kill_client")) != 0 {
		t.Error("the site was asked again although nothing changed")
	}
	if _, err := db.Exec(`UPDATE users SET is_active=true WHERE id='leaver'`); err != nil {
		t.Fatal(err)
	}
	sweeper.sweep()
	if lastCCD()["disabled"] != nil {
		t.Error("the reactivated user's client stays refused")
	}

	// Exit routing needs the address; no IPv6 on the interface means blocking it.
	shield := mustCall(g.HandleCreateOpenVPNClient, 201, `{"client_name":"shield","static_ip":"10.201.0.5"}`)
	sid := int(shield["id"].(float64))
	if code, _ := call(g.HandleUpdateOpenVPNClient, sid, `{"static_ip":""}`); code != 400 {
		t.Errorf("shield client without address: %d", code)
	}
	mustCall(g.HandleUpdateOpenVPNClient, sid, `{"client_type":"phone"}`)
	if lastCCD()["block_ipv6"] != true {
		t.Error("an edit took the IPv6 leak protection away")
	}

	// Delete revokes the current certificate.
	mustCall(g.HandleDeleteOpenVPNClient, id, ``)
	if !onCRL("1005") {
		t.Error("the deleted client's certificate still works")
	}

	// An address from the pool: the client still needs the gateway of the tunnel.
	mustCall(g.HandleCreateOpenVPNClient, 201, `{"client_name":"pooled"}`)
	if ccd := lastCCD(); ccd["assigned_ip"] != nil || ccd["server_ipv4"] != "10.201.0.254" {
		t.Errorf("pooled client: %v", ccd)
	}
}

// Bypass networks saved for a device that is not connected are no failure: the
// site gets them when the device connects.
func TestOpenVPNBypassNetworksOfAnOfflineClient_Integration(t *testing.T) {
	g, db := renewalTestGateway(t)
	site := connectOVPNTestSite(t, g, "site-a", nil, nil)
	mustExec(t, db, `INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network) VALUES
		(310,'site-a','ovA','server',1194,'10.200.0.1/24')`)
	mustExec(t, db, `INSERT INTO openvpn_clients (id, interface_id, client_name) VALUES (3100, 310, 'laptop')`)
	mustExec(t, db, `INSERT INTO peer_bypass_networks (openvpn_client_id, network) VALUES (3100, '192.168.1.0/24')`)
	update := func() int {
		t.Helper()
		if err := g.triggerPeerBypassNetworkUpdate(context.Background(), ClientTypeOpenVPN, 3100); err != nil {
			t.Fatal(err)
		}
		return len(site.take("update_peer_bypass_networks"))
	}
	if n := update(); n != 0 {
		t.Errorf("offline: %d commands", n)
	}
	mustExec(t, db, `UPDATE openvpn_clients SET virtual_address='10.200.0.5' WHERE id=3100`)
	if n := update(); n != 1 {
		t.Errorf("connected: %d commands, want 1", n)
	}
}
