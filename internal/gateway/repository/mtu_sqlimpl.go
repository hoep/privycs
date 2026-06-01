package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// MTUSQL is the production *sql.DB-backed MTURepository.
type MTUSQL struct {
	db *sql.DB
}

// NewMTUSQL returns an MTUSQL bound to the given *sql.DB.
func NewMTUSQL(db *sql.DB) *MTUSQL {
	return &MTUSQL{db: db}
}

// ListVPNConnectionsForMTURows migrated from
// cmd/gateway/mtu_fragmentation_api.go's HandleGetMTUWarnings. SQL
// preserved verbatim including the 3-way UNION ALL and the COALESCE
// defaults.
func (r *MTUSQL) ListVPNConnectionsForMTURows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, conn_name, is_connected, interface_id, interface_name,
		       interface_role, interface_mtu, agent_id, protocol
		FROM (
			SELECT p.id, p.peer_name as conn_name, COALESCE(p.is_connected, false) as is_connected,
			       i.id as interface_id, i.interface_name,
			       COALESCE(i.interface_role, 'server') as interface_role,
			       COALESCE(i.mtu, 1420) as interface_mtu, i.agent_id,
			       'wireguard' as protocol
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			UNION ALL
			SELECT c.id, c.client_name, COALESCE(c.is_connected, false),
			       i.id, i.interface_name,
			       COALESCE(i.interface_role, 'server'),
			       1420, i.agent_id, 'openvpn'
			FROM openvpn_clients c
			JOIN openvpn_interfaces i ON c.interface_id = i.id
			UNION ALL
			SELECT c.id, c.connection_name, COALESCE(c.is_connected, false),
			       i.id, i.interface_name,
			       COALESCE(i.interface_role, 'server'),
			       1420, i.agent_id, 'ipsec'
			FROM ipsec_connections c
			JOIN ipsec_interfaces i ON c.interface_id = i.id
		) all_vpn
		ORDER BY interface_name, id
	`)
}

// GetPeerMTUStatusRow migrated from
// cmd/gateway/mtu_fragmentation_api.go's HandleGetPeerMTUStatus. SQL
// preserved verbatim.
func (r *MTUSQL) GetPeerMTUStatusRow(ctx context.Context, peerID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT COALESCE(i.interface_role, 'server'), COALESCE(i.mtu, 1420), i.agent_id, i.interface_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1
	`, peerID)
}

// ListOpenVPNOverlayClientIfaceInfoRows migrated from
// cmd/gateway/mtu_fragmentation_api.go's enrichOpenVPNMtuWarnings. SQL
// preserved verbatim.
func (r *MTUSQL) ListOpenVPNOverlayClientIfaceInfoRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, interface_role, agent_id FROM openvpn_interfaces WHERE interface_role = 'overlay_clients'
	`)
}

// ListIPSecOverlayClientIfaceInfoRows migrated from two byte-identical
// sites in cmd/gateway/mtu_fragmentation_api.go
// (enrichIPSecConnectionMtuWarnings + enrichIPSecMtuWarnings). SQL
// preserved verbatim.
func (r *MTUSQL) ListIPSecOverlayClientIfaceInfoRows(ctx context.Context) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, interface_role, agent_id FROM ipsec_interfaces WHERE interface_role = 'overlay_clients'
	`)
}

// FragmentationAnalyticsRows migrated from
// cmd/gateway/mtu_fragmentation_api.go's HandleGetFragmentationAnalytics
// dynamic-query builder. SQL preserved verbatim including the raw-vs-
// aggregate column-name split and the optional agent_id filter.
func (r *MTUSQL) FragmentationAnalyticsRows(ctx context.Context, tableName string, isRaw bool, startTime time.Time, agentID string) (*sql.Rows, error) {
	var query string
	if isRaw {
		// #nosec G201 -- tableName is constrained by the caller's fixed
		// timeRange->table switch to the known fragmentation_metrics_*
		// tables; never user input.
		query = `SELECT time, agent_id, interface_name, ip_frag_fails, ip_frag_creates,
		         tx_errors, tx_dropped, rx_errors, mtu
		         FROM ` + tableName + ` WHERE time >= $1`
	} else {
		// #nosec G201 -- see note above; tableName is caller-constrained.
		query = `SELECT time, agent_id, interface_name, ip_frag_fails_max, ip_frag_creates_max,
		         tx_errors_max, tx_dropped_max, rx_errors_max, mtu
		         FROM ` + tableName + ` WHERE time >= $1`
	}
	args := []interface{}{startTime}
	argIdx := 2
	if agentID != "" {
		query += ` AND agent_id = $` + fmt.Sprintf("%d", argIdx)
		args = append(args, agentID)
		argIdx++
	}
	query += ` ORDER BY time ASC`
	return r.db.QueryContext(ctx, query, args...)
}

// UpsertFragmentationMetricsPerInterface migrated from
// cmd/gateway/mtu_fragmentation_api.go's writeFragmentationTimeseries
// per-interface branch. SQL preserved verbatim.
func (r *MTUSQL) UpsertFragmentationMetricsPerInterface(ctx context.Context, t time.Time, agentID string, ipFragFails, ipFragCreates, ipReasmFails int64, interfaceName string, txErrors, txDropped, rxErrors int64, mtu int) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO fragmentation_metrics_timeseries
		(time, agent_id, ip_frag_fails, ip_frag_creates, ip_reasm_fails,
		 interface_name, tx_errors, tx_dropped, rx_errors, mtu)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
		  ip_frag_fails = EXCLUDED.ip_frag_fails,
		  ip_frag_creates = EXCLUDED.ip_frag_creates,
		  tx_errors = EXCLUDED.tx_errors,
		  tx_dropped = EXCLUDED.tx_dropped
	`, t, agentID, ipFragFails, ipFragCreates, ipReasmFails,
		interfaceName, txErrors, txDropped, rxErrors, mtu)
	return err
}

// UpsertFragmentationMetricsGlobal migrated from
// cmd/gateway/mtu_fragmentation_api.go's writeFragmentationTimeseries
// global-only branch. SQL preserved verbatim including the literal
// interface_name='_global'.
func (r *MTUSQL) UpsertFragmentationMetricsGlobal(ctx context.Context, t time.Time, agentID string, ipFragFails, ipFragCreates, ipReasmFails int64) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO fragmentation_metrics_timeseries
		(time, agent_id, ip_frag_fails, ip_frag_creates, ip_reasm_fails, interface_name)
		VALUES ($1, $2, $3, $4, $5, '_global')
		ON CONFLICT (time, agent_id, interface_name) DO UPDATE SET
		  ip_frag_fails = EXCLUDED.ip_frag_fails,
		  ip_frag_creates = EXCLUDED.ip_frag_creates
	`, t, agentID, ipFragFails, ipFragCreates, ipReasmFails)
	return err
}

// ListOpenVPNInterfaceNamesByAgentRows migrated from
// cmd/gateway/mtu_fragmentation_api.go's buildTunDeviceNameMap. SQL
// preserved verbatim including ORDER BY id ASC (start order).
func (r *MTUSQL) ListOpenVPNInterfaceNamesByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT interface_name FROM openvpn_interfaces
		WHERE agent_id = $1
		ORDER BY id ASC
	`, agentID)
}
