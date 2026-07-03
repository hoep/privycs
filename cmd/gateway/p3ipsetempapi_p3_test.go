package main

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p3IpseTempApiRouter builds a minimal mux router for a single handler.
func p3IpseTempApiRouter(method, path string, handler http.HandlerFunc) *mux.Router {
	r := mux.NewRouter()
	r.HandleFunc(path, handler).Methods(method)
	return r
}

func TestP3IpseTempApiHandleListIPSecTemplates_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates", nil)
	w := httptest.NewRecorder()

	gw.HandleListIPSecTemplates(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleGetIPSecTemplate_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3IpseTempApiRouter(http.MethodGet, "/api/v1/ipsec/templates/{id}", gw.HandleGetIPSecTemplate)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates/not-a-number", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleGetIPSecTemplate_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3IpseTempApiRouter(http.MethodGet, "/api/v1/ipsec/templates/{id}", gw.HandleGetIPSecTemplate)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleUpdateIPSecTemplate_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3IpseTempApiRouter(http.MethodPut, "/api/v1/ipsec/templates/{id}", gw.HandleUpdateIPSecTemplate)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/templates/not-a-number",
		bytes.NewBufferString(`{}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleUpdateIPSecTemplate_InvalidBody(t *testing.T) {
	gw := &Gateway{}
	router := p3IpseTempApiRouter(http.MethodPut, "/api/v1/ipsec/templates/{id}", gw.HandleUpdateIPSecTemplate)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/templates/1",
		bytes.NewBufferString("not-json"))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleUpdateIPSecTemplate_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3IpseTempApiRouter(http.MethodPut, "/api/v1/ipsec/templates/{id}", gw.HandleUpdateIPSecTemplate)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/templates/1",
		bytes.NewBufferString(`{"template_name":"new-name"}`))
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleListIPSecTemplatesByInterface_NonNumericID(t *testing.T) {
	gw := &Gateway{}
	router := p3IpseTempApiRouter(http.MethodGet, "/api/v1/ipsec/interfaces/{id}/templates",
		gw.HandleListIPSecTemplatesByInterface)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/not-a-number/templates", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d, body=%s", w.Code, w.Body.String())
	}
}

func TestP3IpseTempApiHandleListIPSecTemplatesByInterface_DBError(t *testing.T) {
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	router := p3IpseTempApiRouter(http.MethodGet, "/api/v1/ipsec/interfaces/{id}/templates",
		gw.HandleListIPSecTemplatesByInterface)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/1/templates", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code < 400 {
		t.Errorf("expected error status, got %d, body=%s", w.Code, w.Body.String())
	}
}
