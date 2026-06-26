package main

// Coverage tests for previously-untested IPSec overlay HTTP handlers in
// ipsec_overlay_api.go. All tests drive the handlers via httptest + sqlmock;
// no real database or network is touched. Each handler is exercised on its
// reachable error branches (400 bad param / bad body / validation, 404 not
// found, 500 DB error) plus a happy-path list where it can be reached without
// a live agent WebSocket.
//
// Helpers are prefixed ipovCov to avoid collisions with other coverage tests
// in package main. The shared Gateway is built via newHandlerCovGateway from
// handler_coverage_ipsec_openvpn_test.go (same package).

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// ipovCovProviderColumns mirrors the 19-column SELECT in
// ListOverlayProvidersRows / GetOverlayProviderByIDRow.
var ipovCovProviderColumns = []string{
	"id", "agent_id", "name", "provider_type", "description", "auth_method",
	"username_encrypted", "password_encrypted", "psk_encrypted",
	"certificate_encrypted", "private_key_encrypted", "ca_certificate",
	"ike_proposals", "esp_proposals", "enabled", "created_at", "updated_at",
	"exit_count", "active_exit_count",
}

// ipovCovExitColumns mirrors the 23-column SELECT in
// ListOverlayExitsRows / GetOverlayExitByIDRow.
var ipovCovExitColumns = []string{
	"id", "provider_id", "exit_name", "server_hostname", "server_port",
	"country_code", "city", "remote_id", "local_ts", "remote_ts",
	"weight", "is_active", "health_status", "latency_ms",
	"last_health_check", "last_connected_at",
	"network_namespace", "veth_host_ip", "veth_ns_ip",
	"created_at", "updated_at",
	"provider_name", "agent_id",
}

// ===========================================================================
// HandleGetIPSecOverlayProviders -- list
// ===========================================================================

func TestIpovCovHandleGetIPSecOverlayProviders_Empty_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_overlay_providers`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WillReturnRows(sqlmock.NewRows(ipovCovProviderColumns))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/providers", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIpovCovHandleGetIPSecOverlayProviders_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_overlay_providers`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/providers?limit=50&offset=5", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProviders(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetIPSecOverlayProvider -- single
// ===========================================================================

func TestIpovCovHandleGetIPSecOverlayProvider_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleGetIPSecOverlayProvider_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/providers/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProvider(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpovCovHandleGetIPSecOverlayProvider_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(7).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/providers/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayProvider(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleCreateIPSecOverlayProvider -- validation + agent-not-found branches
// ===========================================================================

func TestIpovCovHandleCreateIPSecOverlayProvider_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{bad`))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleCreateIPSecOverlayProvider_Validation_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Empty body passes JSON decode but fails required-field validation.
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleCreateIPSecOverlayProvider_AgentNotConnected_404(t *testing.T) {
	t.Parallel()
	// Valid request fields but the agent is not in the (empty) agents map.
	g := &Gateway{agents: map[string]*AgentConnection{}}
	body := `{"agent_id":"agent-1","name":"prov","provider_type":"nordvpn","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleUpdateIPSecOverlayProvider -- bad id + not found
// ===========================================================================

func TestIpovCovHandleUpdateIPSecOverlayProvider_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleUpdateIPSecOverlayProvider_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{"name":"x"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleUpdateIPSecOverlayProvider(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteIPSecOverlayProvider -- bad id + not found
// ===========================================================================

func TestIpovCovHandleDeleteIPSecOverlayProvider_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayProvider(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleDeleteIPSecOverlayProvider_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayProvider(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetIPSecOverlayExits -- list
// ===========================================================================

func TestIpovCovHandleGetIPSecOverlayExits_Empty_200(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WillReturnRows(sqlmock.NewRows(ipovCovExitColumns))

	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/overlay/exits?provider_id=2&country_code=US&is_active=true&health_status=healthy", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExits(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d body=%s", w.Code, w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet expectations: %v", err)
	}
}

func TestIpovCovHandleGetIPSecOverlayExits_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_overlay_exits`).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/exits", nil)
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExits(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleGetIPSecOverlayExit -- single
// ===========================================================================

func TestIpovCovHandleGetIPSecOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleGetIPSecOverlayExit_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/exits/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExit(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpovCovHandleGetIPSecOverlayExit_DBError_500(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(7).
		WillReturnError(sqlmock.ErrCancelled)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/overlay/exits/7", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleGetIPSecOverlayExit(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleCreateIPSecOverlayExit -- validation + provider-not-found branches
// ===========================================================================

func TestIpovCovHandleCreateIPSecOverlayExit_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{bad`))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleCreateIPSecOverlayExit_Validation_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleCreateIPSecOverlayExit_ProviderNotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(3).
		WillReturnError(sql.ErrNoRows)

	body := `{"provider_id":3,"exit_name":"us-1","server_hostname":"us1.example.com"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteIPSecOverlayExit -- bad id + not found
// ===========================================================================

func TestIpovCovHandleDeleteIPSecOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleDeleteIPSecOverlayExit_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleDeleteIPSecOverlayExit(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleConnectIPSecOverlayExit / HandleDisconnectIPSecOverlayExit
// -- bad id + not found
// ===========================================================================

func TestIpovCovHandleConnectIPSecOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleConnectIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleConnectIPSecOverlayExit_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleConnectIPSecOverlayExit(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestIpovCovHandleDisconnectIPSecOverlayExit_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDisconnectIPSecOverlayExit(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

func TestIpovCovHandleDisconnectIPSecOverlayExit_NotFound_404(t *testing.T) {
	g, mock := newHandlerCovGateway(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits e`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleDisconnectIPSecOverlayExit(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d body=%s", w.Code, w.Body.String())
	}
}
