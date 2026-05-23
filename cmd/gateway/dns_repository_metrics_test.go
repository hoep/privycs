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

// metricsColumns is the column list returned by scanSingleMetrics /
// scanMetricsList -- defined once and reused so any column-set drift in
// the production query surfaces in test compilation.
var metricsColumns = []string{
	"id", "agent_id", "queries_total", "queries_per_second",
	"cache_size", "cache_hits", "cache_misses", "cache_hit_ratio",
	"response_noerror", "response_nxdomain", "response_servfail", "response_refused",
	"upstream_requests_total", "upstream_errors", "upstream_latency_avg_ms", "upstream_latency_p95_ms",
	"query_types", "top_domains",
	"coredns_uptime_seconds", "coredns_memory_bytes", "coredns_goroutines",
	"coredns_healthy", "upstream_healthy", "recorded_at",
}

// metricsRow returns a sqlmock row populated with sensible defaults. The
// JSON-encoded columns carry valid JSON so unmarshalMetrics doesn't fail.
func metricsRow(id int, agent string) *sqlmock.Rows {
	return sqlmock.NewRows(metricsColumns).AddRow(
		id, agent, int64(100), 1.5,
		10, int64(80), int64(20), 0.8,
		int64(90), int64(5), int64(3), int64(2),
		int64(100), int64(1), 5.5, 10.5,
		[]byte(`{"A":50,"AAAA":50}`), []byte(`[{"domain":"example.com","count":10}]`),
		int64(3600), int64(1048576), 50,
		true, true, time.Now().Truncate(time.Second),
	)
}

// ===== SaveDNSMetrics =====

func TestDNSRepository_SaveDNSMetrics_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)

	mock.ExpectExec(`INSERT INTO dns_metrics`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
			sqlmock.AnyArg(), sqlmock.AnyArg(), sqlmock.AnyArg(),
		).WillReturnResult(sqlmock.NewResult(1, 1))

	metrics := &DNSMetrics{
		AgentID:      "agent-1",
		QueriesTotal: 100,
		QueryTypes:   map[string]int64{"A": 50, "AAAA": 50},
		RecordedAt:   time.Now(),
	}
	if err := r.SaveDNSMetrics(context.Background(), metrics); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("unmet: %v", err)
	}
}

func TestDNSRepository_SaveDNSMetrics_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)

	mock.ExpectExec(`INSERT INTO dns_metrics`).
		WillReturnError(errors.New("connection lost"))
	err := r.SaveDNSMetrics(context.Background(), &DNSMetrics{
		AgentID:    "x",
		RecordedAt: time.Now(),
	})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatestDNSMetrics =====

func TestDNSRepository_GetLatestDNSMetrics_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)

	mock.ExpectQuery(`FROM dns_metrics\s+WHERE agent_id = \$1\s+ORDER BY recorded_at DESC\s+LIMIT 1`).
		WithArgs("agent-1").
		WillReturnRows(metricsRow(1, "agent-1"))

	got, err := r.GetLatestDNSMetrics(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("nil result on happy path")
	}
	if got.AgentID != "agent-1" || got.ID != 1 {
		t.Errorf("mismatch: %+v", got)
	}
	if got.QueryTypes["A"] != 50 || got.QueryTypes["AAAA"] != 50 {
		t.Errorf("QueryTypes not unmarshalled: %+v", got.QueryTypes)
	}
}

func TestDNSRepository_GetLatestDNSMetrics_NoRows(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_metrics`).
		WithArgs("agent-1").
		WillReturnError(sql.ErrNoRows)
	// Production code swallows error and returns nil, nil for not-found.
	got, err := r.GetLatestDNSMetrics(context.Background(), "agent-1")
	if err != nil {
		t.Errorf("scanSingleMetrics returns nil,nil on error: got %v", err)
	}
	if got != nil {
		t.Errorf("nil expected, got %+v", got)
	}
}

// ===== GetDNSMetricsHistory =====

func TestDNSRepository_GetDNSMetricsHistory_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	since := time.Now().Add(-24 * time.Hour)
	rows := metricsRow(1, "agent-1")
	rows.AddRow(2, "agent-1", int64(200), 2.0,
		20, int64(160), int64(40), 0.8,
		int64(180), int64(10), int64(6), int64(4),
		int64(200), int64(2), 6.5, 11.5,
		[]byte(`{"A":100}`), []byte(`[]`),
		int64(3700), int64(2097152), 60,
		true, true, time.Now())
	mock.ExpectQuery(`FROM dns_metrics\s+WHERE agent_id = \$1 AND recorded_at >= \$2\s+ORDER BY recorded_at DESC\s+LIMIT \$3`).
		WithArgs("agent-1", since, 50).
		WillReturnRows(rows)

	list, err := r.GetDNSMetricsHistory(context.Background(), "agent-1", since, 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("want 2 rows, got %d", len(list))
	}
}

func TestDNSRepository_GetDNSMetricsHistory_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`FROM dns_metrics`).
		WillReturnError(errors.New("boom"))
	if _, err := r.GetDNSMetricsHistory(context.Background(), "a", time.Now(), 10); err == nil {
		t.Fatal("expected error")
	}
}

func TestDNSRepository_GetDNSMetricsHistory_BadJSON(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	// Return a row whose query_types column has invalid JSON to exercise
	// unmarshalMetrics error path.
	bad := sqlmock.NewRows(metricsColumns).AddRow(
		1, "a", int64(0), 0.0,
		0, int64(0), int64(0), 0.0,
		int64(0), int64(0), int64(0), int64(0),
		int64(0), int64(0), 0.0, 0.0,
		[]byte(`!!not json!!`), []byte(`[]`),
		int64(0), int64(0), 0, true, true, time.Now(),
	)
	mock.ExpectQuery(`FROM dns_metrics`).WillReturnRows(bad)
	if _, err := r.GetDNSMetricsHistory(context.Background(), "a", time.Now(), 1); err == nil {
		t.Fatal("expected unmarshal error to propagate")
	}
}

// ===== GetAllLatestDNSMetrics =====

func TestDNSRepository_GetAllLatestDNSMetrics_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`SELECT DISTINCT ON \(agent_id\)`).
		WillReturnRows(metricsRow(1, "agent-1"))
	list, err := r.GetAllLatestDNSMetrics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].AgentID != "agent-1" {
		t.Errorf("mismatch: %+v", list)
	}
}

func TestDNSRepository_GetAllLatestDNSMetrics_EmptyResult(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDNSRepository(db)
	mock.ExpectQuery(`SELECT DISTINCT ON`).
		WillReturnRows(sqlmock.NewRows(metricsColumns))
	list, err := r.GetAllLatestDNSMetrics(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 0 {
		t.Errorf("expected empty, got %v", list)
	}
}
