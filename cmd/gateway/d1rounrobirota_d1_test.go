package main

import (
	"context"
	"testing"
)

// Tests in this file cover round_robin_rotation_worker.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager with no
// expectations registered means the first query/exec fails, exercising the
// error-handling code paths without needing to match exact SQL strings.

func D1RounRobiRotaNewWorker(t *testing.T) *RoundRobinRotationWorker {
	t.Helper()
	gw := &Gateway{dbManager: newSQLMockDBManager(t)}
	w := NewRoundRobinRotationWorker(gw)
	// Worker is never Start()-ed in these tests (no goroutine runs), but stop
	// the ticker to avoid leaking it, mirroring round_robin_rotation_worker_test.go.
	t.Cleanup(w.Stop)
	return w
}

func TestD1RounRobiRotaProcessRoundRobinRotations(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()
	// Query fails immediately (no mock expectations); function logs and returns.
	w.processRoundRobinRotations(ctx)
}

func TestD1RounRobiRotaProcessLowestLatencyOptimizations(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()
	w.processLowestLatencyOptimizations(ctx)
}

func TestD1RounRobiRotaProcessGeoOptimizations(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()
	w.processGeoOptimizations(ctx)
}

func TestD1RounRobiRotaProcessOpenVPNClientRotations(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()
	w.processOpenVPNClientRotations(ctx)
}

func TestD1RounRobiRotaRotateRoundRobinPeer(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()

	peer := &PeerRotationInfo{
		RuleID:              1,
		PeerID:              2,
		PeerName:            "peer-a",
		AgentID:             "agent-1",
		ClientInterfaceID:   3,
		ClientInterfaceName: "wg0",
		ClientAllowedIP:     "10.0.0.2/32",
		ServerInterfaceID:   4,
		ProviderInterfaceID: 5,
		Region:              "eu",
		CurrentIndex:        0,
		CurrentExitPeerID:   6,
		CurrentExitName:     "exit-a",
	}

	// getHealthyExitsInRegion query fails -> "no healthy exits in region" error.
	if err := w.rotateRoundRobinPeer(ctx, peer); err == nil {
		t.Fatal("expected error from rotateRoundRobinPeer with no DB expectations, got nil")
	}
}

func TestD1RounRobiRotaOptimizeLowestLatencyPeer(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()

	peer := &PeerRotationInfo{
		RuleID:              1,
		PeerID:              2,
		PeerName:            "peer-a",
		AgentID:             "agent-1",
		ClientInterfaceID:   3,
		ClientInterfaceName: "wg0",
		ProviderInterfaceID: 5,
		CurrentExitPeerID:   6,
		CurrentExitName:     "exit-a",
		CurrentExitLatency:  50.0,
	}

	// BestHealthyExitForInterfaceNoDNSRow scan fails -> "failed to find best exit" error.
	if err := w.optimizeLowestLatencyPeer(ctx, peer); err == nil {
		t.Fatal("expected error from optimizeLowestLatencyPeer with no DB expectations, got nil")
	}
}

func TestD1RounRobiRotaOptimizeGeoPeer(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()

	peer := &PeerRotationInfo{
		RuleID:              1,
		PeerID:              2,
		PeerName:            "peer-a",
		AgentID:             "agent-1",
		ClientInterfaceID:   3,
		ClientInterfaceName: "wg0",
		ProviderInterfaceID: 5,
		Region:              "eu",
		CurrentExitPeerID:   6,
		CurrentExitName:     "exit-a",
		CurrentExitLatency:  50.0,
		ClientCountryCode:   "", // forces fallback to region-based lookup
	}

	// No country -> falls back to BestHealthyExitInRegionNoDNSRow, which fails.
	if err := w.optimizeGeoPeer(ctx, peer); err == nil {
		t.Fatal("expected error from optimizeGeoPeer with no DB expectations, got nil")
	}
}

func TestD1RounRobiRotaLogRotationEvent(t *testing.T) {
	w := D1RounRobiRotaNewWorker(t)
	ctx := context.Background()

	// Void function: DB inserts/queries fail silently (logged). Just verify no panic.
	w.logRotationEvent(ctx, "agent-1", 2, 6, "eu", 1)
}
