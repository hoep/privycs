package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mbMsg builds a GatewayMessage with the given Data map for table-driven tests.
func mbMsg(data map[string]interface{}) GatewayMessage {
	return GatewayMessage{Data: data}
}

// TestMBNewMetricsBatcher verifies construction wires the fields and allocates
// the buffered queue + shutdown channel.
func TestMBNewMetricsBatcher(t *testing.T) {
	gw := &Gateway{}
	b := NewMetricsBatcher(gw, 7, 250*time.Millisecond)

	require.NotNil(t, b)
	assert.Same(t, gw, b.gateway)
	assert.Equal(t, 7, b.batchSize)
	assert.Equal(t, 250*time.Millisecond, b.flushInterval)
	assert.NotNil(t, b.metricsQueue)
	assert.NotNil(t, b.shutdownCh)
	// Buffered queue, large capacity per implementation.
	assert.Equal(t, 10000, cap(b.metricsQueue))
}

// TestMBAddMetricsEmptyIsNoOp asserts an empty slice never enqueues anything.
func TestMBAddMetricsEmptyIsNoOp(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)

	b.AddMetrics("agent-1", nil)
	b.AddMetrics("agent-1", []GatewayMessage{})

	assert.Equal(t, 0, len(b.metricsQueue), "no batch should be enqueued for empty input")
}

// TestMBAddMetricsTypeRouting drives the real metric_type switch and asserts
// each message lands in the correct typed bucket of the enqueued batch.
func TestMBAddMetricsTypeRouting(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)

	metrics := []GatewayMessage{
		mbMsg(map[string]interface{}{"metric_type": "network"}),
		mbMsg(map[string]interface{}{"metric_type": "system"}),
		mbMsg(map[string]interface{}{"metric_type": "health_status"}),
		mbMsg(map[string]interface{}{"metric_type": "vpn"}),
		mbMsg(map[string]interface{}{"metric_type": ""}),          // empty -> vpn
		mbMsg(map[string]interface{}{"metric_type": "weirdtype"}), // default -> vpn
	}

	b.AddMetrics("agent-X", metrics)

	require.Equal(t, 1, len(b.metricsQueue))
	batch := <-b.metricsQueue

	assert.Equal(t, "agent-X", batch.AgentID)
	assert.Len(t, batch.NetworkMetrics, 1)
	assert.Len(t, batch.SystemMetrics, 1)
	assert.Len(t, batch.HealthMetrics, 1)
	// vpn + "" + default = 3 entries in the VPN bucket.
	assert.Len(t, batch.VPNMetrics, 3)
	assert.Empty(t, batch.PeerTrafficMetrics)
	assert.False(t, batch.Timestamp.IsZero())
}

// TestMBAddMetricsConsolidatedAgentMetrics covers the "agent_metrics" branch:
// a single consolidated message fans out to System/Network/VPN buckets based on
// which sub-keys are present.
func TestMBAddMetricsConsolidatedAgentMetrics(t *testing.T) {
	t.Run("all sub-keys present", func(t *testing.T) {
		b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
		b.AddMetrics("agent-c", []GatewayMessage{
			mbMsg(map[string]interface{}{
				"metric_type": "agent_metrics",
				"system":      map[string]interface{}{"cpu": 1},
				"network":     map[string]interface{}{"rx": 1},
				"vpn":         map[string]interface{}{"peers": 1},
			}),
		})

		batch := <-b.metricsQueue
		assert.Len(t, batch.SystemMetrics, 1)
		assert.Len(t, batch.NetworkMetrics, 1)
		assert.Len(t, batch.VPNMetrics, 1)
		assert.Empty(t, batch.HealthMetrics)
	})

	t.Run("only system sub-key present", func(t *testing.T) {
		b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
		b.AddMetrics("agent-c", []GatewayMessage{
			mbMsg(map[string]interface{}{
				"metric_type": "agent_metrics",
				"system":      map[string]interface{}{"cpu": 1},
				// network/vpn absent -> nil -> not appended
			}),
		})

		batch := <-b.metricsQueue
		assert.Len(t, batch.SystemMetrics, 1)
		assert.Empty(t, batch.NetworkMetrics)
		assert.Empty(t, batch.VPNMetrics)
	})

	t.Run("explicit nil sub-key is skipped", func(t *testing.T) {
		b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
		b.AddMetrics("agent-c", []GatewayMessage{
			mbMsg(map[string]interface{}{
				"metric_type": "agent_metrics",
				"system":      nil,
				"network":     map[string]interface{}{"rx": 1},
				"vpn":         nil,
			}),
		})

		batch := <-b.metricsQueue
		assert.Empty(t, batch.SystemMetrics)
		assert.Len(t, batch.NetworkMetrics, 1)
		assert.Empty(t, batch.VPNMetrics)
	})
}

// TestMBAddMetricsMissingMetricType ensures a message with no "metric_type"
// key (nil lookup) falls through to the default branch -> VPN bucket.
func TestMBAddMetricsMissingMetricType(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
	b.AddMetrics("agent-d", []GatewayMessage{
		mbMsg(map[string]interface{}{"foo": "bar"}),
	})

	batch := <-b.metricsQueue
	assert.Len(t, batch.VPNMetrics, 1)
	assert.Empty(t, batch.NetworkMetrics)
	assert.Empty(t, batch.SystemMetrics)
	assert.Empty(t, batch.HealthMetrics)
}

// TestMBAddPeerTrafficNilIsNoOp asserts the nil guard prevents enqueue.
func TestMBAddPeerTrafficNilIsNoOp(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
	b.AddPeerTraffic(nil)
	assert.Equal(t, 0, len(b.metricsQueue))
}

// TestMBAddPeerTrafficEnqueues asserts a non-nil peer traffic record is wrapped
// into a batch with exactly one PeerTrafficMetrics entry whose fields match.
func TestMBAddPeerTrafficEnqueues(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
	hs := time.Now().Add(-30 * time.Second)
	td := &PeerTrafficData{
		AgentID:       "agent-p",
		InterfaceName: "wg0",
		PeerPublicKey: "pubkey123",
		RxBytes:       1000,
		TxBytes:       2000,
		ConnectedIP:   "10.8.0.2",
		LastHandshake: &hs,
		IsConnected:   true,
	}

	b.AddPeerTraffic(td)

	require.Equal(t, 1, len(b.metricsQueue))
	batch := <-b.metricsQueue
	assert.Equal(t, "agent-p", batch.AgentID)
	require.Len(t, batch.PeerTrafficMetrics, 1)
	got := batch.PeerTrafficMetrics[0]
	assert.Equal(t, "wg0", got.InterfaceName)
	assert.Equal(t, "pubkey123", got.PeerPublicKey)
	assert.Equal(t, int64(1000), got.RxBytes)
	assert.Equal(t, int64(2000), got.TxBytes)
	assert.True(t, got.IsConnected)
	// Other typed buckets are allocated empty (not nil) by AddPeerTraffic.
	assert.Empty(t, batch.NetworkMetrics)
	assert.Empty(t, batch.SystemMetrics)
	assert.Empty(t, batch.VPNMetrics)
	assert.Empty(t, batch.HealthMetrics)
}

// TestMBAddMetricsQueueFullDrops fills the queue to capacity using a tiny-cap
// batcher, then asserts the next AddMetrics call drops silently (select default
// branch) rather than blocking.
func TestMBAddMetricsQueueFullDrops(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
	// Replace queue with a capacity-1 channel to exercise the full path quickly.
	b.metricsQueue = make(chan *MetricsBatch, 1)

	m := []GatewayMessage{mbMsg(map[string]interface{}{"metric_type": "vpn"})}

	b.AddMetrics("agent-1", m) // fills the single slot
	require.Equal(t, 1, len(b.metricsQueue))

	// This one must be dropped (default branch), not block the test.
	done := make(chan struct{})
	go func() {
		b.AddMetrics("agent-2", m)
		close(done)
	}()
	select {
	case <-done:
		// good - returned without blocking
	case <-time.After(2 * time.Second):
		t.Fatal("AddMetrics blocked on a full queue instead of dropping")
	}

	assert.Equal(t, 1, len(b.metricsQueue), "queue should still hold exactly one batch")
}

// TestMBAddPeerTrafficQueueFullDrops mirrors the drop behavior for peer traffic.
func TestMBAddPeerTrafficQueueFullDrops(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)
	b.metricsQueue = make(chan *MetricsBatch, 1)

	td := &PeerTrafficData{AgentID: "agent-1", PeerPublicKey: "k"}
	b.AddPeerTraffic(td)
	require.Equal(t, 1, len(b.metricsQueue))

	done := make(chan struct{})
	go func() {
		b.AddPeerTraffic(&PeerTrafficData{AgentID: "agent-2", PeerPublicKey: "k2"})
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("AddPeerTraffic blocked on a full queue instead of dropping")
	}

	assert.Equal(t, 1, len(b.metricsQueue))
}

// TestMBFlushNilDBManagerIsNoOp asserts flushAccumulatedBatches returns safely
// (no panic) when the gateway has no dbManager, even with non-empty accumulators.
func TestMBFlushNilDBManagerIsNoOp(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{dbManager: nil}, 5, time.Second)

	network := map[string][]GatewayMessage{"a": {mbMsg(nil)}}
	system := map[string][]GatewayMessage{}
	vpn := map[string][]GatewayMessage{}
	health := map[string][]GatewayMessage{}
	peer := map[string][]PeerTrafficData{"a": {{AgentID: "a"}}}

	assert.NotPanics(t, func() {
		b.flushAccumulatedBatches(network, system, vpn, health, peer)
	})
}

// TestMBFlushEmptyMapsIsNoOp asserts flushing entirely empty accumulators is a
// safe no-op (nil dbManager guard short-circuits before any iteration).
func TestMBFlushEmptyMapsIsNoOp(t *testing.T) {
	b := NewMetricsBatcher(&Gateway{}, 5, time.Second)

	empty := map[string][]GatewayMessage{}
	emptyPeer := map[string][]PeerTrafficData{}

	assert.NotPanics(t, func() {
		b.flushAccumulatedBatches(empty, empty, empty, empty, emptyPeer)
	})
}
