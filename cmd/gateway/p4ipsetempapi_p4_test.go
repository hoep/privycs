package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

// p4ipsetempapiGateway builds a Gateway whose dbManager resolves to a sqlmock
// DB with no expectations registered, so any query issued against it errors
// out and the handler returns its documented error status.
func p4ipsetempapiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func p4ipsetempapiReq(method, url string, body string, vars map[string]string) *http.Request {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, url, nil)
	} else {
		r = httptest.NewRequest(method, url, strings.NewReader(body))
	}
	if vars != nil {
		r = mux.SetURLVars(r, vars)
	}
	return r
}

// TestP4IpseTempApiHandleListIPSecTemplatesDBError verifies a DB error on the
// list query yields a 500.
func TestP4IpseTempApiHandleListIPSecTemplatesDBError(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodGet, "/api/v1/ipsec/templates", "", nil)
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplates(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleGetIPSecTemplateInvalidID verifies a non-numeric id
// path var yields a 400 before any DB access.
func TestP4IpseTempApiHandleGetIPSecTemplateInvalidID(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodGet, "/api/v1/ipsec/templates/abc", "", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleGetIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleGetIPSecTemplateDBError verifies a valid numeric ID
// with a failing DB query yields a 500.
func TestP4IpseTempApiHandleGetIPSecTemplateDBError(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodGet, "/api/v1/ipsec/templates/1", "", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleGetIPSecTemplate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleUpdateIPSecTemplateInvalidID verifies a non-numeric
// id path var yields a 400 before any body parsing or DB access.
func TestP4IpseTempApiHandleUpdateIPSecTemplateInvalidID(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodPut, "/api/v1/ipsec/templates/abc", "{}", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleUpdateIPSecTemplateInvalidJSON verifies a malformed
// JSON body yields a 400.
func TestP4IpseTempApiHandleUpdateIPSecTemplateInvalidJSON(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodPut, "/api/v1/ipsec/templates/1", "{not-json", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleUpdateIPSecTemplateDBError verifies a valid ID and
// body with a failing DB lookup yields a 500.
func TestP4IpseTempApiHandleUpdateIPSecTemplateDBError(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodPut, "/api/v1/ipsec/templates/1", `{"description":"x"}`, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleListIPSecTemplatesByInterfaceInvalidID verifies a
// non-numeric interface id path var yields a 400.
func TestP4IpseTempApiHandleListIPSecTemplatesByInterfaceInvalidID(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodGet, "/api/v1/ipsec/interfaces/abc/templates", "", map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplatesByInterface(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d body=%s", rec.Code, rec.Body.String())
	}
}

// TestP4IpseTempApiHandleListIPSecTemplatesByInterfaceDBError verifies a valid
// numeric interface ID with a failing DB query yields a 500.
func TestP4IpseTempApiHandleListIPSecTemplatesByInterfaceDBError(t *testing.T) {
	g := p4ipsetempapiGateway(t)
	req := p4ipsetempapiReq(http.MethodGet, "/api/v1/ipsec/interfaces/1/templates", "", map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplatesByInterface(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("expected 500, got %d body=%s", rec.Code, rec.Body.String())
	}
}
