package main

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewAuditLogger tests AuditLogger creation
func TestNewAuditLogger(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	assert.NotNil(t, logger)
	assert.Equal(t, db, logger.db)
}

// TestLogCommandExecution tests logging command execution events
func TestLogCommandExecution(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"command.execute",
		EventCategoryCommandExecution,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	)

	mock.ExpectExec("INSERT INTO audit_events").
		WithArgs(
			event.ID,
			sqlmock.AnyArg(),
			event.EventType,
			event.EventCategory,
			event.Severity,
			event.UserID,
			event.Username,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			event.Success,
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			sqlmock.AnyArg(),
			event.CreatedAt,
			event.RetentionUntil,
		).
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogCommandExecution(ctx, event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLogCommandExecutionInvalidCategory tests invalid event category
func TestLogCommandExecutionInvalidCategory(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"auth.login",
		EventCategoryAuthentication,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	)

	err = logger.LogCommandExecution(ctx, event)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid event category")
}

// TestLogAuthentication tests logging authentication events
func TestLogAuthentication(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"auth.login",
		EventCategoryAuthentication,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	)

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogAuthentication(ctx, event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLogAuthorization tests logging authorization events
func TestLogAuthorization(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"authz.check",
		EventCategoryAuthorization,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	)

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogAuthorization(ctx, event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLogConfigurationChange tests logging config change events
func TestLogConfigurationChange(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	stateBefore := map[string]interface{}{"port": 51820}
	stateAfter := map[string]interface{}{"port": 51821}

	event := NewAuditEvent(
		"config.update",
		EventCategoryConfigChange,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	).
		WithStateBefore(stateBefore).
		WithStateAfter(stateAfter)

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogConfigurationChange(ctx, event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLogSystemEvent tests logging system events
func TestLogSystemEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"system.startup",
		EventCategorySystemEvent,
		EventSeverityInfo,
		"system",
		"system",
		true,
	)

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogSystemEvent(ctx, event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLogSecurityEvent tests logging security events
func TestLogSecurityEvent(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"security.breach_attempt",
		EventCategorySecurityEvent,
		EventSeverityCritical,
		"user-123",
		"test@example.com",
		false,
	).
		WithMetadata("attack_vector", "sql_injection").
		WithTag("security")

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogSecurityEvent(ctx, event)
	assert.NoError(t, err)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestPersistEventValidationError tests validation error handling
func TestPersistEventValidationError(t *testing.T) {
	db, _, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	// Create invalid event (missing user_id)
	event := &AuditEvent{
		EventType:     "test.event",
		EventCategory: EventCategoryCommandExecution,
		UserID:        "",
		Username:      "",
	}

	err = logger.LogCommandExecution(ctx, event)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "validation failed")
}

// TestGetEventByID tests retrieving event by ID
func TestGetEventByID(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	eventID := uuid.New()
	now := time.Now()

	rows := sqlmock.NewRows([]string{
		"id", "command_id", "event_type", "event_category", "severity",
		"user_id", "username", "user_ip", "user_agent",
		"agent_id", "resource_type", "resource_id", "resource_name",
		"state_before", "state_after",
		"success", "error_message", "duration_ms",
		"metadata", "tags",
		"created_at", "retention_until", "archived_at", "deleted_at",
	}).AddRow(
		eventID, nil, "test.event", "command_execution", "info",
		"user-123", "test@example.com", "192.168.1.1", "TestAgent/1.0",
		"agent-1", "interface", "wg0", "VPN Interface",
		nil, nil,
		true, nil, 100,
		"{}", []byte("{}"),
		now, now.Add(90*24*time.Hour), nil, nil,
	)

	mock.ExpectQuery("SELECT .+ FROM audit_events WHERE id").
		WithArgs(eventID).
		WillReturnRows(rows)

	event, err := logger.GetEventByID(ctx, eventID)
	assert.NoError(t, err)
	assert.NotNil(t, event)
	assert.Equal(t, eventID, event.ID)
	assert.Equal(t, "test.event", event.EventType)
	assert.Equal(t, "user-123", event.UserID)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestGetEventByIDNotFound tests event not found error
func TestGetEventByIDNotFound(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	eventID := uuid.New()

	mock.ExpectQuery("SELECT .+ FROM audit_events WHERE id").
		WithArgs(eventID).
		WillReturnError(sql.ErrNoRows)

	event, err := logger.GetEventByID(ctx, eventID)
	assert.Error(t, err)
	assert.Nil(t, event)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestQueryEvents tests querying events with filter
func TestQueryEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	filter := &AuditEventFilter{
		EventCategory: EventCategoryCommandExecution,
		Limit:         10,
		Offset:        0,
	}

	now := time.Now()
	rows := sqlmock.NewRows([]string{
		"id", "command_id", "event_type", "event_category", "severity",
		"user_id", "username", "user_ip", "user_agent",
		"agent_id", "resource_type", "resource_id", "resource_name",
		"state_before", "state_after",
		"success", "error_message", "duration_ms",
		"metadata", "tags",
		"created_at", "retention_until", "archived_at", "deleted_at",
	}).AddRow(
		uuid.New(), nil, "test.event", "command_execution", "info",
		"user-123", "test@example.com", "192.168.1.1", "TestAgent/1.0",
		"agent-1", "interface", "wg0", "VPN Interface",
		nil, nil,
		true, nil, 100,
		"{}", []byte("{}"),
		now, now.Add(90*24*time.Hour), nil, nil,
	)

	mock.ExpectQuery("SELECT .+ FROM audit_events WHERE deleted_at IS NULL AND event_category").
		WithArgs("command_execution").
		WillReturnRows(rows)

	events, err := logger.QueryEvents(ctx, filter)
	assert.NoError(t, err)
	assert.NotNil(t, events)
	assert.Len(t, events, 1)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCountEvents tests counting events
func TestCountEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	filter := &AuditEventFilter{
		EventCategory: EventCategoryCommandExecution,
	}

	rows := sqlmock.NewRows([]string{"count"}).AddRow(42)

	mock.ExpectQuery("SELECT COUNT").
		WithArgs("command_execution").
		WillReturnRows(rows)

	count, err := logger.CountEvents(ctx, filter)
	assert.NoError(t, err)
	assert.Equal(t, 42, count)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestCleanupExpiredEvents tests cleanup functionality
func TestCleanupExpiredEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	rows := sqlmock.NewRows([]string{"cleanup_expired_audit_events"}).AddRow(5)

	mock.ExpectQuery("SELECT cleanup_expired_audit_events").
		WillReturnRows(rows)

	deletedCount, err := logger.CleanupExpiredEvents(ctx)
	assert.NoError(t, err)
	assert.Equal(t, 5, deletedCount)
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestToNullJSON tests JSON marshaling helper
func TestToNullJSON(t *testing.T) {
	// Test with data
	data := map[string]interface{}{
		"key1": "value1",
		"key2": 123,
	}
	result, err := toNullJSON(data)
	assert.NoError(t, err)
	assert.True(t, result.Valid)
	assert.Contains(t, result.String, "key1")

	// Test with nil
	result, err = toNullJSON(nil)
	assert.NoError(t, err)
	assert.False(t, result.Valid)

	// Test with empty map
	result, err = toNullJSON(map[string]interface{}{})
	assert.NoError(t, err)
	assert.False(t, result.Valid)
}

// TestToNullUUID tests UUID conversion helper
func TestToNullUUID(t *testing.T) {
	// Test with UUID
	id := uuid.New()
	result := toNullUUID(&id)
	assert.True(t, result.Valid)
	assert.Equal(t, id.String(), result.String)

	// Test with nil
	result = toNullUUID(nil)
	assert.False(t, result.Valid)
}

// TestFromNullUUID tests UUID parsing helper
func TestFromNullUUID(t *testing.T) {
	// Test with valid UUID
	id := uuid.New()
	ns := sql.NullString{String: id.String(), Valid: true}
	result := fromNullUUID(ns)
	assert.NotNil(t, result)
	assert.Equal(t, id, *result)

	// Test with invalid UUID
	ns = sql.NullString{String: "invalid", Valid: true}
	result = fromNullUUID(ns)
	assert.Nil(t, result)

	// Test with null
	ns = sql.NullString{Valid: false}
	result = fromNullUUID(ns)
	assert.Nil(t, result)
}

// TestToNullInt tests int conversion helper
func TestToNullInt(t *testing.T) {
	// Test with value
	result := toNullInt(100)
	assert.True(t, result.Valid)
	assert.Equal(t, int64(100), result.Int64)

	// Test with zero
	result = toNullInt(0)
	assert.False(t, result.Valid)
}

// TestFromNullTime tests time conversion helper
func TestFromNullTime(t *testing.T) {
	// Test with time
	now := time.Now()
	nt := sql.NullTime{Time: now, Valid: true}
	result := fromNullTime(nt)
	assert.NotNil(t, result)
	assert.Equal(t, now, *result)

	// Test with null
	nt = sql.NullTime{Valid: false}
	result = fromNullTime(nt)
	assert.Nil(t, result)
}

// TestLogCommandExecutionWithAllFields tests full event logging
func TestLogCommandExecutionWithAllFields(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	commandID := uuid.New()
	stateBefore := map[string]interface{}{"port": 51820}
	stateAfter := map[string]interface{}{"port": 51821}
	metadata := map[string]interface{}{"reason": "update"}

	event := NewAuditEvent(
		"command.execute",
		EventCategoryCommandExecution,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	).
		WithCommand(commandID).
		WithAgent("agent-1").
		WithResource("interface", "wg0", "VPN Interface").
		WithStateBefore(stateBefore).
		WithStateAfter(stateAfter).
		WithUserContext("192.168.1.1", "TestAgent/1.0").
		WithDuration(150 * time.Millisecond).
		WithMetadata("reason", "update").
		WithTag("production")

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogCommandExecution(ctx, event)
	assert.NoError(t, err)
	assert.Equal(t, &commandID, event.CommandID)
	assert.Equal(t, "agent-1", event.AgentID)
	assert.Equal(t, "192.168.1.1", event.UserIP)
	assert.Equal(t, 150, event.DurationMs)
	assert.Equal(t, metadata, event.Metadata)
	assert.Contains(t, event.Tags, "production")
	assert.NoError(t, mock.ExpectationsWereMet())
}

// TestLogCommandExecutionWithError tests error logging
func TestLogCommandExecutionWithError(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	logger := NewAuditLogger(db)
	ctx := context.Background()

	event := NewAuditEvent(
		"command.execute",
		EventCategoryCommandExecution,
		EventSeverityInfo,
		"user-123",
		"test@example.com",
		true,
	).WithError(assert.AnError)

	mock.ExpectExec("INSERT INTO audit_events").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = logger.LogCommandExecution(ctx, event)
	assert.NoError(t, err)
	assert.False(t, event.Success)
	assert.Contains(t, event.ErrorMessage, "assert.AnError")
	assert.Equal(t, EventSeverityError, event.Severity)
	assert.NoError(t, mock.ExpectationsWereMet())
}
