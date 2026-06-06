package repository

import (
	"context"
	"database/sql"
	"time"
)

// MTURepository covers SQL for the MTU / fragmentation diagnostics
// subsystem: cross-protocol VPN-connection + interface reads used to
// compute MTU warnings, and the fragmentation_metrics_* timeseries /
// aggregate tables.
//
// Scope (Phase 2.30): the nine inline-SQL sites in
// cmd/gateway/mtu_fragmentation_api.go. The fragmentation-evidence
// correlation logic (per-protocol kernel-interface matching, severity
// thresholds) stays in the handler; only the SQL boundary moves.
type MTURepository interface {
	// ListVPNConnectionsForMTURows returns *sql.Rows with the 9-col
	// cross-protocol VPN-connection projection (UNION ALL across
	// wireguard_peers / openvpn_clients / ipsec_connections joined to
	// their interfaces) used by HandleGetMTUWarnings. Pattern-D
	// row-handoff.
	ListVPNConnectionsForMTURows(ctx context.Context) (*sql.Rows, error)

	// GetPeerMTUStatusRow returns *sql.Row with
	// (interface_role, mtu, agent_id, interface_name) for a WireGuard
	// peer, used by HandleGetPeerMTUStatus. Pattern-D row-handoff.
	GetPeerMTUStatusRow(ctx context.Context, peerID string) *sql.Row

	// ListOpenVPNOverlayClientIfaceInfoRows returns *sql.Rows with
	// (id, interface_role, agent_id) for openvpn_interfaces with
	// interface_role='overlay_clients'. Used by
	// enrichOpenVPNMtuWarnings.
	ListOpenVPNOverlayClientIfaceInfoRows(ctx context.Context) (*sql.Rows, error)

	// ListIPSecOverlayClientIfaceInfoRows returns *sql.Rows with
	// (id, interface_role, agent_id) for ipsec_interfaces with
	// interface_role='overlay_clients'. Used by both
	// enrichIPSecConnectionMtuWarnings and enrichIPSecMtuWarnings
	// (byte-identical SQL).
	ListIPSecOverlayClientIfaceInfoRows(ctx context.Context) (*sql.Rows, error)

	// FragmentationAnalyticsRows returns *sql.Rows for the
	// fragmentation analytics query. tableName + isRaw select between
	// the raw timeseries table (distinct column names: ip_frag_fails
	// vs ip_frag_fails_max etc.) and the aggregate tables; agentID is
	// an optional filter. tableName is interpolated into the SQL, so
	// the CALLER must constrain it to the known fragmentation_metrics_*
	// tables -- HandleGetFragmentationAnalytics derives it from a fixed
	// timeRange->table switch, never from user input.
	FragmentationAnalyticsRows(ctx context.Context, tableName string, isRaw bool, startTime time.Time, agentID string) (*sql.Rows, error)

	// UpsertFragmentationMetricsPerInterface writes one
	// fragmentation_metrics_timeseries row per interface
	// (ON CONFLICT (time, agent_id, interface_name) DO UPDATE). Used
	// by writeFragmentationTimeseries's per-interface branch.
	UpsertFragmentationMetricsPerInterface(ctx context.Context, t time.Time, agentID string, ipFragFails, ipFragCreates, ipReasmFails int64, interfaceName string, txErrors, txDropped, rxErrors int64, mtu int) error

	// UpsertFragmentationMetricsGlobal writes a single global
	// fragmentation_metrics_timeseries row with interface_name='_global'
	// when no per-interface data is available. Distinct from the
	// per-interface variant: fewer columns, literal '_global', and a
	// narrower ON CONFLICT update set.
	UpsertFragmentationMetricsGlobal(ctx context.Context, t time.Time, agentID string, ipFragFails, ipFragCreates, ipReasmFails int64) error

	// ListOpenVPNInterfaceNamesByAgentRows returns *sql.Rows with the
	// interface_name list for an agent's OpenVPN interfaces ordered by
	// id ASC. Used by buildTunDeviceNameMap to map kernel tun devices
	// to interface names by start order.
	ListOpenVPNInterfaceNamesByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
