//go:build integration

package main

// The life of a WireGuard peer: what the console saves must also be what the
// site has, and a site that refuses must leave the record unchanged.

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/gorilla/mux"
)

func testWGKeyPair(t *testing.T) (priv, pub string) {
	t.Helper()
	k, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(k.Bytes()), base64.StdEncoding.EncodeToString(k.PublicKey().Bytes())
}

func TestWireGuardPeerLifecycle_Integration(t *testing.T) {
	g, db := newIntegrationGateway(t)
	g.connectionPool = g.dbManager.connectionPool
	g.agentKeyManager = NewAgentKeyManager(func() *sql.DB { return db }, "wg-peer-test")
	g.agents = map[string]*AgentConnection{}
	caCert, caKey := testOpenVPNCA(t)
	site := connectOVPNTestSite(t, g, "site-a", caCert, caKey)

	if _, err := db.Exec(`INSERT INTO wireguard_interfaces (id, agent_id, interface_name, interface_type, interface_role, address, listen_port, public_key) VALUES
		(300,'site-a','wgA','server','overlay_clients','10.30.0.1/22,fd00:30::1/64',51820,'ifA'),
		(301,'site-a','wgB','server','overlay_clients','10.31.0.1/24',51821,'ifB'),
		(302,'site-off','wgOff','server','overlay_clients','10.32.0.1/24',51822,'ifC')`); err != nil {
		t.Fatal(err)
	}
	privA, pubA := testWGKeyPair(t)
	_, pubB := testWGKeyPair(t)
	insert := func(id, iface int, name, pub, allowed string) {
		t.Helper()
		if _, err := db.Exec(`INSERT INTO wireguard_peers (id, interface_id, peer_name, public_key, allowed_ips, wg_interface_ip, peer_type,
			persistent_keepalive, server_networks, in_config_file, preshared_key_encrypted) VALUES ($1,$2,$3,$4,$5,$5,'client',25,'10.99.0.0/16',true,'')`,
			id, iface, name, pub, allowed); err != nil {
			t.Fatal(err)
		}
	}
	insert(1, 300, "alice", pubA, "10.30.2.5/32")
	insert(2, 300, "bob", pubB, "10.30.2.6/32")
	insert(3, 302, "carol", "offline-key", "10.32.0.5/32")
	if _, err := db.Exec(`SELECT setval(pg_get_serial_sequence('wireguard_peers','id'), 100)`); err != nil {
		t.Fatal(err)
	}

	call := func(h http.HandlerFunc, key string, id int, body string) (int, map[string]interface{}) {
		t.Helper()
		r := mux.SetURLVars(httptest.NewRequest(http.MethodPost, "/", bytes.NewBufferString(body)), map[string]string{key: strconv.Itoa(id)})
		w := httptest.NewRecorder()
		h(w, r)
		out := map[string]interface{}{}
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}
	type row struct {
		allowed, networks, server string
		keepalive                 int
		inConfig                  bool
	}
	read := func(id int) (r row) {
		t.Helper()
		if err := db.QueryRow(`SELECT allowed_ips, COALESCE(peer_networks,''), COALESCE(server_networks,''), persistent_keepalive, in_config_file
			FROM wireguard_peers WHERE id=$1`, id).Scan(&r.allowed, &r.networks, &r.server, &r.keepalive, &r.inConfig); err != nil {
			t.Fatal(err)
		}
		return r
	}

	t.Run("rename keeps everything else and does not bother the site", func(t *testing.T) {
		before := read(1)
		if code, out := call(g.HandleUpdatePeer, "id", 1, `{"peer_name":"alice2"}`); code != 200 {
			t.Fatalf("%d %v", code, out)
		}
		if after := read(1); after != before {
			t.Errorf("before %+v, after %+v", before, after)
		}
		if n := len(site.take("update_wireguard_peer")); n != 0 {
			t.Errorf("%d commands sent", n)
		}
	})

	t.Run("networks behind the peer reach the site", func(t *testing.T) {
		site.reset("")
		if code, out := call(g.HandleUpdatePeer, "id", 1, `{"allowed_ips":["10.30.2.5/32"],"peer_networks":"192.168.50.0/24","persistent_keepalive":0}`); code != 200 {
			t.Fatalf("%d %v", code, out)
		}
		sent := site.take("update_wireguard_peer")
		if len(sent) != 1 || fmt.Sprint(sent[0]["allowed_ips"]) != "[10.30.2.5/32 192.168.50.0/24]" || sent[0]["persistent_keepalive"] != float64(0) {
			t.Errorf("sent %v", sent)
		}
		if r := read(1); r.allowed != "10.30.2.5/32,192.168.50.0/24" || r.networks != "192.168.50.0/24" || r.keepalive != 0 || r.server != "10.99.0.0/16" {
			t.Errorf("stored %+v", r)
		}
	})

	t.Run("a wrong or taken address is refused", func(t *testing.T) {
		site.reset("")
		for _, body := range []string{
			`{"allowed_ips":["10.30.2.6/32"]}`,
			`{"allowed_ips":["10.77.0.5/32"]}`,
			`{"allowed_ips":["10.30.0.1/32"]}`,
			`{"peer_networks":"0.0.0.0/0"}`,
			`{"persistent_keepalive":70000}`,
		} {
			if code, out := call(g.HandleUpdatePeer, "id", 1, body); code != 400 {
				t.Errorf("%s: %d %v", body, code, out)
			}
		}
		if len(site.take("update_wireguard_peer")) != 0 {
			t.Error("a rejected change reached the site")
		}
	})

	t.Run("nothing is saved when the site refuses or is offline", func(t *testing.T) {
		site.reset("update_wireguard_peer")
		before := read(2)
		if code, _ := call(g.HandleUpdatePeer, "id", 2, `{"allowed_ips":["10.30.2.7/32"]}`); code < 400 {
			t.Errorf("refused change answered %d", code)
		}
		if after := read(2); after != before {
			t.Errorf("before %+v, after %+v", before, after)
		}
		if code, _ := call(g.HandleUpdatePeer, "id", 3, `{"persistent_keepalive":10}`); code < 400 || read(3).keepalive != 25 {
			t.Errorf("offline change answered %d, keepalive %d", code, read(3).keepalive)
		}
	})

	t.Run("bulk keepalive and delete report each peer", func(t *testing.T) {
		site.reset("")
		code, out := call(g.HandleBulkPeerOperation, "id", 300, `{"type":"update","peers":[{"id":2,"persistent_keepalive":0},{"id":3,"persistent_keepalive":0}]}`)
		if code != 200 || out["success_count"] != float64(1) || out["failure_count"] != float64(1) || read(2).keepalive != 0 || read(3).keepalive != 25 {
			t.Errorf("%d %v", code, out)
		}
		site.reset("remove_wireguard_peer")
		code, out = call(g.HandleBulkPeerOperation, "id", 300, `{"type":"remove","peers":[{"id":2}]}`)
		if code != 200 || out["failure_count"] != float64(1) {
			t.Errorf("%d %v", code, out)
		}
		var pending, active bool
		if err := db.QueryRow(`SELECT COALESCE(pending_deletion,false), is_active FROM wireguard_peers WHERE id=2`).Scan(&pending, &active); err != nil || pending || !active {
			t.Errorf("a refused deletion left pending=%v active=%v err=%v", pending, active, err)
		}
	})

	t.Run("move keeps the source while the old site refuses", func(t *testing.T) {
		site.reset("remove_wireguard_peer")
		body := `{"peer_ids":[1],"target_interface_id":301,"mode":"move","protocol":"wireguard"}`
		code, out := call(g.HandlePeerCloneMoveExecute, "id", 0, body)
		results, _ := out["results"].([]interface{})
		if code != 200 || len(results) != 1 || results[0].(map[string]interface{})["status"] != "error" {
			t.Fatalf("%d %v", code, out)
		}
		read(1) // still there
		var allowed string
		if err := db.QueryRow(`SELECT allowed_ips FROM wireguard_peers WHERE interface_id=301`).Scan(&allowed); err != nil || allowed != "10.31.0.5/32,192.168.50.0/24" {
			t.Errorf("copy has %q, %v (%v)", allowed, err, results)
		}
	})

	t.Run("an expired peer leaves the site even when not connected, and comes back", func(t *testing.T) {
		if _, err := db.Exec(`UPDATE wireguard_peers SET expires_at = NOW() - interval '1 hour', is_connected=false WHERE id=2`); err != nil {
			t.Fatal(err)
		}
		worker := &PeerExpiryWorker{gateway: g}
		site.reset("remove_wireguard_peer")
		worker.expireWireGuardPeers()
		if !read(2).inConfig {
			t.Error("recorded as removed although the site refused")
		}
		site.reset("")
		worker.expireWireGuardPeers()
		if len(site.take("remove_wireguard_peer")) != 1 || read(2).inConfig {
			t.Error("the expired peer was not removed")
		}
		if code, out := call(g.HandleUpdatePeer, "id", 2, `{"clear_expiry":true}`); code != 200 {
			t.Fatalf("%d %v", code, out)
		}
		if len(site.take("peer.add")) != 1 || !read(2).inConfig {
			t.Error("the extended peer did not come back")
		}
	})

	t.Run("a deactivated user's peer leaves the site and comes back with the user", func(t *testing.T) {
		if _, err := db.Exec(`INSERT INTO users (id, email, password_hash, role, is_active) VALUES ('leaver','leaver@example.test','x','user',false);
			UPDATE users SET is_active=false WHERE id='system';
			UPDATE wireguard_peers SET user_id='system' WHERE id=1;
			UPDATE wireguard_peers SET user_id='leaver' WHERE id=2`); err != nil {
			t.Fatal(err)
		}
		worker := &PeerExpiryWorker{gateway: g}
		site.reset("")
		worker.sweep()
		if removed := site.take("remove_wireguard_peer"); len(removed) != 1 || read(2).inConfig || !read(1).inConfig {
			t.Fatalf("removed %v, leaver on site %v, site-to-site peer on site %v", removed, read(2).inConfig, read(1).inConfig)
		}
		if code, out := call(g.HandleUpdatePeer, "id", 2, `{"persistent_keepalive":11,"clear_expiry":true}`); code != 200 || len(site.take("peer.add")) != 0 {
			t.Errorf("an edit let the peer in again: %d %v", code, out)
		}
		site.reset("")
		worker.sweep()
		if len(site.take("remove_wireguard_peer")) != 0 || len(site.take("peer.add")) != 0 {
			t.Error("the site was asked again although nothing changed")
		}

		if _, err := db.Exec(`UPDATE users SET is_active=true WHERE id='leaver'`); err != nil {
			t.Fatal(err)
		}
		site.reset("peer.add")
		worker.sweep()
		if read(2).inConfig {
			t.Error("recorded as back although the site refused")
		}
		site.reset("")
		worker.sweep()
		if added := site.take("peer.add"); len(added) != 1 || !read(2).inConfig {
			t.Errorf("the peer did not come back: %v", added)
		}
		site.reset("")
		worker.sweep()
		if len(site.take("peer.add")) != 0 {
			t.Error("the peer was added twice")
		}
	})

	t.Run("only the matching private key is accepted", func(t *testing.T) {
		if _, err := db.Exec(`UPDATE wireguard_peers SET preshared_key_encrypted='kept' WHERE id=1`); err != nil {
			t.Fatal(err)
		}
		other, _ := testWGKeyPair(t)
		if code, _ := call(g.handleImportPeerPrivateKey, "peer_id", 1, `{"private_key":"`+other+`"}`); code != 400 {
			t.Errorf("foreign key answered %d", code)
		}
		if code, out := call(g.handleImportPeerPrivateKey, "peer_id", 1, `{"private_key":"`+privA+`"}`); code != 200 {
			t.Errorf("%d %v", code, out)
		}
		var psk string
		if err := db.QueryRowContext(context.Background(), `SELECT preshared_key_encrypted FROM wireguard_peers WHERE id=1`).Scan(&psk); err != nil || psk != "kept" {
			t.Errorf("preshared key is %q, %v", psk, err)
		}
	})

	t.Run("a new peer is checked and brings its networks", func(t *testing.T) {
		g.commandTracker = NewCommandTracker(db)
		create := func(w http.ResponseWriter, r *http.Request) {
			g.HandleAddPeerToInterface(w, withClaims(r, &JWTClaims{UserID: "admin-1", Email: "admin@example.test"}))
		}
		_, pub := testWGKeyPair(t)
		site.reset("")
		for _, bad := range []string{
			`"wg_interface_ip":"10.30.2.6/32"`,
			`"wg_interface_ip":"10.55.0.4/32"`,
			`"wg_interface_ip":"10.30.2.9/32","peer_networks":"10.30.0.0/24"`,
		} {
			if code, out := call(create, "id", 300, `{"peer_name":"dora","tunnel_type":"full","public_key":"`+pub+`",`+bad+`}`); code != 400 {
				t.Errorf("%s: %d %v", bad, code, out)
			}
		}
		if code, out := call(create, "id", 300, `{"peer_name":"dora","tunnel_type":"full","public_key":"`+pub+`","wg_interface_ip":"10.30.2.9","peer_networks":"192.168.60.0/24"}`); code >= 300 {
			t.Fatalf("%d %v", code, out)
		}
		var allowed string
		if err := db.QueryRow(`SELECT allowed_ips FROM wireguard_peers WHERE peer_name='dora'`).Scan(&allowed); err != nil || !sameWGEntries(splitCommaList(allowed), []string{"10.30.2.9/32", "192.168.60.0/24"}) {
			t.Errorf("stored %q, %v", allowed, err)
		}
	})
}
