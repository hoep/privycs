package main

import (
	"testing"
)

func mcCollector() *WSMetricsCollector {
	return &WSMetricsCollector{}
}

func TestMCCalculateAverageLatency(t *testing.T) {
	c := mcCollector()

	t.Run("nil map returns 0", func(t *testing.T) {
		if got := c.calculateAverageLatency(nil); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("empty map returns 0", func(t *testing.T) {
		if got := c.calculateAverageLatency(map[string]interface{}{}); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("direct float64 values averaged", func(t *testing.T) {
		in := map[string]interface{}{
			"peerA": 10.0,
			"peerB": 20.0,
		}
		if got := c.calculateAverageLatency(in); got != 15.0 {
			t.Errorf("got %v, want 15.0", got)
		}
	})

	t.Run("zero and negative latencies excluded from average", func(t *testing.T) {
		// Only latency > 0 contributes. 10 and 30 -> avg 20.
		in := map[string]interface{}{
			"peerA":    10.0,
			"peerZero": 0.0,
			"peerNeg":  -5.0,
			"peerB":    30.0,
		}
		if got := c.calculateAverageLatency(in); got != 20.0 {
			t.Errorf("got %v, want 20.0", got)
		}
	})

	t.Run("all zero -> count 0 -> returns 0", func(t *testing.T) {
		in := map[string]interface{}{"a": 0.0, "b": 0.0}
		if got := c.calculateAverageLatency(in); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("non-float values ignored", func(t *testing.T) {
		// strings/ints are not float64 -> skipped; only 40.0 counts.
		in := map[string]interface{}{
			"str":   "not a number",
			"int":   5,
			"valid": 40.0,
		}
		if got := c.calculateAverageLatency(in); got != 40.0 {
			t.Errorf("got %v, want 40.0", got)
		}
	})

	t.Run("nested peer_latencies map", func(t *testing.T) {
		in := map[string]interface{}{
			"peer_latencies": map[string]float64{
				"peerA": 100.0,
				"peerB": 200.0,
			},
		}
		if got := c.calculateAverageLatency(in); got != 150.0 {
			t.Errorf("got %v, want 150.0", got)
		}
	})

	t.Run("nested key present but wrong type falls back to direct scan", func(t *testing.T) {
		// "peer_latencies" exists but is not map[string]float64, so the type
		// assertion fails (ok=false) and the function falls through to the
		// direct-value scan. The nested value itself is not a float64, so it is
		// skipped; only the sibling float64 is averaged.
		in := map[string]interface{}{
			"peer_latencies": "wrong type",
			"peerA":          50.0,
		}
		if got := c.calculateAverageLatency(in); got != 50.0 {
			t.Errorf("got %v, want 50.0", got)
		}
	})
}

func TestMCCalculatePacketLoss(t *testing.T) {
	c := mcCollector()

	t.Run("nil map returns 0", func(t *testing.T) {
		if got := c.calculatePacketLoss(nil); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("empty map returns 0", func(t *testing.T) {
		if got := c.calculatePacketLoss(map[string]interface{}{}); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("missing interface_packet_loss key returns 0", func(t *testing.T) {
		in := map[string]interface{}{"something_else": 1.0}
		if got := c.calculatePacketLoss(in); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("wrong inner type returns 0", func(t *testing.T) {
		in := map[string]interface{}{"interface_packet_loss": "not a map"}
		if got := c.calculatePacketLoss(in); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("averages loss values", func(t *testing.T) {
		in := map[string]interface{}{
			"interface_packet_loss": map[string]float64{
				"wg0": 2.0,
				"wg1": 4.0,
			},
		}
		if got := c.calculatePacketLoss(in); got != 3.0 {
			t.Errorf("got %v, want 3.0", got)
		}
	})

	t.Run("zero loss counts (>= 0 inclusive)", func(t *testing.T) {
		// 0.0 is included since the filter is loss >= 0. avg of {0,6} = 3.
		in := map[string]interface{}{
			"interface_packet_loss": map[string]float64{
				"wg0": 0.0,
				"wg1": 6.0,
			},
		}
		if got := c.calculatePacketLoss(in); got != 3.0 {
			t.Errorf("got %v, want 3.0", got)
		}
	})

	t.Run("empty inner map returns 0", func(t *testing.T) {
		in := map[string]interface{}{
			"interface_packet_loss": map[string]float64{},
		}
		if got := c.calculatePacketLoss(in); got != 0.0 {
			t.Errorf("got %v, want 0.0", got)
		}
	})

	t.Run("negative loss excluded from count", func(t *testing.T) {
		// loss >= 0 filter drops -1.0; only 8.0 counts -> avg 8.0.
		in := map[string]interface{}{
			"interface_packet_loss": map[string]float64{
				"wg0": -1.0,
				"wg1": 8.0,
			},
		}
		if got := c.calculatePacketLoss(in); got != 8.0 {
			t.Errorf("got %v, want 8.0", got)
		}
	})
}
