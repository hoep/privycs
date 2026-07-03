package main

import (
	"context"
	"database/sql"
	"math"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// p2UserSettApiNewAPI builds a *UserSettingsAPI whose getDB returns a
// sqlmock database with no expectations registered, so repository calls
// error out deterministically without hitting a real database.
func p2UserSettApiNewAPI(t *testing.T) *UserSettingsAPI {
	t.Helper()
	db, _, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewUserSettingsAPI(func() *sql.DB { return db }, &Gateway{})
}

// --- safeIntToInt32 ---

func TestP2UserSettApiSafeIntToInt32_InRange(t *testing.T) {
	v, err := safeIntToInt32(120)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if v != 120 {
		t.Errorf("expected 120, got %d", v)
	}
}

func TestP2UserSettApiSafeIntToInt32_TooLarge(t *testing.T) {
	_, err := safeIntToInt32(math.MaxInt32 + 1)
	if err == nil {
		t.Fatalf("expected error for value exceeding MaxInt32")
	}
}

func TestP2UserSettApiSafeIntToInt32_TooSmall(t *testing.T) {
	_, err := safeIntToInt32(math.MinInt32 - 1)
	if err == nil {
		t.Fatalf("expected error for value less than MinInt32")
	}
}

func TestP2UserSettApiSafeIntToInt32_Boundaries(t *testing.T) {
	if _, err := safeIntToInt32(math.MaxInt32); err != nil {
		t.Errorf("MaxInt32 should be valid, got error: %v", err)
	}
	if _, err := safeIntToInt32(math.MinInt32); err != nil {
		t.Errorf("MinInt32 should be valid, got error: %v", err)
	}
}

// --- UpdateUserSettings ---

func TestP2UserSettApiUpdateUserSettings_Unauthorized(t *testing.T) {
	api := p2UserSettApiNewAPI(t)
	req := httptest.NewRequest("PUT", "/api/v1/user/settings", nil)
	rec := httptest.NewRecorder()

	api.UpdateUserSettings(rec, req)

	if rec.Code != 401 {
		t.Errorf("expected 401 without user claims, got %d", rec.Code)
	}
}

func TestP2UserSettApiUpdateUserSettings_InvalidBody(t *testing.T) {
	api := p2UserSettApiNewAPI(t)
	req := httptest.NewRequest("PUT", "/api/v1/user/settings", strings.NewReader("{not json"))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.UpdateUserSettings(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP2UserSettApiUpdateUserSettings_DBError(t *testing.T) {
	api := p2UserSettApiNewAPI(t)
	req := httptest.NewRequest("PUT", "/api/v1/user/settings", strings.NewReader(`{"theme":"dark"}`))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.UpdateUserSettings(rec, req)

	if rec.Code != 500 {
		t.Errorf("expected 500 from unmocked DB error path (EnsureUserSettings), got %d", rec.Code)
	}
}

// --- PatchUserSettings ---

func TestP2UserSettApiPatchUserSettings_Unauthorized(t *testing.T) {
	api := p2UserSettApiNewAPI(t)
	req := httptest.NewRequest("PATCH", "/api/v1/user/settings", nil)
	rec := httptest.NewRecorder()

	api.PatchUserSettings(rec, req)

	if rec.Code != 401 {
		t.Errorf("expected 401 without user claims, got %d", rec.Code)
	}
}

func TestP2UserSettApiPatchUserSettings_InvalidBody(t *testing.T) {
	api := p2UserSettApiNewAPI(t)
	req := httptest.NewRequest("PATCH", "/api/v1/user/settings", strings.NewReader("{not json"))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.PatchUserSettings(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid JSON body, got %d", rec.Code)
	}
}

func TestP2UserSettApiPatchUserSettings_DBError(t *testing.T) {
	api := p2UserSettApiNewAPI(t)
	req := httptest.NewRequest("PATCH", "/api/v1/user/settings", strings.NewReader(`{"theme":"dark"}`))
	ctx := context.WithValue(req.Context(), ctxKeyUserClaims, &JWTClaims{UserID: "u1"})
	req = req.WithContext(ctx)
	rec := httptest.NewRecorder()

	api.PatchUserSettings(rec, req)

	if rec.Code != 500 {
		t.Errorf("expected 500 from unmocked DB error path (EnsureUserSettings), got %d", rec.Code)
	}
}
