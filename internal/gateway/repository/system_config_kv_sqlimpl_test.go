package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSystemConfigKVSQL_GetValueRow verifies the key-value read binds the key.
func TestSystemConfigKVSQL_GetValueRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT value FROM system_config WHERE key = \$1`).
		WithArgs("auto_update").
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow(`{"x":1}`))

	var v sql.NullString
	if err := NewSystemConfigKVSQL(db).GetValueRow(context.Background(), "auto_update").Scan(&v); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !v.Valid || v.String != `{"x":1}` {
		t.Errorf("got %q", v.String)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSystemConfigKVSQL_UpsertValue verifies the key-value upsert binds key and
// value.
func TestSystemConfigKVSQL_UpsertValue(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO system_config \(key, value, updated_at\)\s+VALUES \(\$1, \$2, NOW\(\)\)\s+ON CONFLICT \(key\) DO UPDATE SET value = \$2`).
		WithArgs("auto_update", `{"x":1}`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewSystemConfigKVSQL(db).UpsertValue(context.Background(), "auto_update", `{"x":1}`); err != nil {
		t.Fatalf("UpsertValue: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
