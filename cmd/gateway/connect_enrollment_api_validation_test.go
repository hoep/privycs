package main

// Coverage tests for connect_enrollment_api.go input-validation
// branches that return BEFORE any DB call (Phase F-243).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// ---------------------------------------------------------------------------
// HandleCreateConnectEnrollmentToken
// ---------------------------------------------------------------------------

func TestHandleCreateConnectEnrollmentToken_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleCreateConnectEnrollmentToken(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleCreateConnectEnrollmentToken_MissingLabel_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_id": 1}` // label missing
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateConnectEnrollmentToken(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "label") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleCreateConnectEnrollmentToken_MissingInterfaceID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"label": "x"}` // interface_id is 0 -> rejected
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleCreateConnectEnrollmentToken(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "interface_id") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleRevokeConnectEnrollmentToken
// ---------------------------------------------------------------------------

// CONTRACT PIN: token ID <= 0 is rejected with 400 ("Invalid token
// ID"). This includes empty path and non-numeric path -- both map
// to 0 via strconv.Atoi ignoring its error.
func TestHandleRevokeConnectEnrollmentToken_BadID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRevokeConnectEnrollmentToken(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleRevokeConnectEnrollmentToken_ZeroID_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "0"})
	w := httptest.NewRecorder()
	g.HandleRevokeConnectEnrollmentToken(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleConnectEnroll
// ---------------------------------------------------------------------------

func TestHandleConnectEnroll_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleConnectEnroll(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: token field is mandatory on the enrollment payload.
// Without it, the request never reaches ValidateAndConsumeConnectToken
// -- this avoids burning the no-such-token rate-limit budget on
// missing-field requests.
func TestHandleConnectEnroll_MissingToken_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	g.HandleConnectEnroll(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "token is required") {
		t.Errorf("wording: %s", w.Body.String())
	}
}
