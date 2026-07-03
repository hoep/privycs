package main

// Coverage tests for connect_enrollment_v2_api.go.
//
// Focus (in the task's priority order):
//   1. Pure helpers: containsProtocol, resolveAWGObfuscationLines nil/DB-error
//      early returns (no HTTP, no live DB rows).
//   2. Handler validation / early-error branches driven via httptest:
//      - HandleConnectEnrollV2      : bad JSON body (400), missing token (400),
//                                     token validation DB-error path (403).
//      - HandleConnectGetConfig     : missing/non-Bearer auth (401), invalid
//                                     JWT (401).
//      - HandleConnectEnrollQR      : bad body (400), missing label/interface
//                                     (400), token-create DB-error (500).
//      - HandleConnectGetGateways   : invalid Bearer JWT with no user ctx (401),
//                                     unauthenticated fall-through hitting the
//                                     ListActive DB-error path (500).
//
// Happy paths that require multi-statement transactional sqlmock expectations
// (full enrollment, full config reconstruction) are intentionally SKIPPED — the
// enrollment flow spans BeginTx + several queries + agent WebSocket commands and
// the query regexes are too fragile to pin reliably.
//
// All identifiers are prefixed "Gw1EnrollV2" and shared helpers
// (newSQLMockDBManager) are reused, never redeclared.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// gw1EnrollV2NewGateway builds a minimal *Gateway whose dbManager is backed by a
// no-expectations sqlmock DB, so any query the handler reaches errors out and the
// documented error path (not a nil-panic) is exercised.
func gw1EnrollV2NewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
}

// ===========================================================================
// Pure helper: containsProtocol
// ===========================================================================

func TestGw1EnrollV2_ContainsProtocol(t *testing.T) {
	list := []string{"wireguard", "openvpn"}

	if !containsProtocol(list, "wireguard") {
		t.Errorf("expected wireguard to be present")
	}
	if !containsProtocol(list, "openvpn") {
		t.Errorf("expected openvpn to be present")
	}
	if containsProtocol(list, "ipsec") {
		t.Errorf("did not expect ipsec to be present")
	}
	if containsProtocol(nil, "wireguard") {
		t.Errorf("empty list must never contain a protocol")
	}
}

// ===========================================================================
// Pure-ish helper: resolveAWGObfuscationLines early returns
// ===========================================================================

func TestGw1EnrollV2_ResolveAWGObfuscationLines_NilDBManager(t *testing.T) {
	g := &Gateway{dbManager: nil}
	if got := g.resolveAWGObfuscationLines(context.Background(), 1, 2); got != "" {
		t.Errorf("nil dbManager must return empty string, got %q", got)
	}
}

func TestGw1EnrollV2_ResolveAWGObfuscationLines_DBError(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	// No sqlmock expectations -> GetInterfaceObfuscationConfigRow scan errors ->
	// helper swallows the error and returns "".
	if got := g.resolveAWGObfuscationLines(context.Background(), 1, 2); got != "" {
		t.Errorf("DB error must return empty string, got %q", got)
	}
}

// ===========================================================================
// HandleConnectEnrollV2
// ===========================================================================

func TestGw1EnrollV2_HandleConnectEnrollV2_BadBody_400(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectEnrollV2_MissingToken_400(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2",
		bytes.NewBufferString(`{"hostname":"laptop"}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "token is required") {
		t.Errorf("expected token-required message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectEnrollV2_TokenValidationFails_403(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	// Valid JSON with a token, but the no-expectations sqlmock makes
	// ValidateAndConsumeConnectToken fail at BeginTx -> handler responds 403.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/v2",
		bytes.NewBufferString(`{"token":"deadbeef","hostname":"laptop"}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollV2(w, req)

	if w.Code != http.StatusForbidden {
		t.Fatalf("want 403, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":false`) {
		t.Errorf("expected error envelope: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleConnectGetConfig
// ===========================================================================

func TestGw1EnrollV2_HandleConnectGetConfig_MissingAuth_401(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	w := httptest.NewRecorder()
	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "missing authorization") {
		t.Errorf("expected missing-authorization message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectGetConfig_NonBearerAuth_401(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req.Header.Set("Authorization", "Basic Zm9vOmJhcg==")
	w := httptest.NewRecorder()
	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "missing authorization") {
		t.Errorf("expected missing-authorization message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectGetConfig_InvalidJWT_401(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	// Bearer with an unparseable JWT -> ValidateConnectClientJWT errors -> 401.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/config/wireguard", nil)
	req.Header.Set("Authorization", "Bearer not.a.jwt")
	req = mux.SetURLVars(req, map[string]string{"protocol": "wireguard"})
	w := httptest.NewRecorder()
	g.HandleConnectGetConfig(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
}

// ===========================================================================
// HandleConnectEnrollQR
// ===========================================================================

func TestGw1EnrollV2_HandleConnectEnrollQR_BadBody_400(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr",
		bytes.NewBufferString("{broken"))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid request body") {
		t.Errorf("expected invalid-body message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectEnrollQR_MissingLabel_400(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr",
		bytes.NewBufferString(`{"interface_id":1}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "label and interface_id required") {
		t.Errorf("expected label/interface message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectEnrollQR_MissingInterface_400(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr",
		bytes.NewBufferString(`{"label":"office"}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "label and interface_id required") {
		t.Errorf("expected label/interface message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectEnrollQR_TokenCreateDBError_500(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	// Valid label + interface_id -> defaults applied -> CreateConnectEnrollmentToken
	// hits the no-expectations sqlmock and errors -> handler responds 500.
	req := httptest.NewRequest(http.MethodPost, "/api/v1/connect/enroll/qr",
		bytes.NewBufferString(`{"label":"office","interface_id":1}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "failed to create enrollment token") {
		t.Errorf("expected token-create-failure message: %s", w.Body.String())
	}
}

// ===========================================================================
// HandleConnectGetGateways
// ===========================================================================

func TestGw1EnrollV2_HandleConnectGetGateways_InvalidBearerNoUser_401(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	// Bearer JWT that fails validation AND no user_id in context -> 401.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/gateways", nil)
	req.Header.Set("Authorization", "Bearer not.a.jwt")
	w := httptest.NewRecorder()
	g.HandleConnectGetGateways(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "invalid authorization") {
		t.Errorf("expected invalid-authorization message: %s", w.Body.String())
	}
}

func TestGw1EnrollV2_HandleConnectGetGateways_NoAuthDBError_500(t *testing.T) {
	g := gw1EnrollV2NewGateway(t)
	// No Authorization header: Phase-A fall-through (unchanged behaviour), then
	// ListActive on the no-expectations sqlmock returns (nil, err) -> 500.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/connect/gateways", nil)
	w := httptest.NewRecorder()
	g.HandleConnectGetGateways(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "failed to query gateways") {
		t.Errorf("expected query-gateways-failure message: %s", w.Body.String())
	}
}
