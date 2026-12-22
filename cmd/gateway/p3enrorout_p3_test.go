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
	"time"

	"github.com/DATA-DOG/go-sqlmock"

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
	req := p3EnroRoutReqWithID(http.MethodGet, "/api/v1/admin/enrollment-tokens/5/install-script?token=abc", "5")
	w := httptest.NewRecorder()

	g.handleGetInstallScript(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404 when token lookup fails, got %d body=%s", w.Code, w.Body.String())
	}
}

// The id alone must not hand out the script: it embeds the plaintext token.
func TestP3EnroRoutInstallScript_MissingTokenReturns401(t *testing.T) {
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := p3EnroRoutReqWithID(http.MethodGet, "/api/v1/admin/enrollment-tokens/1/install-script", "1")
	w := httptest.NewRecorder()

	g.handleGetInstallScript(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Fatalf("want 401 without ?token=, got %d body=%s", w.Code, w.Body.String())
	}
	if strings.Contains(w.Body.String(), "ENROLLMENT_TOKEN") {
		t.Fatalf("install script served without the token")
	}
}

func TestP3EnroRoutInstallScript_WrongAndRightToken(t *testing.T) {
	const secret = "0123456789abcdef0123456789abcdef"
	cols := []string{"id", "token", "token_hint", "label", "created_by", "location", "agent_tags",
		"expires_at", "used_at", "used_by_agent_id", "used_from_ip",
		"max_uses", "use_count", "is_revoked", "created_at"}
	// The database holds only the digest of the token.
	stored := hashEnrollmentToken(secret)
	run := func(provided string) *httptest.ResponseRecorder {
		db, mock, err := sqlmock.New()
		if err != nil {
			t.Fatalf("sqlmock.New: %v", err)
		}
		t.Cleanup(func() { _ = db.Close() })
		mock.ExpectQuery("FROM agent_enrollment_tokens").WithArgs(1).WillReturnRows(
			sqlmock.NewRows(cols).AddRow(1, stored, enrollmentTokenHint(secret), "site", nil, nil, "{}",
				time.Now().Add(time.Hour), nil, nil, nil, 10, 0, false, time.Now()))
		g := &Gateway{dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}}}
		req := p3EnroRoutReqWithID(http.MethodGet,
			"/api/v1/admin/enrollment-tokens/1/install-script?token="+provided, "1")
		w := httptest.NewRecorder()
		g.handleGetInstallScript(w, req)
		return w
	}

	if w := run("ffffffffffffffffffffffffffffffff"); w.Code != http.StatusNotFound ||
		strings.Contains(w.Body.String(), secret) {
		t.Fatalf("wrong token: want 404 without the secret, got %d body=%s", w.Code, w.Body.String())
	}
	// The digest copied from the database is not the token.
	if w := run(stored); w.Code != http.StatusNotFound ||
		strings.Contains(w.Body.String(), "ENROLLMENT_TOKEN") {
		t.Fatalf("SECURITY: stored digest accepted as the token: got %d body=%.200s", w.Code, w.Body.String())
	}
	if w := run(secret); w.Code != http.StatusOK ||
		!strings.Contains(w.Body.String(), `ENROLLMENT_TOKEN="`+secret+`"`) {
		t.Fatalf("right token: want 200 with the script, got %d body=%.200s", w.Code, w.Body.String())
	}
}
