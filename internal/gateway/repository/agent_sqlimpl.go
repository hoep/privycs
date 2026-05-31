package repository

import (
	"context"
	"database/sql"
	"time"
)

// AgentSQL is the production *sql.DB-backed implementation of
// AgentRepository. Construct via NewAgentSQL; all methods accept a context
// and respect ctx.Done() through database/sql's standard cancellation.
type AgentSQL struct {
	db *sql.DB
}

// NewAgentSQL returns an AgentSQL bound to the given *sql.DB. The pointer
// is stored, not copied; the caller retains ownership of the connection
// pool's lifecycle.
func NewAgentSQL(db *sql.DB) *AgentSQL {
	return &AgentSQL{db: db}
}

// SetSuricataInstalled is the migrated body from
// cmd/gateway/suricata_websocket_helpers.go's updateAgentSuricataInstalled.
// The SQL string, parameter order, and timestamp source are preserved
// verbatim from the original site (see docs/gateway_refactor_plan.md
// "Pure-move PRs only").
func (r *AgentSQL) SetSuricataInstalled(ctx context.Context, agentID string, installed bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agents SET suricata_installed = $1, updated_at = $2
		WHERE agent_id = $3
	`, installed, time.Now(), agentID)
	return err
}
