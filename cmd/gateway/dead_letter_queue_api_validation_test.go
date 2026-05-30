package main

// Coverage tests for dead_letter_queue_api.go input-validation
// branches that return BEFORE any manager/repo call (Phase F-245).

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
)

func newDLQAPIHandlers() *DLQAPIHandlers {
	return &DLQAPIHandlers{}
}

// ---------------------------------------------------------------------------
// HandleGetEntry
// ---------------------------------------------------------------------------

func TestHandleDLQGetEntry_BadUUID_400(t *testing.T) {
	t.Parallel()
	h := newDLQAPIHandlers()
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleGetEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleRetryEntry
// ---------------------------------------------------------------------------

func TestHandleDLQRetryEntry_BadUUID_400(t *testing.T) {
	t.Parallel()
	h := newDLQAPIHandlers()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleRetryEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleCancelEntry
// ---------------------------------------------------------------------------

func TestHandleDLQCancelEntry_BadUUID_400(t *testing.T) {
	t.Parallel()
	h := newDLQAPIHandlers()
	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "not-a-uuid"})
	w := httptest.NewRecorder()
	h.HandleCancelEntry(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleCleanup
// ---------------------------------------------------------------------------

// CONTRACT PIN: retention_days must be 1..365. Out-of-range or
// non-numeric short-circuits with 400 before any DB DELETE -- this
// guards against accidentally `DELETE WHERE created_at < NOW() - 0d`.
func TestHandleDLQCleanup_NonNumericRetention_400(t *testing.T) {
	t.Parallel()
	h := newDLQAPIHandlers()
	req := httptest.NewRequest(http.MethodPost,
		"/x?retention_days=abc", nil)
	w := httptest.NewRecorder()
	h.HandleCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "1 and 365") {
		t.Errorf("wording: %s", w.Body.String())
	}
}

func TestHandleDLQCleanup_RetentionTooLow_400(t *testing.T) {
	t.Parallel()
	h := newDLQAPIHandlers()
	req := httptest.NewRequest(http.MethodPost,
		"/x?retention_days=0", nil)
	w := httptest.NewRecorder()
	h.HandleCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}

func TestHandleDLQCleanup_RetentionTooHigh_400(t *testing.T) {
	t.Parallel()
	h := newDLQAPIHandlers()
	req := httptest.NewRequest(http.MethodPost,
		"/x?retention_days=999", nil)
	w := httptest.NewRecorder()
	h.HandleCleanup(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("want 400, got %d", w.Code)
	}
}
