package main

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
)

// TestNewDeadLetterQueueEntry tests entry creation
func TestNewDeadLetterQueueEntry(t *testing.T) {
	commandID := uuid.New()
	entry := NewDeadLetterQueueEntry(
		commandID,
		"interface.create",
		"agent-1",
		"user-1",
		"connection timeout",
	)

	assert.NotNil(t, entry)
	assert.NotEqual(t, uuid.Nil, entry.ID)
	assert.Equal(t, commandID, entry.CommandID)
	assert.Equal(t, "interface.create", entry.CommandType)
	assert.Equal(t, "agent-1", entry.AgentID)
	assert.Equal(t, "user-1", entry.UserID)
	assert.Equal(t, "connection timeout", entry.FailureReason)
	assert.Equal(t, 0, entry.RetryCount)
	assert.Equal(t, 5, entry.MaxRetries)
	assert.Equal(t, DLQStatusPending, entry.Status)
	assert.Equal(t, 5, entry.Priority)
}

// TestWithErrorCode tests setting error code
func TestWithErrorCode(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithErrorCode("ERR_TIMEOUT")

	assert.Equal(t, "ERR_TIMEOUT", entry.ErrorCode)
}

// TestWithErrorDetails tests setting error details
func TestWithErrorDetails(t *testing.T) {
	details := map[string]interface{}{
		"retry_count": 3,
		"last_error":  "connection refused",
	}

	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithErrorDetails(details)

	assert.Equal(t, details, entry.ErrorDetails)
}

// TestWithStackTrace tests setting stack trace
func TestWithStackTrace(t *testing.T) {
	trace := "goroutine 1: panic: test"

	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithStackTrace(trace)

	assert.Equal(t, trace, entry.StackTrace)
}

// TestWithMaxRetries tests setting max retries
func TestWithMaxRetries(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithMaxRetries(10)

	assert.Equal(t, 10, entry.MaxRetries)

	// Invalid value should be ignored
	entry.WithMaxRetries(0)
	assert.Equal(t, 10, entry.MaxRetries)
}

// TestWithBackoffConfig tests setting backoff configuration
func TestWithBackoffConfig(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithBackoffConfig(2000, 600000, 2.5)

	assert.Equal(t, 2000, entry.InitialBackoffMs)
	assert.Equal(t, 600000, entry.MaxBackoffMs)
	assert.Equal(t, 2.5, entry.BackoffMultiplier)
}

// TestWithBackoffConfigInvalid tests invalid backoff configuration
func TestWithBackoffConfigInvalid(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	original := entry.InitialBackoffMs

	// Invalid config should be ignored
	entry.WithBackoffConfig(0, 100, 2.0)
	assert.Equal(t, original, entry.InitialBackoffMs)

	entry.WithBackoffConfig(100, 50, 2.0) // max < initial
	assert.Equal(t, original, entry.InitialBackoffMs)

	entry.WithBackoffConfig(100, 200, 0.5) // multiplier < 1
	assert.Equal(t, original, entry.InitialBackoffMs)
}

// TestWithPriority tests setting priority
func TestWithPriority(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithPriority(8)

	assert.Equal(t, 8, entry.Priority)

	// Invalid values should be ignored
	entry.WithPriority(0)
	assert.Equal(t, 8, entry.Priority)

	entry.WithPriority(11)
	assert.Equal(t, 8, entry.Priority)
}

// TestWithNonce tests setting nonce
func TestWithNonce(t *testing.T) {
	nonce := "abc123def456"

	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithNonce(nonce)

	assert.Equal(t, nonce, entry.Nonce)
}

// TestWithMetadata tests adding metadata
func TestWithMetadata(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithMetadata("key1", "value1").WithMetadata("key2", 123)

	assert.Equal(t, "value1", entry.Metadata["key1"])
	assert.Equal(t, 123, entry.Metadata["key2"])
}

// TestWithTag tests adding tags
func TestWithTag(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithTag("production").WithTag("critical")

	assert.Len(t, entry.Tags, 2)
	assert.Contains(t, entry.Tags, "production")
	assert.Contains(t, entry.Tags, "critical")
}

// TestCalculateNextRetryTime tests exponential backoff calculation
func TestCalculateNextRetryTime(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithBackoffConfig(1000, 60000, 2.0)

	now := time.Now()

	// First retry: 1000ms
	entry.RetryCount = 0
	nextRetry := entry.CalculateNextRetryTime()
	assert.True(t, nextRetry.After(now))
	assert.True(t, nextRetry.Before(now.Add(2*time.Second)))

	// Second retry: 2000ms
	entry.RetryCount = 1
	nextRetry = entry.CalculateNextRetryTime()
	assert.True(t, nextRetry.After(now.Add(1*time.Second)))
	assert.True(t, nextRetry.Before(now.Add(3*time.Second)))

	// Large retry count should cap at MaxBackoffMs
	entry.RetryCount = 100
	nextRetry = entry.CalculateNextRetryTime()
	assert.True(t, nextRetry.After(now.Add(59*time.Second)))
	assert.True(t, nextRetry.Before(now.Add(61*time.Second)))
}

// TestMarkRetrying tests marking entry as retrying
func TestMarkRetrying(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	originalRetryCount := entry.RetryCount
	entry.MarkRetrying()

	assert.Equal(t, DLQStatusRetrying, entry.Status)
	assert.Equal(t, originalRetryCount+1, entry.RetryCount)
	assert.NotNil(t, entry.LastRetryAt)
}

// TestMarkResolved tests marking entry as resolved
func TestMarkResolved(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	entry.MarkResolved()

	assert.Equal(t, DLQStatusResolved, entry.Status)
	assert.NotNil(t, entry.ResolvedAt)
}

// TestMarkPermanentFailure tests marking permanent failure
func TestMarkPermanentFailure(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	entry.MarkPermanentFailure()

	assert.Equal(t, DLQStatusPermanentFailure, entry.Status)
	assert.NotNil(t, entry.ResolvedAt)
}

// TestMarkCancelled tests marking entry as cancelled
func TestMarkCancelled(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	entry.MarkCancelled()

	assert.Equal(t, DLQStatusCancelled, entry.Status)
	assert.NotNil(t, entry.ResolvedAt)
}

// TestScheduleNextRetry tests scheduling next retry
func TestScheduleNextRetry(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	).WithMaxRetries(3)

	// First schedule
	entry.ScheduleNextRetry()
	assert.Equal(t, DLQStatusPending, entry.Status)
	assert.NotNil(t, entry.NextRetryAt)

	// Retry again
	entry.RetryCount = 1
	entry.ScheduleNextRetry()
	assert.Equal(t, DLQStatusPending, entry.Status)

	// Max retries exceeded
	entry.RetryCount = 3
	entry.ScheduleNextRetry()
	assert.Equal(t, DLQStatusPermanentFailure, entry.Status)
}

// TestIsReadyForRetry tests retry readiness check
func TestIsReadyForRetry(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	// Not ready (no NextRetryAt set)
	assert.False(t, entry.IsReadyForRetry())

	// Set next retry in the past
	pastTime := time.Now().Add(-1 * time.Minute)
	entry.NextRetryAt = &pastTime
	assert.True(t, entry.IsReadyForRetry())

	// Set next retry in the future
	futureTime := time.Now().Add(1 * time.Minute)
	entry.NextRetryAt = &futureTime
	assert.False(t, entry.IsReadyForRetry())

	// Not pending status
	entry.Status = DLQStatusResolved
	entry.NextRetryAt = &pastTime
	assert.False(t, entry.IsReadyForRetry())
}

// TestIsPermanentlyFailed tests permanent failure check
func TestIsPermanentlyFailed(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	assert.False(t, entry.IsPermanentlyFailed())

	entry.Status = DLQStatusPermanentFailure
	assert.True(t, entry.IsPermanentlyFailed())
}

// TestIsResolved tests resolved check
func TestIsResolved(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	assert.False(t, entry.IsResolved())

	entry.Status = DLQStatusResolved
	assert.True(t, entry.IsResolved())
}

// TestIsCancelled tests cancelled check
func TestIsCancelled(t *testing.T) {
	entry := NewDeadLetterQueueEntry(
		uuid.New(), "test", "agent-1", "user-1", "test error",
	)

	assert.False(t, entry.IsCancelled())

	entry.Status = DLQStatusCancelled
	assert.True(t, entry.IsCancelled())
}

// TestValidate tests entry validation
func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		entry   *DeadLetterQueueEntry
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid entry",
			entry: NewDeadLetterQueueEntry(
				uuid.New(), "test", "agent-1", "user-1", "test error",
			),
			wantErr: false,
		},
		{
			name: "nil command_id",
			entry: &DeadLetterQueueEntry{
				CommandID:     uuid.Nil,
				CommandType:   "test",
				AgentID:       "agent-1",
				UserID:        "user-1",
				FailureReason: "test",
			},
			wantErr: true,
			errMsg:  "command_id is required",
		},
		{
			name: "empty command_type",
			entry: &DeadLetterQueueEntry{
				CommandID:     uuid.New(),
				CommandType:   "",
				AgentID:       "agent-1",
				UserID:        "user-1",
				FailureReason: "test",
			},
			wantErr: true,
			errMsg:  "command_type is required",
		},
		{
			name: "empty agent_id",
			entry: &DeadLetterQueueEntry{
				CommandID:     uuid.New(),
				CommandType:   "test",
				AgentID:       "",
				UserID:        "user-1",
				FailureReason: "test",
			},
			wantErr: true,
			errMsg:  "agent_id is required",
		},
		{
			name: "empty user_id",
			entry: &DeadLetterQueueEntry{
				CommandID:     uuid.New(),
				CommandType:   "test",
				AgentID:       "agent-1",
				UserID:        "",
				FailureReason: "test",
			},
			wantErr: true,
			errMsg:  "user_id is required",
		},
		{
			name: "empty failure_reason",
			entry: &DeadLetterQueueEntry{
				CommandID:     uuid.New(),
				CommandType:   "test",
				AgentID:       "agent-1",
				UserID:        "user-1",
				FailureReason: "",
			},
			wantErr: true,
			errMsg:  "failure_reason is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.entry.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestValidDLQStatuses tests valid status list
func TestValidDLQStatuses(t *testing.T) {
	statuses := ValidDLQStatuses()
	assert.Len(t, statuses, 5)
	assert.Contains(t, statuses, DLQStatusPending)
	assert.Contains(t, statuses, DLQStatusRetrying)
	assert.Contains(t, statuses, DLQStatusResolved)
	assert.Contains(t, statuses, DLQStatusPermanentFailure)
	assert.Contains(t, statuses, DLQStatusCancelled)
}

// TestIsValidDLQStatus tests status validation
func TestIsValidDLQStatus(t *testing.T) {
	assert.True(t, IsValidDLQStatus("pending"))
	assert.True(t, IsValidDLQStatus("retrying"))
	assert.True(t, IsValidDLQStatus("resolved"))
	assert.True(t, IsValidDLQStatus("permanent_failure"))
	assert.True(t, IsValidDLQStatus("cancelled"))
	assert.False(t, IsValidDLQStatus("invalid"))
	assert.False(t, IsValidDLQStatus(""))
}

// TestFluentBuilder tests fluent builder pattern
func TestFluentBuilder(t *testing.T) {
	commandID := uuid.New()
	entry := NewDeadLetterQueueEntry(
		commandID, "interface.create", "agent-1", "user-1", "timeout",
	).
		WithErrorCode("ERR_TIMEOUT").
		WithStackTrace("stack trace here").
		WithMaxRetries(10).
		WithBackoffConfig(2000, 300000, 2.0).
		WithPriority(9).
		WithNonce("abc123").
		WithMetadata("attempt", 1).
		WithTag("production")

	assert.Equal(t, commandID, entry.CommandID)
	assert.Equal(t, "ERR_TIMEOUT", entry.ErrorCode)
	assert.Equal(t, "stack trace here", entry.StackTrace)
	assert.Equal(t, 10, entry.MaxRetries)
	assert.Equal(t, 2000, entry.InitialBackoffMs)
	assert.Equal(t, 9, entry.Priority)
	assert.Equal(t, "abc123", entry.Nonce)
	assert.Equal(t, 1, entry.Metadata["attempt"])
	assert.Contains(t, entry.Tags, "production")
}
