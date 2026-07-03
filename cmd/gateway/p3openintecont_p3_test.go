package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p3OpenInteContRouter builds a minimal mux router for a single handler bound
// to the OpenVPN interface {id} path, mirroring the pattern used by sibling
// openvpn_interfaces_api tests.
func p3OpenInteContRouter(method, path string, handler http.HandlerFunc) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestP3OpenInteContHandleStartOpenVPNInterface_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/start", gw.HandleStartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/not-a-number/start", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleStartOpenVPNInterface_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/start", gw.HandleStartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/start", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleStopOpenVPNInterface_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/stop", gw.HandleStopOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/abc/stop", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleStopOpenVPNInterface_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/stop", gw.HandleStopOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/stop", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleRestartOpenVPNInterface_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/restart", gw.HandleRestartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/xyz/restart", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleRestartOpenVPNInterface_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/restart", gw.HandleRestartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/restart", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleGetOpenVPNInterfaceStatus_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3OpenInteContRouter(http.MethodGet,
		"/api/v1/openvpn/interfaces/{id}/status", gw.HandleGetOpenVPNInterfaceStatus)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/not-numeric/status", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleGetOpenVPNInterfaceStatus_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3OpenInteContRouter(http.MethodGet,
		"/api/v1/openvpn/interfaces/{id}/status", gw.HandleGetOpenVPNInterfaceStatus)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/1/status", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleSetOpenVPNAutostart_InvalidBody(t *testing.T) {
	gw := &Gateway{}
	router := p3OpenInteContRouter(http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}/autostart", gw.HandleSetOpenVPNAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleSetOpenVPNAutostart_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3OpenInteContRouter(http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}/autostart", gw.HandleSetOpenVPNAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/not-a-number/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3OpenInteContHandleSetOpenVPNAutostart_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3OpenInteContRouter(http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}/autostart", gw.HandleSetOpenVPNAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}
