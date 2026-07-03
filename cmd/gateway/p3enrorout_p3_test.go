package main

// Coverage for cmd/gateway/enrollment_routes.go.
//
// HTTP: handleCreateEnrollmentToken, handleRevokeEnrollmentToken,
// handleGetInstallScript
//
// Driven via httptest. The 400 branches (bad JSON / missing label / bad
// path param) return before any DB access, so a bare &Gateway{} (nil
// dbManager) is safe. The DB-error branches use the shared
// newSQLMockDBManager(t) helper (no expectations => every query errors).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func p3EnroRoutReqWithID(method, target, id string) *http.Request {
	r := httptest.NewRequest(method, target, nil)
	return mux.SetURLVars(r, map[string]string{"id": id})
}

// ===========================================================================
// handleCreateEnrollmentToken
// ===========================================================================

func TestP3EnroRoutCreate_BadJSON(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/enrollment-tokens", strings.NewReader(`{bad`))
	w := httptest.NewRecorder()

	g.handleCreateEnrollmentToken(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on malformed JSON, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3EnroRoutCreate_MissingLabel(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/enrollment-tokens", strings.NewReader(`{}`))
	w := httptest.NewRecorder()

	g.handleCreateEnrollmentToken(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on missing label, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3EnroRoutCreate_DBErrorReturns500(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/admin/enrollment-tokens",
		strings.NewReader(`{"label":"test-agent","expiry_hours":24,"max_uses":1}`))
	w := httptest.NewRecorder()

	g.handleCreateEnrollmentToken(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500 on token-insert DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleRevokeEnrollmentToken
// ===========================================================================

func TestP3EnroRoutRevoke_InvalidID(t *testing.T) {
	g := &Gateway{}
	req := p3EnroRoutReqWithID(http.MethodDelete, "/api/v1/admin/enrollment-tokens/abc", "abc")
	w := httptest.NewRecorder()

	g.handleRevokeEnrollmentToken(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid token ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3EnroRoutRevoke_DBErrorReturns404(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := p3EnroRoutReqWithID(http.MethodDelete, "/api/v1/admin/enrollment-tokens/5", "5")
	w := httptest.NewRecorder()

	g.handleRevokeEnrollmentToken(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 on revoke DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3EnroRoutRevoke_PurgeDBErrorReturns400(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := p3EnroRoutReqWithID(http.MethodDelete, "/api/v1/admin/enrollment-tokens/5?purge=true", "5")
	req.URL.RawQuery = "purge=true"
	w := httptest.NewRecorder()

	g.handleRevokeEnrollmentToken(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on purge-delete DB error, got %d body=%s", w.Code, w.Body.String())
	}
}

// ===========================================================================
// handleGetInstallScript
// ===========================================================================

func TestP3EnroRoutInstallScript_InvalidID(t *testing.T) {
	g := &Gateway{}
	req := p3EnroRoutReqWithID(http.MethodGet, "/api/v1/admin/enrollment-tokens/abc/install-script", "abc")
	w := httptest.NewRecorder()

	g.handleGetInstallScript(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400 on invalid token ID, got %d body=%s", w.Code, w.Body.String())
	}
}

func TestP3EnroRoutInstallScript_DBErrorReturns404(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := p3EnroRoutReqWithID(http.MethodGet, "/api/v1/admin/enrollment-tokens/5/install-script", "5")
	w := httptest.NewRecorder()

	g.handleGetInstallScript(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 when token lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}
