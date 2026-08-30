package repository

import (
	"context"
	"database/sql"
)

// AgentMetricsAgentSpecificRepository backs the per-agent metrics API
// (cmd/gateway/agent_metrics_agent_specific.go): system/network time-series,
// the per-protocol client breakdown, and the bucketed client history. The
// queries are large but static; the scan-target structs live in package main,
// so every method is a Pattern-D row/rows handoff.
type AgentMetricsAgentSpecificRepository interface {
	// GetSystemMetricsTimeseriesRows returns the 22-col system_metrics_timeseries
	// projection for an agent over the last 10 minutes (newest first, LIMIT $2).
	GetSystemMetricsTimeseriesRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error)
	// GetNetworkMetricsDeltaRows returns the per-time-bucket rx/tx totals plus
	// LAG-derived per-second deltas for an agent (LIMIT $2 newest buckets).
	GetNetworkMetricsDeltaRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error)
	// GetClientBreakdownRow returns the current WireGuard/OpenVPN/IPSec connected
	// client counts for an agent (single row, three ints). Pattern-D row-handoff.
	GetClientBreakdownRow(ctx context.Context, agentID string) *sql.Row
	// GetWGClientHistoryRows returns ~30 two-minute buckets of WireGuard client
	// counts over the last hour for an agent. Pattern-D row-handoff.
	GetWGClientHistoryRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// GetOpenVPNCurrentClientCountRow returns the current OpenVPN connected count
	// (clients + namespace-active overlay exits) for an agent.
	GetOpenVPNCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row
	// GetIPSecCurrentClientCountRow returns the current IPSec connected count
	// (connections + namespace-active overlay exits) for an agent.
	GetIPSecCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row
	// GetWGCurrentClientCountRow returns the current connected WireGuard peer
	// count for an agent -- the no-timeseries fallback single point.
	GetWGCurrentClientCountRow(ctx context.Context, agentID string) *sql.Row
	// GetPeerBandwidthRows returns the newest metrics row per peer for an agent
	// (11 cols), with a never-empty display name resolved against
	// wireguard_peers. Pattern-D rows-handoff.
	GetPeerBandwidthRows(ctx context.Context, agentID string) (*sql.Rows, error)
}
