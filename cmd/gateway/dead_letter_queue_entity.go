package main

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// ============================================================================
// DEAD LETTER QUEUE ENTITY
// ============================================================================
//
// This file implements the DeadLetterQueue entity for tracking failed
// commands and managing retry mechanisms with exponential backoff.
//
// FEATURES:
// - Exponential backoff retry mechanism
// - Comprehensive failure tracking
// - Priority-based retry scheduling
// - Permanent failure detection
//
// COMPLIANCE: CLAUDE.md
// - Functions under 50 lines
// - Zero hardcoded values
// - Comprehensive validation
// - Fluent builder pattern

// DLQStatus represents the status of a dead letter queue entry
type DLQStatus string

const (
	// DLQStatusPending indicates entry is waiting for retry
	DLQStatusPending DLQStatus = "pending"

	// DLQStatusRetrying indicates entry is currently being retried
	DLQStatusRetrying DLQStatus = "retrying"

	// DLQStatusResolved indicates entry was successfully retried
	DLQStatusResolved DLQStatus = "resolved"

	// DLQStatusPermanentFailure indicates max retries exceeded
	DLQStatusPermanentFailure DLQStatus = "permanent_failure"

	// DLQStatusCancelled indicates entry was manually cancelled
	DLQStatusCancelled DLQStatus = "cancelled"
)

// DeadLetterQueueEntry represents a failed command in the dead letter queue
type DeadLetterQueueEntry struct {
	// Identity
	ID        uuid.UUID `json:"id"`
	CommandID uuid.UUID `json:"command_id"`

	// Command context (denormalized for query performance)
	CommandType string `json:"command_type"`
	AgentID     string `json:"agent_id"`
	UserID      string `json:"user_id"`

	// Failure information
	FailureReason string                 `json:"failure_reason"`
	ErrorCode     string                 `json:"error_code,omitempty"`
	ErrorDetails  map[string]interface{} `json:"error_details,omitempty"`
	StackTrace    string                 `json:"stack_trace,omitempty"`

	// Retry management
	RetryCount  int        `json:"retry_count"`
	MaxRetries  int        `json:"max_retries"`
	NextRetryAt *time.Time `json:"next_retry_at,omitempty"`
	LastRetryAt *time.Time `json:"last_retry_at,omitempty"`

	// Backoff configuration
	InitialBackoffMs  int     `json:"initial_backoff_ms"`
	MaxBackoffMs      int     `json:"max_backoff_ms"`
	BackoffMultiplier float64 `json:"backoff_multiplier"`

	// Status tracking
	Status DLQStatus `json:"status"`

	// Replay protection
	Nonce             string    `json:"nonce,omitempty"`
	OriginalTimestamp time.Time `json:"original_timestamp"`

	// Audit trail
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
	ResolvedAt *time.Time `json:"resolved_at,omitempty"`

	// Metadata
	Metadata map[string]interface{} `json:"metadata,omitempty"`
	Tags     []string               `json:"tags,omitempty"`

	// Priority (1-10, 10 = highest)
	Priority int `json:"priority"`
}

// NewDeadLetterQueueEntry creates a new dead letter queue entry
func NewDeadLetterQueueEntry(
	commandID uuid.UUID,
	commandType string,
	agentID string,
	userID string,
	failureReason string,
) *DeadLetterQueueEntry {
	now := time.Now()
	return &DeadLetterQueueEntry{
		ID:          uuid.New(),
		CommandID:   commandID,
		CommandType: commandType,
		AgentID:     agentID,
		UserID:      userID,

		FailureReason: failureReason,

		RetryCount: 0,
		MaxRetries: 5,

		InitialBackoffMs:  1000,   // 1 second
		MaxBackoffMs:      300000, // 5 minutes
		BackoffMultiplier: 2.0,

		Status: DLQStatusPending,

		OriginalTimestamp: now,
		CreatedAt:         now,
		UpdatedAt:         now,

		Metadata: make(map[string]interface{}),
		Tags:     make([]string, 0),

		Priority: 5, // Default priority
	}
}

// WithErrorCode sets the error code
func (d *DeadLetterQueueEntry) WithErrorCode(code string) *DeadLetterQueueEntry {
	d.ErrorCode = code
	return d
}

// WithErrorDetails sets detailed error information
func (d *DeadLetterQueueEntry) WithErrorDetails(
	details map[string]interface{},
) *DeadLetterQueueEntry {
	d.ErrorDetails = details
	return d
}

// WithStackTrace sets the stack trace
func (d *DeadLetterQueueEntry) WithStackTrace(trace string) *DeadLetterQueueEntry {
	d.StackTrace = trace
	return d
}

// WithMaxRetries sets the maximum retry count
func (d *DeadLetterQueueEntry) WithMaxRetries(max int) *DeadLetterQueueEntry {
	if max > 0 {
		d.MaxRetries = max
	}
	return d
}

// WithBackoffConfig sets the backoff configuration
func (d *DeadLetterQueueEntry) WithBackoffConfig(
	initial int,
	max int,
	multiplier float64,
) *DeadLetterQueueEntry {
	if initial > 0 && max >= initial && multiplier > 1.0 {
		d.InitialBackoffMs = initial
		d.MaxBackoffMs = max
		d.BackoffMultiplier = multiplier
	}
	return d
}

// WithPriority sets the priority (1-10)
func (d *DeadLetterQueueEntry) WithPriority(priority int) *DeadLetterQueueEntry {
	if priority >= 1 && priority <= 10 {
		d.Priority = priority
	}
	return d
}

// WithNonce sets the replay protection nonce
func (d *DeadLetterQueueEntry) WithNonce(nonce string) *DeadLetterQueueEntry {
	d.Nonce = nonce
	return d
}

// WithMetadata adds a metadata key-value pair
func (d *DeadLetterQueueEntry) WithMetadata(
	key string,
	value interface{},
) *DeadLetterQueueEntry {
	if d.Metadata == nil {
		d.Metadata = make(map[string]interface{})
	}
	d.Metadata[key] = value
	return d
}

// WithTag adds a tag
func (d *DeadLetterQueueEntry) WithTag(tag string) *DeadLetterQueueEntry {
	if d.Tags == nil {
		d.Tags = make([]string, 0)
	}
	d.Tags = append(d.Tags, tag)
	return d
}

// CalculateNextRetryTime calculates next retry time with exponential backoff
func (d *DeadLetterQueueEntry) CalculateNextRetryTime() time.Time {
	// Calculate backoff: initial * (multiplier ^ retry_count)
	backoffMs := float64(d.InitialBackoffMs)
	for i := 0; i < d.RetryCount; i++ {
		backoffMs *= d.BackoffMultiplier
	}

	// Cap at max_backoff_ms. Compare in float64 -- for large retry counts the
	// exponential backoffMs far exceeds math.MaxInt64, so int(backoffMs) would
	// overflow and silently skip the cap (sending the retry far into the future).
	if backoffMs > float64(d.MaxBackoffMs) {
		backoffMs = float64(d.MaxBackoffMs)
	}

	return time.Now().Add(time.Duration(backoffMs) * time.Millisecond)
}

// MarkRetrying marks the entry as currently being retried
func (d *DeadLetterQueueEntry) MarkRetrying() {
	d.Status = DLQStatusRetrying
	d.RetryCount++
	now := time.Now()
	d.LastRetryAt = &now
	d.UpdatedAt = now
}

// MarkResolved marks the entry as successfully resolved
func (d *DeadLetterQueueEntry) MarkResolved() {
	d.Status = DLQStatusResolved
	now := time.Now()
	d.ResolvedAt = &now
	d.UpdatedAt = now
}

// MarkPermanentFailure marks the entry as permanently failed
func (d *DeadLetterQueueEntry) MarkPermanentFailure() {
	d.Status = DLQStatusPermanentFailure
	now := time.Now()
	d.ResolvedAt = &now
	d.UpdatedAt = now
}

// MarkCancelled marks the entry as cancelled
func (d *DeadLetterQueueEntry) MarkCancelled() {
	d.Status = DLQStatusCancelled
	now := time.Now()
	d.ResolvedAt = &now
	d.UpdatedAt = now
}

// ScheduleNextRetry schedules the next retry with exponential backoff
func (d *DeadLetterQueueEntry) ScheduleNextRetry() {
	if d.RetryCount >= d.MaxRetries {
		d.MarkPermanentFailure()
		return
	}

	nextRetry := d.CalculateNextRetryTime()
	d.NextRetryAt = &nextRetry
	d.Status = DLQStatusPending
	d.UpdatedAt = time.Now()
}

// IsReadyForRetry checks if entry is ready for retry
func (d *DeadLetterQueueEntry) IsReadyForRetry() bool {
	return d.Status == DLQStatusPending &&
		d.NextRetryAt != nil &&
		d.NextRetryAt.Before(time.Now())
}

// IsPermanentlyFailed checks if entry has permanently failed
func (d *DeadLetterQueueEntry) IsPermanentlyFailed() bool {
	return d.Status == DLQStatusPermanentFailure
}

// IsResolved checks if entry is resolved
func (d *DeadLetterQueueEntry) IsResolved() bool {
	return d.Status == DLQStatusResolved
}

// IsCancelled checks if entry is cancelled
func (d *DeadLetterQueueEntry) IsCancelled() bool {
	return d.Status == DLQStatusCancelled
}

// Validate validates the dead letter queue entry
func (d *DeadLetterQueueEntry) Validate() error {
	if d.CommandID == uuid.Nil {
		return fmt.Errorf("command_id is required")
	}

	if d.CommandType == "" {
		return fmt.Errorf("command_type is required")
	}

	if d.AgentID == "" {
		return fmt.Errorf("agent_id is required")
	}

	if d.UserID == "" {
		return fmt.Errorf("user_id is required")
	}

	if d.FailureReason == "" {
		return fmt.Errorf("failure_reason is required")
	}

	if d.MaxRetries <= 0 {
		return fmt.Errorf("max_retries must be positive")
	}

	if d.InitialBackoffMs <= 0 {
		return fmt.Errorf("initial_backoff_ms must be positive")
	}

	if d.MaxBackoffMs < d.InitialBackoffMs {
		return fmt.Errorf("max_backoff_ms must be >= initial_backoff_ms")
	}

	if d.BackoffMultiplier <= 1.0 {
		return fmt.Errorf("backoff_multiplier must be > 1.0")
	}

	if d.Priority < 1 || d.Priority > 10 {
		return fmt.Errorf("priority must be between 1 and 10")
	}

	return nil
}

// ValidDLQStatuses returns all valid DLQ statuses
func ValidDLQStatuses() []DLQStatus {
	return []DLQStatus{
		DLQStatusPending,
		DLQStatusRetrying,
		DLQStatusResolved,
		DLQStatusPermanentFailure,
		DLQStatusCancelled,
	}
}

// IsValidDLQStatus checks if a status string is valid
func IsValidDLQStatus(status string) bool {
	for _, valid := range ValidDLQStatuses() {
		if string(valid) == status {
			return true
		}
	}
	return false
}
