package usecases

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// agentLogsTable is the per-table retention policy that governs agent logs.
// cleanup_agent_logs reads its period from data_retention_policies, not from
// data_retention_config, so the global configuration has no column for it.
const agentLogsTable = "agent_logs"

// agentLogsFallbackDays mirrors the fallback in cleanup_agent_logs, used
// when no enabled policy row exists.
const agentLogsFallbackDays = 30

// readAgentLogsRetentionDays returns the period cleanup_agent_logs applies:
// the enabled policy row for agent_logs, or the function's own fallback.
func readAgentLogsRetentionDays(ctx context.Context, db *sql.DB) (int, error) {
	if db == nil {
		return 0, errors.New("database connection not available")
	}
	var days int
	err := db.QueryRowContext(ctx, `
		SELECT retention_days FROM data_retention_policies
		WHERE table_name = $1 AND enabled = true
		ORDER BY updated_at DESC NULLS LAST, id DESC
		LIMIT 1`, agentLogsTable).Scan(&days)
	if errors.Is(err, sql.ErrNoRows) {
		return agentLogsFallbackDays, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read agent_logs policy: %w", err)
	}
	return days, nil
}

// writeAgentLogsRetentionDays sets the agent_logs policy to days, creating
// the row when it does not exist yet.
func writeAgentLogsRetentionDays(ctx context.Context, db *sql.DB, days int) error {
	if db == nil {
		return errors.New("database connection not available")
	}
	if days < 1 {
		return fmt.Errorf("agent_logs retention must be at least 1 day, got %d", days)
	}
	_, err := db.ExecContext(ctx, `
		INSERT INTO data_retention_policies
			(table_name, retention_days, aggregation_tier, enabled, description, created_at, updated_at)
		VALUES ($1, $2, 'raw', true, $3, NOW(), NOW())
		ON CONFLICT (table_name) DO UPDATE
		SET retention_days = EXCLUDED.retention_days,
		    enabled = true,
		    description = EXCLUDED.description,
		    updated_at = NOW()`,
		agentLogsTable, days, fmt.Sprintf("Agent log entries (%d days)", days))
	if err != nil {
		return fmt.Errorf("write agent_logs policy: %w", err)
	}
	return nil
}
