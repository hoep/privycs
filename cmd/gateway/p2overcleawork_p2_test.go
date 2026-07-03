package main

import (
	"context"
	"testing"
)

// TestP2OverCleaWorkStopClosesStopChanAndReturns verifies Stop() closes
// stopChan and returns as soon as doneChan is closed, without requiring the
// real Start() loop (which we must not spin up from a test).
func TestP2OverCleaWorkStopClosesStopChanAndReturns(t *testing.T) {
	w := &OverlayCleanupWorker{
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
	}
	close(w.doneChan) // simulate the run loop having already exited

	w.Stop()

	select {
	case <-w.stopChan:
	default:
		t.Fatal("expected Stop() to close stopChan")
	}
}

// TestP2OverCleaWorkRunOnceNoAgentsIsNoop verifies runOnce returns quickly
// (before touching any agent or the DB) when there are no connected agents.
func TestP2OverCleaWorkRunOnceNoAgentsIsNoop(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	w := &OverlayCleanupWorker{gateway: gw}

	w.runOnce()
}

// TestP2OverCleaWorkReconcileAgentNotConnectedReturnsEarly verifies
// reconcileAgent bails out after queryAgentInventory fails for a
// disconnected/unknown agent, without reaching the DB-backed expected-state
// lookup.
func TestP2OverCleaWorkReconcileAgentNotConnectedReturnsEarly(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	w := &OverlayCleanupWorker{gateway: gw}

	w.reconcileAgent(context.Background(), "nonexistent-agent")
}

// TestP2OverCleaWorkQueryAgentInventoryAgentNotConnected verifies
// queryAgentInventory surfaces an error (and a nil inventory) when the
// target agent is not connected, rather than blocking or panicking.
func TestP2OverCleaWorkQueryAgentInventoryAgentNotConnected(t *testing.T) {
	gw := &Gateway{agents: map[string]*AgentConnection{}}
	w := &OverlayCleanupWorker{gateway: gw}

	inv, err := w.queryAgentInventory(context.Background(), "nonexistent-agent")

	if err == nil {
		t.Fatal("expected an error for a disconnected agent")
	}
	if inv != nil {
		t.Fatal("expected nil inventory on error")
	}
}
