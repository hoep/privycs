package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestSSLHealthSQL_ListSSLDashboardRows verifies the dashboard reader.
func TestSSLHealthSQL_ListSSLDashboardRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ssl_dashboard`).
		WillReturnRows(sqlmock.NewRows([]string{"domain"}).AddRow("example.com"))

	rows, err := NewSSLHealthSQL(db).ListSSLDashboardRows(context.Background())
	if err != nil {
		t.Fatalf("ListSSLDashboardRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSSLHealthSQL_ListSSLHealthMetricsRows verifies the allowlisted interval
// is interpolated into the INTERVAL clause and the domain is bound.
func TestSSLHealthSQL_ListSSLHealthMetricsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INTERVAL '7 days'`).
		WithArgs("example.com").
		WillReturnRows(sqlmock.NewRows([]string{"metric_name"}).AddRow("days_until_expiry"))

	rows, err := NewSSLHealthSQL(db).ListSSLHealthMetricsRows(context.Background(), "example.com", "7 days")
	if err != nil {
		t.Fatalf("ListSSLHealthMetricsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestSSLHealthSQL_InsertSSLHealthMetric verifies the 5-param metric insert.
func TestSSLHealthSQL_InsertSSLHealthMetric(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO ssl_health_metrics`).
		WithArgs(1, "days_until_expiry", 30.0, "days", "ok").
		WillReturnResult(sqlmock.NewResult(1, 1))

	err = NewSSLHealthSQL(db).InsertSSLHealthMetric(context.Background(), 1, "days_until_expiry", 30.0, "days", "ok")
	if err != nil {
		t.Fatalf("InsertSSLHealthMetric: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
