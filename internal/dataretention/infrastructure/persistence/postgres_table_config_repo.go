// Package persistence provides database persistence implementations.
package persistence

import (
	"context"
	"database/sql"
	"errors"

	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// PostgresTableConfigRepository implements TableConfigRepository.
type PostgresTableConfigRepository struct {
	db *sql.DB
}

// NewPostgresTableConfigRepository creates a new repository.
func NewPostgresTableConfigRepository(db *sql.DB) repositories.TableConfigRepository {
	return &PostgresTableConfigRepository{db: db}
}

// Create creates a new table configuration.
func (r *PostgresTableConfigRepository) Create(ctx context.Context, config *entities.TableConfig) error {
	query := `
		INSERT INTO data_retention_table_config (
			table_name, enabled, raw_retention_hours, one_min_retention_days,
			five_min_retention_days, hourly_retention_days,
			collection_frequency_per_min, current_size_mb, estimated_size_mb
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		config.TableName, config.Enabled, config.RawRetentionHours,
		config.OneMinRetentionDays, config.FiveMinRetentionDays,
		config.HourlyRetentionDays, config.CollectionFrequencyPerMin,
		config.CurrentSizeMB, config.EstimatedSizeMB,
	).Scan(&config.ID, &config.CreatedAt, &config.UpdatedAt)
}

// GetByTableName retrieves configuration for a specific table.
func (r *PostgresTableConfigRepository) GetByTableName(ctx context.Context, tableName entities.TableName) (*entities.TableConfig, error) {
	query := `
		SELECT id, table_name, enabled, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       collection_frequency_per_min, current_size_mb,
		       COALESCE(estimated_size_mb, 0), created_at, updated_at
		FROM data_retention_table_config
		WHERE table_name = $1
	`

	return r.scanTableConfig(r.db.QueryRowContext(ctx, query, string(tableName)))
}

// GetAll retrieves all table configurations.
func (r *PostgresTableConfigRepository) GetAll(ctx context.Context) ([]*entities.TableConfig, error) {
	query := `
		SELECT id, table_name, enabled, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       collection_frequency_per_min, current_size_mb,
		       COALESCE(estimated_size_mb, 0), created_at, updated_at
		FROM data_retention_table_config
		ORDER BY current_size_mb DESC
	`

	return r.scanTableConfigs(r.db.QueryContext(ctx, query))
}

// GetEnabled retrieves enabled table configurations.
func (r *PostgresTableConfigRepository) GetEnabled(ctx context.Context) ([]*entities.TableConfig, error) {
	query := `
		SELECT id, table_name, enabled, raw_retention_hours, one_min_retention_days,
		       five_min_retention_days, hourly_retention_days,
		       collection_frequency_per_min, current_size_mb,
		       COALESCE(estimated_size_mb, 0), created_at, updated_at
		FROM data_retention_table_config
		WHERE enabled = true
		ORDER BY current_size_mb DESC
	`

	return r.scanTableConfigs(r.db.QueryContext(ctx, query))
}

// Update updates an existing table configuration.
func (r *PostgresTableConfigRepository) Update(ctx context.Context, config *entities.TableConfig) error {
	query := `
		UPDATE data_retention_table_config
		SET enabled = $1, raw_retention_hours = $2, one_min_retention_days = $3,
		    five_min_retention_days = $4, hourly_retention_days = $5,
		    collection_frequency_per_min = $6, current_size_mb = $7, estimated_size_mb = $8
		WHERE table_name = $9
		RETURNING updated_at
	`

	return r.db.QueryRowContext(ctx, query,
		config.Enabled, config.RawRetentionHours, config.OneMinRetentionDays,
		config.FiveMinRetentionDays, config.HourlyRetentionDays,
		config.CollectionFrequencyPerMin, config.CurrentSizeMB,
		config.EstimatedSizeMB, config.TableName,
	).Scan(&config.UpdatedAt)
}

// UpdateSize updates table sizes.
func (r *PostgresTableConfigRepository) UpdateSize(ctx context.Context, tableName entities.TableName, currentMB, estimatedMB int) error {
	query := `
		UPDATE data_retention_table_config
		SET current_size_mb = $1, estimated_size_mb = $2
		WHERE table_name = $3
	`

	_, err := r.db.ExecContext(ctx, query, currentMB, estimatedMB, string(tableName))
	return err
}

// Delete deletes a table configuration.
func (r *PostgresTableConfigRepository) Delete(ctx context.Context, tableName entities.TableName) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM data_retention_table_config WHERE table_name = $1", string(tableName))
	return err
}

// scanTableConfig scans a single table config row.
func (r *PostgresTableConfigRepository) scanTableConfig(row *sql.Row) (*entities.TableConfig, error) {
	config := &entities.TableConfig{}
	var tableNameStr string

	err := row.Scan(
		&config.ID, &tableNameStr, &config.Enabled, &config.RawRetentionHours,
		&config.OneMinRetentionDays, &config.FiveMinRetentionDays,
		&config.HourlyRetentionDays, &config.CollectionFrequencyPerMin,
		&config.CurrentSizeMB, &config.EstimatedSizeMB,
		&config.CreatedAt, &config.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("table config not found")
		}
		return nil, err
	}

	config.TableName = entities.TableName(tableNameStr)
	return config, nil
}

// scanTableConfigs scans multiple table config rows.
func (r *PostgresTableConfigRepository) scanTableConfigs(rows *sql.Rows, err error) ([]*entities.TableConfig, error) {
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	var configs []*entities.TableConfig

	for rows.Next() {
		config := &entities.TableConfig{}
		var tableNameStr string

		err := rows.Scan(
			&config.ID, &tableNameStr, &config.Enabled, &config.RawRetentionHours,
			&config.OneMinRetentionDays, &config.FiveMinRetentionDays,
			&config.HourlyRetentionDays, &config.CollectionFrequencyPerMin,
			&config.CurrentSizeMB, &config.EstimatedSizeMB,
			&config.CreatedAt, &config.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		config.TableName = entities.TableName(tableNameStr)
		configs = append(configs, config)
	}

	return configs, rows.Err()
}
