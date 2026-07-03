package main

// Coverage tests for openvpn_overlay_exits_api.go.
//
// Strategy: httptest + shared no-expectations sqlmock DB manager so any
// repository call naturally errors out and the handler takes its
// documented error branch. sendOpenVPNOverlayExitUpdate is exercised
// directly with a disconnected agent (safe, no goroutine/network access).

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
)

func p2openoverexit1Gateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t), agents: map[string]*AgentConnection{}}
}

func p2openoverexit1Router(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/openvpn/overlay/exits/{id}", gw.HandleUpdateOpenVPNOverlayExit).Methods(http.MethodPut)
	r.HandleFunc("/api/v1/openvpn/overlay/exits/{id}", gw.HandleDeleteOpenVPNOverlayExit).Methods(http.MethodDelete)
	r.HandleFunc("/api/v1/openvpn/overlay/exits/multi-delete", gw.HandleMultiDeleteOpenVPNOverlayExits).Methods(http.MethodPost)
	return r
}

// ---------------------------------------------------------------------
// HandleUpdateOpenVPNOverlayExit
// ---------------------------------------------------------------------

func TestP2OpenOverExit1Update_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/abc", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2OpenOverExit1Update_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/5", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2OpenOverExit1Update_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/overlay/exits/5", bytes.NewBufferString(`{"description":"x"}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	// GetByID against the mock DB fails with a generic (non "exit not
	// found") error -> handler falls into its internal-error branch.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleDeleteOpenVPNOverlayExit
// ---------------------------------------------------------------------

func TestP2OpenOverExit1Delete_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn/overlay/exits/abc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2OpenOverExit1Delete_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/openvpn/overlay/exits/7", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleMultiDeleteOpenVPNOverlayExits
// ---------------------------------------------------------------------

func TestP2OpenOverExit1MultiDelete_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/multi-delete", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2OpenOverExit1MultiDelete_EmptyExitIDsReturns400(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/multi-delete", bytes.NewBufferString(`{"exit_ids":[]}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2OpenOverExit1MultiDelete_TooManyExitIDsReturns400(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	ids := "[" + strings.TrimSuffix(strings.Repeat("1,", 101), ",") + "]"
	body := `{"exit_ids":` + ids + `}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/multi-delete", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2OpenOverExit1MultiDelete_AllLookupsFailReturnsSummary(t *testing.T) {
	t.Parallel()
	router := p2openoverexit1Router(p2openoverexit1Gateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/overlay/exits/multi-delete", bytes.NewBufferString(`{"exit_ids":[1,2]}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	// Every per-exit GetByID fails against the mock DB (no expectations),
	// which the handler tolerates and reports back as skipped/failed with
	// a 200 (success reflects whether "failed" is empty).
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// sendOpenVPNOverlayExitUpdate
// ---------------------------------------------------------------------

func TestP2OpenOverExit1SendOpenVPNOverlayExitUpdate_AgentNotConnectedNoPanic(t *testing.T) {
	t.Parallel()
	gw := p2openoverexit1Gateway(t)
	exit := &entities.OpenVPNOverlayExit{ID: 1, ExitName: "exit-1", ProviderID: 1}
	// Should simply log a warning and return -- no panic, no network I/O.
	gw.sendOpenVPNOverlayExitUpdate("disconnected-agent", exit)
}
