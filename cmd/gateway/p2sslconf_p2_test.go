package main

// Coverage tests for cmd/gateway/ssl_config.go (Phase P2 batch).
// Prefix: P2SslConf
//
// GetDefaultConfiguration, SaveConfiguration, UpdateConfiguration are all
// *SSLAPIHandler methods backed by h.getDB(). We back it with an
// unconfigured sqlmock *sql.DB so every query errors deterministically,
// driving the handlers' documented error branches without a real database.

import (
	"bytes"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func p2SslConfNewHandler(t *testing.T) *SSLAPIHandler {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &SSLAPIHandler{getDB: func() *sql.DB { return db }}
}

func TestP2SslConf_GetDefaultConfiguration_MockDBError_500(t *testing.T) {
	t.Parallel()
	h := p2SslConfNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	h.GetDefaultConfiguration(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 (query fails against the unconfigured mock DB, not sql.ErrNoRows), got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2SslConf_SaveConfiguration_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := p2SslConfNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	h.SaveConfiguration(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2SslConf_SaveConfiguration_ValidBodyMockDBError_500(t *testing.T) {
	t.Parallel()
	h := p2SslConfNewHandler(t)
	body := `{"domain":"example.com","email":"admin@example.com","dnsProvider":"cloudflare","autoRenewal":true,"wildcard":false,"certificateType":"rsa","keySize":2048}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.SaveConfiguration(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500 (upsert fails against the unconfigured mock DB), got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2SslConf_UpdateConfiguration_BadJSON_400(t *testing.T) {
	t.Parallel()
	h := p2SslConfNewHandler(t)
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	// UpdateConfiguration simply delegates to SaveConfiguration.
	h.UpdateConfiguration(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d: %s", w.Code, w.Body.String())
	}
}

func TestP2SslConf_UpdateConfiguration_ValidBodyMockDBError_500(t *testing.T) {
	t.Parallel()
	h := p2SslConfNewHandler(t)
	body := `{"domain":"example.com","email":"admin@example.com","dnsProvider":"cloudflare"}`
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	h.UpdateConfiguration(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d: %s", w.Code, w.Body.String())
	}
}
