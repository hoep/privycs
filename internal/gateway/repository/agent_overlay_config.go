package repository

import (
	"context"
	"database/sql"
)

// AgentOverlayConfigRepository reads and writes the overlay-veth subnet/prefix
// columns on agent_configurations.
type AgentOverlayConfigRepository interface {
	// GetOverlayConfigRow returns (overlay_veth_base_subnet::text,
	// overlay_veth_prefix_length) COALESCEd to defaults for an agent.
	// Pattern-D row-handoff; sql.ErrNoRows => defaults.
	GetOverlayConfigRow(ctx context.Context, agentID string) *sql.Row

	// UpdateOverlayConfig writes the overlay subnet (cast to cidr) and prefix
	// length for an agent and returns sql.Result. Three values variadic:
	// subnet, prefix, agent_id.
	UpdateOverlayConfig(ctx context.Context, args ...interface{}) (sql.Result, error)
}
