package main

// Coverage tests for email_service.go (Phase F-118).
//
// Covers:
//   NewEmailService -- trivial constructor that wires a default
//                      EmailConfig onto a ConnectionPoolManager.
//
// CONTRACT PIN: this constructor MUST NOT touch the connection pool
// during construction (no DB ping, no network), so it is safe to call
// from cold-start code paths and from tests with a nil/dummy pool.

import (
	"testing"
	"time"
)

func TestNewEmailService_HappyDefaults(t *testing.T) {
	t.Parallel()
	// We pass nil pool intentionally: the constructor must only
	// store the reference, never dereference it. If a future refactor
	// adds a DB ping or dial, this test will start failing -- which
	// is the desired regression signal (a side-effect at construction
	// time would break cold-start ordering).
	svc, err := NewEmailService(nil)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if svc == nil {
		t.Fatal("svc must not be nil")
	}
	if svc.config == nil {
		t.Fatal("default config must be populated")
	}

	// Pin the defaults that downstream worker logic depends on. The
	// queue-process loop, retry budget, and "From: Privycs" branding
	// are all consumed by background workers; surprises here would
	// silently degrade the email pipeline.
	got := svc.config
	if got.MaxQueueSize != 1000 {
		t.Errorf("MaxQueueSize: got %d want 1000", got.MaxQueueSize)
	}
	if got.MaxRetryAttempts != 3 {
		t.Errorf("MaxRetryAttempts: got %d want 3", got.MaxRetryAttempts)
	}
	if got.RetryDelay != 5*time.Minute {
		t.Errorf("RetryDelay: got %v want 5m", got.RetryDelay)
	}
	if got.QueueProcessDelay != 10*time.Second {
		t.Errorf("QueueProcessDelay: got %v want 10s", got.QueueProcessDelay)
	}
	if got.DefaultFromName != "Privycs" {
		t.Errorf("DefaultFromName: got %q want %q", got.DefaultFromName, "Privycs")
	}
}

// CONTRACT PIN: the constructor stores the connection pool by
// reference, not by copy. A later swap on the pool variable must be
// visible to the service (we don't want a frozen-at-construction
// snapshot).
func TestNewEmailService_PoolStoredByReference(t *testing.T) {
	t.Parallel()
	pool := &ConnectionPoolManager{}
	svc, err := NewEmailService(pool)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if svc.connectionPool != pool {
		t.Error("connectionPool was not stored by reference")
	}
}
