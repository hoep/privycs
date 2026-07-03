package main

import (
	"testing"
	"time"
)

// TestUcAgCrowdsecNewReporter verifies the constructor wires all fields.
func TestUcAgCrowdsecNewReporter(t *testing.T) {
	agent := &WebSocketAgent{}
	interval := 42 * time.Second

	r := NewCrowdSecReporter(agent, "agent-xyz", interval)

	if r == nil {
		t.Fatal("NewCrowdSecReporter returned nil")
	}
	if r.agent != agent {
		t.Error("agent field not set to provided agent")
	}
	if r.agentID != "agent-xyz" {
		t.Errorf("agentID = %q, want %q", r.agentID, "agent-xyz")
	}
	if r.reportInterval != interval {
		t.Errorf("reportInterval = %v, want %v", r.reportInterval, interval)
	}
	if r.stopCh == nil {
		t.Error("stopCh not initialized")
	}
	if r.configChangeCh == nil {
		t.Error("configChangeCh not initialized")
	}
	if cap(r.configChangeCh) != 1 {
		t.Errorf("configChangeCh capacity = %d, want 1", cap(r.configChangeCh))
	}
	if r.knownDecisions == nil {
		t.Error("knownDecisions map not initialized")
	}
	if len(r.knownDecisions) != 0 {
		t.Errorf("knownDecisions should start empty, got %d entries", len(r.knownDecisions))
	}
	if !r.lastDecisionSync.IsZero() {
		t.Error("lastDecisionSync should be the zero time initially")
	}
}

// TestUcAgCrowdsecUpdateIntervalDelivers verifies UpdateInterval enqueues the
// new interval onto the buffered config-change channel.
func TestUcAgCrowdsecUpdateIntervalDelivers(t *testing.T) {
	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-1", time.Minute)

	newInterval := 10 * time.Second
	r.UpdateInterval(newInterval)

	select {
	case got := <-r.configChangeCh:
		if got != newInterval {
			t.Errorf("received interval = %v, want %v", got, newInterval)
		}
	default:
		t.Fatal("expected an interval on configChangeCh, channel was empty")
	}
}

// TestUcAgCrowdsecUpdateIntervalBufferFull verifies UpdateInterval does not
// block and silently drops the second update when the buffer is already full.
func TestUcAgCrowdsecUpdateIntervalBufferFull(t *testing.T) {
	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-1", time.Minute)

	first := 5 * time.Second
	second := 99 * time.Second

	// Fill the single-slot buffer, then push again; the default branch must
	// keep this from blocking.
	r.UpdateInterval(first)
	done := make(chan struct{})
	go func() {
		r.UpdateInterval(second)
		close(done)
	}()

	select {
	case <-done:
		// non-blocking as expected
	case <-time.After(2 * time.Second):
		t.Fatal("UpdateInterval blocked when buffer was full")
	}

	// The first (already-buffered) value must be preserved; the second dropped.
	got := <-r.configChangeCh
	if got != first {
		t.Errorf("buffered interval = %v, want %v (second update should have been dropped)", got, first)
	}
}

// TestUcAgCrowdsecReportAlertUnauthenticated exercises reportAlert against an
// unauthenticated agent. SendMessage returns an error before touching any
// channel or config, so this must complete without panicking.
func TestUcAgCrowdsecReportAlertUnauthenticated(t *testing.T) {
	r := NewCrowdSecReporter(&WebSocketAgent{}, "agent-report", time.Minute)

	alert := map[string]interface{}{
		"scenario": "crowdsecurity/ssh-bf",
		"source":   "1.2.3.4",
	}

	// Should not panic; the send fails silently on the unauthenticated agent.
	r.reportAlert(alert)
}
