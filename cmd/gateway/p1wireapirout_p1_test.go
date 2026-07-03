package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
)

// p1WireApiRoutmkHandler builds a WireGuardAPIHandler backed by a sqlmock DB
// (queries error out, exercising the handler's DB-error branches).
func p1WireApiRoutmkHandler(t *testing.T) *WireGuardAPIHandler {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	peersRepo := repository.NewVPNPeersRepository(db)
	integration := NewWireGuardIntegration(peersRepo, nil, nil)
	return NewWireGuardAPIHandler(integration, peersRepo)
}

func TestP1WireApiRoutNewWireGuardAPIHandler(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	if h == nil {
		t.Fatal("expected non-nil handler")
	}
	if h.integration == nil || h.peersRepo == nil {
		t.Error("expected integration and peersRepo to be set")
	}
}

func TestP1WireApiRoutGenerateUserConfigDBError(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wireguard/users/user-1/config", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": "user-1"})
	rec := httptest.NewRecorder()

	h.GenerateUserConfig(rec, req)

	// ListUserPeers fails against the mock DB (no expectations) -> 500.
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1WireApiRoutGenerateUserConfigBadInterfaceIDIgnored(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wireguard/users/user-1/config?interface_id=not-a-number", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": "user-1"})
	rec := httptest.NewRecorder()

	// A malformed interface_id is just logged (Sscanf error swallowed), then
	// falls through to the same DB-error path.
	h.GenerateUserConfig(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1WireApiRoutDownloadUserConfigDBError(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/wireguard/users/user-2/config/download", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": "user-2"})
	rec := httptest.NewRecorder()

	h.DownloadUserConfig(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d", rec.Code)
	}
}

func TestP1WireApiRoutGenerateKeyPairDoesNotPanic(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/wireguard/keypair", nil)
	rec := httptest.NewRecorder()

	// Depends on the "wg" binary being present on the test host; either
	// outcome (200 success or 500 exec failure) is acceptable -- we only
	// assert it completes without panicking and returns a valid HTTP status.
	h.GenerateKeyPair(rec, req)
	if rec.Code != http.StatusOK && rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 200 or 500, got %d", rec.Code)
	}
}

func TestP1WireApiRoutLookupPeerByPublicKeyMissingParam(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peers/lookup", nil)
	rec := httptest.NewRecorder()

	h.LookupPeerByPublicKey(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestP1WireApiRoutLookupPeerByPublicKeyDBError(t *testing.T) {
	h := p1WireApiRoutmkHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/vpn/peers/lookup?public_key=abc123", nil)
	rec := httptest.NewRecorder()

	h.LookupPeerByPublicKey(rec, req)
	// GetPeerByPublicKey fails against the mock DB (no expectations) -> 404.
	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}
