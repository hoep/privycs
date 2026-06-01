package repository

import (
	"context"
	"database/sql"
)

// AgentKeySQL is the production *sql.DB-backed AgentKeyRepository.
type AgentKeySQL struct {
	db *sql.DB
}

// NewAgentKeySQL returns an AgentKeySQL bound to the given *sql.DB.
func NewAgentKeySQL(db *sql.DB) *AgentKeySQL {
	return &AgentKeySQL{db: db}
}

// GetActiveKeyEncryptedRow -- getActiveKeyForAgent. SQL preserved verbatim.
func (r *AgentKeySQL) GetActiveKeyEncryptedRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT encryption_key_encrypted
		FROM agent_encryption_keys
		WHERE agent_id = $1 AND is_active = true
		ORDER BY key_version DESC
		LIMIT 1`, agentID)
}

// InsertNewAgentKey -- generateNewKeyForAgent store. SQL preserved
// verbatim (COALESCE(MAX(key_version))+1 auto-version; agentID is bound
// twice as $1 and $3).
func (r *AgentKeySQL) InsertNewAgentKey(ctx context.Context, agentID, encryptedKey string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_encryption_keys
		(agent_id, encryption_key_encrypted, key_version, created_at, last_used, last_rotated, is_active)
		VALUES ($1, $2,
			COALESCE((SELECT MAX(key_version) FROM agent_encryption_keys WHERE agent_id = $3), 0) + 1,
			NOW(), NOW(), NOW(), true)`, agentID, encryptedKey, agentID)
	return err
}

// ListAllAgentKeysRows -- DecryptWithAnyAgentKey. SQL preserved verbatim.
func (r *AgentKeySQL) ListAllAgentKeysRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT encryption_key_encrypted FROM agent_encryption_keys
		WHERE agent_id = $1 ORDER BY is_active DESC, key_version DESC`, agentID)
}

// UpdateKeyLastUsed -- updateKeyLastUsed. SQL preserved verbatim.
func (r *AgentKeySQL) UpdateKeyLastUsed(ctx context.Context, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_encryption_keys
		SET last_used = NOW()
		WHERE agent_id = $1 AND is_active = true`, agentID)
	return err
}

// DeactivateOldKeys -- deactivateOldKeys. SQL preserved verbatim.
func (r *AgentKeySQL) DeactivateOldKeys(ctx context.Context, agentID string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_encryption_keys
		SET is_active = false
		WHERE agent_id = $1 AND is_active = true`, agentID)
	return err
}

// InsertKeyAudit -- logKeyAction. SQL preserved verbatim.
func (r *AgentKeySQL) InsertKeyAudit(ctx context.Context, agentID, action string, keyVersion int, detailsJSON string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO agent_encryption_key_audit
		(agent_id, action, key_version, timestamp, details)
		VALUES ($1, $2, $3, NOW(), $4)`, agentID, action, keyVersion, detailsJSON)
	return err
}

// CountActiveKeysRow -- stats. SQL preserved verbatim.
func (r *AgentKeySQL) CountActiveKeysRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true")
}

// CountActiveKeyAgentsRow -- stats. SQL preserved verbatim.
func (r *AgentKeySQL) CountActiveKeyAgentsRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT COUNT(DISTINCT agent_id) FROM agent_encryption_keys WHERE is_active = true")
}

// CountKeysTodayRow -- stats. SQL preserved verbatim.
func (r *AgentKeySQL) CountKeysTodayRow(ctx context.Context) *sql.Row {
	return r.db.QueryRowContext(ctx,
		"SELECT COUNT(*) FROM agent_encryption_keys WHERE DATE(created_at) = CURRENT_DATE")
}
