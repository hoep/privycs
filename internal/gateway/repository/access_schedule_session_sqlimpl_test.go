package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestNetworkAccessSyncSQL_GrantScheduleChanged(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	since, until := time.Now().Add(-time.Minute), time.Now()
	mock.ExpectQuery(`access_control_matrix.*user_network_access.*group_network_access`).
		WithArgs(since, until).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	changed, err := NewNetworkAccessSyncSQL(db).GrantScheduleChanged(context.Background(), since, until)
	if err != nil || !changed {
		t.Fatalf("got %v, %v; want true, nil", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestAuthSQL_SessionRecordExistsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS \(SELECT 1 FROM user_sessions WHERE session_token = \$1\)`).
		WithArgs("tok").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	var exists bool
	if err := NewAuthSQL(db).SessionRecordExistsRow(context.Background(), "tok").Scan(&exists); err != nil || !exists {
		t.Fatalf("got %v, %v; want true, nil", exists, err)
	}
}
