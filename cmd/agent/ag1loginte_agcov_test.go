package main

import (
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Tests for cmd/agent/log_integration.go

func TestAG1LogInteUpdateLogLevelNilStructuredLogger(t *testing.T) {
	t.Parallel()
	a := &Agent{}
	// structuredLogger is nil -> must return early without panicking.
	a.UpdateLogLevel("DEBUG")
}

func TestAG1LogInteUpdateLogLevelSetsLevel(t *testing.T) {
	t.Parallel()
	sl := logger.NewStructuredLogger(logger.LoggerConfig{
		Component: "agent-test",
		Level:     logger.INFO,
	})
	a := &Agent{structuredLogger: sl}

	a.UpdateLogLevel("DEBUG")

	if sl.GetLevel() != logger.DEBUG {
		t.Errorf("expected level DEBUG after UpdateLogLevel, got %v", sl.GetLevel())
	}
}

func TestAG1LogInteUpdateComponentLogLevel(t *testing.T) {
	t.Parallel()
	a := &Agent{}
	// Currently just logs; must not panic regardless of Agent state.
	a.UpdateComponentLogLevel("wireguard", "DEBUG")
}

func TestAG1LogInteShutdownLoggingNilFields(t *testing.T) {
	t.Parallel()
	a := &Agent{}
	// Both logBatcher and structuredLogger are nil -> must be a safe no-op.
	a.ShutdownLogging()
}

func TestAG1LogInteShutdownLoggingWithBatcherAndLogger(t *testing.T) {
	t.Parallel()
	batcher := NewAgentLogBatcher(nil, 50, 5*time.Second)
	sl := logger.NewStructuredLogger(logger.LoggerConfig{
		Component: "agent-test",
		Level:     logger.INFO,
	})
	a := &Agent{
		logBatcher:       batcher,
		structuredLogger: sl,
	}

	// Flush on an empty batch is a no-op; Stop() returns quickly since
	// Start() was never called (its WaitGroup counter is zero).
	a.ShutdownLogging()
}
