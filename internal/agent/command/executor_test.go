package command

import (
	"context"
	"testing"
	"time"
)

func TestNewExecutor(t *testing.T) {
	executor := NewExecutor(false)
	if executor == nil {
		t.Fatal("NewExecutor returned nil")
	}
}

func TestExecutorSetTimeout(t *testing.T) {
	executor := NewExecutor(false)
	timeout := 30 * time.Second
	executor.SetTimeout(timeout)

	if executor.timeout != timeout {
		t.Errorf("Expected timeout %v, got %v", timeout, executor.timeout)
	}
}

func TestExecutorSandboxMode(t *testing.T) {
	// Test sandbox mode enabled
	executorSandboxed := NewExecutor(true)
	if !executorSandboxed.sandboxMode {
		t.Error("Expected sandbox mode to be enabled")
	}

	// Test sandbox mode disabled
	executorUnsandboxed := NewExecutor(false)
	if executorUnsandboxed.sandboxMode {
		t.Error("Expected sandbox mode to be disabled")
	}
}

func TestExecutorContext(t *testing.T) {
	executor := NewExecutor(false)
	ctx := context.Background()

	// Test with invalid command to avoid actual execution
	_, err := executor.Execute(ctx, "invalid-command-that-does-not-exist")
	if err == nil {
		t.Error("Expected error for invalid command")
	}
}
