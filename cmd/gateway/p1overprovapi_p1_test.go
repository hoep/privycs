package main

import (
	"bytes"
	"context"
	"database/sql"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/overlay-service/application/use_cases"
)

func p1OverProvApiNewHandler(t *testing.T) *OverlayProviderAPIHandler {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	g := &Gateway{
		agents: map[string]*AgentConnection{},
	}
	return NewOverlayProviderAPIHandler(func() *sql.DB { return db }, g)
}

// --- HandleImportProvider ---

func TestP1OverProvApiHandleImportProvider_BadJSON(t *testing.T) {
	h := p1OverProvApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/providers/import", bytes.NewBufferString("{not json"))
	rec := httptest.NewRecorder()
	h.HandleImportProvider(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- HandleActivateProvider ---

func TestP1OverProvApiHandleActivateProvider_BadJSON(t *testing.T) {
	h := p1OverProvApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/providers/activate", bytes.NewBufferString("{not json"))
	rec := httptest.NewRecorder()
	h.HandleActivateProvider(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- HandleSelectBestEndpoint ---

func TestP1OverProvApiHandleSelectBestEndpoint_BadJSON(t *testing.T) {
	h := p1OverProvApiNewHandler(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/overlay/select-best-endpoint", bytes.NewBufferString("{not json"))
	rec := httptest.NewRecorder()
	h.HandleSelectBestEndpoint(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// --- getUserIDFromContext ---

func TestP1OverProvApiGetUserIDFromContext_NoClaims(t *testing.T) {
	h := p1OverProvApiNewHandler(t)
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	if got := h.getUserIDFromContext(req); got != nil {
		t.Errorf("expected nil user ID without claims, got %v", *got)
	}
}

func TestP1OverProvApiGetUserIDFromContext_WithClaims(t *testing.T) {
	h := p1OverProvApiNewHandler(t)
	claims := &JWTClaims{UserID: "user-123"}
	ctx := context.WithValue(context.Background(), ctxKeyUserClaims, claims)
	req := httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx)
	got := h.getUserIDFromContext(req)
	if got == nil || *got != "user-123" {
		t.Errorf("expected user ID 'user-123', got %v", got)
	}
}

// --- sendOverlaySwitchCommand ---

func TestP1OverProvApiSendOverlaySwitchCommand_AgentNotFoundDBError(t *testing.T) {
	h := p1OverProvApiNewHandler(t)
	cfg := &use_cases.ActivateResponse{
		InterfaceID:  1,
		ProviderName: "test-provider",
		Endpoint:     "1.2.3.4:51820",
		PublicKey:    "pubkey",
		AllowedIPs:   "0.0.0.0/0",
	}
	// GetInterfaceAgentID fails against the mock DB -> agent not found -> error.
	err := h.sendOverlaySwitchCommand(context.Background(), cfg)
	if err == nil {
		t.Fatalf("expected error when agent cannot be resolved, got nil")
	}
}
