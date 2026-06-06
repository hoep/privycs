package repository

import "context"

// IPSecMetricsRepository abstracts SQL access for the agent IPSec metrics
// ingest handler (cmd/gateway/websocket_ipsec_metrics_handler.go): the
// per-connection traffic timeseries upsert, the live ipsec_connections byte
// counters, and the per-interface aggregate timeseries upsert.
//
// Scope (Phase 2.101): the 3 inline-SQL sites in websocket_ipsec_metrics_handler.go.
type IPSecMetricsRepository interface {
	// UpsertIPSecTrafficTimeseries upserts a per-connection traffic sample
	// (12 values variadic).
	UpsertIPSecTrafficTimeseries(ctx context.Context, args ...interface{}) error
	// UpdateIPSecConnectionBytes updates the live bytes_in/bytes_out counters
	// on ipsec_connections, scoped by interface name + remote_id (4 values
	// variadic).
	UpdateIPSecConnectionBytes(ctx context.Context, args ...interface{}) error
	// UpsertIPSecInterfaceMetricsTimeseries upserts a per-interface aggregate
	// sample (9 values variadic).
	UpsertIPSecInterfaceMetricsTimeseries(ctx context.Context, args ...interface{}) error
}
