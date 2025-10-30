// Package persistence provides database persistence implementations.
package persistence

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/dataretention/domain/repositories"
)

// PostgresStorageHistoryRepository implements StorageHistoryRepository.
type PostgresStorageHistoryRepository struct {
	db *sql.DB
}

// NewPostgresStorageHistoryRepository creates a new repository.
func NewPostgresStorageHistoryRepository(db *sql.DB) repositories.StorageHistoryRepository {
	return &PostgresStorageHistoryRepository{db: db}
}

// Create creates a new storage snapshot.
func (r *PostgresStorageHistoryRepository) Create(ctx context.Context, snapshot *repositories.StorageSnapshot) error {
	query := `
		INSERT INTO data_retention_storage_history (
			snapshot_date, total_size_bytes, raw_size_bytes,
			one_min_size_bytes, five_min_size_bytes, hourly_size_bytes,
			per_table_sizes, active_preset, active_config
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (snapshot_date) DO UPDATE SET
			total_size_bytes = EXCLUDED.total_size_bytes,
			raw_size_bytes = EXCLUDED.raw_size_bytes,
			one_min_size_bytes = EXCLUDED.one_min_size_bytes,
			five_min_size_bytes = EXCLUDED.five_min_size_bytes,
			hourly_size_bytes = EXCLUDED.hourly_size_bytes,
			per_table_sizes = EXCLUDED.per_table_sizes,
			active_preset = EXCLUDED.active_preset,
			active_config = EXCLUDED.active_config
		RETURNING id, total_size_mb, created_at
	`

	perTableJSON, _ := json.Marshal(snapshot.PerTableSizes)
	activeConfigJSON, _ := json.Marshal(snapshot.ActiveConfig)

	return r.db.QueryRowContext(ctx, query,
		snapshot.SnapshotDate, snapshot.TotalSizeBytes, snapshot.RawSizeBytes,
		snapshot.OneMinSizeBytes, snapshot.FiveMinSizeBytes, snapshot.HourlySizeBytes,
		perTableJSON, snapshot.ActivePreset, activeConfigJSON,
	).Scan(&snapshot.ID, &snapshot.TotalSizeMB, &snapshot.CreatedAt)
}

// GetLatest retrieves the most recent snapshot.
func (r *PostgresStorageHistoryRepository) GetLatest(ctx context.Context) (*repositories.StorageSnapshot, error) {
	query := `
		SELECT id, snapshot_date, total_size_bytes, total_size_mb,
		       raw_size_bytes, COALESCE(one_min_size_bytes, 0),
		       COALESCE(five_min_size_bytes, 0), COALESCE(hourly_size_bytes, 0),
		       per_table_sizes, COALESCE(active_preset, ''),
		       COALESCE(active_config, '{}'), created_at
		FROM data_retention_storage_history
		ORDER BY snapshot_date DESC
		LIMIT 1
	`

	return r.scanSnapshot(r.db.QueryRowContext(ctx, query))
}

// GetByDate retrieves snapshot for a specific date.
func (r *PostgresStorageHistoryRepository) GetByDate(ctx context.Context, date time.Time) (*repositories.StorageSnapshot, error) {
	query := `
		SELECT id, snapshot_date, total_size_bytes, total_size_mb,
		       raw_size_bytes, COALESCE(one_min_size_bytes, 0),
		       COALESCE(five_min_size_bytes, 0), COALESCE(hourly_size_bytes, 0),
		       per_table_sizes, COALESCE(active_preset, ''),
		       COALESCE(active_config, '{}'), created_at
		FROM data_retention_storage_history
		WHERE snapshot_date = $1
	`

	return r.scanSnapshot(r.db.QueryRowContext(ctx, query, date.Format("2006-01-02")))
}

// GetTrend retrieves snapshots for date range.
func (r *PostgresStorageHistoryRepository) GetTrend(ctx context.Context, startDate, endDate time.Time) ([]*repositories.StorageSnapshot, error) {
	query := `
		SELECT id, snapshot_date, total_size_bytes, total_size_mb,
		       raw_size_bytes, COALESCE(one_min_size_bytes, 0),
		       COALESCE(five_min_size_bytes, 0), COALESCE(hourly_size_bytes, 0),
		       per_table_sizes, COALESCE(active_preset, ''),
		       COALESCE(active_config, '{}'), created_at
		FROM data_retention_storage_history
		WHERE snapshot_date >= $1 AND snapshot_date <= $2
		ORDER BY snapshot_date ASC
	`

	return r.scanSnapshots(r.db.QueryContext(ctx, query, startDate, endDate))
}

// GetLast30Days retrieves last 30 days of snapshots.
func (r *PostgresStorageHistoryRepository) GetLast30Days(ctx context.Context) ([]*repositories.StorageSnapshot, error) {
	return r.GetTrend(ctx, time.Now().AddDate(0, 0, -30), time.Now())
}

// scanSnapshot scans a single snapshot row.
func (r *PostgresStorageHistoryRepository) scanSnapshot(row *sql.Row) (*repositories.StorageSnapshot, error) {
	snapshot := &repositories.StorageSnapshot{}
	var perTableJSON, activeConfigJSON []byte

	err := row.Scan(
		&snapshot.ID, &snapshot.SnapshotDate, &snapshot.TotalSizeBytes,
		&snapshot.TotalSizeMB, &snapshot.RawSizeBytes, &snapshot.OneMinSizeBytes,
		&snapshot.FiveMinSizeBytes, &snapshot.HourlySizeBytes,
		&perTableJSON, &snapshot.ActivePreset, &activeConfigJSON, &snapshot.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errors.New("snapshot not found")
		}
		return nil, err
	}

	if err := json.Unmarshal(perTableJSON, &snapshot.PerTableSizes); err != nil {
		return nil, fmt.Errorf("failed to unmarshal per_table_sizes: %w", err)
	}
	if err := json.Unmarshal(activeConfigJSON, &snapshot.ActiveConfig); err != nil {
		return nil, fmt.Errorf("failed to unmarshal active_config: %w", err)
	}

	return snapshot, nil
}

// scanSnapshots scans multiple snapshot rows.
func (r *PostgresStorageHistoryRepository) scanSnapshots(rows *sql.Rows, err error) ([]*repositories.StorageSnapshot, error) {
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = rows.Close()
	}()

	var snapshots []*repositories.StorageSnapshot

	for rows.Next() {
		snapshot := &repositories.StorageSnapshot{}
		var perTableJSON, activeConfigJSON []byte

		err := rows.Scan(
			&snapshot.ID, &snapshot.SnapshotDate, &snapshot.TotalSizeBytes,
			&snapshot.TotalSizeMB, &snapshot.RawSizeBytes, &snapshot.OneMinSizeBytes,
			&snapshot.FiveMinSizeBytes, &snapshot.HourlySizeBytes,
			&perTableJSON, &snapshot.ActivePreset, &activeConfigJSON, &snapshot.CreatedAt,
		)

		if err != nil {
			return nil, err
		}

		if err := json.Unmarshal(perTableJSON, &snapshot.PerTableSizes); err != nil {
			return nil, fmt.Errorf("failed to unmarshal per_table_sizes: %w", err)
		}
		if err := json.Unmarshal(activeConfigJSON, &snapshot.ActiveConfig); err != nil {
			return nil, fmt.Errorf("failed to unmarshal active_config: %w", err)
		}

		snapshots = append(snapshots, snapshot)
	}

	return snapshots, rows.Err()
}
