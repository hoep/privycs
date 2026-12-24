package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

// p1servdischandGateway builds a minimal *Gateway backed by a sqlmock DB with no
// expectations registered (any query errors out).
func p1servdischandGateway(t *testing.T) *Gateway {
	t.Helper()
	return &Gateway{dbManager: newSQLMockDBManager(t)}
}

// TestP1ServDiscHandHandleCreateServiceBadBody verifies invalid JSON yields 400.
func TestP1ServDiscHandHandleCreateServiceBadBody(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", bytes.NewBufferString("{invalid"))
	rec := httptest.NewRecorder()

	g.handleCreateService(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleCreateServiceMissingFields verifies required-field
// validation runs before any DB call.
func TestP1ServDiscHandHandleCreateServiceMissingFields(t *testing.T) {
	g := p1servdischandGateway(t)
	body, _ := json.Marshal(CreateServiceRequest{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	g.handleCreateService(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleCreateServiceInvalidProtocol verifies protocol
// validation runs before any DB call.
func TestP1ServDiscHandHandleCreateServiceInvalidProtocol(t *testing.T) {
	g := p1servdischandGateway(t)
	body, _ := json.Marshal(CreateServiceRequest{
		NetworkID:   "net-1",
		ServiceName: "svc-1",
		Protocol:    "ftp",
		Port:        8080,
		InternalIP:  "10.0.0.5",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	g.handleCreateService(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleCreateServiceInvalidPort verifies port-range
// validation runs before any DB call.
func TestP1ServDiscHandHandleCreateServiceInvalidPort(t *testing.T) {
	g := p1servdischandGateway(t)
	body, _ := json.Marshal(CreateServiceRequest{
		NetworkID:   "net-1",
		ServiceName: "svc-1",
		Protocol:    "tcp",
		Port:        70000,
		InternalIP:  "10.0.0.5",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	g.handleCreateService(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleCreateServiceDBError verifies a fully valid request
// still surfaces a 500 when CreateService fails against the DB (no
// expectations registered on the mock, and no background goroutines are
// started since CreateService errors before that point).
func TestP1ServDiscHandHandleCreateServiceDBError(t *testing.T) {
	g := p1servdischandGateway(t)
	body, _ := json.Marshal(CreateServiceRequest{
		NetworkID:   "net-1",
		ServiceName: "svc-1",
		Protocol:    "tcp",
		Port:        8080,
		InternalIP:  "10.0.0.5",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	g.handleCreateService(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleGetServiceInvalidID verifies a non-numeric ID yields 400.
func TestP1ServDiscHandHandleGetServiceInvalidID(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.handleGetService(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleGetServiceDBError verifies a valid ID with a DB
// error yields 500: the service may well exist.
func TestP1ServDiscHandHandleGetServiceDBError(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.handleGetService(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleDeleteServiceInvalidID verifies a non-numeric ID yields 400.
func TestP1ServDiscHandHandleDeleteServiceInvalidID(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/services/abc", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.handleDeleteService(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleDeleteServiceDBError verifies a valid ID with a DB
// error yields 500 (no background goroutines run on this failure path).
func TestP1ServDiscHandHandleDeleteServiceDBError(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodDelete, "/api/v1/services/1", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.handleDeleteService(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleTriggerHealthCheckInvalidID verifies a non-numeric ID
// yields 400.
func TestP1ServDiscHandHandleTriggerHealthCheckInvalidID(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services/abc/health-check", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.handleTriggerHealthCheck(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleTriggerHealthCheckDBError verifies a valid ID with a
// DB error yields 500 before any agent WebSocket call is made.
func TestP1ServDiscHandHandleTriggerHealthCheckDBError(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/services/1/health-check", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.handleTriggerHealthCheck(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleServiceHealthHistoryInvalidID verifies a non-numeric
// ID yields 400.
func TestP1ServDiscHandHandleServiceHealthHistoryInvalidID(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/abc/health-history", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "abc"})
	rec := httptest.NewRecorder()

	g.handleServiceHealthHistory(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleServiceHealthHistoryDBError verifies a valid ID with
// a DB error yields 500.
func TestP1ServDiscHandHandleServiceHealthHistoryDBError(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/1/health-history", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.handleServiceHealthHistory(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}

// TestP1ServDiscHandHandleServiceHealthHistoryCustomLimit verifies the limit
// query parameter is parsed and the (erroring) DB path is still reached.
func TestP1ServDiscHandHandleServiceHealthHistoryCustomLimit(t *testing.T) {
	g := p1servdischandGateway(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/services/1/health-history?limit=10", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "1"})
	rec := httptest.NewRecorder()

	g.handleServiceHealthHistory(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
}
