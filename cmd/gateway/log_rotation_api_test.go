package main

// Coverage tests for pure helpers in log_rotation_api.go (Phase F-207).
//
// Covers:
//   getLogRotationUserFromContext -- context-value fallback chain
//   getServiceSyncStatus           -- sync status state machine
//   HandleGetLogRotationConfig     -- missing/invalid agent_id branches
//   syncConfigToAgent              -- nil-gateway guard

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ============================================================================
// getLogRotationUserFromContext
// ============================================================================

// CONTRACT PIN: when no user / user_id keys are present, the
// function returns "system". This is the audit-log fallback when
// internal jobs (cron, periodic sync) trigger a config write.
func TestGetLogRotationUserFromContext_NoKeysReturnsSystem(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	if got := getLogRotationUserFromContext(req); got != "system" {
		t.Errorf("got %q want system", got)
	}
}

// The auth middleware stores only *JWTClaims; the logged-in admin's e-mail
// must be recorded, not "system".
func TestGetLogRotationUserFromContext_ClaimsEmail(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims,
		&JWTClaims{UserID: "u-7", Email: "ops@example.test"}))
	if got := getLogRotationUserFromContext(req); got != "ops@example.test" {
		t.Errorf("got %q want the claims e-mail", got)
	}
	req = req.WithContext(context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u-7"}))
	if got := getLogRotationUserFromContext(req); got != "u-7" {
		t.Errorf("got %q want the claims user id", got)
	}
}

// CONTRACT PIN: the "user" key wins over "user_id" (the explicit
// username is preferred over the canonical ID for audit logs).
func TestGetLogRotationUserFromContext_UserKeyWins(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	//nolint:staticcheck // matches production code's untyped context key
	ctx := context.WithValue(req.Context(), ctxKeyUser, "alice")
	//nolint:staticcheck
	ctx = context.WithValue(ctx, ctxKeyUserID, "u-42")
	req = req.WithContext(ctx)
	if got := getLogRotationUserFromContext(req); got != "alice" {
		t.Errorf("got %q want alice", got)
	}
}

// CONTRACT PIN: when only user_id is present, it's returned as
// the fallback (instead of "system").
func TestGetLogRotationUserFromContext_UserIDFallback(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	//nolint:staticcheck
	ctx := context.WithValue(req.Context(), ctxKeyUserID, "u-42")
	req = req.WithContext(ctx)
	if got := getLogRotationUserFromContext(req); got != "u-42" {
		t.Errorf("got %q want u-42", got)
	}
}

// ============================================================================
// getServiceSyncStatus
// ============================================================================

// CONTRACT PIN: applied == nil -> "pending" (the agent hasn't
// reported a current state yet). applied + desired -> "synced"
// (best-effort; deep comparison is a TODO per the comment).
func TestGetServiceSyncStatus_AppliedNilPending(t *testing.T) {
	t.Parallel()
	if got := getServiceSyncStatus(&LogRotationServiceConfig{}, nil); got != "pending" {
		t.Errorf("got %q want pending", got)
	}
}

func TestGetServiceSyncStatus_DesiredNilUnknown(t *testing.T) {
	t.Parallel()
	if got := getServiceSyncStatus(nil, &LogRotationFullConfig{}); got != "unknown" {
		t.Errorf("got %q want unknown", got)
	}
}

func TestGetServiceSyncStatus_BothPresentSynced(t *testing.T) {
	t.Parallel()
	got := getServiceSyncStatus(&LogRotationServiceConfig{},
		&LogRotationFullConfig{})
	if got != "synced" {
		t.Errorf("got %q want synced", got)
	}
}

// ============================================================================
// HandleGetLogRotationConfig
// ============================================================================

func TestHandleGetLogRotationConfig_MissingAgentID_400(t *testing.T) {
	t.Parallel()
	h := &LogRotationAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agent_id": ""})
	w := httptest.NewRecorder()
	h.HandleGetLogRotationConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleGetLogRotationConfig_InvalidAgentID_400(t *testing.T) {
	t.Parallel()
	h := &LogRotationAPIHandler{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	// Use an obviously-bad ID with special chars to fail isValidAgentID.
	req = mux.SetURLVars(req, map[string]string{"agent_id": "DROP TABLE x"})
	w := httptest.NewRecorder()
	h.HandleGetLogRotationConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "invalid agent_id") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// ============================================================================
// syncConfigToAgent -- nil gateway
// ============================================================================

// CONTRACT PIN: nil gateway -> silent return (logged warning).
// The bootstrap path before the gateway is fully wired.
func TestSyncConfigToAgent_NilGatewayNoOp(t *testing.T) {
	t.Parallel()
	h := &LogRotationAPIHandler{gateway: nil}
	// Must not panic.
	h.syncConfigToAgent("agent-1", &LogRotationFullConfig{})
}
