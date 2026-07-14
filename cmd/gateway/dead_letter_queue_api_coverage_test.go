package main

// Coverage tests for dead_letter_queue_api.go handlers that reach PAST the
// input-validation 400 branches (those are covered in
// dead_letter_queue_api_validation_test.go) into the manager/DB layer.
//
// Each handler is driven via httptest + a sqlmock-backed DeadLetterQueueManager;
// no real database, network, exec, or agent traffic is involved. Requests carry
// no JWT claims so logDLQAction short-circuits in GetUserClaims, keeping the
// (intentionally nil) auditLogger untouched on every path under test.
//
// Helper/test names use the distinct "dlqcov" prefix to avoid colliding with
// the existing DLQ validation test helpers in package main.

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// dlqcovHandlers builds a *DLQAPIHandlers whose manager wraps a mocked *sql.DB.
func dlqcovHandlers(t *testing.T) (*DLQAPIHandlers, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return &DLQAPIHandlers{
		manager: NewDeadLetterQueueManager(db),
		// authMiddle/auditLogger intentionally nil: error paths return before
		// any audit logging, success paths short-circuit logDLQAction because
		// the request carries no user_claims.
	}, mock
}

const dlqcovBoom = "dlqcov synthetic db error"

// ---------------------------------------------------------------------------
// HandleListEntries
// ---------------------------------------------------------------------------

func TestDLQCovListEntries_QueryError_500(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/entries", nil)
	w := httptest.NewRecorder()
	h.HandleListEntries(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to query DLQ entries") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestDLQCovListEntries_CountError_500(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	// QueryEntries succeeds with an empty result set...
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}))
	// ...but the COUNT query fails.
	mock.ExpectQuery(`COUNT`).WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/entries", nil)
	w := httptest.NewRecorder()
	h.HandleListEntries(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to count DLQ entries") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestDLQCovListEntries_Success_200(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WillReturnRows(sqlmock.NewRows([]string{"id"})) // zero entries
	mock.ExpectQuery(`COUNT`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/entries?limit=50&offset=0", nil)
	w := httptest.NewRecorder()
	h.HandleListEntries(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"success":true`) {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestDLQCovListEntries_BadFilter_400(t *testing.T) {
	t.Parallel()
	h, _ := dlqcovHandlers(t)
	// A non-numeric limit fails parseDLQFilter before any DB call.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/entries?limit=notanumber", nil)
	w := httptest.NewRecorder()
	h.HandleListEntries(w, req)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("want 400, got %d", w.Code)
	}
}

// ---------------------------------------------------------------------------
// HandleGetEntry
// ---------------------------------------------------------------------------

func TestDLQCovGetEntry_NotFound_404(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WithArgs(id).
		WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	h.HandleGetEntry(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("want 404, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "DLQ entry not found") {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleRetryEntry
// ---------------------------------------------------------------------------

func TestDLQCovRetryEntry_ExecError_500(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE dead_letter_queue`).
		WithArgs(id).
		WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	h.HandleRetryEntry(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
}

// A manual retry must RE-QUEUE the entry (status -> 'pending', due now) so the
// retry worker picks it up and applies the allowlist, the fencing guard and the
// agent-online check. It must NOT claim the entry ('retrying') and must NOT
// dispatch: claiming here would strand the entry, because the worker only ever
// selects status = 'pending'.
func TestDLQCovRetryEntry_Success_200(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'pending'`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1)) // one row affected -> success

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	h.HandleRetryEntry(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "queued for retry") {
		t.Errorf("body = %s", w.Body.String())
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("manual retry must re-queue the entry as pending, not claim it: %v", err)
	}
}

// ---------------------------------------------------------------------------
// HandleCancelEntry
// ---------------------------------------------------------------------------

func TestDLQCovCancelEntry_Error_500(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	id := uuid.New()
	mock.ExpectExec(`dead_letter_queue`).
		WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodPost, "/x", nil)
	req = mux.SetURLVars(req, map[string]string{"id": id.String()})
	w := httptest.NewRecorder()
	h.HandleCancelEntry(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Failed to cancel entry") {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleGetStatistics
// ---------------------------------------------------------------------------

func TestDLQCovStatistics_Error_500(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	mock.ExpectQuery(`dlq_statistics`).WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/stats", nil)
	w := httptest.NewRecorder()
	h.HandleGetStatistics(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to get statistics") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestDLQCovStatistics_Success_200(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	// 11 columns scanned by GetStatistics in order.
	cols := []string{
		"pending", "retrying", "resolved", "permanent_failure", "cancelled",
		"avg_retries", "max_retry", "affected_agents", "affected_users",
		"oldest_pending", "ready_for_retry",
	}
	mock.ExpectQuery(`dlq_statistics`).WillReturnRows(
		sqlmock.NewRows(cols).AddRow(
			1, 2, 3, 4, 5,
			nil, nil, 6, 7,
			nil, 8,
		),
	)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/dlq/stats", nil)
	w := httptest.NewRecorder()
	h.HandleGetStatistics(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "statistics") {
		t.Errorf("body = %s", w.Body.String())
	}
}

// ---------------------------------------------------------------------------
// HandleCleanup
// ---------------------------------------------------------------------------

func TestDLQCovCleanup_Error_500(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	mock.ExpectQuery(`cleanup_resolved_dlq_entries`).
		WillReturnError(pacovErr(dlqcovBoom))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/dlq/cleanup?retention_days=30", nil)
	w := httptest.NewRecorder()
	h.HandleCleanup(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("want 500, got %d", w.Code)
	}
	if !strings.Contains(w.Body.String(), "Failed to cleanup resolved entries") {
		t.Errorf("body = %s", w.Body.String())
	}
}

func TestDLQCovCleanup_Success_200(t *testing.T) {
	t.Parallel()
	h, mock := dlqcovHandlers(t)
	mock.ExpectQuery(`cleanup_resolved_dlq_entries`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"deleted"}).AddRow(3))

	req := httptest.NewRequest(http.MethodPost, "/api/v1/dlq/cleanup?retention_days=7", nil)
	w := httptest.NewRecorder()
	h.HandleCleanup(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("want 200, got %d (body=%s)", w.Code, w.Body.String())
	}
	if !strings.Contains(w.Body.String(), "Cleaned up 3 resolved entries") {
		t.Errorf("body = %s", w.Body.String())
	}
}
