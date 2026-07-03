package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p2OpenClieConfGateway builds a Gateway backed by a sqlmock DatabaseManager
// with no expectations registered, so repository/generator calls fail and the
// handler returns its documented error status instead of panicking.
func p2OpenClieConfGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{
		dbManager: newSQLMockDBManager(t),
	}
}

func TestP2OpenClieConfDownloadBadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-number"})
	rec := httptest.NewRecorder()
	g.HandleDownloadOpenVPNClientConfig(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", rec.Code)
	}
}

func TestP2OpenClieConfDownloadDBError(t *testing.T) {
	g := p2OpenClieConfGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "42"})
	rec := httptest.NewRecorder()
	g.HandleDownloadOpenVPNClientConfig(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on repo lookup failure, got %d", rec.Code)
	}
}

func TestP2OpenClieConfQRCodeBadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "xyz"})
	rec := httptest.NewRecorder()
	g.HandleGetOpenVPNClientQRCode(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", rec.Code)
	}
}

func TestP2OpenClieConfQRCodeDBError(t *testing.T) {
	g := p2OpenClieConfGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x?format=png&size=200", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	rec := httptest.NewRecorder()
	g.HandleGetOpenVPNClientQRCode(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on repo lookup failure, got %d", rec.Code)
	}
}

func TestP2OpenClieConfUserConfigMissingUserID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": ""})
	rec := httptest.NewRecorder()
	g.HandleGetUserOpenVPNConfig(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", rec.Code)
	}
}

func TestP2OpenClieConfUserConfigDBError(t *testing.T) {
	g := p2OpenClieConfGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"user_id": "user-abc"})
	rec := httptest.NewRecorder()
	g.HandleGetUserOpenVPNConfig(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on repo query failure, got %d", rec.Code)
	}
}

func TestP2OpenClieConfRegenerateBadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "bad"})
	rec := httptest.NewRecorder()
	g.HandleRegenerateOpenVPNInterfaceConfigs(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", rec.Code)
	}
}

func TestP2OpenClieConfRegenerateDBError(t *testing.T) {
	g := p2OpenClieConfGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "11"})
	rec := httptest.NewRecorder()
	g.HandleRegenerateOpenVPNInterfaceConfigs(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on generator failure, got %d", rec.Code)
	}
}

func TestP2OpenClieConfPreviewBadID(t *testing.T) {
	g := &Gateway{}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "nope"})
	rec := httptest.NewRecorder()
	g.HandlePreviewOpenVPNClientConfig(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", rec.Code)
	}
}

func TestP2OpenClieConfPreviewDBError(t *testing.T) {
	g := p2OpenClieConfGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "99"})
	rec := httptest.NewRecorder()
	g.HandlePreviewOpenVPNClientConfig(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Errorf("want 500 on repo lookup failure, got %d", rec.Code)
	}
}
