package main

// Coverage tests for web_access_api.go (Phase P1 batch).
//
// Covered:
//   PURE: encryptBasicAuthPassword
//   HTTP: HandleTriggerHealthCheck, HandleDeleteDomain, HandleGenerateCert,
//         HandleGetCertStatus, HandleGetHealthHistory, HandleCheckDNS,
//         HandleSetupDNS, HandleRemoveDNS
//
// All HTTP handlers here read a resource/domain via h.repo.GetResource /
// h.repo.GetDomain before doing anything else risky (agent commands,
// Cloudflare calls, nginx config). Backing the repo with an unconfigured
// sqlmock *sql.DB means every one of those reads fails, so the handlers
// consistently take their documented "not found" branch. That plus the
// bad-ID (400) branch gives safe, DB-panic-free coverage without needing
// real Cloudflare credentials, nginx binaries, or certbot.

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p1WebAcceApiNewHandler builds a WebAccessAPIHandler backed by an
// unconfigured sqlmock DB: any repo call that hits the DB returns a generic
// error, driving the handlers' not-found/error branches without touching a
// real database.
func p1WebAcceApiNewHandler(t *testing.T) (*WebAccessAPIHandler, *Gateway) {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	gw := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}}
	repo := repository.NewWebAccessRepository(db)
	h := NewWebAccessAPIHandler(gw, repo)
	return h, gw
}

// --- PURE: encryptBasicAuthPassword ---

func TestP1WebAcceApi_EncryptBasicAuthPassword_EmptyPlaintextNoop(t *testing.T) {
	h := &WebAccessAPIHandler{}
	res := &repository.WebAccessResource{}
	if err := h.encryptBasicAuthPassword(res); err != nil {
		t.Fatalf("expected nil error for empty plaintext, got %v", err)
	}
	if res.BasicAuthPasswordEncrypted != "" {
		t.Fatalf("expected empty encrypted field, got %q", res.BasicAuthPasswordEncrypted)
	}
}

func TestP1WebAcceApi_EncryptBasicAuthPassword_NoGateway(t *testing.T) {
	h := &WebAccessAPIHandler{}
	res := &repository.WebAccessResource{BasicAuthPassword: "s3cret"}
	if err := h.encryptBasicAuthPassword(res); err == nil {
		t.Fatalf("expected error when gateway is nil")
	}
	// Plaintext must never survive, even on error.
	if res.BasicAuthPassword != "" {
		t.Fatalf("plaintext must be cleared, got %q", res.BasicAuthPassword)
	}
}

func TestP1WebAcceApi_EncryptBasicAuthPassword_NoKeyManager(t *testing.T) {
	h := &WebAccessAPIHandler{gateway: &Gateway{}}
	res := &repository.WebAccessResource{BasicAuthPassword: "s3cret"}
	if err := h.encryptBasicAuthPassword(res); err == nil {
		t.Fatalf("expected error when agentKeyManager is nil")
	}
}

func TestP1WebAcceApi_EncryptBasicAuthPassword_Success(t *testing.T) {
	gw := &Gateway{agentKeyManager: NewAgentKeyManager(nil, "p1webacceapi-test-master-key")}
	h := &WebAccessAPIHandler{gateway: gw}
	res := &repository.WebAccessResource{BasicAuthPassword: "s3cret"}
	if err := h.encryptBasicAuthPassword(res); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.BasicAuthPassword != "" {
		t.Fatalf("plaintext must be cleared after encryption")
	}
	if res.BasicAuthPasswordEncrypted == "" {
		t.Fatalf("expected non-empty encrypted ciphertext")
	}
}

// --- HTTP: bad-ID branches (400) ---

func TestP1WebAcceApi_HandleTriggerHealthCheck_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleTriggerHealthCheck(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleDeleteDomain_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleDeleteDomain(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleGenerateCert_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleGenerateCert(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleGetCertStatus_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleGetCertStatus(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleGetHealthHistory_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleGetHealthHistory(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleCheckDNS_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleCheckDNS(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleSetupDNS_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleSetupDNS(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1WebAcceApi_HandleRemoveDNS_BadID(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	h.HandleRemoveDNS(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// --- HTTP: not-found branches driven by the unconfigured sqlmock DB (404) ---

func TestP1WebAcceApi_HandleTriggerHealthCheck_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleTriggerHealthCheck(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleDeleteDomain_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleDeleteDomain(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleGenerateCert_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleGenerateCert(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleGetCertStatus_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleGetCertStatus(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleGetHealthHistory_QueryError(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleGetHealthHistory(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleCheckDNS_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleCheckDNS(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleSetupDNS_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleSetupDNS(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1WebAcceApi_HandleRemoveDNS_NotFound(t *testing.T) {
	h, _ := p1WebAcceApiNewHandler(t)
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	h.HandleRemoveDNS(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}
