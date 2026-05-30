package main

// Validation-branch coverage tests for ipsec_pki_api.go (Phase F-100).
// Same pattern as F-97/F-98/F-99 -- early-return 400 paths.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// =========================================================================
// HandleGetIPSecCA / Delete -- mux.Vars id validation
// =========================================================================

func newIPSecCAIDRouter(method string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/ca/{id}", handler).Methods(method)
	return r
}

func TestHandleGetIPSecCA_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCAIDRouter(http.MethodGet, gw.HandleGetIPSecCA)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/ca/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid CA ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleDeleteIPSecCA_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCAIDRouter(http.MethodDelete, gw.HandleDeleteIPSecCA)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/ipsec/ca/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleCreateIPSecCA -- JSON + required fields
// =========================================================================

func TestHandleCreateIPSecCA_BadJSONReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca",
		bytes.NewBufferString("{not-json"))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid request body") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecCA_MissingAgentIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca",
		bytes.NewBufferString(`{"name":"ca","common_name":"cn"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "agent_id and name are required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleCreateIPSecCA_MissingNameReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca",
		bytes.NewBufferString(`{"agent_id":"a","common_name":"cn"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleCreateIPSecCA_MissingCommonNameReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/ca",
		bytes.NewBufferString(`{"agent_id":"a","name":"ca"}`))
	w := httptest.NewRecorder()
	gw.HandleCreateIPSecCA(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "common_name is required") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

// =========================================================================
// HandleGetIPSecCertificates / HandleIssueIPSecCertificate -- ca id
// =========================================================================

func newIPSecCACertsRouter(method string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/ca/{id}/certificates",
		handler).Methods(method)
	return r
}

func TestHandleGetIPSecCertificates_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCACertsRouter(http.MethodGet,
		gw.HandleGetIPSecCertificates)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/ca/not-a-number/certificates", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleIssueIPSecCertificate_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCACertsRouter(http.MethodPost,
		gw.HandleIssueIPSecCertificate)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/ca/not-a-number/certificates",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

// =========================================================================
// HandleRevokeIPSecCertificate / HandleRegenerateIPSecCertificate /
// HandleDownloadIPSecCertificate -- cert id validation
// =========================================================================

func newIPSecCertIDRouter(method, suffix string,
	handler func(http.ResponseWriter, *http.Request)) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc("/api/v1/ipsec/certificates/{id}"+suffix,
		handler).Methods(method)
	return r
}

func TestHandleRevokeIPSecCertificate_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCertIDRouter(http.MethodDelete, "",
		gw.HandleRevokeIPSecCertificate)
	req := httptest.NewRequest(http.MethodDelete,
		"/api/v1/ipsec/certificates/not-a-number", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Invalid certificate ID") {
		t.Errorf("unexpected msg: %s", w.Body.String())
	}
}

func TestHandleRegenerateIPSecCertificate_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCertIDRouter(http.MethodPost, "/regenerate",
		gw.HandleRegenerateIPSecCertificate)
	req := httptest.NewRequest(http.MethodPost,
		"/api/v1/ipsec/certificates/not-a-number/regenerate", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}

func TestHandleDownloadIPSecCertificate_NonNumericIDReturns400(t *testing.T) {
	t.Parallel()
	gw := &Gateway{}
	router := newIPSecCertIDRouter(http.MethodGet, "/download",
		gw.HandleDownloadIPSecCertificate)
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/ipsec/certificates/not-a-number/download", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", w.Code)
	}
}
