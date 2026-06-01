package repository

import (
	"context"
	"database/sql"
)

// AgentKeyRepository abstracts SQL access for agent encryption-key
// storage (cmd/gateway/agent_key_manager.go): the agent_encryption_keys
// table (versioned, active/inactive) and the agent_encryption_key_audit
// trail.
//
// Scope (Phase 2.46): the 9 inline-SQL sites in agent_key_manager.go. The
// repository stores and retrieves ONLY the already-encrypted key blobs --
// all key generation, master-key encryption and decryption stay in
// AgentKeyManager. It never sees plaintext keys.
type AgentKeyRepository interface {
	// GetActiveKeyEncryptedRow returns the agent's active encrypted key
	// (highest version). Pattern-D row-handoff; sql.ErrNoRows => no key.
	GetActiveKeyEncryptedRow(ctx context.Context, agentID string) *sql.Row
	// InsertNewAgentKey stores a new encrypted key, auto-incrementing
	// key_version via the COALESCE(MAX)+1 subquery, marked active.
	InsertNewAgentKey(ctx context.Context, agentID, encryptedKey string) error
	// ListAllAgentKeysRows returns every encrypted key for an agent
	// (active first, then by version) for the tolerant-decrypt path.
	ListAllAgentKeysRows(ctx context.Context, agentID string) (*sql.Rows, error)
	// UpdateKeyLastUsed bumps last_used on the agent's active key.
	UpdateKeyLastUsed(ctx context.Context, agentID string) error
	// DeactivateOldKeys clears is_active for an agent's active keys.
	DeactivateOldKeys(ctx context.Context, agentID string) error
	// InsertKeyAudit appends an audit-trail row.
	InsertKeyAudit(ctx context.Context, agentID, action string, keyVersion int, detailsJSON string) error
	// CountActiveKeysRow / CountActiveKeyAgentsRow / CountKeysTodayRow are
	// the stats roll-ups (Pattern-D).
	CountActiveKeysRow(ctx context.Context) *sql.Row
	CountActiveKeyAgentsRow(ctx context.Context) *sql.Row
	CountKeysTodayRow(ctx context.Context) *sql.Row
}
