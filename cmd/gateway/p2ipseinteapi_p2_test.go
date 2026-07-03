package main

// Coverage tests for ipsec_interfaces_api.go.
//
// Strategy: exercise only the pre-DB / early-DB-error branches of the
// handlers via httptest + the shared no-expectations sqlmock DB manager
// (newSQLMockDBManager), and call the pure-ish deployIPSecInterfaceToAgent
// helper directly expecting a load error. Happy paths are skipped since
// they require deep multi-column repository scans that are fragile to
// mock reliably.

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func p2ipseinteapiGateway(t *testing.T) *Gateway {
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p2ipseinteapiRouter(gw *Gateway) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/interfaces", gw.HandleCreateIPSecInterface).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}", gw.HandleUpdateIPSecInterface).Methods(http.MethodPut)
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}", gw.HandleDeleteIPSecInterface).Methods(http.MethodDelete)
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}/start", gw.HandleStartIPSecInterface).Methods(http.MethodPost)
	r.HandleFunc("/api/v1/ipsec/interfaces/{id}/restart", gw.HandleRestartIPSecInterface).Methods(http.MethodPost)
	return r
}

// ---------------------------------------------------------------------
// HandleCreateIPSecInterface
// ---------------------------------------------------------------------

func TestP2IpseInteApiCreate_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := p2ipseinteapiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2IpseInteApiCreate_MissingRequiredFieldsReturns400(t *testing.T) {
	t.Parallel()
	gw := p2ipseinteapiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecInterface(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "required") {
		t.Errorf("unexpected body: %s", w.Body.String())
	}
}

func TestP2IpseInteApiCreate_AgentNotFoundReturns404(t *testing.T) {
	t.Parallel()
	gw := p2ipseinteapiGateway(t)
	body := `{"agent_id":"nonexistent-agent","interface_name":"ipsec0","auth_method":"psk"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces", bytes.NewBufferString(body))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecInterface(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleUpdateIPSecInterface
// ---------------------------------------------------------------------

func TestP2IpseInteApiUpdate_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/abc", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2IpseInteApiUpdate_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/interfaces/5", bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	// No sqlmock expectations configured -> the interface lookup query
	// fails with a generic (non ErrNoRows) error -> 500.
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleDeleteIPSecInterface
// ---------------------------------------------------------------------

func TestP2IpseInteApiDelete_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/interfaces/abc", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2IpseInteApiDelete_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/interfaces/7", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleStartIPSecInterface
// ---------------------------------------------------------------------

func TestP2IpseInteApiStart_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/abc/start", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2IpseInteApiStart_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/9/start", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// HandleRestartIPSecInterface
// ---------------------------------------------------------------------

func TestP2IpseInteApiRestart_InvalidIDReturns400(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/abc/restart", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d (%s)", w.Code, w.Body.String())
	}
}

func TestP2IpseInteApiRestart_DBErrorReturns500(t *testing.T) {
	t.Parallel()
	router := p2ipseinteapiRouter(p2ipseinteapiGateway(t))
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/interfaces/11/restart", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body.String())
	}
}

// ---------------------------------------------------------------------
// deployIPSecInterfaceToAgent (pure-ish: DB load + agent lookup)
// ---------------------------------------------------------------------

func TestP2IpseInteApiDeployIPSecInterfaceToAgent_LoadErrorReturnsWrappedError(t *testing.T) {
	t.Parallel()
	gw := p2ipseinteapiGateway(t)
	err := gw.deployIPSecInterfaceToAgent(context.Background(), 123)
	if err == nil {
		t.Fatal("expected error when the interface load query fails, got nil")
	}
	if !strings.Contains(err.Error(), "load ipsec interface") {
		t.Errorf("unexpected error message: %v", err)
	}
}
