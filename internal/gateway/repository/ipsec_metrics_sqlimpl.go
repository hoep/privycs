package repository

import (
	"context"
	"database/sql"
)

// IPSecMetricsSQL is the production *sql.DB-backed IPSecMetricsRepository.
type IPSecMetricsSQL struct {
	db *sql.DB
}

// NewIPSecMetricsSQL returns an IPSecMetricsSQL bound to the given *sql.DB.
func NewIPSecMetricsSQL(db *sql.DB) *IPSecMetricsSQL {
	return &IPSecMetricsSQL{db: db}
}

// UpsertIPSecTrafficTimeseries -- per-connection traffic upsert. SQL preserved
// verbatim (12 values variadic).
func (r *IPSecMetricsSQL) UpsertIPSecTrafficTimeseries(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ipsec_traffic_timeseries (
			time, agent_id, interface_name, connection_name,
			bytes_in, bytes_out, remote_id, virtual_ip,
			remote_address, is_connected,
			latency_ms, packet_loss_percent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (time, agent_id, interface_name, connection_name) DO UPDATE SET
			bytes_in = EXCLUDED.bytes_in,
			bytes_out = EXCLUDED.bytes_out,
			remote_id = EXCLUDED.remote_id,
			virtual_ip = EXCLUDED.virtual_ip,
			remote_address = EXCLUDED.remote_address,
			is_connected = EXCLUDED.is_connected,
			latency_ms = EXCLUDED.latency_ms,
			packet_loss_percent = EXCLUDED.packet_loss_percent
	`, args...)
	return err
}

// UpdateIPSecConnectionBytes -- live dashboard byte counters. SQL preserved
// except for the site (5 values variadic).
func (r *IPSecMetricsSQL) UpdateIPSecConnectionBytes(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE ipsec_connections SET
			bytes_in = $1,
			bytes_out = $2,
			updated_at = NOW()
		WHERE interface_id IN (
			SELECT id FROM ipsec_interfaces WHERE interface_name = $3 AND agent_id = $5
		) AND remote_id = $4
	`, args...)
	return err
}

// UpsertIPSecInterfaceMetricsTimeseries -- per-interface aggregate upsert. SQL
// preserved verbatim (9 values variadic).
func (r *IPSecMetricsSQL) UpsertIPSecInterfaceMetricsTimeseries(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO ipsec_interface_metrics_timeseries (
			time, agent_id, interface_name,
			connected_clients, total_clients,
			total_bytes_in, total_bytes_out,
			avg_latency_ms, avg_packet_loss_percent
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
			connected_clients = EXCLUDED.connected_clients,
			total_clients = EXCLUDED.total_clients,
			total_bytes_in = EXCLUDED.total_bytes_in,
			total_bytes_out = EXCLUDED.total_bytes_out,
			avg_latency_ms = EXCLUDED.avg_latency_ms,
			avg_packet_loss_percent = EXCLUDED.avg_packet_loss_percent
	`, args...)
	return err
}
