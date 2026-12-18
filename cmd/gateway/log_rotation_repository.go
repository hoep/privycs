package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// LOG ROTATION REPOSITORY
// =============================================================================
//
// Database operations for Log Rotation configuration using agent_config_modules.
// Stores CrowdSec and Suricata log rotation settings per Agent/Site.
//
// TABLE: agent_config_modules (module_name = 'log_rotation')
// - desired_state: JSON with LogRotationFullConfig
// - applied_state: JSON with LogRotationFullConfig (after agent confirms)
//
// COMPLIANCE (CLAUDE.md):
// - Input validation and sanitization
// - SQL injection prevention via parameterized queries
// - No hardcoded values
// - File size <400 lines

const logRotationModuleName = "log_rotation"

// LogRotationRepository handles database operations for log rotation config
type LogRotationRepository struct {
	db *sql.DB
}

// NewLogRotationRepository creates a new log rotation repository
func NewLogRotationRepository(db *sql.DB) *LogRotationRepository {
	return &LogRotationRepository{db: db}
}

// =============================================================================
// CRUD OPERATIONS
// =============================================================================

// GetLogRotationConfig retrieves log rotation config for an agent
func (r *LogRotationRepository) GetLogRotationConfig(ctx context.Context, agentID string) (*LogRotationFullConfig, error) {
	var desiredStateJSON []byte
	var moduleVersion int

	query := `
		SELECT desired_state, module_version
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2
	`

	err := r.db.QueryRowContext(ctx, query, agentID, logRotationModuleName).Scan(&desiredStateJSON, &moduleVersion)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get log rotation config: %w", err)
	}

	var config LogRotationFullConfig
	if err := json.Unmarshal(desiredStateJSON, &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal log rotation config: %w", err)
	}

	config.Version = moduleVersion
	return &config, nil
}

// GetAppliedLogRotationConfig retrieves the applied (confirmed by agent) config
func (r *LogRotationRepository) GetAppliedLogRotationConfig(ctx context.Context, agentID string) (*LogRotationFullConfig, error) {
	var appliedStateJSON sql.NullString
	var moduleVersion int

	query := `
		SELECT applied_state, module_version
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2
	`

	err := r.db.QueryRowContext(ctx, query, agentID, logRotationModuleName).Scan(&appliedStateJSON, &moduleVersion)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get applied log rotation config: %w", err)
	}

	if !appliedStateJSON.Valid || appliedStateJSON.String == "" {
		return nil, nil
	}

	var config LogRotationFullConfig
	if err := json.Unmarshal([]byte(appliedStateJSON.String), &config); err != nil {
		return nil, fmt.Errorf("failed to unmarshal applied log rotation config: %w", err)
	}

	config.Version = moduleVersion
	return &config, nil
}

// CreateLogRotationConfig creates a new log rotation config for an agent
func (r *LogRotationRepository) CreateLogRotationConfig(ctx context.Context, agentID string, config *LogRotationFullConfig, createdBy string) error {
	config.UpdatedAt = time.Now()
	config.UpdatedBy = createdBy
	config.Version = 1

	configJSON, err := config.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	query := `
		INSERT INTO agent_config_modules (
			agent_id, module_name, module_version, desired_state, status, updated_at
		)
		VALUES ($1, $2, $3, $4, 'pending', NOW())
	`

	_, err = r.db.ExecContext(ctx, query, agentID, logRotationModuleName, config.Version, configJSON)
	if err != nil {
		return fmt.Errorf("failed to create log rotation config: %w", err)
	}

	logger.Info("Log rotation config created for agent %s by %s", agentID, createdBy)
	return nil
}

// UpdateLogRotationConfig updates an existing log rotation config
func (r *LogRotationRepository) UpdateLogRotationConfig(ctx context.Context, agentID string, config *LogRotationFullConfig, updatedBy string) (int, error) {
	// Get current version
	var currentVersion int
	err := r.db.QueryRowContext(ctx, `
		SELECT module_version FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`,
		agentID, logRotationModuleName,
	).Scan(&currentVersion)

	if err != nil {
		if err == sql.ErrNoRows {
			// Create new config instead
			if err := r.CreateLogRotationConfig(ctx, agentID, config, updatedBy); err != nil {
				return 0, err
			}
			return 1, nil
		}
		return 0, fmt.Errorf("failed to get current version: %w", err)
	}

	newVersion := currentVersion + 1
	config.UpdatedAt = time.Now()
	config.UpdatedBy = updatedBy
	config.Version = newVersion

	configJSON, err := config.ToJSON()
	if err != nil {
		return 0, fmt.Errorf("failed to marshal config: %w", err)
	}

	query := `
		UPDATE agent_config_modules
		SET desired_state = $1,
		    module_version = $2,
		    status = 'pending',
		    updated_at = NOW()
		WHERE agent_id = $3 AND module_name = $4
	`

	result, err := r.db.ExecContext(ctx, query, configJSON, newVersion, agentID, logRotationModuleName)
	if err != nil {
		return 0, fmt.Errorf("failed to update log rotation config: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return 0, fmt.Errorf("log rotation config not found for agent: %s", agentID)
	}

	logger.Info("Log rotation config updated for agent %s (version %d) by %s", agentID, newVersion, updatedBy)
	return newVersion, nil
}

// DeleteLogRotationConfig deletes a log rotation config
func (r *LogRotationRepository) DeleteLogRotationConfig(ctx context.Context, agentID string) error {
	query := `DELETE FROM agent_config_modules WHERE agent_id = $1 AND module_name = $2`

	result, err := r.db.ExecContext(ctx, query, agentID, logRotationModuleName)
	if err != nil {
		return fmt.Errorf("failed to delete log rotation config: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("log rotation config not found for agent: %s", agentID)
	}

	logger.Info("Log rotation config deleted for agent %s", agentID)
	return nil
}

// =============================================================================
// SYNC STATUS OPERATIONS
// =============================================================================

// MarkConfigApplied marks the config as applied by the agent
func (r *LogRotationRepository) MarkConfigApplied(ctx context.Context, agentID string, appliedConfig *LogRotationFullConfig) error {
	return r.MarkConfigAppliedWithNote(ctx, agentID, appliedConfig, "")
}

// MarkConfigAppliedWithNote marks the config applied and keeps the agent's
// note (e.g. that its own log goes to the systemd journal) for the page.
func (r *LogRotationRepository) MarkConfigAppliedWithNote(ctx context.Context, agentID string, appliedConfig *LogRotationFullConfig, note string) error {
	appliedJSON, err := appliedConfig.ToJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal applied config: %w", err)
	}

	query := `
		UPDATE agent_config_modules
		SET applied_state = $1,
		    status = 'applied',
		    apply_status_message = NULLIF($4, ''),
		    last_applied_at = NOW()
		WHERE agent_id = $2 AND module_name = $3
	`

	_, err = r.db.ExecContext(ctx, query, appliedJSON, agentID, logRotationModuleName, note)
	if err != nil {
		return fmt.Errorf("failed to mark config as applied: %w", err)
	}

	logger.Info("Log rotation config marked as applied for agent %s", agentID)
	return nil
}

// MarkConfigFailed marks the config application as failed
func (r *LogRotationRepository) MarkConfigFailed(ctx context.Context, agentID string, errorMsg string) error {
	query := `
		UPDATE agent_config_modules
		SET status = 'failed',
		    apply_status_message = $1,
		    updated_at = NOW()
		WHERE agent_id = $2 AND module_name = $3
	`

	_, err := r.db.ExecContext(ctx, query, errorMsg, agentID, logRotationModuleName)
	if err != nil {
		return fmt.Errorf("failed to mark config as failed: %w", err)
	}

	logger.Warning("Log rotation config marked as failed for agent %s: %s", agentID, errorMsg)
	return nil
}

// =============================================================================
// QUERY OPERATIONS
// =============================================================================

// ListAllLogRotationConfigs returns all log rotation configurations.
//
// The join used to read "LEFT JOIN agents a ON acm.agent_id = a.agent_id" and
// select a.hostname. There is no agents table -- agent_configurations IS the
// agent table -- so this statement failed with ERROR: relation "agents" does
// not exist on every call and the list was never returned. The column mapping
// is the one already established for the other agents-table sites:
// agents.agent_id -> agent_configurations.agent_id (both character varying),
// agents.hostname -> agent_configurations.agent_hostname.
//
// The LEFT JOIN is preserved, so a module row whose agent row is gone still
// appears with a NULL hostname; the scan below already reads it through a
// sql.NullString, and Hostname stays "" in that case.
func (r *LogRotationRepository) ListAllLogRotationConfigs(ctx context.Context) ([]LogRotationConfigWithAgent, error) {
	query := `
		SELECT
			acm.agent_id,
			a.agent_hostname,
			acm.module_version,
			acm.desired_state,
			acm.applied_state,
			acm.status,
			acm.last_applied_at,
			acm.apply_status_message,
			acm.updated_at
		FROM agent_config_modules acm
		LEFT JOIN agent_configurations a ON acm.agent_id = a.agent_id
		WHERE acm.module_name = $1
		ORDER BY a.agent_hostname ASC
	`

	rows, err := r.db.QueryContext(ctx, query, logRotationModuleName)
	if err != nil {
		return nil, fmt.Errorf("failed to list log rotation configs: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var configs []LogRotationConfigWithAgent
	for rows.Next() {
		var cfg LogRotationConfigWithAgent
		var desiredJSON, appliedJSON sql.NullString
		var lastApplied sql.NullTime
		var applyStatusMessage sql.NullString
		var hostname sql.NullString

		err := rows.Scan(
			&cfg.AgentID,
			&hostname,
			&cfg.Version,
			&desiredJSON,
			&appliedJSON,
			&cfg.Status,
			&lastApplied,
			&applyStatusMessage,
			&cfg.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan log rotation config: %w", err)
		}

		if hostname.Valid {
			cfg.Hostname = hostname.String
		}

		if desiredJSON.Valid {
			if err := json.Unmarshal([]byte(desiredJSON.String), &cfg.Config); err != nil {
				logger.Warning("Failed to unmarshal desired state for %s: %v", cfg.AgentID, err)
			}
		}

		if lastApplied.Valid {
			cfg.LastAppliedAt = &lastApplied.Time
		}
		if applyStatusMessage.Valid {
			cfg.LastError = &applyStatusMessage.String
		}

		configs = append(configs, cfg)
	}

	return configs, rows.Err()
}

// GetPendingLogRotationConfigs returns all configs that need syncing
func (r *LogRotationRepository) GetPendingLogRotationConfigs(ctx context.Context) ([]string, error) {
	query := `
		SELECT agent_id FROM agent_config_modules
		WHERE module_name = $1 AND status IN ('pending', 'failed')
	`

	rows, err := r.db.QueryContext(ctx, query, logRotationModuleName)
	if err != nil {
		return nil, fmt.Errorf("failed to query pending configs: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var agentIDs []string
	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			return nil, fmt.Errorf("failed to scan agent_id: %w", err)
		}
		agentIDs = append(agentIDs, agentID)
	}

	return agentIDs, rows.Err()
}

// =============================================================================
// HELPER TYPES
// =============================================================================

// LogRotationConfigWithAgent includes agent info with the config
type LogRotationConfigWithAgent struct {
	AgentID       string                 `json:"agent_id"`
	Hostname      string                 `json:"hostname"`
	Version       int                    `json:"version"`
	Config        *LogRotationFullConfig `json:"config"`
	Status        string                 `json:"status"`
	LastAppliedAt *time.Time             `json:"last_applied_at,omitempty"`
	LastError     *string                `json:"last_error,omitempty"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// EnsureDefaultConfig creates default config if none exists
func (r *LogRotationRepository) EnsureDefaultConfig(ctx context.Context, agentID string, createdBy string) (*LogRotationFullConfig, error) {
	// Check if config exists
	existing, err := r.GetLogRotationConfig(ctx, agentID)
	if err != nil {
		return nil, err
	}

	if existing != nil {
		return existing, nil
	}

	// Create default config
	defaultConfig := DefaultLogRotationConfig()
	if err := r.CreateLogRotationConfig(ctx, agentID, defaultConfig, createdBy); err != nil {
		return nil, err
	}

	return defaultConfig, nil
}

// GetSyncStatus returns the current sync status for an agent's log rotation config
// GetStatusMessage returns the last apply message (failure reason or the
// agent's note), empty if none.
func (r *LogRotationRepository) GetStatusMessage(ctx context.Context, agentID string) (string, error) {
	var msg sql.NullString
	err := r.db.QueryRowContext(ctx, `
		SELECT apply_status_message FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2`, agentID, logRotationModuleName).Scan(&msg)
	if err == sql.ErrNoRows {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to get status message: %w", err)
	}
	return msg.String, nil
}

func (r *LogRotationRepository) GetSyncStatus(ctx context.Context, agentID string) (string, error) {
	var status string

	query := `
		SELECT status FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2
	`

	err := r.db.QueryRowContext(ctx, query, agentID, logRotationModuleName).Scan(&status)
	if err != nil {
		if err == sql.ErrNoRows {
			return "", nil
		}
		return "", fmt.Errorf("failed to get sync status: %w", err)
	}

	// Map DB status to frontend status
	switch status {
	case "applied":
		return "synced", nil
	case "pending":
		return "pending", nil
	case "failed":
		return "failed", nil
	default:
		return status, nil
	}
}
