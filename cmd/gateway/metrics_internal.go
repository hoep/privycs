package main

import (
	"fmt"
	"runtime"
	"strings"
	"sync/atomic"
)

// dispatcherMessagesDropped counts inbound agent messages that were dropped
// because an AgentConnection.messageQueue (buffer 10000) was full at the time
// of enqueue. Incremented at the drop site in websocket_connection_handler.go.
// Exposed as the Prometheus counter privycs_dispatcher_messages_dropped_total.
var dispatcherMessagesDropped uint64

// metricsBatcherDropped counts metrics batches that the MetricsBatcher dropped
// because its metricsQueue (buffer 10000) overflowed. Incremented at the
// drop-on-overflow sites in metrics_batcher.go. Exposed as the Prometheus
// counter privycs_metrics_batcher_dropped_total.
var metricsBatcherDropped uint64

// writeInternalMetrics emits gateway-internal health instruments in Prometheus
// text-exposition format: dispatcher queue depth and drops, metrics-batcher
// drops, live goroutine count, and database connection-pool statistics.
func (h *PrometheusMetricsHandler) writeInternalMetrics(b *strings.Builder) {
	// Dispatcher queue depth: sum of pending messages across all agent queues.
	var queueDepth int
	h.gateway.agentsMutex.RLock()
	for _, a := range h.gateway.agents {
		if a != nil {
			queueDepth += len(a.messageQueue)
		}
	}
	h.gateway.agentsMutex.RUnlock()

	writeHelp(b, "privycs_dispatcher_queue_depth", "Total pending messages across all agent dispatcher queues")
	writeType(b, "privycs_dispatcher_queue_depth", "gauge")
	fmt.Fprintf(b, "privycs_dispatcher_queue_depth %d\n", queueDepth)

	writeHelp(b, "privycs_dispatcher_messages_dropped_total", "Total inbound agent messages dropped due to a full dispatcher queue")
	writeType(b, "privycs_dispatcher_messages_dropped_total", "counter")
	fmt.Fprintf(b, "privycs_dispatcher_messages_dropped_total %d\n", atomic.LoadUint64(&dispatcherMessagesDropped))

	writeHelp(b, "privycs_metrics_batcher_dropped_total", "Total metrics batches dropped due to a full metrics-batcher queue")
	writeType(b, "privycs_metrics_batcher_dropped_total", "counter")
	fmt.Fprintf(b, "privycs_metrics_batcher_dropped_total %d\n", atomic.LoadUint64(&metricsBatcherDropped))

	writeHelp(b, "privycs_goroutines", "Number of goroutines currently running in the gateway process")
	writeType(b, "privycs_goroutines", "gauge")
	fmt.Fprintf(b, "privycs_goroutines %d\n", runtime.NumGoroutine())

	// Database connection-pool statistics. Guard against a nil dbManager or a
	// nil underlying *sql.DB (e.g. pool not yet initialized).
	if h.gateway.dbManager == nil {
		return
	}
	db := h.gateway.dbManager.GetDB()
	if db == nil {
		return
	}
	stats := db.Stats()

	writeHelp(b, "privycs_db_pool_connections_in_use", "Database connections currently in use")
	writeType(b, "privycs_db_pool_connections_in_use", "gauge")
	fmt.Fprintf(b, "privycs_db_pool_connections_in_use %d\n", stats.InUse)

	writeHelp(b, "privycs_db_pool_wait_count_total", "Total number of connections waited for from the database pool")
	writeType(b, "privycs_db_pool_wait_count_total", "counter")
	fmt.Fprintf(b, "privycs_db_pool_wait_count_total %d\n", stats.WaitCount)

	writeHelp(b, "privycs_db_pool_max_open_connections", "Maximum number of open connections allowed to the database")
	writeType(b, "privycs_db_pool_max_open_connections", "gauge")
	fmt.Fprintf(b, "privycs_db_pool_max_open_connections %d\n", stats.MaxOpenConnections)
}
