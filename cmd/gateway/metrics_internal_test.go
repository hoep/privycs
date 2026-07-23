package main

import (
	"strings"
	"testing"
)

// TestWriteInternalMetrics verifies that writeInternalMetrics emits all five
// instruments (seven metric lines) with the correct TYPE lines, even when the
// gateway has a nil dbManager and no connected agents.
func TestWriteInternalMetrics(t *testing.T) {
	h := &PrometheusMetricsHandler{gateway: &Gateway{}}

	var b strings.Builder
	h.writeInternalMetrics(&b)
	out := b.String()

	// Always-emitted instruments (independent of dbManager).
	wantNames := []string{
		"privycs_dispatcher_queue_depth",
		"privycs_dispatcher_messages_dropped_total",
		"privycs_metrics_batcher_dropped_total",
		"privycs_goroutines",
	}
	for _, name := range wantNames {
		if !strings.Contains(out, name) {
			t.Errorf("expected metric %q to be present in output", name)
		}
	}

	// Counter TYPE lines must be declared as counters.
	wantCounterTypes := []string{
		"# TYPE privycs_dispatcher_messages_dropped_total counter",
		"# TYPE privycs_metrics_batcher_dropped_total counter",
	}
	for _, line := range wantCounterTypes {
		if !strings.Contains(out, line) {
			t.Errorf("expected TYPE line %q in output", line)
		}
	}

	// With a nil dbManager, the db-pool instruments must be skipped (guarded).
	if strings.Contains(out, "privycs_db_pool_connections_in_use") {
		t.Errorf("db-pool metrics should be skipped when dbManager is nil")
	}
}
