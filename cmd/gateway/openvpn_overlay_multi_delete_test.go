package main

// Coverage tests for HandleMultiDeleteOpenVPNOverlayExits validation
// branches (Phase F-224).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHandleMultiDeleteOpenVPNOverlayExits_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.HandleMultiDeleteOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleMultiDeleteOpenVPNOverlayExits_EmptyList_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(`{"exit_ids":[]}`))
	w := httptest.NewRecorder()
	g.HandleMultiDeleteOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "No exit IDs provided") {
		t.Errorf("wording missing: %s", w.Body.String())
	}
}

// CONTRACT PIN: max 100 deletes per call. Without this guard, an
// admin could trigger a transaction that runs for many minutes
// and times out the HTTP request mid-flight.
func TestHandleMultiDeleteOpenVPNOverlayExits_TooMany_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	// Build 101 IDs.
	ids := "["
	for i := 0; i < 101; i++ {
		if i > 0 {
			ids += ","
		}
		ids += "1"
	}
	ids += "]"
	body := `{"exit_ids":` + ids + `}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	g.HandleMultiDeleteOpenVPNOverlayExits(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "100") {
		t.Errorf("wording must reference the 100 limit: %s", w.Body.String())
	}
}
