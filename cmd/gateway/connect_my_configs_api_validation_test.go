package main

// Coverage tests for connect_my_configs_api.go validation
// branches (Phase F-307).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// myCfgClaimsCtx -- mirrors auth_middleware bare-string key.
//
//nolint:staticcheck // SA1029: must match auth_middleware untyped key
func myCfgClaimsCtx(parent context.Context) context.Context {
	return context.WithValue(parent, ctxKeyUserClaims, &JWTClaims{
		UserID: "test-user",
	})
}

func TestHandleDownloadMyConfig_NoClaims_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.handleDownloadMyConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleDownloadMyConfig_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = req.WithContext(myCfgClaimsCtx(req.Context()))
	req = mux.SetURLVars(req, map[string]string{"id": "wireguard-abc"})
	w := httptest.NewRecorder()
	g.handleDownloadMyConfig(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
