package repository

import (
	"context"
	"database/sql"
	"time"
)

// DashboardRepository serves the read-only aggregate queries behind the
// dashboard views (geo map, bandwidth charts). All methods hand back raw
// *sql.Rows because the scan target structs live in package main.
type DashboardRepository interface {
	// ListAgentGeoRows returns (agent_id, public_ipv4, public_fqdn) for every
	// configured agent -- the geo-map IP source.
	ListAgentGeoRows(ctx context.Context) (*sql.Rows, error)

	// QueryBandwidthHistoryRows returns the bucketed rx/tx aggregate for a
	// dashboard chart. interval and table are caller-validated allowlist
	// literals (a closed switch that 400s on anything else).
	QueryBandwidthHistoryRows(ctx context.Context, interval, table string, since time.Time) (*sql.Rows, error)

	// ListAgentVersionsRows returns (agent_id, display_name, agent_version)
	// for every configured agent -- the dashboard-updates version table.
	ListAgentVersionsRows(ctx context.Context) (*sql.Rows, error)

	// GetAgentDisplayNameRow returns COALESCE(agent_hostname, agent_id) for an
	// agent. Pattern-D row-handoff (caller falls back to the id on error).
	GetAgentDisplayNameRow(ctx context.Context, agentID string) *sql.Row

	// ListInterfacesWithPeersRows returns every wireguard_interfaces row with its
	// peers aggregated as a json array (json_agg ... FILTER), feeding the
	// dashboard interfaces panel. Pattern-D row-handoff.
	ListInterfacesWithPeersRows(ctx context.Context) (*sql.Rows, error)

	// ListActiveAgentConfigsRows returns the 9-col active-agent projection
	// (id/hostname/public-ip/status/last_seen/public_ipv4/ipv6/fqdn/location)
	// for the dashboard agents panel. Pattern-D row-handoff.
	ListActiveAgentConfigsRows(ctx context.Context) (*sql.Rows, error)
	// GetLatestAgentHealthRow returns the newest agent_health_status row for an
	// agent (6-col projection, LIMIT 1). Pattern-D row-handoff.
	GetLatestAgentHealthRow(ctx context.Context, agentID string) *sql.Row
}
