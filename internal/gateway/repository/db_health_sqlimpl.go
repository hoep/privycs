package repository

import (
	"context"
	"database/sql"
)

// DBHealthSQL is the production *sql.DB-backed DBHealthRepository.
type DBHealthSQL struct {
	db *sql.DB
}

// NewDBHealthSQL returns a DBHealthSQL bound to the given *sql.DB.
func NewDBHealthSQL(db *sql.DB) *DBHealthSQL {
	return &DBHealthSQL{db: db}
}

// SelectOne -- HealthChecker simple-query probe. SQL preserved verbatim.
func (r *DBHealthSQL) SelectOne(ctx context.Context) (int, error) {
	var result int
	err := r.db.QueryRowContext(ctx, "SELECT 1").Scan(&result)
	return result, err
}
