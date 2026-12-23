//go:build integration

package main

import (
	"bytes"
	"context"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// An IPSec connection and an OpenVPN client with the same number: the exit
// routing dialog of the IPSec connection must read and change only that one.
func TestSharedClientID_KeepsProtocolsApart(t *testing.T) {
	gw, db := newIntegrationGateway(t)
	exec := func(q string, args ...interface{}) {
		t.Helper()
		if _, err := db.Exec(q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	exec(`INSERT INTO agent_configurations (agent_id, agent_hostname) VALUES ('site-a','a'),('site-b','b')`)
	exec(`INSERT INTO openvpn_interfaces (id, agent_id, interface_name, interface_role) VALUES (20,'site-a','ovnA','overlay_clients')`)
	exec(`INSERT INTO openvpn_clients (id, interface_id, client_name) VALUES (92,20,'someone-else')`)
	exec(`INSERT INTO ipsec_interfaces (id, agent_id, interface_name, interface_role) VALUES (30,'site-b','ipsB','overlay_clients')`)
	exec(`INSERT INTO ipsec_connections (id, interface_id, connection_name) VALUES (92,30,'mine')`)
	exec(`INSERT INTO peer_bypass_networks (openvpn_client_id, network, network_type, enabled) VALUES (92,'10.1.0.0/24','bypass',true)`)
	exec(`INSERT INTO ipsec_bypass_networks (connection_id, network, network_type, enabled) VALUES (92,'10.2.0.0/24','bypass',true)`)

	m := NewOverlayClientRoutingManager(gw)
	for typ, want := range map[ClientType]string{ClientTypeIPSec: "10.2.0.0/24", ClientTypeOpenVPN: "10.1.0.0/24"} {
		got, err := m.GetPeerBypassNetworks(context.Background(), typ, 92)
		if err != nil || len(got) != 1 || got[0].Network != want {
			t.Fatalf("%s: %v %v, want %s", typ, got, err, want)
		}
	}

	put := func(query string) *httptest.ResponseRecorder {
		req := mux.SetURLVars(httptest.NewRequest("PUT", "/x"+query, bytes.NewBufferString(`{"networks":["10.3.0.0/24"]}`)), map[string]string{"peerId": "92"})
		rec := httptest.NewRecorder()
		gw.HandleReplacePeerBypassNetworks(rec, req)
		return rec
	}
	count := func(q string) (n int) {
		t.Helper()
		if err := db.QueryRow(q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	if rec := put(""); rec.Code != 409 {
		t.Fatalf("without protocol: %d %s", rec.Code, rec.Body.String())
	}
	if rec := put("?client_protocol=ipsec"); rec.Code != 200 {
		t.Fatalf("ipsec: %d %s", rec.Code, rec.Body.String())
	}
	if n := count(`SELECT count(*) FROM ipsec_bypass_networks WHERE connection_id=92 AND network='10.3.0.0/24'`); n != 1 {
		t.Fatal("the IPSec connection was not changed")
	}
	if n := count(`SELECT count(*) FROM peer_bypass_networks WHERE openvpn_client_id=92 AND network='10.1.0.0/24'`); n != 1 {
		t.Fatal("the OpenVPN client with the same number was changed")
	}
}
