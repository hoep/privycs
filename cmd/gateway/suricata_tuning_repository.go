package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// Mirrors LogRotationRepository — uses agent_config_modules with
// module_name = 'suricata_tuning'.

const suricataTuningModuleName = "suricata_tuning"

// SuricataTuningRepository handles DB operations for Suricata tuning.
type SuricataTuningRepository struct {
	db *sql.DB
}

// NewSuricataTuningRepository creates a new repository.
func NewSuricataTuningRepository(db *sql.DB) *SuricataTuningRepository {
	return &SuricataTuningRepository{db: db}
}

// Get returns the desired-state config for an agent, or nil if no row exists.
func (r *SuricataTuningRepository) Get(ctx context.Context, agentID string) (*SuricataTuningConfig, error) {
	var desiredJSON []byte
	var moduleVersion int

	err := r.db.QueryRowContext(ctx, `
		SELECT desired_state, module_version
		FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2
	`, agentID, suricataTuningModuleName).Scan(&desiredJSON, &moduleVersion)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query suricata tuning config: %w", err)
	}

	var cfg SuricataTuningConfig
	if err := json.Unmarshal(desiredJSON, &cfg); err != nil {
		return nil, fmt.Errorf("failed to decode suricata tuning config: %w", err)
	}
	cfg.Version = moduleVersion
	return &cfg, nil
}

// Create inserts a fresh row at version 1, status='pending'.
func (r *SuricataTuningRepository) Create(ctx context.Context, agentID string, cfg *SuricataTuningConfig, createdBy string) error {
	cfg.UpdatedAt = time.Now()
	cfg.UpdatedBy = createdBy
	cfg.Version = 1

	payload, err := cfg.ToJSON()
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		INSERT INTO agent_config_modules (
			agent_id, module_name, module_version, desired_state, status, updated_at
		) VALUES ($1, $2, 1, $3, 'pending', NOW())
	`, agentID, suricataTuningModuleName, payload)
	if err != nil {
		return fmt.Errorf("insert suricata tuning config: %w", err)
	}

	logger.Info("Suricata tuning config created for agent %s by %s", agentID, createdBy)
	return nil
}

// Update bumps the module_version and sets status='pending'. Creates if missing.
func (r *SuricataTuningRepository) Update(ctx context.Context, agentID string, cfg *SuricataTuningConfig, updatedBy string) (int, error) {
	var currentVersion int
	err := r.db.QueryRowContext(ctx, `
		SELECT module_version FROM agent_config_modules
		WHERE agent_id = $1 AND module_name = $2
	`, agentID, suricataTuningModuleName).Scan(&currentVersion)

	if err == sql.ErrNoRows {
		if err := r.Create(ctx, agentID, cfg, updatedBy); err != nil {
			return 0, err
		}
		return 1, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get current version: %w", err)
	}

	newVersion := currentVersion + 1
	cfg.UpdatedAt = time.Now()
	cfg.UpdatedBy = updatedBy
	cfg.Version = newVersion

	payload, err := cfg.ToJSON()
	if err != nil {
		return 0, fmt.Errorf("marshal config: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		UPDATE agent_config_modules
		SET desired_state = $1, module_version = $2, status = 'pending', updated_at = NOW()
		WHERE agent_id = $3 AND module_name = $4
	`, payload, newVersion, agentID, suricataTuningModuleName)
	if err != nil {
		return 0, fmt.Errorf("update suricata tuning config: %w", err)
	}

	logger.Info("Suricata tuning config updated for agent %s (version %d) by %s", agentID, newVersion, updatedBy)
	return newVersion, nil
}

// MarkApplied records the agent's successful application.
func (r *SuricataTuningRepository) MarkApplied(ctx context.Context, agentID string, applied *SuricataTuningConfig) error {
	payload, err := applied.ToJSON()
	if err != nil {
		return fmt.Errorf("marshal applied state: %w", err)
	}

	_, err = r.db.ExecContext(ctx, `
		UPDATE agent_config_modules
		SET applied_state = $1, status = 'applied', apply_status_message = NULL, last_applied_at = NOW()
		WHERE agent_id = $2 AND module_name = $3
	`, payload, agentID, suricataTuningModuleName)
	if err != nil {
		return fmt.Errorf("mark applied: %w", err)
	}
	return nil
}

// MarkFailed records an agent-reported failure with reason.
func (r *SuricataTuningRepository) MarkFailed(ctx context.Context, agentID string, errorMsg string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE agent_config_modules
		SET status = 'failed', apply_status_message = $1, updated_at = NOW()
		WHERE agent_id = $2 AND module_name = $3
	`, errorMsg, agentID, suricataTuningModuleName)
	if err != nil {
		return fmt.Errorf("mark failed: %w", err)
	}
	logger.Warning("Suricata tuning config marked failed for agent %s: %s", agentID, errorMsg)
	return nil
}

// EnsureDefault creates a default row if none exists and returns the effective config.
func (r *SuricataTuningRepository) EnsureDefault(ctx context.Context, agentID string, createdBy string) (*SuricataTuningConfig, error) {
	existing, err := r.Get(ctx, agentID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return existing, nil
	}
	def := DefaultSuricataTuningConfig()
	if err := r.Create(ctx, agentID, def, createdBy); err != nil {
		return nil, err
	}
	return def, nil
}
