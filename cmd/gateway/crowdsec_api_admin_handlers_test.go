package main

// Coverage tests for crowdsec_api_admin_http.go (Phase F-228).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleBlockIP_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleBlockIP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleBlockIP_BadIPCIDR_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"ip_address":"not-an-ip","decision_type":"ban","duration":"1h"}`
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.handleBlockIP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
