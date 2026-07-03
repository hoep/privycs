package main

// Coverage for cmd/gateway/command_tracker.go
// Prefix: P3CommTrac
//
// We construct *CommandTracker via a bare struct literal (never
// NewCommandTracker, which spins up a monitorTimeouts goroutine we must not
// start in this shared, non-isolated test tree). checkTimeouts is exercised
// with an empty in-memory command set (no timed-out commands -> no DB
// touched). handleTimeout is exercised against an unknown command ID, which
// fails in transitionUnderLock before any DB access. scanCommandRow is
// exercised via sqlmock-backed *sql.Rows, matching the pattern used in
// internal/gateway/repository/command_tracker_sqlimpl_test.go.

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func p3commtracNewTracker() *CommandTracker {
	return &CommandTracker{
		commands:   make(map[uuid.UUID]*Command),
		agentIndex: make(map[string][]uuid.UUID),
	}
}

func TestP3CommTracCheckTimeoutsEmpty(t *testing.T) {
	ct := p3commtracNewTracker()

	// Must not panic with no active commands and a nil db.
	ct.checkTimeouts()
}

func TestP3CommTracHandleTimeoutNotFound(t *testing.T) {
	ct := p3commtracNewTracker()

	err := ct.handleTimeout(context.Background(), uuid.New())
	if err == nil {
		t.Fatal("expected an error for an unknown command ID")
	}
}

func TestP3CommTracScanCommandRowSuccess(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	ct := &CommandTracker{db: db}

	cols := []string{
		"id", "command_type", "command_payload", "agent_id", "interface_id", "peer_id",
		"state", "initiated_by_user_id", "initiated_by_username",
		"created_at", "acknowledged_at", "executing_at", "completed_at",
		"acknowledgment_timeout_ms", "execution_timeout_ms",
		"success", "error_message", "result_data", "pre_state", "post_state",
		"retry_count", "max_retries", "parent_command_id", "metadata",
		"deleted_at", "updated_at",
	}
	now := time.Now()
	rows := sqlmock.NewRows(cols).AddRow(
		uuid.New().String(), "deploy_interface", []byte(`{"k":"v"}`), "agent-1", nil, nil,
		"pending", "user-1", "tester",
		now, nil, nil, nil,
		30000, 60000,
		nil, "", nil, nil, nil,
		0, 3, nil,
		[]byte(`{}`),
		nil, now,
	)

	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	sqlRows, err := db.Query("SELECT * FROM commands")
	if err != nil {
		t.Fatalf("db.Query: %v", err)
	}
	defer func() { _ = sqlRows.Close() }()

	if !sqlRows.Next() {
		t.Fatal("expected one row")
	}

	cmd, err := ct.scanCommandRow(sqlRows)
	if err != nil {
		t.Fatalf("scanCommandRow: %v", err)
	}
	if cmd.AgentID != "agent-1" {
		t.Errorf("expected agent-1, got %q", cmd.AgentID)
	}
	if cmd.State != CommandStatePending {
		t.Errorf("expected pending state, got %q", cmd.State)
	}
}

func TestP3CommTracScanCommandRowInvalidPayloadJSON(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	ct := &CommandTracker{db: db}

	cols := []string{
		"id", "command_type", "command_payload", "agent_id", "interface_id", "peer_id",
		"state", "initiated_by_user_id", "initiated_by_username",
		"created_at", "acknowledged_at", "executing_at", "completed_at",
		"acknowledgment_timeout_ms", "execution_timeout_ms",
		"success", "error_message", "result_data", "pre_state", "post_state",
		"retry_count", "max_retries", "parent_command_id", "metadata",
		"deleted_at", "updated_at",
	}
	now := time.Now()
	rows := sqlmock.NewRows(cols).AddRow(
		uuid.New().String(), "deploy_interface", []byte("not-json"), "agent-1", nil, nil,
		"pending", "user-1", "tester",
		now, nil, nil, nil,
		30000, 60000,
		nil, "", nil, nil, nil,
		0, 3, nil,
		[]byte(`{}`),
		nil, now,
	)

	mock.ExpectQuery("SELECT").WillReturnRows(rows)

	sqlRows, err := db.Query("SELECT * FROM commands")
	if err != nil {
		t.Fatalf("db.Query: %v", err)
	}
	defer func() { _ = sqlRows.Close() }()

	if !sqlRows.Next() {
		t.Fatal("expected one row")
	}

	_, err = ct.scanCommandRow(sqlRows)
	if err == nil {
		t.Fatal("expected an error unmarshalling invalid payload JSON")
	}
}
