package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DOMAIN ENTITIES
// ============================================================================

// WhitelistEntry represents a whitelisted IP or CIDR subnet
type WhitelistEntry struct {
	ID            int64      `json:"id"`
	AgentID       string     `json:"agent_id"`
	IPAddress     string     `json:"ip_address"` // CIDR notation string for PostgreSQL INET
	CIDRNotation  string     `json:"cidr_notation"`
	WhitelistType string     `json:"whitelist_type"`
	Reason        *string    `json:"reason,omitempty"`
	CreatedBy     *string    `json:"created_by,omitempty"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     *time.Time `json:"updated_at,omitempty"`
	IsActive      bool       `json:"is_active"`
	Source        *string    `json:"source,omitempty"`      // "gateway", "manual", "agent"
	SyncStatus    *string    `json:"sync_status,omitempty"` // "synced", "pending", "conflict"
}

// WhitelistSyncStatus tracks synchronization state per agent
type WhitelistSyncStatus struct {
	ID             int64      `json:"id"`
	AgentID        string     `json:"agent_id"`
	LastSyncAt     *time.Time `json:"last_sync_at,omitempty"`
	SyncStatus     string     `json:"sync_status"`
	SyncError      *string    `json:"sync_error,omitempty"`
	EntriesCount   int        `json:"entries_count"`
	ParserVerified bool       `json:"parser_verified"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty"`
}

// ============================================================================
// REPOSITORY INTERFACE
// ============================================================================

// WhitelistRepository provides database access for whitelist operations
type WhitelistRepository struct {
	getDB func() *sql.DB
}

// NewWhitelistRepository creates a new whitelist repository instance
func NewWhitelistRepository(getDB func() *sql.DB) *WhitelistRepository {
	return &WhitelistRepository{
		getDB: getDB,
	}
}

// ============================================================================
// WHITELIST ENTRY OPERATIONS
// ============================================================================

// CreateEntry adds a new whitelist entry to the database
func (r *WhitelistRepository) CreateEntry(ctx context.Context, entry *WhitelistEntry) error {
	query := `
		INSERT INTO crowdsec_whitelist (
			agent_id, ip_address, cidr_notation, whitelist_type,
			reason, created_by, is_active, source, sync_status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (agent_id, ip_address, is_active)
		DO UPDATE SET
			updated_at = NOW(),
			cidr_notation = EXCLUDED.cidr_notation,
			whitelist_type = EXCLUDED.whitelist_type,
			reason = COALESCE(NULLIF(EXCLUDED.reason, ''), crowdsec_whitelist.reason),
			source = EXCLUDED.source,
			sync_status = EXCLUDED.sync_status
		RETURNING id, created_at, updated_at`

	// Set defaults for source and sync_status if not provided
	if entry.Source == nil {
		defaultSource := "gateway"
		entry.Source = &defaultSource
	}
	if entry.SyncStatus == nil {
		defaultStatus := "pending"
		entry.SyncStatus = &defaultStatus
	}

	err := r.getDB().QueryRowContext(ctx,
		query,
		entry.AgentID,
		entry.CIDRNotation, // Use CIDR string directly for INET field
		entry.CIDRNotation,
		entry.WhitelistType,
		entry.Reason,
		entry.CreatedBy,
		entry.IsActive,
		entry.Source,
		entry.SyncStatus,
	).Scan(&entry.ID, &entry.CreatedAt, &entry.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create whitelist entry: %w", err)
	}

	logger.Info("[WHITELIST] Created entry %d for agent %s: %s", entry.ID, entry.AgentID, entry.CIDRNotation)
	return nil
}

// GetActiveEntries retrieves all active whitelist entries for an agent
func (r *WhitelistRepository) GetActiveEntries(ctx context.Context, agentID string) ([]WhitelistEntry, error) {
	query := `
		SELECT id, agent_id, ip_address, cidr_notation, whitelist_type,
		       reason, created_by, created_at, updated_at, is_active,
		       source, sync_status
		FROM crowdsec_whitelist
		WHERE agent_id = $1 AND is_active = true
		ORDER BY created_at DESC`

	rows, err := r.getDB().QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query whitelist entries: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	return r.scanWhitelistEntries(rows)
}

// GetAllEntries retrieves all active whitelist entries for display
func (r *WhitelistRepository) GetAllEntries(ctx context.Context, agentID string) ([]WhitelistEntry, error) {
	query := `
		SELECT id, agent_id, ip_address, cidr_notation, whitelist_type,
		       reason, created_by, created_at, updated_at, is_active,
		       source, sync_status
		FROM crowdsec_whitelist
		WHERE agent_id = $1 AND is_active = true
		ORDER BY created_at DESC`

	rows, err := r.getDB().QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query all entries: %w", err)
	}
	defer func() {
		_ = rows.Close()
	}()

	return r.scanWhitelistEntries(rows)
}

// GetEntryByID retrieves a specific whitelist entry by ID
func (r *WhitelistRepository) GetEntryByID(ctx context.Context, id int64) (*WhitelistEntry, error) {
	query := `
		SELECT id, agent_id, ip_address, cidr_notation, whitelist_type,
		       reason, created_by, created_at, updated_at, is_active,
		       source, sync_status
		FROM crowdsec_whitelist
		WHERE id = $1`

	entry := &WhitelistEntry{}
	err := r.getDB().QueryRowContext(ctx, query, id).Scan(
		&entry.ID,
		&entry.AgentID,
		&entry.IPAddress,
		&entry.CIDRNotation,
		&entry.WhitelistType,
		&entry.Reason,
		&entry.CreatedBy,
		&entry.CreatedAt,
		&entry.UpdatedAt,
		&entry.IsActive,
		&entry.Source,
		&entry.SyncStatus,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("whitelist entry %d not found", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get entry: %w", err)
	}

	return entry, nil
}

// UpdateEntry updates an existing whitelist entry
func (r *WhitelistRepository) UpdateEntry(ctx context.Context, entry *WhitelistEntry) error {
	query := `
		UPDATE crowdsec_whitelist
		SET cidr_notation = $1,
		    whitelist_type = $2,
		    reason = $3,
		    updated_at = NOW()
		WHERE id = $4 AND agent_id = $5
		RETURNING updated_at`

	err := r.getDB().QueryRowContext(ctx,
		query,
		entry.CIDRNotation,
		entry.WhitelistType,
		entry.Reason,
		entry.ID,
		entry.AgentID,
	).Scan(&entry.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("entry %d not found or access denied", entry.ID)
	}
	if err != nil {
		return fmt.Errorf("failed to update entry: %w", err)
	}

	logger.Info("[WHITELIST] Updated entry %d for agent %s", entry.ID, entry.AgentID)
	return nil
}

// UpdateEntrySource updates the source field for an entry (for bidirectional sync).
//
// updated_at stays as it is: the site reports the file it was just sent, and an
// entry changed after the dispatch would never be confirmed (MarkEntriesSynced).
func (r *WhitelistRepository) UpdateEntrySource(ctx context.Context, id int64, source string) error {
	result, err := r.getDB().ExecContext(ctx, `UPDATE crowdsec_whitelist SET source = $1 WHERE id = $2`, source, id)
	if err != nil {
		return fmt.Errorf("failed to update entry source: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}
	if affected == 0 {
		return fmt.Errorf("entry %d not found", id)
	}

	logger.Info("[WHITELIST] Updated entry %d source to '%s'", id, source)
	return nil
}

// DeleteEntry performs physical delete on a whitelist entry
func (r *WhitelistRepository) DeleteEntry(ctx context.Context, agentID string, ipAddress string) error {
	query := `
		DELETE FROM crowdsec_whitelist
		WHERE agent_id = $1 AND ip_address = $2`

	result, err := r.getDB().ExecContext(ctx, query, agentID, ipAddress)
	if err != nil {
		return fmt.Errorf("failed to delete entry: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf("no entry found for %s", ipAddress)
	}

	logger.Info("[WHITELIST] Physically deleted entry for agent %s: %s", agentID, ipAddress)
	return nil
}

// DeleteEntryByID performs physical delete by entry ID
func (r *WhitelistRepository) DeleteEntryByID(ctx context.Context, id int64, agentID string) error {
	query := `
		DELETE FROM crowdsec_whitelist
		WHERE id = $1 AND agent_id = $2`

	result, err := r.getDB().ExecContext(ctx, query, id, agentID)
	if err != nil {
		return fmt.Errorf("failed to delete entry: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows: %w", err)
	}

	if affected == 0 {
		return fmt.Errorf("entry %d not found", id)
	}

	logger.Info("[WHITELIST] Physically deleted entry %d for agent %s", id, agentID)
	return nil
}

// ============================================================================
// SYNC STATUS OPERATIONS
// ============================================================================

// GetSyncStatus retrieves synchronization status for an agent
func (r *WhitelistRepository) GetSyncStatus(ctx context.Context, agentID string) (*WhitelistSyncStatus, error) {
	query := `
		SELECT id, agent_id, last_sync_at, sync_status, sync_error,
		       entries_count, parser_verified, created_at, updated_at
		FROM crowdsec_whitelist_sync
		WHERE agent_id = $1`

	status := &WhitelistSyncStatus{}
	err := r.getDB().QueryRowContext(ctx, query, agentID).Scan(
		&status.ID,
		&status.AgentID,
		&status.LastSyncAt,
		&status.SyncStatus,
		&status.SyncError,
		&status.EntriesCount,
		&status.ParserVerified,
		&status.CreatedAt,
		&status.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil // No sync status yet - not an error
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get sync status: %w", err)
	}

	return status, nil
}

// CreateOrUpdateSyncStatus creates or updates sync status
func (r *WhitelistRepository) CreateOrUpdateSyncStatus(ctx context.Context, status *WhitelistSyncStatus) error {
	query := `
		INSERT INTO crowdsec_whitelist_sync (
			agent_id, last_sync_at, sync_status, sync_error,
			entries_count, parser_verified
		) VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (agent_id)
		DO UPDATE SET
			last_sync_at = EXCLUDED.last_sync_at,
			sync_status = EXCLUDED.sync_status,
			sync_error = EXCLUDED.sync_error,
			entries_count = EXCLUDED.entries_count,
			parser_verified = EXCLUDED.parser_verified,
			updated_at = NOW()
		RETURNING id, created_at, updated_at`

	err := r.getDB().QueryRowContext(ctx,
		query,
		status.AgentID,
		status.LastSyncAt,
		status.SyncStatus,
		status.SyncError,
		status.EntriesCount,
		status.ParserVerified,
	).Scan(&status.ID, &status.CreatedAt, &status.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to upsert sync status: %w", err)
	}

	return nil
}

// MarkEntriesSynced promotes an agent's active entries to sync_status 'synced'
// after the agent confirmed a sync that was dispatched at asOf.
//
// Only rows last written at or before asOf are touched: an entry added or edited
// while the sync was in flight was not part of what the agent applied and must
// stay 'pending' until the next confirmed sync carries it. updated_at is left
// alone on purpose -- it is the very timestamp this cutoff compares against.
func (r *WhitelistRepository) MarkEntriesSynced(ctx context.Context, agentID string, asOf time.Time) (int64, error) {
	query := `
		UPDATE crowdsec_whitelist
		SET sync_status = 'synced'
		WHERE agent_id = $1
		  AND is_active = true
		  AND sync_status IS DISTINCT FROM 'synced'
		  AND COALESCE(updated_at, created_at) <= $2`

	result, err := r.getDB().ExecContext(ctx, query, agentID, asOf)
	if err != nil {
		return 0, fmt.Errorf("failed to mark whitelist entries synced: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed to get affected rows: %w", err)
	}

	return affected, nil
}

// UpdateSyncStatusField updates specific sync status field
func (r *WhitelistRepository) UpdateSyncStatusField(ctx context.Context, agentID, field string, value interface{}) error {
	allowedFields := map[string]bool{
		"sync_status":     true,
		"sync_error":      true,
		"parser_verified": true,
	}

	if !allowedFields[field] {
		return fmt.Errorf("field %s not allowed for update", field)
	}

	query := fmt.Sprintf(`
		UPDATE crowdsec_whitelist_sync
		SET %s = $1, updated_at = NOW()
		WHERE agent_id = $2`, field)

	_, err := r.getDB().ExecContext(ctx, query, value, agentID)
	if err != nil {
		return fmt.Errorf("failed to update %s: %w", field, err)
	}

	return nil
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// scanWhitelistEntries scans SQL rows into WhitelistEntry slice
func (r *WhitelistRepository) scanWhitelistEntries(rows *sql.Rows) ([]WhitelistEntry, error) {
	var entries []WhitelistEntry

	for rows.Next() {
		var entry WhitelistEntry
		err := rows.Scan(
			&entry.ID,
			&entry.AgentID,
			&entry.IPAddress,
			&entry.CIDRNotation,
			&entry.WhitelistType,
			&entry.Reason,
			&entry.CreatedBy,
			&entry.CreatedAt,
			&entry.UpdatedAt,
			&entry.IsActive,
			&entry.Source,
			&entry.SyncStatus,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan row: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return entries, nil
}

// GetActiveEntriesCount returns count of active entries for agent
func (r *WhitelistRepository) GetActiveEntriesCount(ctx context.Context, agentID string) (int, error) {
	query := `SELECT COUNT(*) FROM crowdsec_whitelist WHERE agent_id = $1 AND is_active = true`

	var count int
	err := r.getDB().QueryRowContext(ctx, query, agentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count entries: %w", err)
	}

	return count, nil
}

// ============================================================================
// WEBSOCKET MESSAGE TYPES
// ============================================================================

// WhitelistSyncRequest represents sync request from Gateway to Agent
type WhitelistSyncRequest struct {
	AgentID  string           `json:"agent_id"`
	Entries  []WhitelistEntry `json:"entries"`
	SyncID   string           `json:"sync_id"`
	Metadata json.RawMessage  `json:"metadata,omitempty"`
}

// WhitelistSyncResponse represents sync response from Agent to Gateway
type WhitelistSyncResponse struct {
	AgentID        string          `json:"agent_id"`
	SyncID         string          `json:"sync_id"`
	Success        bool            `json:"success"`
	Error          *string         `json:"error,omitempty"`
	EntriesWritten int             `json:"entries_written"`
	ParserLoaded   bool            `json:"parser_loaded"`
	ParserName     string          `json:"parser_name"`
	Metadata       json.RawMessage `json:"metadata,omitempty"`
}
