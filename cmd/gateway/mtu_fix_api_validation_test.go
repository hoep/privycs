package main

// Coverage tests for mtu_fix_api.go validation branches
// (Phase F-306).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func TestHandleFixMTU_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleFixMTU(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// CONTRACT PIN: MTU bounded [1280, 1500]. 1280 is IPv6 minimum;
// 1500 is standard Ethernet. Outside this range -> 400 BEFORE the
// DB UPDATE.
func TestHandleFixMTU_TooLow_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_name":"wg0","new_mtu":500}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleFixMTU(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "1280") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleFixMTU_TooHigh_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	body := `{"interface_name":"wg0","new_mtu":9000}`
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString(body))
	req = mux.SetURLVars(req, map[string]string{"agent_id": "a-1"})
	w := httptest.NewRecorder()
	g.HandleFixMTU(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
