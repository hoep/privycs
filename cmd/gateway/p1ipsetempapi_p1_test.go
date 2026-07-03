package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p1ipsetempapiGateway builds a minimal *Gateway backed by a sqlmock DB with no
// expectations registered (any query errors out).
func p1ipsetempapiGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// TestP1IpseTempApiHandleListIPSecTemplatesDBError verifies a DB query error yields 500.
func TestP1IpseTempApiHandleListIPSecTemplatesDBError(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates", nil)
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplates(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleGetIPSecTemplateInvalidID verifies a non-numeric ID yields 400.
func TestP1IpseTempApiHandleGetIPSecTemplateInvalidID(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleGetIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleGetIPSecTemplateDBError verifies a valid ID with a DB error yields 500.
func TestP1IpseTempApiHandleGetIPSecTemplateDBError(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/templates/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleGetIPSecTemplate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleCreateIPSecTemplateBadBody verifies invalid JSON yields 400.
func TestP1IpseTempApiHandleCreateIPSecTemplateBadBody(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/templates", bytes.NewBufferString("{invalid"))
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleCreateIPSecTemplateMissingName verifies an empty
// template_name is rejected before any DB call.
func TestP1IpseTempApiHandleCreateIPSecTemplateMissingName(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	body, _ := json.Marshal(CreateIPSecTemplateRequest{TemplateName: "   "})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/templates", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleCreateIPSecTemplateDBError verifies a valid request with
// a DB error yields 500 (via the RETURNING id/created_at/updated_at scan failure).
func TestP1IpseTempApiHandleCreateIPSecTemplateDBError(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	body, _ := json.Marshal(CreateIPSecTemplateRequest{TemplateName: "my-template"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ipsec/templates", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	g.HandleCreateIPSecTemplate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleUpdateIPSecTemplateInvalidID verifies a non-numeric ID yields 400.
func TestP1IpseTempApiHandleUpdateIPSecTemplateInvalidID(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/templates/abc", bytes.NewBufferString("{}"))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleUpdateIPSecTemplateBadBody verifies invalid JSON yields 400.
func TestP1IpseTempApiHandleUpdateIPSecTemplateBadBody(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/templates/1", bytes.NewBufferString("{invalid"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleUpdateIPSecTemplateDBError verifies a valid ID/body with
// a DB error on the existence check yields 500.
func TestP1IpseTempApiHandleUpdateIPSecTemplateDBError(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	name := "new-name"
	body, _ := json.Marshal(UpdateIPSecTemplateRequest{TemplateName: &name})
	req := httptest.NewRequest(http.MethodPut, "/api/v1/ipsec/templates/1", bytes.NewBuffer(body))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleUpdateIPSecTemplate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleDeleteIPSecTemplateInvalidID verifies a non-numeric ID yields 400.
func TestP1IpseTempApiHandleDeleteIPSecTemplateInvalidID(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/templates/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleDeleteIPSecTemplate(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleDeleteIPSecTemplateDBError verifies a valid ID with a DB
// error yields 500.
func TestP1IpseTempApiHandleDeleteIPSecTemplateDBError(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/ipsec/templates/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleDeleteIPSecTemplate(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleListIPSecTemplatesByInterfaceInvalidID verifies a
// non-numeric interface ID yields 400.
func TestP1IpseTempApiHandleListIPSecTemplatesByInterfaceInvalidID(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/abc/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplatesByInterface(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1IpseTempApiHandleListIPSecTemplatesByInterfaceDBError verifies a valid
// interface ID with a DB error yields 500.
func TestP1IpseTempApiHandleListIPSecTemplatesByInterfaceDBError(t *testing.T) {
	g := p1ipsetempapiGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/ipsec/interfaces/1/templates", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.HandleListIPSecTemplatesByInterface(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
