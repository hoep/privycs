package main

// Coverage tests for the OpenVPN clients HTTP handlers in openvpn_clients_api.go.
//
// Each handler is driven via httptest + sqlmock; no real database, network,
// agent WebSocket, or shell command is touched. Only the self-contained
// early-return branches are exercised:
//
//   - 400 bad path parameter (strconv.Atoi fails before any DB / twin guard)
//   - 404 not found (repo returns sql.ErrNoRows)
//   - 500 DB error (no sqlmock expectation registered -> query errors)
//   - 200 empty-result happy path for the two routing trigger handlers
//
// The create/update/disconnect/regenerate success branches are deliberately NOT
// driven past their first DB lookup because they go on to dispatch synchronous
// commands to a live agent; those paths are out of scope for unit tests.
//
// Unique names: ovClientsCov* helpers, TestOVClientsCov* tests. The shared
// newHandlerCovGateway helper (handler_coverage_ipsec_openvpn_test.go) is
// reused, not redeclared.

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// sqlmockNoRows returns sql.ErrNoRows so a sqlmock WillReturnError reproduces a
// repository "not found" result, mapping to the handler's documented 404 branch.
func sqlmockNoRows() error { return sql.ErrNoRows }

// ovClientsCovColumns mirrors the 9-column SELECT used by both routing-trigger
// repository queries; only the column names matter for an empty rows result.
var ovClientsCovColumns = []string{
	"client_id", "common_name", "real_address", "virtual_address",
	"interface_name", "agent_id", "overlay_routing_policy",
	"overlay_provider_interface_id", "overlay_provider_vpn_type",
}

// ===========================================================================
// HandleGetOpenVPNClients -- list, DB error 500
// ===========================================================================

func TestOVClientsCovGetClients_DBError_500(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	// No expectation registered: the COUNT query inside GetAll fails -> 500.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/clients", nil)
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClients(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetOpenVPNClient -- bad ID 400, not found 404, DB error 500
// ===========================================================================

func TestOVClientsCovGetClient_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovGetClient_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	// scanClient returns sql.ErrNoRows unwrapped -> handler maps to 404.
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmockNoRows())

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/clients/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClient(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovGetClient_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/clients/9", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNClient(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetOpenVPNInterfaceClients -- bad ID 400, DB error 500
// ===========================================================================

func TestOVClientsCovInterfaceClients_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceClients(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovInterfaceClients_DBError_500(t *testing.T) {
	g, _ := newHandlerCovGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/3/clients", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "3"})
	w := httptest.NewRecorder()
	g.HandleGetOpenVPNInterfaceClients(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteOpenVPNClient -- bad ID 400 (short-circuits before twin guard)
// ===========================================================================

func TestOVClientsCovDelete_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	w := httptest.NewRecorder()
	g.HandleDeleteOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDisconnectOpenVPNClient -- bad ID 400, not found 404
// ===========================================================================

func TestOVClientsCovDisconnect_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()
	g.HandleDisconnectOpenVPNClient(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovDisconnect_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmockNoRows())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/clients/4/disconnect", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	g.HandleDisconnectOpenVPNClient(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRegenerateOpenVPNClientCert -- bad ID 400, not found 404
// ===========================================================================

func TestOVClientsCovRegenerate_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "??"})
	w := httptest.NewRecorder()
	g.HandleRegenerateOpenVPNClientCert(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovRegenerate_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmockNoRows())

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/clients/8/regenerate-cert", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "8"})
	w := httptest.NewRecorder()
	g.HandleRegenerateOpenVPNClientCert(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleTriggerMissingOpenVPNRouting -- empty result 200, DB error 500
// ===========================================================================

func TestOVClientsCovTriggerMissing_Empty_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnRows(sqlmock.NewRows(ovClientsCovColumns)) // zero rows -> no agent dispatch

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/routing/trigger-missing", nil)
	w := httptest.NewRecorder()
	g.HandleTriggerMissingOpenVPNRouting(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovTriggerMissing_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/routing/trigger-missing", nil)
	w := httptest.NewRecorder()
	g.HandleTriggerMissingOpenVPNRouting(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleRepairEmptyOpenVPNRouting -- empty result 200, DB error 500
// ===========================================================================

func TestOVClientsCovRepairEmpty_Empty_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnRows(sqlmock.NewRows(ovClientsCovColumns))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/routing/repair-empty", nil)
	w := httptest.NewRecorder()
	g.HandleRepairEmptyOpenVPNRouting(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestOVClientsCovRepairEmpty_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM openvpn_clients`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/routing/repair-empty", nil)
	w := httptest.NewRecorder()
	g.HandleRepairEmptyOpenVPNRouting(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}
