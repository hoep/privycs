package main

// Coverage tests for agent_config_endpoints.go validation branches
// (Phase F-309).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleUpdatePublicEndpoints_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.handleUpdatePublicEndpoints(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleAgentReportPublicEndpoints_BadJSON_400(t *testing.T) {
	t.Parallel()
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()
	g.handleAgentReportPublicEndpoints(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
