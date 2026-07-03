package main

import (
	"bytes"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func p2IpseTempApiNewGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

func TestP2IpseTempApiHandleListIPSecTemplates_DBError(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/ipsec/templates", nil)
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplates(rec, req)

	if rec.Code != 500 {
		t.Errorf("expected 500 on DB query error, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleGetIPSecTemplate_InvalidID(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/ipsec/templates/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleGetIPSecTemplate(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleGetIPSecTemplate_DBError(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/ipsec/templates/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleGetIPSecTemplate(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected error status on DB query error, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleUpdateIPSecTemplate_InvalidID(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/ipsec/templates/abc", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleUpdateIPSecTemplate_InvalidBody(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/ipsec/templates/1", bytes.NewBufferString(`{not-json`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid body, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleUpdateIPSecTemplate_DBError(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("PUT", "/api/v1/ipsec/templates/1", bytes.NewBufferString(`{"template_name":"x"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected error status on DB query error, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleListIPSecTemplatesByInterface_InvalidID(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/ipsec/interfaces/abc/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplatesByInterface(rec, req)

	if rec.Code != 400 {
		t.Errorf("expected 400 for invalid id, got %d", rec.Code)
	}
}

func TestP2IpseTempApiHandleListIPSecTemplatesByInterface_DBError(t *testing.T) {
	g := p2IpseTempApiNewGateway(t)
	req := httptest.NewRequest("GET", "/api/v1/ipsec/interfaces/1/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplatesByInterface(rec, req)

	if rec.Code < 400 {
		t.Errorf("expected error status on DB query error, got %d", rec.Code)
	}
}
