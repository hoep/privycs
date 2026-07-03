package main

// Coverage for cmd/gateway/openvpn_interfaces_control.go
// Prefix: P4OpenInteCont
//
// All five handlers funnel through prepareOpenVPNControlContext, which
// parses {id} from the URL and then looks up the interface via the DB.
// A non-numeric id 400s before any DB access; a numeric id with a
// DB that errors on every query (sqlmock, no expectations registered)
// exercises the "failed to retrieve interface" 5xx branch.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p4OpenInteContRouter(method, path string, handler http.HandlerFunc) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestP4OpenInteContHandleStartOpenVPNInterfaceNonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p4OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/start", gw.HandleStartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/not-a-number/start", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleStartOpenVPNInterfaceDBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p4OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/start", gw.HandleStartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/start", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleStopOpenVPNInterfaceNonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p4OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/stop", gw.HandleStopOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/abc/stop", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleStopOpenVPNInterfaceDBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p4OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/stop", gw.HandleStopOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/stop", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleRestartOpenVPNInterfaceNonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p4OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/restart", gw.HandleRestartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/xyz/restart", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleRestartOpenVPNInterfaceDBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p4OpenInteContRouter(http.MethodPost,
		"/api/v1/openvpn/interfaces/{id}/restart", gw.HandleRestartOpenVPNInterface)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/openvpn/interfaces/1/restart", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleGetOpenVPNInterfaceStatusNonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p4OpenInteContRouter(http.MethodGet,
		"/api/v1/openvpn/interfaces/{id}/status", gw.HandleGetOpenVPNInterfaceStatus)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/not-numeric/status", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleGetOpenVPNInterfaceStatusDBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p4OpenInteContRouter(http.MethodGet,
		"/api/v1/openvpn/interfaces/{id}/status", gw.HandleGetOpenVPNInterfaceStatus)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/openvpn/interfaces/1/status", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleSetOpenVPNAutostartInvalidBody(t *testing.T) {
	gw := &Gateway{}
	router := p4OpenInteContRouter(http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}/autostart", gw.HandleSetOpenVPNAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleSetOpenVPNAutostartNonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p4OpenInteContRouter(http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}/autostart", gw.HandleSetOpenVPNAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/not-a-number/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP4OpenInteContHandleSetOpenVPNAutostartDBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p4OpenInteContRouter(http.MethodPut,
		"/api/v1/openvpn/interfaces/{id}/autostart", gw.HandleSetOpenVPNAutostart)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/openvpn/interfaces/1/autostart",
		bytes.NewBufferString(`{"autostart":true}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}
