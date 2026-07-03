package main

// Coverage tests for domain_routing_api.go (Phase P1 batch).
//
// Covered HTTP handlers: HandleListDomainRoutingGroups,
// HandleGetDomainRoutingGroup, HandleUpdateDomainRoutingGroup,
// HandleDeleteDomainRoutingGroup, HandleAddDomainRoutingRule,
// HandleRemoveDomainRoutingRule, HandleForceSyncDomainRouting.
//
// All of these load a repository.DomainRoutingGroup (or, for
// HandleRemoveDomainRoutingRule, a rule->group lookup) before doing
// anything else. Backing g.dbManager with the shared unconfigured
// sqlmock helper makes every one of those reads fail, driving each
// handler's documented DB-error branch without a real database.

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func TestP1DomaRoutApi_HandleListDomainRoutingGroups_MissingAgentID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": ""})
	w := httptest.NewRecorder()
	g.HandleListDomainRoutingGroups(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleListDomainRoutingGroups_DBError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"agentId": "agent-1"})
	w := httptest.NewRecorder()
	g.HandleListDomainRoutingGroups(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1DomaRoutApi_HandleGetDomainRoutingGroup_BadID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleGetDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleGetDomainRoutingGroup_DBError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleGetDomainRoutingGroup(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1DomaRoutApi_HandleUpdateDomainRoutingGroup_BadID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleUpdateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleUpdateDomainRoutingGroup_BadJSON(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleUpdateDomainRoutingGroup_DBError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPut, "/x", bytes.NewBufferString(`{"group_name":"g1"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleUpdateDomainRoutingGroup(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1DomaRoutApi_HandleDeleteDomainRoutingGroup_BadID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleDeleteDomainRoutingGroup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleDeleteDomainRoutingGroup_DBError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleDeleteDomainRoutingGroup(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1DomaRoutApi_HandleAddDomainRoutingRule_BadID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"domain_pattern":"example.com"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleAddDomainRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleAddDomainRoutingRule_BadJSON(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString("not-json"))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleAddDomainRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleAddDomainRoutingRule_EmptyPattern(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"domain_pattern":""}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleAddDomainRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleAddDomainRoutingRule_DBError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", bytes.NewBufferString(`{"domain_pattern":"example.com"}`))
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleAddDomainRoutingRule(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1DomaRoutApi_HandleRemoveDomainRoutingRule_BadID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleRemoveDomainRoutingRule(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleRemoveDomainRoutingRule_NotFound(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodDelete, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleRemoveDomainRoutingRule(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
}

func TestP1DomaRoutApi_HandleForceSyncDomainRouting_BadID(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	w := httptest.NewRecorder()
	g.HandleForceSyncDomainRouting(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestP1DomaRoutApi_HandleForceSyncDomainRouting_DBError(t *testing.T) {
	t.Parallel()
	g := &Gateway{dbManager: newSQLMockDBManager(t)}
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	w := httptest.NewRecorder()
	g.HandleForceSyncDomainRouting(w, req)
	if w.Code != http.StatusInternalServerError {
		t.Errorf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
}
