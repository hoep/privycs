//go:build integration

package main

// The life of a device enrolled with privycs-connect: one token gives it a
// client per protocol, and all of them live and end together.

import (
	"bytes"
	"context"
	"crypto/x509"
	"database/sql"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestConnectDeviceLifecycle_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "connect-device-test")
	g.unifiedVPNRepo = NewUnifiedVPNRepository(db)
	g.commandTracker = NewCommandTracker(db)
	g.agents = map[string]*AgentConnection{}
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-c", caCert, caKey)

	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatal(err)
		}
	}
	count := func(q string, args ...interface{}) (n int) {
		t.Helper()
		if err := db.QueryRow(q, args...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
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

	keyDER, err := x509.MarshalECPrivateKey(caKey)
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := g.agentKeyManager.EncryptKey(string(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})))
	if err != nil {
		t.Fatal(err)
	}
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname, public_fqdn, public_ipv4) VALUES ('site-c','site-c','','192.0.2.10')`)
	exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, listen_port, public_key, obfuscation_enabled) VALUES
		(500,'site-c','wg0','server','server','10.50.0.1/24, fd00:50::1/64',51820,'SERVER-PUB',false),
		(501,'site-c','awg0','server','server','10.51.0.1/24',51821,'SERVER-PUB2',true)`)
	exec(`INSERT INTO openvpn_certificate_authorities (id, name, agent_id, ca_cert, ca_key_encrypted, common_name) VALUES (60,'ca','site-c',$1,$2,'ca')`,
		string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caCert.Raw})), sealed)
	exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role, listen_port, server_network, ca_id, status) VALUES (510,'site-c','ovC','server',1194,'10.52.0.0/24',60,'active')`)
	if code, out := call(g.HandleCreateIPSecCA, 0, `{"agent_id":"site-c","name":"ca1","common_name":"CA 1"}`); code != 201 {
		t.Fatalf("CA: %d %v", code, out)
	}
	exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_type, interface_role, auth_method, local_id, rekey_time, ike_proposals, esp_proposals, ca_id, status)
		SELECT 520, 'site-c', 'ipsC', 'server', 'server', 'pubkey', 'vpn.example.org', 14400, '{aes256-sha256-ecp256}', '{aes256-sha256}', MAX(id), 'active' FROM ipsec_certificate_authorities`)
	exec(`INSERT INTO users (id, email, is_active) VALUES ('u-connect','connect-owner@example.org',true)`)

	for body, want := range map[string]string{
		`{"label":"x","interface_id":501}`:                                                  "AmneziaWG",
		`{"label":"x","interface_id":999}`:                                                  "Unknown interface",
		`{"label":"x","interface_id":500,"tunnel_type":"split"}`:                            "at least one network",
		`{"label":"x","interface_id":500,"tunnel_type":"split","server_networks":"office"}`: "office",
	} {
		if code, out := call(g.HandleCreateConnectEnrollmentToken, 0, body); code != 400 || !strings.Contains(fmt.Sprint(out["message"]), want) {
			t.Errorf("%s: %d %v", body, code, out)
		}
	}
	code, tok := call(g.HandleCreateConnectEnrollmentToken, 0, `{"label":"laptops","interface_id":500,"max_uses":3,
		"tunnel_type":"split","server_networks":"10.60.0.0/16","dns_override":"10.60.0.53","user_id":"u-connect"}`)
	if code != 201 {
		t.Fatalf("token: %d %v", code, tok)
	}
	tokenID := int(tok["id"].(float64))
	enroll := func() (int, map[string]interface{}) {
		t.Helper()
		return call(g.HandleConnectEnrollV2, 0, fmt.Sprintf(`{"token":%q,"hostname":"laptop","os":"linux","arch":"amd64"}`, tok["token"]))
	}
	used := func() int { return count(`SELECT use_count FROM connect_enrollment_tokens WHERE id=$1`, tokenID) }
	clients := func(peerID int) int {
		return count(`SELECT (SELECT COUNT(*) FROM openvpn_clients WHERE connect_peer_id=$1)+(SELECT COUNT(*) FROM ipsec_connections WHERE connect_peer_id=$1)`, peerID)
	}

	t.Run("a failed enrollment leaves nothing behind", func(t *testing.T) {
		site.reset("openvpn_create_client")
		if code, out := enroll(); code < 400 || fmt.Sprint(out["error"]) == "" {
			t.Fatalf("%d %v", code, out)
		}
		if used() != 0 {
			t.Error("the token lost a use")
		}
		if n := count(`SELECT (SELECT COUNT(*) FROM openvpn_clients)+(SELECT COUNT(*) FROM ipsec_connections)`); n != 0 {
			t.Errorf("%d clients left", n)
		}
		if n := count(`SELECT COUNT(*) FROM wireguard_peers WHERE interface_id=500 AND NOT COALESCE(pending_deletion,false)`); n != 0 {
			t.Errorf("%d peers left", n)
		}
		if len(site.take("peer.add")) != 1 {
			t.Error("the peer was not on the site")
		}
		exec(`DELETE FROM wireguard_peers WHERE interface_id=500`) // the site's answer to peer.remove
	})

	site.reset("")
	code, first := enroll()
	if code != 201 {
		t.Fatalf("%d %v", code, first)
	}
	peerID := int(first["peer_id"].(float64))

	t.Run("every protocol gets a complete configuration", func(t *testing.T) {
		wg := first["wireguard"].(map[string]interface{})
		iface, peer := wg["interface"].(map[string]interface{}), wg["peer"].(map[string]interface{})
		if !strings.Contains(fmt.Sprint(iface["address"]), "10.50.0.") || !strings.Contains(fmt.Sprint(iface["address"]), "fd00:50::") ||
			fmt.Sprint(iface["dns"]) != "10.60.0.53" || peer["allowed_ips"] != "10.60.0.0/16" {
			t.Errorf("WireGuard: address %v, dns %v, allowed %v", iface["address"], iface["dns"], peer["allowed_ips"])
		}
		ovpn, _ := first["openvpn"].(map[string]interface{})
		if !strings.Contains(fmt.Sprint(ovpn["config_file"]), "<cert>") {
			t.Error("the OpenVPN profile has no certificate")
		}
		ips, _ := first["ipsec"].(map[string]interface{})
		if ips["remote_ts"] != "10.60.0.0/16" || ips["client_cert_pem"] == "" || ips["client_key_pem"] == "" || ips["ca_cert_pem"] == "" {
			t.Errorf("IPSec: remote_ts %v, cert %v", ips["remote_ts"], ips["client_cert_pem"] != "")
		}
		if ips["remote_address"] != "192.0.2.10" || !strings.HasPrefix(fmt.Sprint(ovpn["endpoint"]), "192.0.2.10") {
			t.Errorf("server address: IPSec %v, OpenVPN %v", ips["remote_address"], ovpn["endpoint"])
		}
		if clients(peerID) != 2 || used() != 1 {
			t.Errorf("%d clients, %d uses", clients(peerID), used())
		}
		if n := count(`SELECT COUNT(*) FROM openvpn_clients WHERE connect_peer_id=$1 AND user_id='u-connect'`, peerID); n != 1 {
			t.Error("the OpenVPN client has no owner")
		}
	})

	t.Run("a second device with the same hostname gets its own clients", func(t *testing.T) {
		code, second := enroll()
		if code != 201 {
			t.Fatalf("%d %v", code, second)
		}
		id := int(second["peer_id"].(float64))
		var name string
		if err := db.QueryRow(`SELECT peer_name FROM wireguard_peers WHERE id=$1`, id).Scan(&name); err != nil || name != "connect-laptop-2" {
			t.Errorf("name %q %v", name, err)
		}
		if clients(id) != 2 || clients(peerID) != 2 {
			t.Errorf("clients %d and %d", clients(peerID), clients(id))
		}
	})

	t.Run("the clients follow the end of access of the peer", func(t *testing.T) {
		exec(`UPDATE wireguard_peers SET expires_at = NOW() + INTERVAL '1 day' WHERE id=$1`, peerID)
		if err := g.syncConnectDeviceClients(context.Background(), peerID); err != nil {
			t.Fatal(err)
		}
		if n := count(`SELECT (SELECT COUNT(*) FROM openvpn_clients WHERE connect_peer_id=$1 AND expires_at IS NOT NULL)+(SELECT COUNT(*) FROM ipsec_connections WHERE connect_peer_id=$1 AND expires_at IS NOT NULL)`, peerID); n != 2 {
			t.Errorf("%d of 2 clients end", n)
		}
	})

	t.Run("deleting the token keeps the devices", func(t *testing.T) {
		r := mux.SetURLVars(httptest.NewRequest(http.MethodDelete, "/?permanent=true", nil), map[string]string{"id": strconv.Itoa(tokenID)})
		w := httptest.NewRecorder()
		if g.HandleRevokeConnectEnrollmentToken(w, r); w.Code != http.StatusNoContent {
			t.Fatalf("%d %s", w.Code, w.Body.String())
		}
		if count(`SELECT COUNT(*) FROM connect_client_credentials WHERE peer_id=$1`, peerID) != 1 {
			t.Error("the device lost its credentials")
		}
	})

	t.Run("deleting the peer ends every access of the device", func(t *testing.T) {
		site.reset("")
		if code, out := call(g.HandleDeletePeer, peerID, ""); code != 200 {
			t.Fatalf("%d %v", code, out)
		}
		if clients(peerID) != 0 {
			t.Errorf("%d clients left", clients(peerID))
		}
		if len(site.take("ipsec_load_crl")) == 0 {
			t.Error("the site still accepts the IPSec certificate")
		}
		var crl string
		if err := db.QueryRow(`SELECT COALESCE(crl,'') FROM openvpn_certificate_authorities WHERE id=60`).Scan(&crl); err != nil || crl == "" ||
			len(crlSerials(parseTestCRL(t, crl))) != 1 {
			t.Errorf("the OpenVPN certificate is not revoked: %v", err)
		}
	})
}
