package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// expectClientLookups registers the three existence checks for one client id.
func expectClientLookups(mock sqlmock.Sqlmock, id, wireguard, openvpn, ipsec int) {
	for _, l := range []struct {
		table string
		count int
	}{{"wireguard_peers", wireguard}, {"openvpn_clients", openvpn}, {"ipsec_connections", ipsec}} {
		mock.ExpectQuery(`FROM ` + l.table + ` WHERE id`).WithArgs(id).
			WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(l.count))
	}
}

func TestResolveClientType(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	m := NewOverlayClientRoutingManager(gw)
	ctx := context.Background()

	// Production has 15 ids that are an OpenVPN client and an IPSec connection.
	expectClientLookups(mock, 92, 0, 1, 1)
	if _, err := m.ResolveClientType(ctx, 92, ""); !errors.Is(err, errClientTypeAmbiguous) {
		t.Fatalf("shared id without protocol: %v", err)
	}
	mock.ExpectQuery(`FROM ipsec_connections WHERE id`).WithArgs(92).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	if got, err := m.ResolveClientType(ctx, 92, "ipsec"); err != nil || got != ClientTypeIPSec {
		t.Fatalf("declared ipsec: %q %v", got, err)
	}
	expectClientLookups(mock, 7, 1, 0, 0)
	if got, err := m.ResolveClientType(ctx, 7, ""); err != nil || got != ClientTypeWireGuard {
		t.Fatalf("unique id: %q %v", got, err)
	}
	mock.ExpectQuery(`FROM openvpn_clients WHERE id`).WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	if _, err := m.ResolveClientType(ctx, 7, "openvpn"); !errors.Is(err, errClientNotFound) {
		t.Fatalf("wrong protocol: %v", err)
	}
	if _, err := m.ResolveClientType(ctx, 7, "pptp"); !errors.Is(err, errClientTypeInvalid) {
		t.Fatalf("unknown protocol: %v", err)
	}
	mock.ExpectQuery(`FROM wireguard_peers WHERE id`).WillReturnError(errors.New("db down"))
	_, err := m.ResolveClientType(ctx, 7, "")
	if err == nil || errors.Is(err, errClientNotFound) {
		t.Fatalf("a failed lookup must not read as not found: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Every request that would change a client is refused when the id is shared
// and no protocol is given; nothing is written.
func TestClientRoutingHandlers_RefuseAmbiguousID(t *testing.T) {
	for name, c := range map[string]struct {
		method, body string
		call         func(*Gateway, http.ResponseWriter, *http.Request)
	}{
		"add":         {"POST", `{"network":"10.0.0.0/24"}`, (*Gateway).HandleAddPeerBypassNetwork},
		"delete":      {"DELETE", `{"network":"10.0.0.0/24"}`, (*Gateway).HandleDeletePeerBypassNetwork},
		"batch":       {"POST", `{"networks":["10.0.0.0/24"]}`, (*Gateway).HandleAddPeerBypassNetworksBatch},
		"replace":     {"PUT", `{"networks":["10.0.0.0/24"]}`, (*Gateway).HandleReplacePeerBypassNetworks},
		"exit":        {"PUT", `{"exit_peer_id":1,"server_interface_id":2}`, (*Gateway).HandleSetPeerExit},
		"round robin": {"PUT", `{"server_interface_id":2}`, (*Gateway).HandleSetRoundRobin},
		"list":        {"GET", ``, (*Gateway).HandleListPeerBypassNetworks},
		"routing":     {"GET", ``, (*Gateway).HandleGetPeerRouting},
		"select":      {"POST", `{"client_peer_id":92,"provider_interface_id":1}`, (*Gateway).HandleSelectExit},
	} {
		t.Run(name, func(t *testing.T) {
			gw, mock := gwWithMockDB(t)
			expectClientLookups(mock, 92, 0, 1, 1)
			req := mux.SetURLVars(httptest.NewRequest(c.method, "/x", bytes.NewBufferString(c.body)), map[string]string{"peerId": "92"})
			rec := httptest.NewRecorder()
			c.call(gw, rec, req)
			if rec.Code != http.StatusConflict {
				t.Fatalf("want 409, got %d (%s)", rec.Code, rec.Body.String())
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// A device without a shield has no exits to choose from.
func TestFixedExitAndRoundRobin_NeedAShield(t *testing.T) {
	for name, call := range map[string]func(*Gateway, http.ResponseWriter, *http.Request){
		"exit": (*Gateway).HandleSetPeerExit, "round robin": (*Gateway).HandleSetRoundRobin,
	} {
		gw, mock := gwWithMockDB(t)
		mock.ExpectQuery(`FROM ipsec_connections WHERE id`).WithArgs(92).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
		mock.ExpectQuery(`FROM ipsec_connections c JOIN ipsec_interfaces`).WithArgs(92).WillReturnRows(sqlmock.NewRows([]string{"agent", "provider"}))
		req := mux.SetURLVars(httptest.NewRequest("PUT", "/x?client_protocol=ipsec",
			bytes.NewBufferString(`{"exit_peer_id":1,"server_interface_id":2}`)), map[string]string{"peerId": "92"})
		rec := httptest.NewRecorder()
		call(gw, rec, req)
		if rec.Code != http.StatusBadRequest || !bytes.Contains(rec.Body.Bytes(), []byte("not on a shield")) {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
		}
	}
}

// The location comes from the client's own table.
func TestClientLastSeen_UsesOwnProtocol(t *testing.T) {
	gw, mock := gwWithMockDB(t)
	m := NewOverlayClientRoutingManager(gw)
	mock.ExpectQuery(`FROM ipsec_connections`).WithArgs(92).
		WillReturnRows(sqlmock.NewRows([]string{"ip", "country"}).AddRow("192.0.2.9", ""))
	ip, _, err := m.clientLastSeen(context.Background(), 92, "ipsec")
	if err != nil || ip.String != "192.0.2.9" {
		t.Fatalf("%v %v", ip, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Excluded networks of a WireGuard client live in its own configuration; the
// OpenVPN update that used to run for them always failed.
func TestApplyPeerNetworkChange_WireGuardExcludedNeedsNoAgent(t *testing.T) {
	gw, _ := gwWithMockDB(t)
	if err := gw.applyPeerNetworkChange(context.Background(), ClientTypeWireGuard, 7, "excluded"); err != nil {
		t.Fatal(err)
	}
}
