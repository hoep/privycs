package main

// Coverage for cmd/gateway/metrics_batcher.go (Phase P4 batch).
// Prefix: P4MetrBatc
//
// Start/Stop launch a background goroutine + ticker (processBatches); per
// established precedent in this package (see p3metrbatc_p3_test.go) we avoid
// starting goroutines/tickers in these unit tests and only exercise
// flushAccumulatedBatches directly, on branches not already covered by the
// sibling P3 file: a non-nil dbManager (backed by newSQLMockDBManager) with
// fully empty accumulator maps (so no metricsWriter method is ever invoked,
// keeping the call side-effect-free while still exercising the "dbManager
// != nil" path instead of the nil-guard short circuit), and a nil-gateway-
// backed batcher with only peer-traffic data populated.

import (
	"testing"
	"time"
)

// dbManager present (non-nil) but every accumulator map is empty: the nil
// guard is skipped, but every per-map range loop iterates zero times so no
// DatabaseMetricsWriter method is ever called (metricsWriter is left nil by
// newSQLMockDBManager, so calling one would panic -- this test proves the
// empty-map path never reaches that code).
func TestP4MetrBatcFlushAccumulatedBatches_NonNilDBManagerEmptyMaps(t *testing.T) {
	t.Parallel()
	b := NewMetricsBatcher(&Gateway{dbManager: newSQLMockDBManager(t)}, 5, time.Minute)

	empty := map[string][]GatewayMessage{}
	emptyPeer := map[string][]PeerTrafficData{}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("flushAccumulatedBatches panicked with non-nil dbManager + empty maps: %v", r)
		}
	}()
	b.flushAccumulatedBatches(empty, empty, empty, empty, emptyPeer)
}

// gateway.dbManager == nil must short-circuit before any iteration, even
// when only the peer-traffic accumulator has data.
func TestP4MetrBatcFlushAccumulatedBatches_NilDBManagerPeerTrafficOnly(t *testing.T) {
	t.Parallel()
	b := NewMetricsBatcher(&Gateway{dbManager: nil}, 5, time.Minute)

	empty := map[string][]GatewayMessage{}
	peer := map[string][]PeerTrafficData{
		"agent-9": {{AgentID: "agent-9", PeerPublicKey: "pk9", RxBytes: 100, TxBytes: 200}},
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("flushAccumulatedBatches panicked with nil dbManager: %v", r)
		}
	}()
	b.flushAccumulatedBatches(empty, empty, empty, empty, peer)
}
