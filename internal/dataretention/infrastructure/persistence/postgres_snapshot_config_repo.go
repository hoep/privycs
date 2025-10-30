// Package persistence provides PostgreSQL implementations of repositories.
package persistence

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// PostgresSnapshotConfigRepository is a PostgreSQL implementation of SnapshotConfigRepository.
type PostgresSnapshotConfigRepository struct {
	db *sql.DB
}

// NewPostgresSnapshotConfigRepository creates a new PostgreSQL snapshot configuration repository.
func NewPostgresSnapshotConfigRepository(db *sql.DB) repositories.SnapshotConfigRepository {
	return &PostgresSnapshotConfigRepository{db: db}
}

// GetActive retrieves the currently active snapshot configuration.
func (r *PostgresSnapshotConfigRepository) GetActive(ctx context.Context) (*entities.SnapshotConfig, error) {
	query := `
		SELECT
			id,
			interval_minutes,
			enabled,
			created_at,
			updated_at,
			updated_by,
			COALESCE(change_reason, '') as change_reason
		FROM data_retention_snapshot_config
		WHERE enabled = true
		ORDER BY created_at DESC
		LIMIT 1
	`

	config := &entities.SnapshotConfig{}
	err := r.db.QueryRowContext(ctx, query).Scan(
		&config.ID,
		&config.IntervalMinutes,
		&config.Enabled,
		&config.CreatedAt,
		&config.UpdatedAt,
		&config.UpdatedBy,
		&config.ChangeReason,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("no active snapshot configuration found")
	}

	if err != nil {
		return nil, fmt.Errorf("failed to get active snapshot configuration: %w", err)
	}

	return config, nil
}

// Update updates the snapshot interval by creating a new configuration.
func (r *PostgresSnapshotConfigRepository) Update(ctx context.Context, config *entities.SnapshotConfig) error {
	// Validate the configuration
	if err := config.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	// Start transaction
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Disable old configuration
	_, err = tx.ExecContext(ctx, `
		UPDATE data_retention_snapshot_config
		SET enabled = false
		WHERE enabled = true
	`)
	if err != nil {
		return fmt.Errorf("failed to disable old configuration: %w", err)
	}

	// Create new configuration
	query := `
		INSERT INTO data_retention_snapshot_config (
			interval_minutes,
			enabled,
			updated_by,
			change_reason
		) VALUES ($1, true, $2, $3)
		RETURNING id, created_at, updated_at
	`

	err = tx.QueryRowContext(ctx, query,
		config.IntervalMinutes,
		config.UpdatedBy,
		config.ChangeReason,
	).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create new configuration: %w", err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// GetHistory retrieves configuration change history.
func (r *PostgresSnapshotConfigRepository) GetHistory(ctx context.Context, limit int) ([]*entities.SnapshotConfig, error) {
	query := `
		SELECT
			id,
			interval_minutes,
			enabled,
			created_at,
			updated_at,
			updated_by,
			COALESCE(change_reason, '') as change_reason
		FROM data_retention_snapshot_config
		ORDER BY created_at DESC
		LIMIT $1
	`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query configuration history: %w", err)
	}
	defer rows.Close()

	configs := make([]*entities.SnapshotConfig, 0, limit)
	for rows.Next() {
		config := &entities.SnapshotConfig{}
		err := rows.Scan(
			&config.ID,
			&config.IntervalMinutes,
			&config.Enabled,
			&config.CreatedAt,
			&config.UpdatedAt,
			&config.UpdatedBy,
			&config.ChangeReason,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan configuration: %w", err)
		}
		configs = append(configs, config)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating configuration rows: %w", err)
	}

	return configs, nil
}
