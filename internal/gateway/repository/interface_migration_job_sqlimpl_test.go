package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestInterfaceMigrationJobSQL_GetStatusAndTargetRow verifies the job poll
// read binds the job id and returns status + target.
func TestInterfaceMigrationJobSQL_GetStatusAndTargetRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT COALESCE\(status,''\), target_interface_id FROM interface_migration_jobs WHERE id = \$1`).
		WithArgs("job-1").
		WillReturnRows(sqlmock.NewRows([]string{"status", "target_interface_id"}).AddRow("completed", 7))

	var status string
	var targetID *int
	err = NewInterfaceMigrationJobSQL(db).GetStatusAndTargetRow(context.Background(), "job-1").Scan(&status, &targetID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if status != "completed" || targetID == nil || *targetID != 7 {
		t.Errorf("got status=%q target=%v", status, targetID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
