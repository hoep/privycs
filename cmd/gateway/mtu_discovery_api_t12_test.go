package main

// Coverage tests for mtu_discovery_api.go (HandleMTUDiscoveryStart agent
// dispatch branches + HandleMTUDiscoveryInterfaces). Prefix: TestT12MTU.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// t12MTUNewGateway builds a Gateway whose connectionPool resolves to a
// sqlmock-backed *sql.DB, with an empty agents map.
func t12MTUNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// ===========================================================================
// HandleMTUDiscoveryStart
// ===========================================================================

func TestT12MTUDiscoveryStart_AgentOffline_503(t *testing.T) {
	t.Parallel()
	g, _ := t12MTUNewGateway(t)

	body := `{"targets":[{"id":"1","name":"peer1","target_ip":"10.0.0.1"}]}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryStart(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12MTUDiscoveryStart_SendCommandError_503(t *testing.T) {
	t.Parallel()
	g, _ := t12MTUNewGateway(t)
	// Agent present but its commandChannel is nil -> SendCommand returns
	// ErrCommandTimeout immediately.
	g.agents["agent-1"] = &AgentConnection{ID: "agent-1"}

	body := `{"targets":[{"id":"1","name":"peer1","target_ip":"10.0.0.1"}]}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryStart(w, req)

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("want 503, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleMTUDiscoveryInterfaces
// ===========================================================================

func TestT12MTUDiscoveryInterfaces_WGQueryError_500(t *testing.T) {
	t.Parallel()
	g, mock := t12MTUNewGateway(t)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryInterfaces(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestT12MTUDiscoveryInterfaces_AllEmpty_200(t *testing.T) {
	t.Parallel()
	g, mock := t12MTUNewGateway(t)

	wgCols := []string{"id", "interface_name", "address", "mtu", "interface_role",
		"peer_id", "peer_name", "allowed_ips", "is_connected", "endpoint", "last_handshake"}
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnRows(sqlmock.NewRows(wgCols))

	ovpnCols := []string{"id", "interface_name", "interface_role", "device_type",
		"client_id", "client_name", "assigned_ip", "is_connected"}
	mock.ExpectQuery(`FROM openvpn_interfaces`).WillReturnRows(sqlmock.NewRows(ovpnCols))

	ipsecCols := []string{"id", "interface_name", "interface_role",
		"conn_id", "connection_name", "virtual_ip", "is_connected", "remote_address"}
	mock.ExpectQuery(`FROM ipsec_interfaces`).WillReturnRows(sqlmock.NewRows(ipsecCols))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"interfaces":[]`) {
		t.Errorf("expected empty interfaces list, got %s", w.Body.String())
	}
}

// TestT12MTUDiscoveryInterfaces_WGRowsWithPeers exercises the WireGuard
// interface/peer grouping loop across several branches: a host-IP peer, a
// subnet peer (gateway-candidate derivation), an overlay_providers peer
// (forced ping to 1.1.1.1 + namespace), and an overlay_clients peer relying
// on the endpoint fallback (client_mtu 1340). OpenVPN/IPSec queries are left
// unmocked -- since order-mode sqlmock has no expectations left for them,
// they fail and are silently skipped by the handler (err != nil branch).
func TestT12MTUDiscoveryInterfaces_WGRowsWithPeers_200(t *testing.T) {
	t.Parallel()
	g, mock := t12MTUNewGateway(t)

	wgCols := []string{"id", "interface_name", "address", "mtu", "interface_role",
		"peer_id", "peer_name", "allowed_ips", "is_connected", "endpoint", "last_handshake"}
	now := time.Now()
	rows := sqlmock.NewRows(wgCols).
		AddRow(1, "wg0", "10.0.0.1", 1420, "normal", 1, "peer1", "10.0.0.5/32", true, "1.2.3.4:51820", now).
		AddRow(1, "wg0", "10.0.0.1", 1420, "normal", 2, "peer2", "10.0.1.0/24", false, nil, nil).
		AddRow(2, "wg1", "10.0.2.1", 1420, "overlay_providers", 3, "peer3", nil, true, "1.2.3.4:51820", nil).
		AddRow(3, "wg2", "10.0.3.1", 1420, "overlay_clients", 4, "peer4", nil, false, "5.6.7.8:51820", nil)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnRows(rows)

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleMTUDiscoveryInterfaces(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"name":"wg0"`) || !strings.Contains(body, `"name":"wg2"`) {
		t.Errorf("expected wg0/wg2 groups, got %s", body)
	}
	if !strings.Contains(body, `"client_mtu":1340`) {
		t.Errorf("expected overlay_clients client_mtu 1340, got %s", body)
	}
	if !strings.Contains(body, `"ping_target":"1.1.1.1"`) {
		t.Errorf("expected overlay_providers ping_target 1.1.1.1, got %s", body)
	}
	if !strings.Contains(body, `"namespace":"ns-peer3"`) {
		t.Errorf("expected overlay_providers namespace, got %s", body)
	}
}
