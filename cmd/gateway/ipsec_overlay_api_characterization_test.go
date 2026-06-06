package main

// Characterization tests for HandleCreateIPSecOverlayExit's post-validation DB
// branch (the existing validation test covers only the 400s; the provider
// agent-not-connected 404 is already covered for the provider handler). After
// validation, a single provider lookup gates 404 "Provider not found" (no rows)
// / 500 "Failed to verify provider" (real error). Test-only.

import (
	"bytes"
	"database/sql"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func newOverlayCharTestGateway(t *testing.T) (*Gateway, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &Gateway{
		dbManager: &DatabaseManager{connectionPool: &ConnectionPoolManager{currentDB: db}},
		agents:    map[string]*AgentConnection{},
	}, mock
}

func TestHandleCreateIPSecOverlayExit_ProviderNotFound_404(t *testing.T) {
	g, mock := newOverlayCharTestGateway(t)
	mock.ExpectQuery("FROM ipsec_overlay_providers").WillReturnError(sql.ErrNoRows)

	body := `{"provider_id":7,"exit_name":"e","server_hostname":"h"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/overlay/exits", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Provider not found")) {
		t.Errorf("expected body 'Provider not found', got %s", w.Body.String())
	}
}

func TestHandleCreateIPSecOverlayExit_ProviderDBError_500(t *testing.T) {
	g, mock := newOverlayCharTestGateway(t)
	mock.ExpectQuery("FROM ipsec_overlay_providers").WillReturnError(errors.New("boom"))

	body := `{"provider_id":7,"exit_name":"e","server_hostname":"h"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/overlay/exits", bytes.NewReader([]byte(body)))
	w := httptest.NewRecorder()
	g.HandleCreateIPSecOverlayExit(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !bytes.Contains(w.Body.Bytes(), []byte("Failed to verify provider")) {
		t.Errorf("expected body 'Failed to verify provider', got %s", w.Body.String())
	}
}
