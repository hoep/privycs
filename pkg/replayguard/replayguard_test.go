package replayguard

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNewReplayProtection tests creation
func TestNewReplayProtection(t *testing.T) {
	rp := NewReplayProtection(
		10*time.Minute,
		1*time.Minute,
		5*time.Minute,
	)
	assert.NotNil(t, rp)
	assert.Equal(t, 10*time.Minute, rp.maxAge)
	assert.Equal(t, 1*time.Minute, rp.cleanupInterval)
	assert.Equal(t, 5*time.Minute, rp.timestampTolerance)

	// Cleanup
	rp.Stop()
}

// TestNewDefaultReplayProtection tests default creation
func TestNewDefaultReplayProtection(t *testing.T) {
	rp := NewDefaultReplayProtection()
	assert.NotNil(t, rp)
	assert.Equal(t, 10*time.Minute, rp.maxAge)
	assert.Equal(t, 5*time.Minute, rp.timestampTolerance)

	rp.Stop()
}

// TestValidateCommandSuccess tests successful validation
func TestValidateCommandSuccess(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()
	nonce := GenerateNonce("test-data")
	timestamp := time.Now()

	err := rp.ValidateCommand(ctx, commandID, nonce, timestamp)
	assert.NoError(t, err)
}

// TestValidateCommandNilUUID tests nil UUID validation
func TestValidateCommandNilUUID(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	err := rp.ValidateCommand(ctx, uuid.Nil, "", time.Now())
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid command_id")
}

// TestValidateCommandDuplicateID tests duplicate command detection
func TestValidateCommandDuplicateID(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()
	timestamp := time.Now()

	// First command should succeed
	err := rp.ValidateCommand(ctx, commandID, "", timestamp)
	require.NoError(t, err)

	// Duplicate command should fail
	err = rp.ValidateCommand(ctx, commandID, "", timestamp.Add(1*time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate command detected")
}

// TestValidateCommandDuplicateNonce tests duplicate nonce detection
func TestValidateCommandDuplicateNonce(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	nonce := GenerateNonce("test-data")
	timestamp := time.Now()

	// First command should succeed
	err := rp.ValidateCommand(ctx, uuid.New(), nonce, timestamp)
	require.NoError(t, err)

	// Duplicate nonce should fail
	err = rp.ValidateCommand(ctx, uuid.New(), nonce, timestamp.Add(1*time.Second))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "duplicate nonce detected")
}

// TestValidateTimestampZero tests zero timestamp validation
func TestValidateTimestampZero(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()

	err := rp.ValidateCommand(ctx, commandID, "", time.Time{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timestamp is required")
}

// TestValidateTimestampTooOld tests old timestamp validation
func TestValidateTimestampTooOld(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()
	timestamp := time.Now().Add(-10 * time.Minute) // 10 minutes old

	err := rp.ValidateCommand(ctx, commandID, "", timestamp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timestamp too old")
}

// TestValidateTimestampFuture tests future timestamp validation
func TestValidateTimestampFuture(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()
	timestamp := time.Now().Add(2 * time.Minute) // 2 minutes in future

	err := rp.ValidateCommand(ctx, commandID, "", timestamp)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "timestamp in the future")
}

// TestValidateTimestampClockSkew tests clock skew tolerance
func TestValidateTimestampClockSkew(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()
	timestamp := time.Now().Add(30 * time.Second) // 30 seconds in future (within tolerance)

	err := rp.ValidateCommand(ctx, commandID, "", timestamp)
	assert.NoError(t, err)
}

// TestCleanup tests cleanup of old entries
func TestCleanup(t *testing.T) {
	rp := NewReplayProtection(
		100*time.Millisecond, // Very short maxAge for testing
		50*time.Millisecond,  // Fast cleanup
		5*time.Minute,
	)
	defer rp.Stop()

	ctx := context.Background()

	// Add some commands
	for i := 0; i < 5; i++ {
		commandID := uuid.New()
		rp.ValidateCommand(ctx, commandID, "", time.Now())
	}

	metrics := rp.GetMetrics()
	assert.Equal(t, 5, metrics["tracked_commands"])

	// Wait for cleanup
	time.Sleep(200 * time.Millisecond)

	// Entries should be cleaned up
	metrics = rp.GetMetrics()
	assert.Equal(t, 0, metrics["tracked_commands"])
}

// TestReplayProtectionGetMetrics tests replay protection metrics retrieval
func TestReplayProtectionGetMetrics(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()

	// Add some commands and nonces
	for i := 0; i < 3; i++ {
		commandID := uuid.New()
		nonce := GenerateNonce("test-" + commandID.String())
		rp.ValidateCommand(ctx, commandID, nonce, time.Now())
	}

	metrics := rp.GetMetrics()
	assert.Equal(t, 3, metrics["tracked_commands"])
	assert.Equal(t, 3, metrics["tracked_nonces"])
	assert.Equal(t, 600.0, metrics["max_age_seconds"])     // 10 minutes
	assert.Equal(t, 300.0, metrics["timestamp_tolerance"]) // 5 minutes
}

// TestGenerateNonce tests nonce generation
func TestGenerateNonce(t *testing.T) {
	nonce1 := GenerateNonce("test-data")
	nonce2 := GenerateNonce("test-data")

	// Nonces should be different (includes timestamp)
	assert.NotEqual(t, nonce1, nonce2)

	// Should be valid hex
	assert.Len(t, nonce1, 64) // SHA256 = 64 hex chars
	assert.Len(t, nonce2, 64)
}

// TestValidateNonceFormat tests nonce format validation
func TestValidateNonceFormat(t *testing.T) {
	tests := []struct {
		name    string
		nonce   string
		wantErr bool
		errMsg  string
	}{
		{
			name:    "valid nonce",
			nonce:   "abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789",
			wantErr: false,
		},
		{
			name:    "empty nonce",
			nonce:   "",
			wantErr: true,
			errMsg:  "nonce is empty",
		},
		{
			name:    "nonce too short",
			nonce:   "abc123",
			wantErr: true,
			errMsg:  "nonce too short",
		},
		{
			name:    "nonce too long",
			nonce:   string(make([]byte, 300)),
			wantErr: true,
			errMsg:  "nonce too long",
		},
		{
			name:    "invalid hex characters",
			nonce:   "zzzzzzzzzzzzzzzzz",
			wantErr: true,
			errMsg:  "must be valid hexadecimal",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateNonceFormat(tt.nonce)
			if tt.wantErr {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestReplayProtectionConcurrency tests concurrent validation
func TestReplayProtectionConcurrency(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	done := make(chan bool)
	errors := make(chan error, 100)

	// Run concurrent validations with different IDs
	for i := 0; i < 100; i++ {
		go func(index int) {
			commandID := uuid.New()
			nonce := GenerateNonce("test-" + commandID.String())
			err := rp.ValidateCommand(ctx, commandID, nonce, time.Now())
			if err != nil {
				errors <- err
			}
			done <- true
		}(i)
	}

	// Wait for all goroutines
	for i := 0; i < 100; i++ {
		<-done
	}
	close(errors)

	// All should succeed (unique IDs)
	errorCount := 0
	for range errors {
		errorCount++
	}
	assert.Equal(t, 0, errorCount)

	metrics := rp.GetMetrics()
	assert.Equal(t, 100, metrics["tracked_commands"])
	assert.Equal(t, 100, metrics["tracked_nonces"])
}

// TestReplayProtectionDuplicateConcurrent tests concurrent duplicate detection
func TestReplayProtectionDuplicateConcurrent(t *testing.T) {
	if testing.Short() {
		t.Skip("repair backlog -- see docs/test_coverage_plan.md phase A")
	}
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID := uuid.New()
	done := make(chan bool)
	successes := make(chan bool, 10)

	// Try to validate the same command concurrently
	for i := 0; i < 10; i++ {
		go func() {
			err := rp.ValidateCommand(ctx, commandID, "", time.Now())
			if err == nil {
				successes <- true
			}
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}
	close(successes)

	// Only one should succeed
	successCount := 0
	for range successes {
		successCount++
	}
	assert.Equal(t, 1, successCount)
}

// TestReplayProtectionWithoutNonce tests validation without nonce
func TestReplayProtectionWithoutNonce(t *testing.T) {
	rp := NewDefaultReplayProtection()
	defer rp.Stop()

	ctx := context.Background()
	commandID1 := uuid.New()
	commandID2 := uuid.New()
	timestamp := time.Now()

	// Both should succeed (different IDs, no nonce)
	err := rp.ValidateCommand(ctx, commandID1, "", timestamp)
	assert.NoError(t, err)

	err = rp.ValidateCommand(ctx, commandID2, "", timestamp.Add(1*time.Second))
	assert.NoError(t, err)

	metrics := rp.GetMetrics()
	assert.Equal(t, 2, metrics["tracked_commands"])
	assert.Equal(t, 0, metrics["tracked_nonces"])
}
