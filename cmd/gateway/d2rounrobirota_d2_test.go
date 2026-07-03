package main

import (
	"context"
	"testing"
)

// Tests in this file cover round_robin_rotation_worker.go DB-backed functions
// using Strategy 1 (DB-error path): a sqlmock-backed *DatabaseManager with no
// expectations registered means the first query fails, exercising the
// query-construction + error-handling code without matching any SQL text.

func D2RounRobiRotaNewWorker(t *testing.T) *RoundRobinRotationWorker {
	t.Helper()
	gw := &Gateway{
		dbManager: newSQLMockDBManager(t),
		agents:    map[string]*AgentConnection{},
	}
	return &RoundRobinRotationWorker{gateway: gw}
}

func TestD2RounRobiRotaProcessRoundRobinRotationsNoPanic(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	// PeersNeedingRoundRobinRotationRows fails on the errored mock; the
	// function logs and returns early. We only assert it doesn't panic.
	w.processRoundRobinRotations(context.Background())
}

func TestD2RounRobiRotaProcessLowestLatencyOptimizationsNoPanic(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	w.processLowestLatencyOptimizations(context.Background())
}

func TestD2RounRobiRotaProcessGeoOptimizationsNoPanic(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	w.processGeoOptimizations(context.Background())
}

func TestD2RounRobiRotaProcessOpenVPNClientRotationsNoPanic(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	w.processOpenVPNClientRotations(context.Background())
}

func TestD2RounRobiRotaRotateRoundRobinPeerFailsOnDBError(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	peer := &PeerRotationInfo{
		RuleID:            1,
		PeerID:            2,
		PeerName:          "peer-1",
		AgentID:           "agent-1",
		ClientInterfaceID: 3,
		Region:            "europe",
	}
	// getHealthyExitsInRegion queries the errored mock and fails, so the
	// function returns an error before ever touching the agent map.
	if err := w.rotateRoundRobinPeer(context.Background(), peer); err == nil {
		t.Fatal("expected error from rotateRoundRobinPeer with no DB expectations, got nil")
	}
}

func TestD2RounRobiRotaOptimizeLowestLatencyPeerFailsOnDBError(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	peer := &PeerRotationInfo{
		RuleID:             1,
		PeerID:             2,
		PeerName:           "peer-1",
		AgentID:            "agent-1",
		ClientInterfaceID:  3,
		CurrentExitPeerID:  5,
		CurrentExitLatency: 50.0,
	}
	if err := w.optimizeLowestLatencyPeer(context.Background(), peer); err == nil {
		t.Fatal("expected error from optimizeLowestLatencyPeer with no DB expectations, got nil")
	}
}

func TestD2RounRobiRotaOptimizeGeoPeerFailsOnDBError(t *testing.T) {
	w := D2RounRobiRotaNewWorker(t)
	peer := &PeerRotationInfo{
		RuleID:             1,
		PeerID:             2,
		PeerName:           "peer-1",
		AgentID:            "agent-1",
		ClientInterfaceID:  3,
		Region:             "europe",
		CurrentExitPeerID:  5,
		CurrentExitLatency: 50.0,
		ClientCountryCode:  "", // empty -> falls through to region-only lookup, which also fails
	}
	if err := w.optimizeGeoPeer(context.Background(), peer); err == nil {
		t.Fatal("expected error from optimizeGeoPeer with no DB expectations, got nil")
	}
}
