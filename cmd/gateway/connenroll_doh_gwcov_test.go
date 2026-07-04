package main

// Coverage tests for connect_enrollment_api.go and doh_providers_api_routes.go.
//
// Strategy: build a Gateway wired to a sqlmock-backed DatabaseManager with NO
// query expectations registered (newSQLMockDBManager helper from
// test_db_helper_test.go). The handlers' first DB call then errors, driving
// them into their documented error-response branches (400/403/500) without
// needing a real database or fragile query-string matching. Bad-input
// branches (invalid JSON, missing params, invalid IDs) are exercised directly
// against validation logic that runs before any DB access.
//
// Success paths that spawn background goroutines (peer geo lookup, overlay
// routing auto-create, DoH agent re-sync) are intentionally NOT exercised
// here per the hermetic-test constraints for this package.

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func connEnrollDohGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

// ============================================================================
// HandleCreateConnectEnrollmentToken
// ============================================================================

func TestGwcov_HandleCreateConnectEnrollmentToken_BadJSON(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", strings.NewReader("{not json"))
	w := httptest.NewRecorder()
	gw.HandleCreateConnectEnrollmentToken(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleCreateConnectEnrollmentToken_ValidationError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"label":"","interface_id":0}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", strings.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateConnectEnrollmentToken(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleCreateConnectEnrollmentToken_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"label":"laptop","interface_id":1}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enrollment-tokens", strings.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateConnectEnrollmentToken(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

// ============================================================================
// HandleGetConnectEnrollmentTokens
// ============================================================================

func TestGwcov_HandleGetConnectEnrollmentTokens_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/connect/enrollment-tokens", nil)
	w := httptest.NewRecorder()
	gw.HandleGetConnectEnrollmentTokens(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestGwcov_HandleGetConnectEnrollmentTokens_WithInterfaceID_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/connect/enrollment-tokens?interface_id=3", nil)
	w := httptest.NewRecorder()
	gw.HandleGetConnectEnrollmentTokens(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

// ============================================================================
// HandleRevokeConnectEnrollmentToken
// ============================================================================

func TestGwcov_HandleRevokeConnectEnrollmentToken_InvalidID(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/abc", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleRevokeConnectEnrollmentToken(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleRevokeConnectEnrollmentToken_RevokeDBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/5", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	gw.HandleRevokeConnectEnrollmentToken(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestGwcov_HandleRevokeConnectEnrollmentToken_PermanentDBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/connect/enrollment-tokens/5?permanent=true", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "5"})
	w := httptest.NewRecorder()
	gw.HandleRevokeConnectEnrollmentToken(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

// ============================================================================
// HandleConnectEnroll (error branches only -- happy path spawns goroutines)
// ============================================================================

func TestGwcov_HandleConnectEnroll_BadJSON(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", strings.NewReader("{not json"))
	w := httptest.NewRecorder()
	gw.HandleConnectEnroll(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleConnectEnroll_MissingToken(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"hostname":"laptop"}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", strings.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleConnectEnroll(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleConnectEnroll_InvalidToken(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"token":"deadbeef","hostname":"laptop"}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll", strings.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleConnectEnroll(w, r)

	// ValidateAndConsumeConnectToken fails at BeginTx (no sqlmock expectation
	// registered) -> handler responds 403 Forbidden.
	if w.Code != http.StatusForbidden {
		t.Errorf("status = %d want 403", w.Code)
	}
}

// ============================================================================
// HandleConnectRefresh
// ============================================================================

func TestGwcov_HandleConnectRefresh_MissingAuth(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/connect/refresh", nil)
	w := httptest.NewRecorder()
	gw.HandleConnectRefresh(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d want 401", w.Code)
	}
}

func TestGwcov_HandleConnectRefresh_InvalidJWT(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/connect/refresh", nil)
	r.Header.Set("Authorization", "Bearer not-a-real-jwt")
	w := httptest.NewRecorder()
	gw.HandleConnectRefresh(w, r)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("status = %d want 401", w.Code)
	}
}

// ============================================================================
// Helper function coverage: bareTunnelIPs
// ============================================================================

func TestGwcov_BareTunnelIPs(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"10.0.0.5/32", "10.0.0.5"},
		{"10.0.0.5/32, fd00::5/128", "10.0.0.5, fd00::5"},
		{"", ""},
	}
	for _, c := range cases {
		if got := bareTunnelIPs(c.in); got != c.want {
			t.Errorf("bareTunnelIPs(%q) = %q want %q", c.in, got, c.want)
		}
	}
}

// ============================================================================
// resolveServerEndpoint / resolveDNS (DB error -> fallback branches)
// ============================================================================

func TestGwcov_ResolveServerEndpoint_FallsBackToRequestHost(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodGet, "/anything", nil)
	r.Host = "example.test:8443"

	got := gw.resolveServerEndpoint(r.Context(), "agent-1", r)
	if got != "example.test" {
		t.Errorf("resolveServerEndpoint = %q want %q", got, "example.test")
	}
}

func TestGwcov_ResolveDNS_OverridePrecedence(t *testing.T) {
	gw := connEnrollDohGateway(t)

	if got := gw.resolveDNS(context.Background(), "agent-1", "9.9.9.9"); got != "9.9.9.9" {
		t.Errorf("resolveDNS override = %q want %q", got, "9.9.9.9")
	}
}

func TestGwcov_ResolveDNS_DBErrorFallsBackToDefault(t *testing.T) {
	gw := connEnrollDohGateway(t)

	got := gw.resolveDNS(context.Background(), "agent-1", "")
	if got != "1.1.1.1, 8.8.8.8" {
		t.Errorf("resolveDNS default = %q want %q", got, "1.1.1.1, 8.8.8.8")
	}
}

// ============================================================================
// DoH provider handlers
// ============================================================================

func TestGwcov_HandleListDohProviders_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/doh-providers", nil)
	w := httptest.NewRecorder()
	gw.HandleListDohProviders(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestGwcov_HandleCreateDohProvider_BadJSON(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodPost, "/api/v1/domain-routing/doh-providers", strings.NewReader("{not json"))
	w := httptest.NewRecorder()
	gw.HandleCreateDohProvider(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleCreateDohProvider_MissingFields(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"provider_name":"","ip_or_cidr":""}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/domain-routing/doh-providers", strings.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateDohProvider(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleCreateDohProvider_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"provider_name":"custom","ip_or_cidr":"1.2.3.4/32","protocol":"doh","port":443}`
	r := httptest.NewRequest(http.MethodPost, "/api/v1/domain-routing/doh-providers", strings.NewReader(body))
	w := httptest.NewRecorder()
	gw.HandleCreateDohProvider(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestGwcov_HandleUpdateDohProvider_InvalidID(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodPut, "/api/v1/domain-routing/doh-providers/abc", strings.NewReader(`{}`))
	r = mux.SetURLVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleUpdateDohProvider(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleUpdateDohProvider_BadJSON(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodPut, "/api/v1/domain-routing/doh-providers/1", strings.NewReader("{not json"))
	r = mux.SetURLVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	gw.HandleUpdateDohProvider(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleUpdateDohProvider_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	body := `{"provider_name":"custom","ip_or_cidr":"1.2.3.4/32","enabled":true}`
	r := httptest.NewRequest(http.MethodPut, "/api/v1/domain-routing/doh-providers/1", strings.NewReader(body))
	r = mux.SetURLVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	gw.HandleUpdateDohProvider(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestGwcov_HandleDeleteDohProvider_InvalidID(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/domain-routing/doh-providers/abc", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	gw.HandleDeleteDohProvider(w, r)

	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d want 400", w.Code)
	}
}

func TestGwcov_HandleDeleteDohProvider_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodDelete, "/api/v1/domain-routing/doh-providers/1", nil)
	r = mux.SetURLVars(r, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	gw.HandleDeleteDohProvider(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

func TestGwcov_HandleResetDohProviders_DBError(t *testing.T) {
	gw := connEnrollDohGateway(t)

	r := httptest.NewRequest(http.MethodPost, "/api/v1/domain-routing/doh-providers/reset", nil)
	w := httptest.NewRecorder()
	gw.HandleResetDohProviders(w, r)

	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d want 500", w.Code)
	}
}

// syncDohProvidersToAllAgents with an empty agent set: exercises the
// zero-agents loop synchronously (no background goroutine involved --
// the handlers only invoke this via "go", we call it directly here).
func TestGwcov_SyncDohProvidersToAllAgents_NoAgents(t *testing.T) {
	gw := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}

	gw.syncDohProvidersToAllAgents()
}

// ============================================================================
// RegisterDohProviderRoutes -- ensures routes register without panicking.
// ============================================================================

func TestGwcov_RegisterDohProviderRoutes(t *testing.T) {
	gw := connEnrollDohGateway(t)
	router := mux.NewRouter()

	gw.RegisterDohProviderRoutes(router, nil)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/domain-routing/doh-providers", nil)
	match := &mux.RouteMatch{}
	if !router.Match(req, match) {
		t.Errorf("expected route to match GET /api/v1/domain-routing/doh-providers")
	}
}
