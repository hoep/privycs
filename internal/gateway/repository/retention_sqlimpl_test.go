package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestRetentionSQL_ListRetentionPoliciesRows verifies the policy list query
// scans into the handler's expected column order.
func TestRetentionSQL_ListRetentionPoliciesRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM data_retention_policies`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "table_name", "retention_days"}).
			AddRow(1, "metrics", 30))

	rows, err := NewRetentionSQL(db).ListRetentionPoliciesRows(context.Background())
	if err != nil {
		t.Fatalf("ListRetentionPoliciesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRetentionSQL_UpdateRetentionPolicyRow verifies the UPDATE ... RETURNING
// binds the four params and returns the audit columns.
func TestRetentionSQL_UpdateRetentionPolicyRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`UPDATE data_retention_policies`).
		WithArgs(90, true, "ninety days", "metrics").
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(7, "2026-01-01", "2026-06-01"))

	var id int
	var created, updated string
	err = NewRetentionSQL(db).
		UpdateRetentionPolicyRow(context.Background(), 90, true, "ninety days", "metrics").
		Scan(&id, &created, &updated)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got id %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRetentionSQL_GetDatabaseSizeRow verifies the database-size reader.
func TestRetentionSQL_GetDatabaseSizeRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`pg_database_size\(current_database\(\)\)`).
		WillReturnRows(sqlmock.NewRows([]string{"pretty", "bytes"}).AddRow("12 MB", int64(12582912)))

	var pretty string
	var bytes int64
	if err := NewRetentionSQL(db).GetDatabaseSizeRow(context.Background()).Scan(&pretty, &bytes); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if pretty != "12 MB" || bytes != 12582912 {
		t.Errorf("got %q/%d", pretty, bytes)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestRetentionSQL_ListRetentionComplianceRows verifies the compliance view
// reader executes.
func TestRetentionSQL_ListRetentionComplianceRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM v_retention_policy_compliance`).
		WillReturnRows(sqlmock.NewRows([]string{"table_name", "rows_to_cleanup"}).
			AddRow("metrics", int64(500)))

	rows, err := NewRetentionSQL(db).ListRetentionComplianceRows(context.Background())
	if err != nil {
		t.Fatalf("ListRetentionComplianceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
