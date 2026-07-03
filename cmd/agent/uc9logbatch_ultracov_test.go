package main

import (
	"testing"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// uc9LogBatchMakeLog builds a StructuredLog with a distinct message for identity checks.
func uc9LogBatchMakeLog(msg string) logger.StructuredLog {
	return logger.StructuredLog{
		Timestamp: time.Unix(1700000000, 0).UTC(),
		Level:     "info",
		Component: "agent",
		Message:   msg,
		Context:   map[string]interface{}{"k": "v"},
		AgentID:   "agent-uc9",
		Source:    "console",
	}
}

// TestUc9LogBatchRingBufferBasic exercises Add/Count/DrainAll on a non-full buffer.
func TestUc9LogBatchRingBufferBasic(t *testing.T) {
	rb := NewLogRingBuffer(5)
	if rb == nil {
		t.Fatal("NewLogRingBuffer returned nil")
	}
	if rb.Count() != 0 {
		t.Fatalf("fresh buffer count = %d, want 0", rb.Count())
	}
	if rb.IsFull() {
		t.Fatal("fresh buffer reported full")
	}
	// DrainAll on empty must be nil.
	if got := rb.DrainAll(); got != nil {
		t.Fatalf("DrainAll on empty = %v, want nil", got)
	}

	rb.Add(uc9LogBatchMakeLog("a"))
	rb.Add(uc9LogBatchMakeLog("b"))
	rb.Add(uc9LogBatchMakeLog("c"))
	if rb.Count() != 3 {
		t.Fatalf("count after 3 adds = %d, want 3", rb.Count())
	}
	if rb.IsFull() {
		t.Fatal("buffer of 5 with 3 items should not be full")
	}

	drained := rb.DrainAll()
	if len(drained) != 3 {
		t.Fatalf("drained len = %d, want 3", len(drained))
	}
	if drained[0].Message != "a" || drained[1].Message != "b" || drained[2].Message != "c" {
		t.Fatalf("FIFO order violated: %q %q %q", drained[0].Message, drained[1].Message, drained[2].Message)
	}
	// After drain the buffer must be reset.
	if rb.Count() != 0 {
		t.Fatalf("count after drain = %d, want 0", rb.Count())
	}
	if got := rb.DrainAll(); got != nil {
		t.Fatalf("DrainAll after reset = %v, want nil", got)
	}
}

// TestUc9LogBatchRingBufferFull fills exactly to capacity.
func TestUc9LogBatchRingBufferFull(t *testing.T) {
	rb := NewLogRingBuffer(3)
	rb.Add(uc9LogBatchMakeLog("1"))
	rb.Add(uc9LogBatchMakeLog("2"))
	rb.Add(uc9LogBatchMakeLog("3"))
	if !rb.IsFull() {
		t.Fatal("buffer at capacity should be full")
	}
	if rb.Count() != 3 {
		t.Fatalf("count = %d, want 3", rb.Count())
	}
	drained := rb.DrainAll()
	if len(drained) != 3 || drained[0].Message != "1" || drained[2].Message != "3" {
		t.Fatalf("unexpected drain contents: %+v", drained)
	}
}

// TestUc9LogBatchRingBufferOverflow drives the FIFO eviction (write past capacity).
func TestUc9LogBatchRingBufferOverflow(t *testing.T) {
	rb := NewLogRingBuffer(3)
	// Add 5 items into a size-3 buffer: 1,2 should be evicted, leaving 3,4,5.
	for _, m := range []string{"1", "2", "3", "4", "5"} {
		rb.Add(uc9LogBatchMakeLog(m))
	}
	if !rb.IsFull() {
		t.Fatal("overflowed buffer should be full")
	}
	if rb.Count() != 3 {
		t.Fatalf("count after overflow = %d, want 3", rb.Count())
	}
	drained := rb.DrainAll()
	if len(drained) != 3 {
		t.Fatalf("drained len = %d, want 3", len(drained))
	}
	if drained[0].Message != "3" || drained[1].Message != "4" || drained[2].Message != "5" {
		t.Fatalf("FIFO eviction wrong order: %q %q %q", drained[0].Message, drained[1].Message, drained[2].Message)
	}
}

// TestUc9LogBatchRingBufferReuseAfterOverflow verifies the buffer keeps working post-drain.
func TestUc9LogBatchRingBufferReuseAfterOverflow(t *testing.T) {
	rb := NewLogRingBuffer(2)
	rb.Add(uc9LogBatchMakeLog("x"))
	rb.Add(uc9LogBatchMakeLog("y"))
	rb.Add(uc9LogBatchMakeLog("z")) // evicts x
	_ = rb.DrainAll()
	// Reuse.
	rb.Add(uc9LogBatchMakeLog("p"))
	if rb.Count() != 1 {
		t.Fatalf("reuse count = %d, want 1", rb.Count())
	}
	drained := rb.DrainAll()
	if len(drained) != 1 || drained[0].Message != "p" {
		t.Fatalf("reuse drain wrong: %+v", drained)
	}
}

// TestUc9LogBatchNewAgentLogBatcher checks constructor field wiring.
func TestUc9LogBatchNewAgentLogBatcher(t *testing.T) {
	b := NewAgentLogBatcher(nil, 4, 50*time.Millisecond)
	if b == nil {
		t.Fatal("NewAgentLogBatcher returned nil")
	}
	if b.batchSize != 4 {
		t.Fatalf("batchSize = %d, want 4", b.batchSize)
	}
	if b.flushInterval != 50*time.Millisecond {
		t.Fatalf("flushInterval = %v, want 50ms", b.flushInterval)
	}
	if b.localBuffer == nil {
		t.Fatal("localBuffer not initialized")
	}
	if b.shutdownCh == nil {
		t.Fatal("shutdownCh not initialized")
	}
	if b.GetBufferedCount() != 0 {
		t.Fatalf("fresh buffered count = %d, want 0", b.GetBufferedCount())
	}
}

// TestUc9LogBatchAddLogBuffersWhenDisconnected verifies AddLog routes to the local
// buffer when there is no connected gateway (nil wsAgent => not connected).
func TestUc9LogBatchAddLogBuffersWhenDisconnected(t *testing.T) {
	// batchSize 2 => second AddLog triggers flushLocked which buffers locally.
	b := NewAgentLogBatcher(nil, 2, time.Hour)
	b.AddLog(uc9LogBatchMakeLog("one"))
	if b.GetBufferedCount() != 0 {
		t.Fatalf("after 1 add, buffered = %d, want 0 (still pending, not flushed)", b.GetBufferedCount())
	}
	b.AddLog(uc9LogBatchMakeLog("two")) // reaches batchSize -> flushLocked -> buffer
	if b.GetBufferedCount() != 2 {
		t.Fatalf("after batch flush, buffered = %d, want 2", b.GetBufferedCount())
	}
	// Pending slice should be reset.
	b.mutex.Lock()
	pending := len(b.logs)
	b.mutex.Unlock()
	if pending != 0 {
		t.Fatalf("pending logs after flush = %d, want 0", pending)
	}
}

// TestUc9LogBatchManualFlushBuffers checks explicit Flush moves pending logs into the buffer.
func TestUc9LogBatchManualFlushBuffers(t *testing.T) {
	b := NewAgentLogBatcher(nil, 100, time.Hour)
	b.AddLog(uc9LogBatchMakeLog("a"))
	b.AddLog(uc9LogBatchMakeLog("b"))
	b.AddLog(uc9LogBatchMakeLog("c"))
	if b.GetBufferedCount() != 0 {
		t.Fatalf("before flush buffered = %d, want 0", b.GetBufferedCount())
	}
	b.Flush()
	if b.GetBufferedCount() != 3 {
		t.Fatalf("after flush buffered = %d, want 3", b.GetBufferedCount())
	}
}

// TestUc9LogBatchFlushEmptyNoop ensures flushing with no pending logs is a no-op.
func TestUc9LogBatchFlushEmptyNoop(t *testing.T) {
	b := NewAgentLogBatcher(nil, 10, time.Hour)
	b.Flush() // nothing pending
	if b.GetBufferedCount() != 0 {
		t.Fatalf("empty flush buffered = %d, want 0", b.GetBufferedCount())
	}
}

// TestUc9LogBatchFlushBufferedLogsNilAgent covers the early-return when disconnected.
func TestUc9LogBatchFlushBufferedLogsNilAgent(t *testing.T) {
	b := NewAgentLogBatcher(nil, 10, time.Hour)
	// Seed the local buffer directly.
	b.localBuffer.Add(uc9LogBatchMakeLog("buffered"))
	b.flushBufferedLogs() // nil wsAgent => returns early, buffer untouched
	if b.GetBufferedCount() != 1 {
		t.Fatalf("after flushBufferedLogs with nil agent, buffered = %d, want 1", b.GetBufferedCount())
	}
}

// TestUc9LogBatchFlushBufferedLogsDisconnectedAgent covers early-return with a
// non-nil but unauthenticated (disconnected) agent.
func TestUc9LogBatchFlushBufferedLogsDisconnectedAgent(t *testing.T) {
	ws := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-uc9"}}
	if ws.IsConnected() {
		t.Fatal("zero-value agent should report disconnected")
	}
	b := NewAgentLogBatcher(ws, 10, time.Hour)
	b.localBuffer.Add(uc9LogBatchMakeLog("buffered"))
	b.flushBufferedLogs()
	if b.GetBufferedCount() != 1 {
		t.Fatalf("disconnected flushBufferedLogs drained buffer; buffered = %d, want 1", b.GetBufferedCount())
	}
}

// TestUc9LogBatchSendBatchEmpty ensures sending an empty batch is a safe no-op.
func TestUc9LogBatchSendBatchEmpty(t *testing.T) {
	b := NewAgentLogBatcher(nil, 10, time.Hour)
	b.sendBatch(nil)                      // must not panic despite nil wsAgent
	b.sendBatch([]logger.StructuredLog{}) // empty slice branch
}

// TestUc9LogBatchSendBatchUnauthenticated exercises the full sendBatch body including
// the SendMessage error branch (agent present but not authenticated).
func TestUc9LogBatchSendBatchUnauthenticated(t *testing.T) {
	ws := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-uc9"}}
	b := NewAgentLogBatcher(ws, 10, time.Hour)
	logs := []logger.StructuredLog{
		uc9LogBatchMakeLog("first"),
		uc9LogBatchMakeLog("second"),
	}
	// SendMessage returns "not authenticated"; sendBatch logs it and returns without panic.
	b.sendBatch(logs)
}

// TestUc9LogBatchFlushLockedBuffersWithDisconnectedAgent drives flushLocked's
// disconnected branch through a non-nil agent to make sure the buffer path is hit.
func TestUc9LogBatchFlushLockedBuffersWithDisconnectedAgent(t *testing.T) {
	ws := &WebSocketAgent{config: &GatewayClientConfig{AgentID: "agent-uc9"}}
	b := NewAgentLogBatcher(ws, 100, time.Hour)
	b.AddLog(uc9LogBatchMakeLog("a"))
	b.AddLog(uc9LogBatchMakeLog("b"))
	b.Flush()
	if b.GetBufferedCount() != 2 {
		t.Fatalf("disconnected agent flush buffered = %d, want 2", b.GetBufferedCount())
	}
}
