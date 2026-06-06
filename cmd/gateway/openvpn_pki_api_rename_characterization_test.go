package main

// Characterization tests for HandleRenameOpenVPNCA's DB-backed branch. The
// existing validation test covers only the 400s (bad id, name validation). After
// the (extracted) ValidateOpenVPNCAName passes, a single GetByIDPublic lookup
// gates the response. Test-only; pins CURRENT behavior.
//
// FINDING (pinned, not fixed -- outward-facing 404-vs-500 product decision):
// the handler has an `if err == sql.ErrNoRows { 404 "CA not found" }` branch, but
// that branch is DEAD CODE. The repository's scanCA() converts sql.ErrNoRows into
// `fmt.Errorf("CA not found")` (a NEW error value), so the handler's direct
// `== sql.ErrNoRows` comparison never matches and a missing CA falls through to
// 500 "Failed to retrieve CA". Both the no-rows and the real-error cases below
// therefore observably yield 500.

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

func newRenameCATestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
	}, mock
}

func renameCAReq(t *testing.T, id string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodPatch,
		"/api/v1/openvpn/cas/"+id+"/rename",
		bytes.NewReader([]byte(`{"name":"renamed-ca"}`)))
	return mux.SetURLVars(req, map[string]string{"id": id})
}

// Missing CA: scanCA turns sql.ErrNoRows into a "CA not found" string error, so
// the handler's `== sql.ErrNoRows` 404 branch is bypassed -> observable 500.
func TestHandleRenameOpenVPNCA_NotFound_Yields500_DeadNotFoundBranch(t *testing.T) {
	g, mock := newRenameCATestGateway(t)
	mock.ExpectQuery("FROM openvpn_certificate_authorities").WillReturnError(sql.ErrNoRows)

	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, renameCAReq(t, "3"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 (404 branch is dead -- scanCA wraps ErrNoRows), got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Failed to retrieve CA")) {
		t.Errorf("expected body 'Failed to retrieve CA', got %s", w.Body.String())
	}
}

func TestHandleRenameOpenVPNCA_DBError_500(t *testing.T) {
	g, mock := newRenameCATestGateway(t)
	mock.ExpectQuery("FROM openvpn_certificate_authorities").WillReturnError(errors.New("boom"))

	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, renameCAReq(t, "3"))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Failed to retrieve CA")) {
		t.Errorf("expected body 'Failed to retrieve CA', got %s", w.Body.String())
	}
}
