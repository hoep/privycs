package main

// Coverage for the remaining 0%-coverage functions in:
//   - agent_updates_api.go   (Gateway.broadcastUpdateEvent -- with-listeners path)
//   - connect_enrollment_api.go (Gateway.allocateNextPeerIP)
//   - interface_twin_api.go  (Gateway.finalizeTwinLink guard clauses,
//     Gateway.HandleLinkInterfaceTwin DB-unavailable / conflict / success)
//
// HandleUpdateWebSocket is intentionally NOT covered here (websocket
// upgrade handshake). finalizeTwinLink's polling loop (time.Sleep-based,
// launched via `go` at the call site) is likewise not driven end-to-end --
// only its immediate guard-clause returns are exercised, which need no
// sleep and cannot start the loop.
//
// Reuses newConnectEnrollGateway from connect_enrollment_db_test.go (same
// package) for the sqlmock-backed Gateway/dbManager wiring.

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/websocket"
)

// ============================================================================
// Gateway.broadcastUpdateEvent -- with-registered-listeners path
// ============================================================================

var gw3UpdatesUpgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

// gw3UpdatesConnPair spins up a real in-process websocket connection pair
// so broadcastUpdateEvent's per-listener WriteMessage loop can be driven
// against a genuine *websocket.Conn (safeWSConn wraps a concrete type, not
// an interface).
func gw3UpdatesConnPair(t *testing.T) (*websocket.Conn, *websocket.Conn) {
	t.Helper()

	connCh := make(chan *websocket.Conn, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := gw3UpdatesUpgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		connCh <- c
	}))
	t.Cleanup(srv.Close)

	wsURL := "ws" + strings.TrimPrefix(srv.URL, "http")
	clientConn, _, err := websocket.DefaultDialer.Dial(wsURL, nil)
	if err != nil {
		t.Fatalf("dial websocket: %v", err)
	}
	t.Cleanup(func() { _ = clientConn.Close() })

	serverConn := <-connCh
	t.Cleanup(func() { _ = serverConn.Close() })

	return serverConn, clientConn
}

func TestGw3BroadcastUpdateEvent_WithListenerDeliversMessage(t *testing.T) {
	serverConn, clientConn := gw3UpdatesConnPair(t)

	g := &Gateway{}
	g.registerUpdateListener("agent-1", "ws-1", serverConn)

	g.broadcastUpdateEvent("agent-1", map[string]interface{}{
		"type": "upgrade_output",
		"line": "installing package",
	})

	_ = clientConn.SetReadDeadline(time.Now().Add(3 * time.Second))
	_, data, err := clientConn.ReadMessage()
	if err != nil {
		t.Fatalf("expected broadcast message on client side, got error: %v", err)
	}
	if !strings.Contains(string(data), "upgrade_output") {
		t.Errorf("body = %s, want it to contain upgrade_output", data)
	}
}

// ============================================================================
// Gateway.allocateNextPeerIP
// ============================================================================

func TestGw3AllocateNextPeerIP_NoIPv4Configured_Error(t *testing.T) {
	g, _ := newConnectEnrollGateway(t)

	_, err := g.allocateNextPeerIP(context.Background(), 1, "fd00:10:100::1/64")
	if err == nil {
		t.Fatal("expected error when interface has no IPv4 address")
	}
	if !strings.Contains(err.Error(), "IPv4") {
		t.Errorf("error = %v, want it to mention IPv4", err)
	}
}

func TestGw3AllocateNextPeerIP_QueryError_Propagates(t *testing.T) {
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`SELECT allowed_ips FROM wireguard_peers`).
		WillReturnError(errors.New("db down"))

	_, err := g.allocateNextPeerIP(context.Background(), 7, "10.100.10.1/24")
	if err == nil {
		t.Fatal("expected error to propagate from ListInterfaceAllowedIPs")
	}
}

func TestGw3AllocateNextPeerIP_Happy_NoPeersYet(t *testing.T) {
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`SELECT allowed_ips FROM wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}))
	mock.ExpectQuery(`FROM agent_port_forwards`).
		WillReturnRows(sqlmock.NewRows([]string{"host"}).AddRow("10.100.10.2"))

	ip, err := g.allocateNextPeerIP(context.Background(), 7, "10.100.10.1/24")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// .2 is free, but a published service leads there.
	if ip != "10.100.10.3/32" {
		t.Errorf("ip = %q, want 10.100.10.3/32", ip)
	}
}

func TestGw3AllocateNextPeerIP_Happy_SkipsUsedIPv4AndAllocatesIPv6(t *testing.T) {
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`SELECT allowed_ips FROM wireguard_peers`).
		WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}).
			AddRow("10.100.10.2/32, fd00:10:100::2/128"))
	mock.ExpectQuery(`FROM agent_port_forwards`).
		WillReturnRows(sqlmock.NewRows([]string{"host"}))

	ip, err := g.allocateNextPeerIP(context.Background(), 7, "10.100.10.1/24,fd00:10:100::1/64")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(ip, "10.100.10.3/32") {
		t.Errorf("ip = %q, want it to contain the next free v4 host 10.100.10.3/32", ip)
	}
	if !strings.Contains(ip, "fd00:10:100::3/128") {
		t.Errorf("ip = %q, want it to contain the next free v6 host fd00:10:100::3/128", ip)
	}
}

// ============================================================================
// Gateway.finalizeTwinLink -- guard-clause fast returns (no polling loop
// / no sleep is ever entered on these paths)
// ============================================================================

func TestGw3FinalizeTwinLink_NilDBManager_NoPanic(t *testing.T) {
	g := &Gateway{}
	// Must return immediately (dbManager is nil) without entering the
	// polling loop or panicking.
	g.finalizeTwinLink("job-1", 5, "wireguard", false)
}

func TestGw3FinalizeTwinLink_NilDB_NoPanic(t *testing.T) {
	g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{}}}
	// connectionPool.currentDB is nil -> GetDB() returns nil -> immediate return.
	g.finalizeTwinLink("job-1", 5, "wireguard", false)
}

// ============================================================================
// Gateway.HandleLinkInterfaceTwin -- DB-unavailable / conflict / success
// (only the BadJSON/MissingIDs/UnknownProtocol validation branches were
// previously covered elsewhere).
// ============================================================================

func TestGw3HandleLinkInterfaceTwin_DBUnavailable_500(t *testing.T) {
	g := &Gateway{}
	body := `{"source_interface_id":1,"clone_interface_id":2,"protocol":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleLinkInterfaceTwin(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d: %s", w.Code, w.Body.String())
	}
}

func TestGw3HandleLinkInterfaceTwin_CloneAlreadyManaged_409(t *testing.T) {
	g, mock := newConnectEnrollGateway(t)
	mock.ExpectQuery(`SELECT source_interface_id, id, autosync FROM interface_twins`).
		WithArgs("wireguard", 2).
		WillReturnRows(sqlmock.NewRows([]string{"source_interface_id", "id", "autosync"}).
			AddRow(9, 3, false))

	body := `{"source_interface_id":1,"clone_interface_id":2,"protocol":"wireguard"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleLinkInterfaceTwin(w, req)

	if w.Code != http.StatusConflict {
		t.Errorf("want 409, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "already a managed clone") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestGw3HandleLinkInterfaceTwin_Success_200(t *testing.T) {
	g, mock := newConnectEnrollGateway(t)

	emptyCloneRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"source_interface_id", "id", "autosync"})
	}
	emptySourceRows := func() *sqlmock.Rows {
		return sqlmock.NewRows([]string{"clone_interface_id", "id", "autosync"})
	}

	// First twinInfoFor call (role == "clone" check): no row on either query -> "".
	mock.ExpectQuery(`SELECT source_interface_id, id, autosync FROM interface_twins`).
		WithArgs("wireguard", 2).
		WillReturnRows(emptyCloneRows())
	mock.ExpectQuery(`SELECT clone_interface_id, id, autosync FROM interface_twins`).
		WithArgs("wireguard", 2).
		WillReturnRows(emptySourceRows())

	// Second twinInfoFor call (role == "source" check): also "".
	mock.ExpectQuery(`SELECT source_interface_id, id, autosync FROM interface_twins`).
		WithArgs("wireguard", 2).
		WillReturnRows(emptyCloneRows())
	mock.ExpectQuery(`SELECT clone_interface_id, id, autosync FROM interface_twins`).
		WithArgs("wireguard", 2).
		WillReturnRows(emptySourceRows())

	mock.ExpectQuery(`INSERT INTO interface_twins`).
		WithArgs(1, 2, "wireguard", true).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))

	body := `{"source_interface_id":1,"clone_interface_id":2,"protocol":"wireguard","autosync":true}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()

	g.HandleLinkInterfaceTwin(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d: %s", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"twin_id":7`) {
		t.Errorf("body = %s, want it to contain twin_id:7", w.Body.String())
	}
}
