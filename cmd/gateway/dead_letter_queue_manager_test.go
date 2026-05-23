package main

// Tests for dead_letter_queue_manager.go. All 13 funcs were 0%%.
// Existing dead_letter_queue_entity_test.go covers Validate +
// ScheduleNextRetry; this addendum covers the manager wrapper.

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/testutil"
)

func newDLQManagerForTest(t *testing.T) (*DeadLetterQueueManager, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewDeadLetterQueueManager(db), mock
}

// makeValidDLQEntry returns an entry that passes Validate so AddFailedCommand
// reaches the INSERT.
func makeValidDLQEntry() *DeadLetterQueueEntry {
	return NewDeadLetterQueueEntry(
		uuid.New(), "test_command", "agent-1", "user-1",
		"transient network error",
	)
}

// 25-col SELECT shared by GetEntryByID + GetPendingRetries + QueryEntries.
var dlqEntryCols = []string{
	"id", "command_id", "command_type", "agent_id", "user_id",
	"failure_reason", "error_code", "error_details", "stack_trace",
	"retry_count", "max_retries", "next_retry_at", "last_retry_at",
	"initial_backoff_ms", "max_backoff_ms", "backoff_multiplier",
	"status", "nonce", "original_timestamp",
	"created_at", "updated_at", "resolved_at", "metadata", "tags", "priority",
}

func dlqEntryRow(id uuid.UUID) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	return sqlmock.NewRows(dlqEntryCols).AddRow(
		id, uuid.New(), "test_command", "agent-1", "user-1",
		"transient network error", "TIMEOUT", `{"key":"value"}`, "stack...",
		1, 5, &now, &now,
		1000, 300000, 2.0,
		"pending", "nonce-123", now,
		now, now, nil, `{"meta":"data"}`, "{tag1,tag2}", 5,
	)
}

// ============================================================================
// NewDeadLetterQueueManager
// ============================================================================

func TestNewDeadLetterQueueManager(t *testing.T) {
	t.Parallel()
	m, _ := newDLQManagerForTest(t)
	if m == nil || m.db == nil {
		t.Fatal("constructor did not initialise")
	}
}

// ============================================================================
// AddFailedCommand
// ============================================================================

func TestDLQManager_AddFailedCommand_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`INSERT INTO dead_letter_queue`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	entry := makeValidDLQEntry()
	if err := m.AddFailedCommand(context.Background(), entry); err != nil {
		t.Fatal(err)
	}
	// ScheduleNextRetry should have populated NextRetryAt.
	if entry.NextRetryAt == nil {
		t.Error("NextRetryAt must be set by ScheduleNextRetry before INSERT")
	}
}

func TestDLQManager_AddFailedCommand_ValidationFails(t *testing.T) {
	t.Parallel()
	m, _ := newDLQManagerForTest(t)
	// Empty FailureReason fails Validate -> no DB call expected.
	entry := &DeadLetterQueueEntry{
		ID: uuid.New(), CommandID: uuid.New(),
		CommandType: "x", AgentID: "a", UserID: "u",
		// FailureReason empty -> validation fails
	}
	if err := m.AddFailedCommand(context.Background(), entry); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestDLQManager_AddFailedCommand_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`INSERT INTO dead_letter_queue`).WillReturnError(errors.New("boom"))
	if err := m.AddFailedCommand(context.Background(), makeValidDLQEntry()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetPendingRetries
// ============================================================================

func TestDLQManager_GetPendingRetries_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue\s+WHERE status = 'pending'.*ORDER BY priority DESC, next_retry_at ASC\s+LIMIT \$1`).
		WithArgs(10).
		WillReturnRows(dlqEntryRow(uuid.New()))
	got, err := m.GetPendingRetries(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestDLQManager_GetPendingRetries_QueryError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).WillReturnError(errors.New("boom"))
	if _, err := m.GetPendingRetries(context.Background(), 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestDLQManager_GetPendingRetries_ScanError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := m.GetPendingRetries(context.Background(), 10); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// MarkRetrying
// ============================================================================

func TestDLQManager_MarkRetrying_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	id := uuid.New()
	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'retrying'`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.MarkRetrying(context.Background(), id); err != nil {
		t.Fatal(err)
	}
}

func TestDLQManager_MarkRetrying_NotFound(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`UPDATE dead_letter_queue`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := m.MarkRetrying(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestDLQManager_MarkRetrying_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`UPDATE dead_letter_queue`).WillReturnError(errors.New("boom"))
	if err := m.MarkRetrying(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// MarkResolved
// ============================================================================

func TestDLQManager_MarkResolved_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'resolved'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.MarkResolved(context.Background(), uuid.New()); err != nil {
		t.Fatal(err)
	}
}

func TestDLQManager_MarkResolved_NotInRetryingStatus(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	// rows=0 = entry not in retrying status (production rejects).
	mock.ExpectExec(`UPDATE dead_letter_queue`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := m.MarkResolved(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected 'not in retrying status' error")
	}
}

func TestDLQManager_MarkResolved_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`UPDATE dead_letter_queue`).WillReturnError(errors.New("boom"))
	if err := m.MarkResolved(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// MarkFailed -- delegates to MarkPermanentFailure when MaxRetries exceeded
// ============================================================================

func TestDLQManager_MarkFailed_WithinRetryLimit_SchedulesNextRetry(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	id := uuid.New()
	// 1. GetEntryByID: retry_count=2, max_retries=5 -> within limit
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM dead_letter_queue\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(dlqEntryCols).AddRow(
			id, uuid.New(), "x", "a", "u",
			"fail", "C", `{}`, "",
			2, 5, &now, &now,
			1000, 300000, 2.0,
			"retrying", "n", now,
			now, now, nil, `{}`, "{}", 5,
		))
	// 2. UPDATE to set status='pending' + new next_retry_at
	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'pending'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.MarkFailed(context.Background(), id, "retry again"); err != nil {
		t.Fatal(err)
	}
}

func TestDLQManager_MarkFailed_MaxRetriesExceeded_PermanentFailure(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	id := uuid.New()
	now := time.Now().Truncate(time.Second)
	// GetEntryByID: retry_count=5, max_retries=5 -> at limit
	mock.ExpectQuery(`FROM dead_letter_queue\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(sqlmock.NewRows(dlqEntryCols).AddRow(
			id, uuid.New(), "x", "a", "u",
			"fail", "C", `{}`, "",
			5, 5, &now, &now,
			1000, 300000, 2.0,
			"retrying", "n", now,
			now, now, nil, `{}`, "{}", 5,
		))
	// MarkPermanentFailure fires UPDATE with status='permanent_failure'.
	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'permanent_failure'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.MarkFailed(context.Background(), id, "final boom"); err != nil {
		t.Fatal(err)
	}
}

func TestDLQManager_MarkFailed_GetEntryError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).WillReturnError(errors.New("boom"))
	if err := m.MarkFailed(context.Background(), uuid.New(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestDLQManager_MarkFailed_UpdateError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	id := uuid.New()
	now := time.Now()
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WillReturnRows(sqlmock.NewRows(dlqEntryCols).AddRow(
			id, uuid.New(), "x", "a", "u",
			"fail", "C", `{}`, "",
			1, 5, &now, &now,
			1000, 300000, 2.0,
			"retrying", "n", now,
			now, now, nil, `{}`, "{}", 5,
		))
	mock.ExpectExec(`UPDATE dead_letter_queue`).WillReturnError(errors.New("boom"))
	if err := m.MarkFailed(context.Background(), id, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// MarkPermanentFailure (direct)
// ============================================================================

func TestDLQManager_MarkPermanentFailure_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'permanent_failure'`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := m.MarkPermanentFailure(context.Background(), uuid.New(), "no retries left"); err != nil {
		t.Fatal(err)
	}
}

func TestDLQManager_MarkPermanentFailure_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectExec(`UPDATE dead_letter_queue`).WillReturnError(errors.New("boom"))
	if err := m.MarkPermanentFailure(context.Background(), uuid.New(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetEntryByID
// ============================================================================

func TestDLQManager_GetEntryByID_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	id := uuid.New()
	mock.ExpectQuery(`FROM dead_letter_queue\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(dlqEntryRow(id))
	got, err := m.GetEntryByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id {
		t.Errorf("id mismatch: got %v want %v", got.ID, id)
	}
	if got.ErrorCode != "TIMEOUT" {
		t.Errorf("error_code unwrap: %q", got.ErrorCode)
	}
	if got.ErrorDetails["key"] != "value" {
		t.Errorf("error_details JSON unmarshal: %+v", got.ErrorDetails)
	}
}

func TestDLQManager_GetEntryByID_NotFound(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).WillReturnError(sql.ErrNoRows)
	if _, err := m.GetEntryByID(context.Background(), uuid.New()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// QueryEntries
// ============================================================================

func TestDLQManager_QueryEntries_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	// Empty filter -> minimal query without WHERE filters.
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WillReturnRows(dlqEntryRow(uuid.New()))
	got, err := m.QueryEntries(context.Background(), &DLQFilter{Limit: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("len = %d", len(got))
	}
}

func TestDLQManager_QueryEntries_QueryError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).WillReturnError(errors.New("boom"))
	if _, err := m.QueryEntries(context.Background(), &DLQFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestDLQManager_QueryEntries_ScanError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dead_letter_queue`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(uuid.New()))
	if _, err := m.QueryEntries(context.Background(), &DLQFilter{}); err == nil {
		t.Fatal("expected scan error")
	}
}

// ============================================================================
// CountEntries
// ============================================================================

func TestDLQManager_CountEntries_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM dead_letter_queue`).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(42))
	got, err := m.CountEntries(context.Background(), &DLQFilter{})
	if err != nil {
		t.Fatal(err)
	}
	if got != 42 {
		t.Errorf("got %d", got)
	}
}

func TestDLQManager_CountEntries_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if _, err := m.CountEntries(context.Background(), &DLQFilter{}); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// GetStatistics
// ============================================================================

func TestDLQManager_GetStatistics_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	now := time.Now()
	avg := 2.5
	mock.ExpectQuery(`FROM dlq_statistics`).
		WillReturnRows(sqlmock.NewRows([]string{
			"pending", "retrying", "resolved", "permanent", "cancelled",
			"avg_retries", "max_retry_count",
			"affected_agents", "affected_users", "oldest_pending", "ready_for_retry",
		}).AddRow(10, 2, 100, 5, 1, &avg, int64(5), 3, 4, &now, 7))
	stats, err := m.GetStatistics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if stats["pending_count"] != 10 || stats["resolved_count"] != 100 {
		t.Errorf("stats = %+v", stats)
	}
	// Nullable fields populated since we passed valid values.
	if stats["avg_retries_to_success"] != 2.5 {
		t.Errorf("avg_retries = %v want 2.5", stats["avg_retries_to_success"])
	}
	if _, ok := stats["oldest_pending"]; !ok {
		t.Error("oldest_pending should be present when NullTime is valid")
	}
}

func TestDLQManager_GetStatistics_NullableFieldsOmitted(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	// All 3 nullable fields are NULL -> production omits them from the
	// result map. Pins this contract.
	mock.ExpectQuery(`FROM dlq_statistics`).
		WillReturnRows(sqlmock.NewRows([]string{
			"pending", "retrying", "resolved", "permanent", "cancelled",
			"avg_retries", "max_retry_count",
			"affected_agents", "affected_users", "oldest_pending", "ready_for_retry",
		}).AddRow(0, 0, 0, 0, 0, nil, nil, 0, 0, nil, 0))
	stats, err := m.GetStatistics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := stats["avg_retries_to_success"]; ok {
		t.Error("NULL avg_retries must be omitted from result map")
	}
	if _, ok := stats["max_retry_count"]; ok {
		t.Error("NULL max_retry_count must be omitted")
	}
	if _, ok := stats["oldest_pending"]; ok {
		t.Error("NULL oldest_pending must be omitted")
	}
}

func TestDLQManager_GetStatistics_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`FROM dlq_statistics`).WillReturnError(errors.New("boom"))
	if _, err := m.GetStatistics(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ============================================================================
// CleanupResolved -- stored function
// ============================================================================

func TestDLQManager_CleanupResolved_Happy(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`SELECT cleanup_resolved_dlq_entries\(\$1\)`).
		WithArgs(30).
		WillReturnRows(sqlmock.NewRows([]string{"deleted"}).AddRow(15))
	got, err := m.CleanupResolved(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if got != 15 {
		t.Errorf("got %d", got)
	}
}

func TestDLQManager_CleanupResolved_DBError(t *testing.T) {
	t.Parallel()
	m, mock := newDLQManagerForTest(t)
	mock.ExpectQuery(`cleanup_resolved_dlq_entries`).WillReturnError(errors.New("boom"))
	if _, err := m.CleanupResolved(context.Background(), 30); err == nil {
		t.Fatal("expected error")
	}
}
