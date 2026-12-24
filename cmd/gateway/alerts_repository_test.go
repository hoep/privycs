package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newAlertsRepoForTest(t *testing.T) (*AlertsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewAlertsRepository(func() *sql.DB { return db }), mock
}

// ===== CreateAlert =====

func TestAlertsRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO system_alerts_history`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at"}).AddRow(42, now))
	a := &SystemAlert{
		AlertID:   "alert-1",
		AlertType: "cpu",
		Severity:  SeverityWarning,
		Category:  "system",
		Title:     "High CPU",
		Message:   "CPU > 80%",
	}
	if err := r.CreateAlert(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if a.ID != 42 {
		t.Errorf("ID not set: %d", a.ID)
	}
}

func TestAlertsRepo_Create_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO system_alerts_history`).
		WillReturnError(errors.New("boom"))
	if err := r.CreateAlert(context.Background(), &SystemAlert{AlertID: "x"}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== AcknowledgeAlert =====

func TestAlertsRepo_Acknowledge_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`UPDATE system_alerts_history\s+SET acknowledged_at`).
		WithArgs("alert-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.AcknowledgeAlert(context.Background(), "alert-1", "alice"); err != nil {
		t.Fatal(err)
	}
}

func TestAlertsRepo_Acknowledge_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`UPDATE system_alerts_history`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.AcknowledgeAlert(context.Background(), "x", "u"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestAlertsRepo_Acknowledge_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`UPDATE system_alerts_history`).WillReturnError(errors.New("boom"))
	if err := r.AcknowledgeAlert(context.Background(), "x", "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ResolveAlert =====

func TestAlertsRepo_Resolve_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`UPDATE system_alerts_history\s+SET\s+resolved = TRUE`).
		WithArgs("alert-1", "manual", "alice").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.ResolveAlert(context.Background(), "alert-1", "manual", "alice"); err != nil {
		t.Fatal(err)
	}
}

func TestAlertsRepo_Resolve_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`UPDATE system_alerts_history`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.ResolveAlert(context.Background(), "x", "m", "u"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestAlertsRepo_Resolve_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`UPDATE system_alerts_history`).WillReturnError(errors.New("boom"))
	if err := r.ResolveAlert(context.Background(), "x", "m", "u"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetActiveAlerts =====

func TestAlertsRepo_GetActive_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	cols := []string{
		"id", "alert_id", "alert_type", "severity", "category", "title", "message",
		"metric_value", "threshold_value", "created_at", "acknowledged_at",
		"server_id", "agent_id", "hostname", "actions_available", "metadata",
	}
	rows := sqlmock.NewRows(cols).
		AddRow(1, "a-1", "cpu", "critical", "system", "T", "M", nil, nil, time.Now(), nil, nil, nil, nil, []byte(`{}`), []byte(`{}`))
	mock.ExpectQuery(`FROM system_alerts_history\s+WHERE resolved = FALSE`).
		WillReturnRows(rows)
	got, err := r.GetActiveAlerts(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].AlertID != "a-1" {
		t.Errorf("got %+v", got)
	}
}

func TestAlertsRepo_GetActive_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`FROM system_alerts_history`).WillReturnError(errors.New("boom"))
	if _, err := r.GetActiveAlerts(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetAlertHistory =====

func TestAlertsRepo_GetHistory_NoFilters(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	cols := []string{
		"id", "alert_id", "alert_type", "severity", "category", "title", "message",
		"metric_value", "threshold_value", "created_at", "acknowledged_at",
		"resolved_at", "resolved", "resolution_method", "resolved_by",
		"server_id", "agent_id", "hostname", "actions_available", "actions_taken", "metadata",
	}
	mock.ExpectQuery(`FROM system_alerts_history\s+WHERE created_at > CURRENT_TIMESTAMP - INTERVAL '24 hours'`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(1, "a", "t", "info", "c", "T", "M", nil, nil, time.Now(),
				nil, nil, false, nil, nil, nil, nil, nil, []byte(`{}`), []byte(`{}`), []byte(`{}`)))
	got, err := r.GetAlertHistory(context.Background(), 24, "", "", 100, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestAlertsRepo_GetHistory_BothFilters(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	cols := []string{
		"id", "alert_id", "alert_type", "severity", "category", "title", "message",
		"metric_value", "threshold_value", "created_at", "acknowledged_at",
		"resolved_at", "resolved", "resolution_method", "resolved_by",
		"server_id", "agent_id", "hostname", "actions_available", "actions_taken", "metadata",
	}
	mock.ExpectQuery(`AND category = \$1\s+AND severity = \$2`).
		WithArgs("system", "critical", 100, 0).
		WillReturnRows(sqlmock.NewRows(cols))
	if _, err := r.GetAlertHistory(context.Background(), 12, "system", "critical", 100, 0); err != nil {
		t.Fatal(err)
	}
}

func TestAlertsRepo_GetHistory_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`FROM system_alerts_history`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAlertHistory(context.Background(), 1, "", "", 100, 0); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetAlertStatistics =====

func TestAlertsRepo_GetStatistics_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`FROM alert_statistics`).
		WillReturnRows(sqlmock.NewRows([]string{
			"last_24h", "last_hour", "active_critical", "active_warning",
			"resolved_24h", "total_alerts", "active_alerts",
		}).AddRow(100, 10, 2, 5, 90, 200, 7))
	got, err := r.GetAlertStatistics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Last24h != 100 || got.ActiveAlerts != 7 {
		t.Errorf("got %+v", got)
	}
}

func TestAlertsRepo_GetStatistics_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`FROM alert_statistics`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAlertStatistics(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== AutoResolveOldAlerts =====

func TestAlertsRepo_AutoResolveOldAlerts_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`SELECT auto_resolve_old_alerts`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.AutoResolveOldAlerts(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestAlertsRepo_AutoResolveOldAlerts_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectExec(`auto_resolve_old_alerts`).WillReturnError(errors.New("boom"))
	if err := r.AutoResolveOldAlerts(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== CheckAlertCooldown =====

func TestAlertsRepo_CheckCooldown_InCooldown(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)\s+FROM system_alerts_history\s+WHERE alert_type = \$1`).
		WithArgs("cpu", nil).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	in, err := r.CheckAlertCooldown(context.Background(), "cpu", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !in {
		t.Error("expected in cooldown")
	}
}

func TestAlertsRepo_CheckCooldown_NotInCooldown(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).
		WithArgs("cpu", nil).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(0))
	in, err := r.CheckAlertCooldown(context.Background(), "cpu", nil)
	if err != nil {
		t.Fatal(err)
	}
	if in {
		t.Error("expected NOT in cooldown")
	}
}

func TestAlertsRepo_CheckCooldown_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newAlertsRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if _, err := r.CheckAlertCooldown(context.Background(), "x", nil); err == nil {
		t.Fatal("expected error")
	}
}
