package main

// Coverage tests for cmd/gateway/metrics_batcher.go (Phase P3 batch).
// Prefix: P3MetrBatc
//
// Start/Stop launch a background goroutine + ticker (processBatches); per the
// test-writing contract we avoid starting goroutines/tickers here, so those
// two are intentionally NOT exercised (mirrors the existing
// metrics_batcher_test.go precedent, which only covers flushAccumulatedBatches
// directly). flushAccumulatedBatches is exercised here for branches not
// already covered by that sibling file: a nil dbManager guard with multiple
// distinct agent buckets across all five metric categories, and a fully
// empty-but-non-nil-map call.

import (
	"testing"
	"time"
)

// gateway.dbManager == nil must short-circuit before any iteration, even when
// every category bucket has data for more than one agent.
func TestP3MetrBatc_FlushAccumulatedBatches_NilDBManagerMultiAgentNoPanic(t *testing.T) {
	t.Parallel()
	b := NewMetricsBatcher(&Gateway{dbManager: nil}, 10, time.Minute)

	network := map[string][]GatewayMessage{
		"agent-1": {{Type: "metrics", Data: map[string]interface{}{"metric_type": "network"}}},
		"agent-2": {{Type: "metrics", Data: map[string]interface{}{"metric_type": "network"}}},
	}
	system := map[string][]GatewayMessage{
		"agent-1": {{Type: "metrics", Data: map[string]interface{}{"metric_type": "system"}}},
	}
	vpn := map[string][]GatewayMessage{
		"agent-2": {{Type: "metrics", Data: map[string]interface{}{"metric_type": "vpn"}}},
	}
	health := map[string][]GatewayMessage{
		"agent-1": {{Type: "metrics", Data: map[string]interface{}{"metric_type": "health_status"}}},
	}
	peer := map[string][]PeerTrafficData{
		"agent-1": {{AgentID: "agent-1", PeerPublicKey: "pk1"}},
		"agent-2": {{AgentID: "agent-2", PeerPublicKey: "pk2"}},
	}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("flushAccumulatedBatches panicked with nil dbManager: %v", r)
		}
	}()
	b.flushAccumulatedBatches(network, system, vpn, health, peer)
}

// A NewMetricsBatcher with a nil *Gateway itself must not be touched by
// flushAccumulatedBatches when all accumulator maps are empty non-nil maps --
// only the `b.gateway.dbManager == nil` guard is dereferenced, which requires
// gateway to be non-nil. Use a zero-value Gateway (dbManager unset -> nil).
func TestP3MetrBatc_FlushAccumulatedBatches_EmptyMapsZeroValueGateway(t *testing.T) {
	t.Parallel()
	b := NewMetricsBatcher(&Gateway{}, 1, time.Minute)

	empty := map[string][]GatewayMessage{}
	emptyPeer := map[string][]PeerTrafficData{}

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("flushAccumulatedBatches panicked on empty maps: %v", r)
		}
	}()
	b.flushAccumulatedBatches(empty, empty, empty, empty, emptyPeer)
}
