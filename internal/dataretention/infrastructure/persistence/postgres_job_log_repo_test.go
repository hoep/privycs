package persistence

import (
	"context"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/dataretention/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

// jobLogColumns is the column set returned by the full job-log SELECT.
var jobLogColumns = []string{
	"id", "job_name", "job_type", "tier", "start_time", "end_time", "duration_ms",
	"status", "rows_processed", "rows_deleted", "space_freed_mb",
	"error_message", "error_code", "triggered_by", "triggered_by_user",
	"configuration_snapshot", "created_at",
}

// jobLogRow returns a faithful row for the full job-log SELECT.
func jobLogRow() []driver.Value {
	return []driver.Value{
		int64(1), "nightly", "cleanup", "raw", time.Now(), time.Now(), 1200,
		"succeeded", int64(100), int64(50), 10,
		"", "", "cron", "",
		[]byte(`{}`), time.Now(),
	}
}

func newJobLogRepo(t *testing.T) (*PostgresJobLogRepository, sqlmock.Sqlmock) {
	db, mock := testutil.NewSQLMock(t)
	return NewPostgresJobLogRepository(db).(*PostgresJobLogRepository), mock
}

func TestPostgresJobLogRepo_Create_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	tier := entities.JobTierRaw
	log := &entities.JobLog{
		JobName:               "nightly",
		JobType:               entities.JobTypeCleanup,
		Tier:                  &tier,
		Status:                entities.JobStatusRunning,
		TriggeredBy:           entities.TriggerSourceCron,
		StartTime:             time.Now(),
		ConfigurationSnapshot: map[string]interface{}{"preset": "balanced"},
	}

	mock.ExpectQuery(`INSERT INTO data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(int64(7), time.Now()))

	if err := repo.Create(context.Background(), log); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if log.ID != 7 {
		t.Fatalf("expected ID 7, got %d", log.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresJobLogRepo_Create_Error(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	log := &entities.JobLog{JobName: "x", JobType: entities.JobTypeCleanup, TriggeredBy: entities.TriggerSourceCron, StartTime: time.Now()}

	mock.ExpectQuery(`INSERT INTO data_retention_job_log`).WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), log); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresJobLogRepo_GetByID_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)

	mock.ExpectQuery(`FROM data_retention_job_log\s+WHERE id = \$1`).
		WithArgs(int64(1)).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))

	got, err := repo.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.JobName != "nightly" || got.Tier == nil || *got.Tier != entities.JobTierRaw {
		t.Fatalf("unexpected result: %+v", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresJobLogRepo_GetByID_Error(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).WillReturnError(errors.New("nope"))
	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresJobLogRepo_GetRecent_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))
	got, err := repo.GetRecent(context.Background(), 10)
	if err != nil {
		t.Fatalf("GetRecent: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("expected 1, got %d", len(got))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresJobLogRepo_GetRecent_Error(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).WillReturnError(errors.New("q"))
	if _, err := repo.GetRecent(context.Background(), 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresJobLogRepo_GetByType_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))
	if _, err := repo.GetByType(context.Background(), entities.JobTypeCleanup, 5); err != nil {
		t.Fatalf("GetByType: %v", err)
	}
}

func TestPostgresJobLogRepo_GetByStatus_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))
	if _, err := repo.GetByStatus(context.Background(), entities.JobStatusSucceeded, 5); err != nil {
		t.Fatalf("GetByStatus: %v", err)
	}
}

func TestPostgresJobLogRepo_GetByTimeRange_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))
	if _, err := repo.GetByTimeRange(context.Background(), time.Now().Add(-time.Hour), time.Now()); err != nil {
		t.Fatalf("GetByTimeRange: %v", err)
	}
}

func TestPostgresJobLogRepo_GetFailedJobs_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))
	if _, err := repo.GetFailedJobs(context.Background(), time.Now().Add(-time.Hour), 5); err != nil {
		t.Fatalf("GetFailedJobs: %v", err)
	}
}

func TestPostgresJobLogRepo_GetRunningJobs_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).
		WillReturnRows(sqlmock.NewRows(jobLogColumns).AddRow(jobLogRow()...))
	if _, err := repo.GetRunningJobs(context.Background()); err != nil {
		t.Fatalf("GetRunningJobs: %v", err)
	}
}

func TestPostgresJobLogRepo_GetRunningJobs_Error(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`FROM data_retention_job_log`).WillReturnError(errors.New("x"))
	if _, err := repo.GetRunningJobs(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresJobLogRepo_Update_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	end := time.Now()
	dur := 500
	log := &entities.JobLog{
		ID:      9,
		Status:  entities.JobStatusSucceeded,
		EndTime: &end,
		Metrics: entities.JobExecutionMetrics{DurationMS: &dur, RowsProcessed: 1, RowsDeleted: 1, SpaceFreedMB: 1},
	}
	mock.ExpectExec(`UPDATE data_retention_job_log`).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.Update(context.Background(), log); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPostgresJobLogRepo_Update_Error(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	log := &entities.JobLog{ID: 9}
	mock.ExpectExec(`UPDATE data_retention_job_log`).WillReturnError(errors.New("fail"))
	if err := repo.Update(context.Background(), log); err == nil {
		t.Fatal("expected error")
	}
}

func TestPostgresJobLogRepo_GetSuccessRate_Success(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`success_rate`).
		WillReturnRows(sqlmock.NewRows([]string{"success_rate"}).AddRow(95.5))
	rate, err := repo.GetSuccessRate(context.Background(), entities.JobTypeCleanup, time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("GetSuccessRate: %v", err)
	}
	if rate != 95.5 {
		t.Fatalf("expected 95.5, got %v", rate)
	}
}

func TestPostgresJobLogRepo_GetSuccessRate_Null(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`success_rate`).
		WillReturnRows(sqlmock.NewRows([]string{"success_rate"}).AddRow(nil))
	rate, err := repo.GetSuccessRate(context.Background(), entities.JobTypeCleanup, time.Now())
	if err != nil {
		t.Fatalf("GetSuccessRate: %v", err)
	}
	if rate != 0 {
		t.Fatalf("expected 0 for null, got %v", rate)
	}
}

func TestPostgresJobLogRepo_GetSuccessRate_Error(t *testing.T) {
	repo, mock := newJobLogRepo(t)
	mock.ExpectQuery(`success_rate`).WillReturnError(errors.New("x"))
	if _, err := repo.GetSuccessRate(context.Background(), entities.JobTypeCleanup, time.Now()); err == nil {
		t.Fatal("expected error")
	}
}
