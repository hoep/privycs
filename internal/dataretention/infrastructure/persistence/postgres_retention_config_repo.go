// Package persistence provides database persistence implementations.
//
// COMPLIANCE: CLAUDE.md - Clean Architecture
// - Infrastructure implements domain interfaces
// - Parameterized queries (no SQL injection)
// - Context-aware for cancellation
package persistence

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// PostgresRetentionConfigRepository implements RetentionConfigRepository.
type PostgresRetentionConfigRepository struct {
	db *sql.DB
}

// NewPostgresRetentionConfigRepository creates a new repository.
func NewPostgresRetentionConfigRepository(db *sql.DB) repositories.RetentionConfigRepository {
	return &PostgresRetentionConfigRepository{db: db}
}

// Create creates a new retention configuration.
func (r *PostgresRetentionConfigRepository) Create(ctx context.Context, config *entities.RetentionConfig) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO data_retention_config (
			preset, raw_retention_hours, one_min_retention_days,
			five_min_retention_days, hourly_retention_days, non_aggregated_retention_days,
			cleanup_enabled, cleanup_interval_hours, dry_run, enabled, updated_by, change_reason,
			estimated_size_mb, estimated_savings_percent, daily_retention_days
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		config.Preset, config.RawRetentionHours, config.OneMinRetentionDays,
		config.FiveMinRetentionDays, config.HourlyRetentionDays, config.NonAggregatedRetentionDays,
		config.CleanupEnabled, config.CleanupIntervalHours, config.DryRun, config.Enabled,
		config.UpdatedBy, config.ChangeReason, config.EstimatedSizeMB, config.EstimatedSavingsPercent,
		config.DailyRetentionDays,
	).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
}

// GetActive retrieves the active retention configuration.
func (r *PostgresRetentionConfigRepository) GetActive(ctx context.Context) (*entities.RetentionConfig, error) {
	query := `
		SELECT id, preset, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       COALESCE(daily_retention_days, 0),
		       COALESCE(non_aggregated_retention_days, 730),
		       COALESCE(cleanup_enabled, false), COALESCE(cleanup_interval_hours, 6),
		       COALESCE(dry_run, false), enabled, created_at, updated_at, updated_by,
		       COALESCE(change_reason, ''), COALESCE(estimated_size_mb, 0),
		       COALESCE(estimated_savings_percent, 0)
		FROM data_retention_config
		WHERE enabled = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	return r.scanConfig(r.db.QueryRowContext(ctx, query))
}

// GetByID retrieves a configuration by ID.
func (r *PostgresRetentionConfigRepository) GetByID(ctx context.Context, id int64) (*entities.RetentionConfig, error) {
	query := `
		SELECT id, preset, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       COALESCE(daily_retention_days, 0),
		       COALESCE(non_aggregated_retention_days, 730),
		       COALESCE(cleanup_enabled, false), COALESCE(cleanup_interval_hours, 6),
		       COALESCE(dry_run, false), enabled, created_at, updated_at, updated_by,
		       COALESCE(change_reason, ''), COALESCE(estimated_size_mb, 0),
		       COALESCE(estimated_savings_percent, 0)
		FROM data_retention_config
		WHERE id = $1
	`

	return r.scanConfig(r.db.QueryRowContext(ctx, query, id))
}

// GetByPreset retrieves configurations by preset.
func (r *PostgresRetentionConfigRepository) GetByPreset(ctx context.Context, preset entities.Preset) ([]*entities.RetentionConfig, error) {
	query := `
		SELECT id, preset, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       COALESCE(daily_retention_days, 0),
		       COALESCE(non_aggregated_retention_days, 730),
		       COALESCE(cleanup_enabled, false), COALESCE(cleanup_interval_hours, 6),
		       COALESCE(dry_run, false), enabled, created_at, updated_at, updated_by,
		       COALESCE(change_reason, ''), COALESCE(estimated_size_mb, 0),
		       COALESCE(estimated_savings_percent, 0)
		FROM data_retention_config
		WHERE preset = $1
		ORDER BY created_at DESC
	`

	return r.scanConfigs(r.db.QueryContext(ctx, query, string(preset)))
}

// Update updates an existing configuration.
func (r *PostgresRetentionConfigRepository) Update(ctx context.Context, config *entities.RetentionConfig) error {
	if err := config.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE data_retention_config
		SET preset = $1, raw_retention_hours = $2, one_min_retention_days = $3,
		    five_min_retention_days = $4, hourly_retention_days = $5,
		    cleanup_enabled = $6, cleanup_interval_hours = $7, dry_run = $8, enabled = $9,
		    updated_by = $10, change_reason = $11, estimated_size_mb = $12,
		    estimated_savings_percent = $13, daily_retention_days = $15
		WHERE id = $14
		RETURNING updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		config.Preset, config.RawRetentionHours, config.OneMinRetentionDays,
		config.FiveMinRetentionDays, config.HourlyRetentionDays, config.CleanupEnabled,
		config.CleanupIntervalHours, config.DryRun, config.Enabled, config.UpdatedBy, config.ChangeReason,
		config.EstimatedSizeMB, config.EstimatedSavingsPercent, config.ID,
		config.DailyRetentionDays,
	).Scan(&config.UpdatedAt)
}

// Delete deletes a configuration (business rule: cannot delete active).
func (r *PostgresRetentionConfigRepository) Delete(ctx context.Context, id int64) error {
	var enabled bool
	err := r.db.QueryRowContext(ctx, "SELECT enabled FROM data_retention_config WHERE id = $1", id).Scan(&enabled)
	if err != nil {
		return fmt.Errorf("config not found: %w", err)
	}

	if enabled {
		return errors.New("cannot delete active configuration")
	}

	_, err = r.db.ExecContext(ctx, "DELETE FROM data_retention_config WHERE id = $1", id)
	return err
}

// GetHistory retrieves configuration history.
func (r *PostgresRetentionConfigRepository) GetHistory(ctx context.Context, limit int) ([]*entities.RetentionConfig, error) {
	query := `
		SELECT id, preset, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       COALESCE(daily_retention_days, 0),
		       COALESCE(non_aggregated_retention_days, 730),
		       COALESCE(cleanup_enabled, false), COALESCE(cleanup_interval_hours, 6),
		       COALESCE(dry_run, false), enabled, created_at, updated_at, updated_by,
		       COALESCE(change_reason, ''), COALESCE(estimated_size_mb, 0),
		       COALESCE(estimated_savings_percent, 0)
		FROM data_retention_config
		ORDER BY created_at DESC
		LIMIT $1
	`

	return r.scanConfigs(r.db.QueryContext(ctx, query, limit))
}

// scanConfig scans a single config row.
func (r *PostgresRetentionConfigRepository) scanConfig(row *sql.Row) (*entities.RetentionConfig, error) {
	config := &entities.RetentionConfig{}
	var presetStr string

	err := row.Scan(
		&config.ID, &presetStr, &config.RawRetentionHours, &config.OneMinRetentionDays,
		&config.FiveMinRetentionDays, &config.HourlyRetentionDays, &config.DailyRetentionDays,
		&config.NonAggregatedRetentionDays,
		&config.CleanupEnabled, &config.CleanupIntervalHours, &config.DryRun, &config.Enabled,
		&config.CreatedAt, &config.UpdatedAt, &config.UpdatedBy, &config.ChangeReason,
		&config.EstimatedSizeMB, &config.EstimatedSavingsPercent,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("config not found")
		}
		return nil, err
	}

	config.Preset = entities.Preset(presetStr)
	return config, nil
}

// scanConfigs scans multiple config rows.
func (r *PostgresRetentionConfigRepository) scanConfigs(rows *sql.Rows, err error) ([]*entities.RetentionConfig, error) {
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	var configs []*entities.RetentionConfig

	for rows.Next() {
		config := &entities.RetentionConfig{}
		var presetStr string

		err := rows.Scan(
			&config.ID, &presetStr, &config.RawRetentionHours, &config.OneMinRetentionDays,
			&config.FiveMinRetentionDays, &config.HourlyRetentionDays, &config.DailyRetentionDays,
			&config.NonAggregatedRetentionDays,
			&config.CleanupEnabled, &config.CleanupIntervalHours, &config.DryRun, &config.Enabled,
			&config.CreatedAt, &config.UpdatedAt, &config.UpdatedBy, &config.ChangeReason,
			&config.EstimatedSizeMB, &config.EstimatedSavingsPercent,
		)

		if err != nil {
			return nil, err
		}

		config.Preset = entities.Preset(presetStr)
		configs = append(configs, config)
	}

	return configs, rows.Err()
}

// GetDB returns the underlying database connection.
// This is used by use cases that need direct database access for operations
// not covered by the repository interface (e.g., enabling aggregation).
func (r *PostgresRetentionConfigRepository) GetDB() *sql.DB {
	return r.db
}
