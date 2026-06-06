package repository

import (
	"context"
	"database/sql"
)

// PrometheusMetricsRepository abstracts SQL access for the Prometheus metrics
// endpoint (cmd/gateway/prometheus_metrics.go): the WireGuard + OpenVPN exit
// health enumerations and the latest system-metrics snapshot.
//
// Scope (Phase 2.103): the 3 inline-SQL sites in prometheus_metrics.go.
type PrometheusMetricsRepository interface {
	// ListWGExitHealthRows returns (name, country, health_status, latency,
	// is_connected) for overlay_providers WireGuard exits (Pattern-D).
	ListWGExitHealthRows(ctx context.Context) (*sql.Rows, error)
	// ListOpenVPNExitHealthRows returns (name, country, health_status,
	// latency, is_active) for OpenVPN overlay exits (Pattern-D).
	ListOpenVPNExitHealthRows(ctx context.Context) (*sql.Rows, error)
	// GetLatestSystemMetricsRow returns the most recent system_metrics_
	// timeseries snapshot (Pattern-D).
	GetLatestSystemMetricsRow(ctx context.Context) *sql.Row
}
