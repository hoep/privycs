package main

// Handler-level coverage tests for previously-untested shield-provider link
// HTTP handlers and helpers in shield_provider_link_api.go. These targets were
// at 0% (or very low) statement coverage:
//
//   - HandleCreateShieldProviderLink (bad-body 400 + validation 400 +
//                                     shield-not-found 404)
//   - HandleListShieldProviderLinks  (empty 200 + DB-error 500)
//   - HandleListAvailableProviders   (empty 200 + DB-error 500)
//   - HandleActivateShieldProviderLink   (invalid-id 400 + not-found 404)
//   - HandleDeactivateShieldProviderLink (invalid-id 400 + not-found 404)
//   - HandleDeleteShieldProviderLink     (invalid-id 400 + not-found 404)
//   - getShieldInterfaceInfo / getProviderInfo / getLinkByID / getBypassNetworks
//     (exercised indirectly through the handlers above)
//
// All tests drive the handlers via httptest + sqlmock; no real database or
// network is touched. Helper and test names are prefixed `splCov` /
// `TestSPLCov` to stay unique and avoid colliding with existing helpers
// (newSQLMockDBManager, covWithClaims, wgpeerNewGatewayMock, etc.).

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
)

// splCovNewGateway builds a Gateway whose dbManager / connectionPool both
// resolve to the same mocked *sql.DB.
func splCovNewGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	pool := &ConnectionPoolManager{currentDB: db}
	return &Gateway{
		dbManager:      &DatabaseManager{connectionPool: pool},
		connectionPool: pool,
		agents:         map[string]*AgentConnection{},
	}, mock
}

// ===========================================================================
// HandleCreateShieldProviderLink
// ===========================================================================

func TestSPLCov_HandleCreateShieldProviderLink_BadBody_400(t *testing.T) {
	g, _ := splCovNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links",
		bytes.NewBufferString("{broken"))
	w := httptest.NewRecorder()
	g.HandleCreateShieldProviderLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

func TestSPLCov_HandleCreateShieldProviderLink_Validation_400(t *testing.T) {
	g, _ := splCovNewGateway(t)
	// Missing shield_interface_id -> validateCreateShieldLinkRequest rejects.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links",
		bytes.NewBufferString(`{"shield_interface_type":"wireguard","provider_type":"wireguard","provider_id":1}`))
	w := httptest.NewRecorder()
	g.HandleCreateShieldProviderLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "shield_interface_id is required") {
		t.Errorf("expected validation message: %s", w.Body.String())
	}
}

func TestSPLCov_HandleCreateShieldProviderLink_ShieldNotFound_404(t *testing.T) {
	g, mock := splCovNewGateway(t)
	// Valid request body; shield interface lookup fails -> 404.
	mock.ExpectQuery(`wireguard_interfaces|wireguard_peers|FROM`).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links",
		bytes.NewBufferString(`{"shield_interface_id":1,"shield_interface_type":"wireguard","provider_type":"wireguard","provider_id":2}`))
	w := httptest.NewRecorder()
	g.HandleCreateShieldProviderLink(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Shield interface not found") {
		t.Errorf("expected shield-not-found message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleListShieldProviderLinks
// ===========================================================================

func TestSPLCov_HandleListShieldProviderLinks_Empty_200(t *testing.T) {
	g, mock := splCovNewGateway(t)
	cols := []string{
		"id", "shield_interface_id", "shield_interface_type", "shield_interface_name",
		"shield_client_subnet", "shield_agent_id", "provider_type", "provider_agent_id",
		"provider_wg_peer_id", "provider_ovpn_exit_id", "provider_namespace",
		"provider_tunnel_device", "link_status", "routing_rules_count", "nat_rules_count",
		"last_error", "created_at", "activated_at",
	}
	mock.ExpectQuery(`FROM overlay_shield_provider_links`).WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/shield-links", nil)
	w := httptest.NewRecorder()
	g.HandleListShieldProviderLinks(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"status":"success"`) {
		t.Errorf("missing success status: %s", body)
	}
	if !strings.Contains(body, `"count":0`) {
		t.Errorf("expected count 0: %s", body)
	}
}

func TestSPLCov_HandleListShieldProviderLinks_DBError_500(t *testing.T) {
	g, mock := splCovNewGateway(t)
	mock.ExpectQuery(`FROM overlay_shield_provider_links`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/shield-links", nil)
	w := httptest.NewRecorder()
	g.HandleListShieldProviderLinks(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list links") {
		t.Errorf("expected list-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleListAvailableProviders
// ===========================================================================

func TestSPLCov_HandleListAvailableProviders_Empty_200(t *testing.T) {
	g, mock := splCovNewGateway(t)
	cols := []string{
		"provider_type", "provider_id", "provider_name", "namespace",
		"tunnel_device", "agent_id", "country_code", "city", "latency_ms",
		"health_status", "is_active",
	}
	mock.ExpectQuery(`FROM v_overlay_providers`).WillReturnRows(sqlmock.NewRows(cols))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-providers", nil)
	w := httptest.NewRecorder()
	g.HandleListAvailableProviders(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (%s)", w.Code, w.Body.String())
	}
	body := w.Body.String()
	if !strings.Contains(body, `"status":"success"`) {
		t.Errorf("missing success status: %s", body)
	}
	if !strings.Contains(body, `"count":0`) {
		t.Errorf("expected count 0: %s", body)
	}
}

func TestSPLCov_HandleListAvailableProviders_DBError_500(t *testing.T) {
	g, mock := splCovNewGateway(t)
	mock.ExpectQuery(`FROM v_overlay_providers`).WillReturnError(errors.New("boom"))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/overlay/available-providers", nil)
	w := httptest.NewRecorder()
	g.HandleListAvailableProviders(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to list providers") {
		t.Errorf("expected list-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleActivateShieldProviderLink
// ===========================================================================

func TestSPLCov_HandleActivateShieldProviderLink_InvalidID_400(t *testing.T) {
	g, _ := splCovNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/abc/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleActivateShieldProviderLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid link ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestSPLCov_HandleActivateShieldProviderLink_NotFound_404(t *testing.T) {
	g, mock := splCovNewGateway(t)
	// getLinkByID fails -> 404.
	mock.ExpectQuery(`FROM overlay_shield_provider_links`).
		WithArgs(7).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/7/activate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	w := httptest.NewRecorder()
	g.HandleActivateShieldProviderLink(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Link not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleDeactivateShieldProviderLink
// ===========================================================================

func TestSPLCov_HandleDeactivateShieldProviderLink_InvalidID_400(t *testing.T) {
	g, _ := splCovNewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/xyz/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	w := httptest.NewRecorder()
	g.HandleDeactivateShieldProviderLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid link ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestSPLCov_HandleDeactivateShieldProviderLink_NotFound_404(t *testing.T) {
	g, mock := splCovNewGateway(t)
	mock.ExpectQuery(`FROM overlay_shield_provider_links`).
		WithArgs(9).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/shield-links/9/deactivate", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "9"})
	w := httptest.NewRecorder()
	g.HandleDeactivateShieldProviderLink(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Link not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleDeleteShieldProviderLink
// ===========================================================================

func TestSPLCov_HandleDeleteShieldProviderLink_InvalidID_400(t *testing.T) {
	g, _ := splCovNewGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/shield-links/nope", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	w := httptest.NewRecorder()
	g.HandleDeleteShieldProviderLink(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Invalid link ID") {
		t.Errorf("expected invalid-id message: %s", w.Body.String())
	}
}

func TestSPLCov_HandleDeleteShieldProviderLink_NotFound_404(t *testing.T) {
	g, mock := splCovNewGateway(t)
	mock.ExpectQuery(`FROM overlay_shield_provider_links`).
		WithArgs(4).
		WillReturnError(sql.ErrNoRows)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/overlay/shield-links/4", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "4"})
	w := httptest.NewRecorder()
	g.HandleDeleteShieldProviderLink(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Link not found") {
		t.Errorf("expected not-found message: %s", w.Body.String())
	}
}
