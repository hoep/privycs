package main

// Characterization tests for HandleRenameOpenVPNCA's DB-backed branch. The
// existing validation test covers only the 400s (bad id, name validation). After
// the (extracted) ValidateOpenVPNCAName passes, a single GetByIDPublic lookup
// gates the response.
//
// FIXED (owner-approved 2026-06-06): a missing CA now returns 404 "CA not
// found", not 500. The repo scanCA() previously turned sql.ErrNoRows into a
// plain "CA not found" string error, defeating the handler's direct
// `== sql.ErrNoRows` and making the 404 dead. scanCA now wraps with %w and the
// handler uses errors.Is, so the 404 branch is live. These tests pin that:
// no-rows -> 404, real DB error -> 500.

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

// Missing CA -> 404 "CA not found" (scanCA wraps sql.ErrNoRows with %w; the
// handler uses errors.Is, so the 404 branch is now reachable).
func TestHandleRenameOpenVPNCA_NotFound_404(t *testing.T) {
	g, mock := newRenameCATestGateway(t)
	mock.ExpectQuery("FROM openvpn_certificate_authorities").WillReturnError(sql.ErrNoRows)

	w := httptest.NewRecorder()
	g.HandleRenameOpenVPNCA(w, renameCAReq(t, "3"))

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("CA not found")) {
		t.Errorf("expected body 'CA not found', got %s", w.Body.String())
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
