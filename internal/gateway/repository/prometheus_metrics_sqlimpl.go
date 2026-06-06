package repository

import (
	"context"
	"database/sql"
)

// PrometheusMetricsSQL is the production *sql.DB-backed
// PrometheusMetricsRepository.
type PrometheusMetricsSQL struct {
	db *sql.DB
}

// NewPrometheusMetricsSQL returns a PrometheusMetricsSQL bound to the given
// *sql.DB.
func NewPrometheusMetricsSQL(db *sql.DB) *PrometheusMetricsSQL {
	return &PrometheusMetricsSQL{db: db}
}

// ListWGExitHealthRows -- writeExitMetrics WireGuard query. SQL preserved
// verbatim.
func (r *PrometheusMetricsSQL) ListWGExitHealthRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT p.peer_name, COALESCE(p.provider_country_code, p.country_code, ''),
		       p.health_status, COALESCE(p.latency_ms, 0), p.is_connected
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.interface_role = 'overlay_providers'
		ORDER BY p.peer_name
	`)
}

// ListOpenVPNExitHealthRows -- writeExitMetrics OpenVPN query. SQL preserved
// verbatim.
func (r *PrometheusMetricsSQL) ListOpenVPNExitHealthRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT exit_name, COALESCE(country_code, ''), health_status, COALESCE(latency_ms, 0), is_active
		FROM openvpn_overlay_exits
		ORDER BY exit_name
	`)
}

// GetLatestSystemMetricsRow -- writeSystemMetrics. SQL preserved verbatim.
func (r *PrometheusMetricsSQL) GetLatestSystemMetricsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT agent_id,
		       COALESCE(cpu_usage_percent, 0), COALESCE(memory_used_percent, 0),
		       COALESCE(memory_total_bytes, 0), COALESCE(memory_used_bytes, 0),
		       COALESCE(system_root_disk_usage_gb, 0), COALESCE(system_root_disk_total_gb, 0),
		       COALESCE(system_load_avg_1m, 0),
		       COALESCE(network_total_rx_bytes, 0), COALESCE(network_total_tx_bytes, 0)
		FROM system_metrics_timeseries
		ORDER BY time DESC LIMIT 1
	`)
}
