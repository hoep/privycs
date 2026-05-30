package main

// Coverage tests for connect_enrollment_v2_api.go input-validation
// branches that return BEFORE any DB/JWT call (Phase F-246).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// HandleConnectEnrollV2
// ---------------------------------------------------------------------------

func TestHandleConnectEnrollV2_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollV2(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleConnectEnrollV2_MissingToken_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollV2(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "token is required") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleConnectGetConfig
// ---------------------------------------------------------------------------

// CONTRACT PIN: missing Authorization header -> 401, before any DB
// or token-validation work. Cheap unauthenticated short-circuit.
func TestHandleConnectGetConfig_NoAuth_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	w := httptest.NewRecorder()
	g.HandleConnectGetConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

func TestHandleConnectGetConfig_BogusBearer_401(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "BasicNotBearer")
	w := httptest.NewRecorder()
	g.HandleConnectGetConfig(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Errorf("want 401, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleConnectEnrollQR
// ---------------------------------------------------------------------------

func TestHandleConnectEnrollQR_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleConnectEnrollQR_MissingLabel_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_id": 1}` // label missing
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "label") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleConnectEnrollQR_MissingInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"label":"x"}` // interface_id is 0
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleConnectEnrollQR(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
