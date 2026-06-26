package main

// Coverage tests for previously-untested NAT-traversal / STUN-TURN / TCP-tunnel
// HTTP handlers in nat_traversal_api.go. Every test drives a handler through
// httptest + sqlmock; no real database, network, TURN server, or agent
// WebSocket is touched. The agents map is empty, so the WebSocket-push helpers
// (pushTCPTunnelConfigToAgent / pushTCPTunnelsToAgent) return early without
// sending any command. natTraversalServer is nil, so its guarded branches are
// skipped. Each handler is exercised on its reachable happy path plus its easy
// error branches (400 invalid body / range, 404 not found, 500 DB error).
//
// The shared Gateway is built via newHandlerCovGateway (handler_coverage_ipsec_
// openvpn_test.go, same package). Helpers/tests are prefixed ntCov to avoid
// clashes with other coverage tests in package main.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ntCovConfigColumns mirrors the SELECT in GetNATTraversalConfig.
var ntCovConfigColumns = []string{
	"id", "stun_enabled", "stun_port",
	"turn_enabled", "turn_relay_port_min", "turn_relay_port_max",
	"turn_tls_enabled", "turn_tls_port",
	"turn_external_ip", "turn_realm",
	"turn_max_relay_bandwidth_mbps", "turn_max_allocations",
	"turn_credential_ttl_seconds", "turn_shared_secret",
	"created_at", "updated_at",
}

// ntCovTunnelColumns mirrors GetTCPTunnels.
var ntCovTunnelColumns = []string{
	"id", "agent_id", "interface_id", "interface_name", "tcp_port",
	"wg_port", "enabled", "created_at", "updated_at",
}

func ntCovMuxReq(method, target string, body []byte, vars map[string]string) *http.Request {
	var r *http.Request
	if body == nil {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, bytes.NewBuffer(body))
	}
	return mux.SetURLVars(r, vars)
}

// ===========================================================================
// HandleGetNATTraversalConfig
// ===========================================================================

func TestNtCovGetConfig_NoRowDefaults200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_config`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nat-traversal/config", nil)
	w := httptest.NewRecorder()
	g.HandleGetNATTraversalConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestNtCovGetConfig_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_config`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nat-traversal/config", nil)
	w := httptest.NewRecorder()
	g.HandleGetNATTraversalConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// HandleUpdateNATTraversalConfig -- validation branches only (no DB)
// ===========================================================================

func TestNtCovUpdateConfig_BadJSON400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/nat-traversal/config",
		bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestNtCovUpdateConfig_BadSTUNPort400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/nat-traversal/config",
		bytes.NewBufferString(`{"stun_port":99999}`))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestNtCovUpdateConfig_RelayPortRange400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/nat-traversal/config",
		bytes.NewBufferString(`{"turn_relay_port_min":60000,"turn_relay_port_max":50000}`))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestNtCovUpdateConfig_MaxAllocations400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/nat-traversal/config",
		bytes.NewBufferString(`{"turn_max_allocations":0}`))
	w := httptest.NewRecorder()
	g.HandleUpdateNATTraversalConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetNATTraversalStatus
// ===========================================================================

func TestNtCovGetStatus_OK200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// 1) config load (defaults via ErrNoRows), 2) session stats aggregate
	mock.ExpectQuery(`FROM nat_traversal_config`).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`FROM nat_traversal_sessions`).
		WillReturnRows(sqlmock.NewRows([]string{"count", "sum"}).AddRow(0, 0))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nat-traversal/status", nil)
	w := httptest.NewRecorder()
	g.HandleGetNATTraversalStatus(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestNtCovGetStatus_ConfigError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_config`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nat-traversal/status", nil)
	w := httptest.NewRecorder()
	g.HandleGetNATTraversalStatus(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// HandleGenerateTURNCredential -- validation branches only (no DB)
// ===========================================================================

func TestNtCovGenerateCredential_BadJSON400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nat-traversal/credentials",
		bytes.NewBufferString("{bad"))
	w := httptest.NewRecorder()
	g.HandleGenerateTURNCredential(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestNtCovGenerateCredential_MissingAgentID400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/nat-traversal/credentials",
		bytes.NewBufferString(`{"agent_id":""}`))
	w := httptest.NewRecorder()
	g.HandleGenerateTURNCredential(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetNATTraversalSessions
// ===========================================================================

func TestNtCovGetSessions_Empty200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_sessions`).
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "credential_id", "agent_id", "client_ip", "client_port",
			"relay_ip", "relay_port", "peer_ip", "peer_port",
			"protocol", "nat_type", "connection_method",
			"bytes_relayed_rx", "bytes_relayed_tx", "started_at", "ended_at",
		}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nat-traversal/sessions", nil)
	w := httptest.NewRecorder()
	g.HandleGetNATTraversalSessions(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestNtCovGetSessions_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_sessions`).
		WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/nat-traversal/sessions", nil)
	w := httptest.NewRecorder()
	g.HandleGetNATTraversalSessions(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// HandleDeleteNATTraversalSession
// ===========================================================================

func TestNtCovDeleteSession_BadID400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := ntCovMuxReq(http.MethodDelete, "/api/v1/nat-traversal/sessions/abc", nil,
		map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteNATTraversalSession(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestNtCovDeleteSession_NotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectExec(`UPDATE nat_traversal_sessions SET ended_at`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 0))

	req := ntCovMuxReq(http.MethodDelete, "/api/v1/nat-traversal/sessions/9", nil,
		map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeleteNATTraversalSession(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetAgentTCPTunnelConfig
// ===========================================================================

func TestNtCovGetAgentTCPConfig_DefaultNoRow200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_agent_config`).
		WithArgs("agent-1").
		WillReturnError(sql.ErrNoRows)

	req := ntCovMuxReq(http.MethodGet, "/api/v1/agents/agent-1/tcp-tunnel", nil,
		map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleGetAgentTCPTunnelConfig(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestNtCovGetAgentTCPConfig_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM nat_traversal_agent_config`).
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	req := ntCovMuxReq(http.MethodGet, "/api/v1/agents/agent-1/tcp-tunnel", nil,
		map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleGetAgentTCPTunnelConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// HandleUpdateAgentTCPTunnelConfig
// ===========================================================================

func TestNtCovUpdateAgentTCPConfig_BadJSON400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := ntCovMuxReq(http.MethodPut, "/api/v1/agents/agent-1/tcp-tunnel",
		[]byte("{bad"), map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleUpdateAgentTCPTunnelConfig(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestNtCovUpdateAgentTCPConfig_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// upsert exec fails -> 500
	mock.ExpectExec(`INSERT INTO nat_traversal_agent_config`).
		WillReturnError(errors.New("boom"))

	req := ntCovMuxReq(http.MethodPut, "/api/v1/agents/agent-1/tcp-tunnel",
		[]byte(`{"tcp_tunnel_enabled":true,"tcp_tunnel_port":8443}`),
		map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleUpdateAgentTCPTunnelConfig(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetTCPTunnels
// ===========================================================================

func TestNtCovGetTCPTunnels_Empty200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM tcp_tunnels`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows(ntCovTunnelColumns))

	req := ntCovMuxReq(http.MethodGet, "/api/v1/agents/agent-1/tcp-tunnels", nil,
		map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleGetTCPTunnels(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestNtCovGetTCPTunnels_DBError500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM tcp_tunnels`).
		WithArgs("agent-1").
		WillReturnError(errors.New("boom"))

	req := ntCovMuxReq(http.MethodGet, "/api/v1/agents/agent-1/tcp-tunnels", nil,
		map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleGetTCPTunnels(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// ===========================================================================
// HandleCreateTCPTunnel -- validation branches (no DB) + interface-not-found
// ===========================================================================

func TestNtCovCreateTCPTunnel_BadJSON400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := ntCovMuxReq(http.MethodPost, "/api/v1/agents/agent-1/tcp-tunnels",
		[]byte("{bad"), map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateTCPTunnel(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestNtCovCreateTCPTunnel_MissingInterfaceID400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := ntCovMuxReq(http.MethodPost, "/api/v1/agents/agent-1/tcp-tunnels",
		[]byte(`{"interface_id":0}`), map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateTCPTunnel(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestNtCovCreateTCPTunnel_InterfaceNotFound404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// GetInterfaceNameAndPort lookup fails -> 404
	mock.ExpectQuery(`(?i)wireguard_interfaces|interfaces`).
		WillReturnError(sql.ErrNoRows)

	req := ntCovMuxReq(http.MethodPost, "/api/v1/agents/agent-1/tcp-tunnels",
		[]byte(`{"interface_id":5}`), map[string]string{"agent_id": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleCreateTCPTunnel(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateTCPTunnel -- validation branches only (no DB)
// ===========================================================================

func TestNtCovUpdateTCPTunnel_BadJSON400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := ntCovMuxReq(http.MethodPut, "/api/v1/tcp-tunnels/1",
		[]byte("{bad"), map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateTCPTunnel(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestNtCovUpdateTCPTunnel_BadPort400(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := ntCovMuxReq(http.MethodPut, "/api/v1/tcp-tunnels/1",
		[]byte(`{"tcp_port":99999}`), map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateTCPTunnel(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}
