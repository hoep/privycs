package main

// Coverage tests for audit_api_handlers.go input-validation
// branches that return BEFORE the logger/DB call (Phase F-248).

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/mux"
)

func newAuditAPIHandlers() *AuditAPIHandlers {
	return &AuditAPIHandlers{}
}

// ---------------------------------------------------------------------------
// HandleGetEvent
// ---------------------------------------------------------------------------

func TestHandleGetAuditEvent_BadUUID_400(t *testing.T) {
	t.Parallel()
	h := newAuditAPIHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleGetEvent(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleListEvents / HandleExportEvents -- bad command_id in query
// ---------------------------------------------------------------------------

// CONTRACT PIN: parseAuditFilter rejects malformed UUIDs in the
// command_id query param. Forward the error to the user as 400
// instead of silently dropping the filter.
func TestHandleListAuditEvents_BadCommandIDFilter_400(t *testing.T) {
	t.Parallel()
	h := newAuditAPIHandlers()
	req := httptest.NewRequest(http.MethodGet,
		"/x?command_id=not-a-uuid", nil)
	w := httptest.NewRecorder()
	h.HandleListEvents(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleExportAuditEvents_BadCommandIDFilter_400(t *testing.T) {
	t.Parallel()
	h := newAuditAPIHandlers()
	req := httptest.NewRequest(http.MethodGet,
		"/x?command_id=not-a-uuid", nil)
	w := httptest.NewRecorder()
	h.HandleExportEvents(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
