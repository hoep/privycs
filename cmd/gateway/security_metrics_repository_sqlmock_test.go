package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newSecMetricsRepoForTest(t *testing.T) (*SecurityMetricsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewSecurityMetricsRepository(func() *sql.DB { return db }), mock
}

var commonMetricsCols = []string{
	"id", "timestamp", "agent_id", "source",
	"alerts_generated", "events_processed_total", "events_processed_ok",
	"events_processed_failed", "processing_success_rate",
	"memory_usage_mb", "cpu_usage_percent",
	"active_threats", "block_decisions_total",
	"collection_duration_ms", "created_at",
}

func validCommonMetrics() *SecurityMetricsCommon {
	return &SecurityMetricsCommon{
		Timestamp: time.Now(), AgentID: "agent-1", Source: "crowdsec",
		AlertsGenerated: 10, EventsProcessedTotal: 1000,
	}
}

// ===== StoreCommonMetrics =====

func TestSecMetricsRepo_StoreCommon_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectExec(`INSERT INTO security_metrics_common`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.StoreCommonMetrics(context.Background(), validCommonMetrics()); err != nil {
		t.Fatal(err)
	}
}

func TestSecMetricsRepo_StoreCommon_NilMetrics(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if err := r.StoreCommonMetrics(context.Background(), nil); err == nil {
		t.Fatal("nil should fail")
	}
}

func TestSecMetricsRepo_StoreCommon_MissingAgentID(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if err := r.StoreCommonMetrics(context.Background(), &SecurityMetricsCommon{Source: "x"}); err == nil {
		t.Fatal("missing agent should fail")
	}
}

func TestSecMetricsRepo_StoreCommon_MissingSource(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if err := r.StoreCommonMetrics(context.Background(), &SecurityMetricsCommon{AgentID: "a"}); err == nil {
		t.Fatal("missing source should fail")
	}
}

func TestSecMetricsRepo_StoreCommon_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectExec(`INSERT INTO security_metrics_common`).WillReturnError(errors.New("boom"))
	if err := r.StoreCommonMetrics(context.Background(), validCommonMetrics()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== StoreSourceSpecificMetrics =====

func TestSecMetricsRepo_StoreSourceSpecific_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectExec(`INSERT INTO security_metrics_source_specific`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	err := r.StoreSourceSpecificMetrics(context.Background(),
		time.Now(), "agent-1", "crowdsec", json.RawMessage(`{"x":1}`))
	if err != nil {
		t.Fatal(err)
	}
}

func TestSecMetricsRepo_StoreSourceSpecific_MissingAgent(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if err := r.StoreSourceSpecificMetrics(context.Background(),
		time.Now(), "", "s", json.RawMessage(`{}`)); err == nil {
		t.Fatal("missing agent should fail")
	}
}

func TestSecMetricsRepo_StoreSourceSpecific_MissingSource(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if err := r.StoreSourceSpecificMetrics(context.Background(),
		time.Now(), "a", "", json.RawMessage(`{}`)); err == nil {
		t.Fatal("missing source should fail")
	}
}

func TestSecMetricsRepo_StoreSourceSpecific_EmptyData(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if err := r.StoreSourceSpecificMetrics(context.Background(),
		time.Now(), "a", "s", nil); err == nil {
		t.Fatal("empty data should fail")
	}
}

func TestSecMetricsRepo_StoreSourceSpecific_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectExec(`INSERT INTO security_metrics_source_specific`).
		WillReturnError(errors.New("boom"))
	if err := r.StoreSourceSpecificMetrics(context.Background(),
		time.Now(), "a", "s", json.RawMessage(`{}`)); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatestCommonMetrics =====

func TestSecMetricsRepo_GetLatestCommon_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM security_metrics_common\s+WHERE agent_id = \$1\s+AND source = \$2`).
		WithArgs("a", "crowdsec").
		WillReturnRows(sqlmock.NewRows(commonMetricsCols).AddRow(
			int64(1), now, "a", "crowdsec",
			10, int64(1000), int64(900),
			int64(100), 90.0,
			50, 25.0,
			5, 50, 100, now,
		))
	got, err := r.GetLatestCommonMetrics(context.Background(), "a", "crowdsec")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.AlertsGenerated != 10 {
		t.Errorf("got %+v", got)
	}
}

func TestSecMetricsRepo_GetLatestCommon_NoSource(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM security_metrics_common\s+WHERE agent_id = \$1`).
		WithArgs("a").
		WillReturnRows(sqlmock.NewRows(commonMetricsCols).AddRow(
			int64(1), now, "a", "crowdsec",
			0, int64(0), int64(0), int64(0), 0.0, 0, 0.0, 0, 0, 0, now,
		))
	if _, err := r.GetLatestCommonMetrics(context.Background(), "a", ""); err != nil {
		t.Fatal(err)
	}
}

func TestSecMetricsRepo_GetLatestCommon_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM security_metrics_common`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetLatestCommonMetrics(context.Background(), "a", "")
	if err != nil {
		t.Errorf("not-found swallowed: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil")
	}
}

func TestSecMetricsRepo_GetLatestCommon_MissingAgent(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if _, err := r.GetLatestCommonMetrics(context.Background(), "", ""); err == nil {
		t.Fatal("missing agent should fail")
	}
}

func TestSecMetricsRepo_GetLatestCommon_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM security_metrics_common`).WillReturnError(errors.New("boom"))
	if _, err := r.GetLatestCommonMetrics(context.Background(), "a", ""); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetCommonMetricsHistory =====

func TestSecMetricsRepo_GetCommonHistory_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	from := now.Add(-time.Hour)
	mock.ExpectQuery(`FROM security_metrics_common\s+WHERE agent_id = \$1\s+AND timestamp >= \$2\s+AND timestamp <= \$3`).
		WithArgs("a", from, now).
		WillReturnRows(sqlmock.NewRows(commonMetricsCols).AddRow(
			int64(1), now, "a", "crowdsec",
			0, int64(0), int64(0), int64(0), 0.0, 0, 0.0, 0, 0, 0, now,
		))
	got, err := r.GetCommonMetricsHistory(context.Background(), "a", "", from, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestSecMetricsRepo_GetCommonHistory_WithSource(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	now := time.Now()
	mock.ExpectQuery(`AND source = \$4`).
		WithArgs("a", sqlmock.AnyArg(), sqlmock.AnyArg(), "crowdsec").
		WillReturnRows(sqlmock.NewRows(commonMetricsCols))
	if _, err := r.GetCommonMetricsHistory(context.Background(), "a", "crowdsec", now, now); err != nil {
		t.Fatal(err)
	}
}

func TestSecMetricsRepo_GetCommonHistory_MissingAgent(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if _, err := r.GetCommonMetricsHistory(context.Background(), "", "", time.Now(), time.Now()); err == nil {
		t.Fatal("missing agent should fail")
	}
}

func TestSecMetricsRepo_GetCommonHistory_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM security_metrics_common`).WillReturnError(errors.New("boom"))
	if _, err := r.GetCommonMetricsHistory(context.Background(), "a", "", time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetSourceSpecificMetrics =====

func TestSecMetricsRepo_GetSourceSpecific_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM security_metrics_source_specific\s+WHERE agent_id = \$1 AND source = \$2`).
		WithArgs("a", "crowdsec", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"id", "timestamp", "agent_id", "source", "metrics_data", "created_at"}).
			AddRow(int64(1), now, "a", "crowdsec", []byte(`{"x":1}`), now))
	got, err := r.GetSourceSpecificMetrics(context.Background(), "a", "crowdsec", time.Now(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestSecMetricsRepo_GetSourceSpecific_MissingAgent(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if _, err := r.GetSourceSpecificMetrics(context.Background(), "", "s", time.Now(), time.Now()); err == nil {
		t.Fatal("missing agent should fail")
	}
}

func TestSecMetricsRepo_GetSourceSpecific_MissingSource(t *testing.T) {
	t.Parallel()
	r, _ := newSecMetricsRepoForTest(t)
	if _, err := r.GetSourceSpecificMetrics(context.Background(), "a", "", time.Now(), time.Now()); err == nil {
		t.Fatal("missing source should fail")
	}
}

func TestSecMetricsRepo_GetSourceSpecific_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newSecMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM security_metrics_source_specific`).WillReturnError(errors.New("boom"))
	if _, err := r.GetSourceSpecificMetrics(context.Background(), "a", "s", time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}
