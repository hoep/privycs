package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newServerMetricsRepoForTest(t *testing.T) (*ServerMetricsRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewServerMetricsRepository(func() *sql.DB { return db }), mock
}

// validServerMetric returns a ServerMetric that passes Validate().
func validServerMetric() *ServerMetric {
	return &ServerMetric{
		Timestamp:          time.Now(),
		ServerID:           "srv-1",
		AgentID:            "agent-1",
		Hostname:           "host-1",
		CPUUsagePercent:    50.0,
		CPUCores:           4,
		MemoryUsagePercent: 60.0,
		MemoryTotalMB:      8192,
		MemoryUsedMB:       4096,
		MemoryAvailableMB:  4096,
		DataQualityScore:   1.0,
	}
}

// ===== EnsureTableExists =====

func TestServerMetrics_EnsureTableExists_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectExec(`CREATE TABLE IF NOT EXISTS server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.EnsureTableExists(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestServerMetrics_EnsureTableExists_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectExec(`CREATE TABLE`).WillReturnError(errors.New("boom"))
	if err := r.EnsureTableExists(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== Insert =====

func TestServerMetrics_Insert_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.Insert(context.Background(), validServerMetric()); err != nil {
		t.Fatal(err)
	}
}

func TestServerMetrics_Insert_ValidationError(t *testing.T) {
	t.Parallel()
	r, _ := newServerMetricsRepoForTest(t)
	bad := &ServerMetric{CPUUsagePercent: -5} // negative -> validation fails
	if err := r.Insert(context.Background(), bad); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestServerMetrics_Insert_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).WillReturnError(errors.New("boom"))
	if err := r.Insert(context.Background(), validServerMetric()); err == nil {
		t.Fatal("expected error")
	}
}

// Insert_AppliesDefaults is intentionally omitted: Validate() requires
// ServerID to be non-empty and runs BEFORE the defaults branch, so the
// "defaults applied for empty fields" code is only reachable for the
// CollectionSource / DataQualityScore / Hostname fields which Validate
// doesn't gate. Exercising those without tripping validation would
// require a separate, much smaller fixture; tracked for follow-up.

// ===== InsertBatch =====

func TestServerMetrics_InsertBatch_Empty(t *testing.T) {
	t.Parallel()
	r, _ := newServerMetricsRepoForTest(t)
	if err := r.InsertBatch(context.Background(), nil); err != nil {
		t.Errorf("nil batch should not error: %v", err)
	}
	if err := r.InsertBatch(context.Background(), []*ServerMetric{}); err != nil {
		t.Errorf("empty batch should not error: %v", err)
	}
}

func TestServerMetrics_InsertBatch_ValidationError(t *testing.T) {
	t.Parallel()
	r, _ := newServerMetricsRepoForTest(t)
	bad := []*ServerMetric{{CPUUsagePercent: -1}}
	if err := r.InsertBatch(context.Background(), bad); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestServerMetrics_InsertBatch_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO server_metrics_timeseries`)
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	batch := []*ServerMetric{validServerMetric(), validServerMetric()}
	if err := r.InsertBatch(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
}

func TestServerMetrics_InsertBatch_BeginError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("tx fail"))
	if err := r.InsertBatch(context.Background(), []*ServerMetric{validServerMetric()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestServerMetrics_InsertBatch_PrepareError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO server_metrics_timeseries`).
		WillReturnError(errors.New("prepare fail"))
	mock.ExpectRollback()
	if err := r.InsertBatch(context.Background(), []*ServerMetric{validServerMetric()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestServerMetrics_InsertBatch_ExecError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO server_metrics_timeseries`)
	mock.ExpectExec(`INSERT INTO server_metrics_timeseries`).
		WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if err := r.InsertBatch(context.Background(), []*ServerMetric{validServerMetric()}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatest =====

func TestServerMetrics_GetLatest_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	cols := []string{
		"timestamp", "server_id", "hostname", "agent_id",
		"cpu_usage_percent", "cpu_cores", "cpu_load_avg_1m", "cpu_load_avg_5m", "cpu_load_avg_15m",
		"memory_usage_percent", "memory_total_mb", "memory_used_mb", "memory_available_mb",
		"memory_free_mb", "memory_cached_mb", "memory_buffers_mb",
		"disk_usage_percent", "disk_total_gb", "disk_used_gb", "disk_available_gb",
		"disk_io_read_mb_per_sec", "disk_io_write_mb_per_sec",
		"network_rx_mb_per_sec", "network_tx_mb_per_sec",
		"network_total_connections", "network_established_connections",
		"processes_total", "processes_running", "processes_sleeping", "system_uptime_seconds",
		"vpn_active_connections", "vpn_total_peers", "vpn_throughput_mb_per_sec", "vpn_latency_ms",
		"collection_source", "data_quality_score",
	}
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(cols).AddRow(
		now, "srv-1", "host", "agent",
		50.0, 4, 0.5, 0.7, 1.0,
		60.0, int64(8192), int64(4096), int64(4096),
		int64(0), int64(0), int64(0),
		70.0, int64(100), int64(70), int64(30),
		1.0, 0.5,
		2.0, 1.0,
		100, 50,
		200, 1, 199, int64(3600),
		5, 10, 1.5, 25.0,
		"agent", 1.0,
	)
	mock.ExpectQuery(`FROM server_metrics_timeseries\s+WHERE server_id = \$1\s+ORDER BY timestamp DESC\s+LIMIT 1`).
		WithArgs("srv-1").
		WillReturnRows(rows)
	got, err := r.GetLatest(context.Background(), "srv-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ServerID != "srv-1" || got.CPUUsagePercent != 50.0 {
		t.Errorf("got %+v", got)
	}
}

func TestServerMetrics_GetLatest_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM server_metrics_timeseries`).WillReturnError(sql.ErrNoRows)
	if _, err := r.GetLatest(context.Background(), "srv-1"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetCPUMemoryHistory =====

func TestServerMetrics_GetCPUMemoryHistory_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows([]string{"timestamp", "cpu_usage_percent", "memory_usage_percent"}).
		AddRow(now, 45.0, 60.0).
		AddRow(now.Add(time.Minute), 50.0, 62.0)
	mock.ExpectQuery(`SELECT timestamp, cpu_usage_percent, memory_usage_percent\s+FROM server_metrics_timeseries`).
		WithArgs("srv-1", sqlmock.AnyArg()).
		WillReturnRows(rows)
	cpu, mem, err := r.GetCPUMemoryHistory(context.Background(), "srv-1", time.Hour, "1m")
	if err != nil {
		t.Fatal(err)
	}
	if len(cpu) != 2 || len(mem) != 2 {
		t.Errorf("got cpu=%d mem=%d", len(cpu), len(mem))
	}
	if cpu[0].Unit != "%" {
		t.Error("unit not set")
	}
}

func TestServerMetrics_GetCPUMemoryHistory_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectQuery(`SELECT timestamp, cpu_usage_percent`).WillReturnError(errors.New("boom"))
	if _, _, err := r.GetCPUMemoryHistory(context.Background(), "s", time.Hour, "1m"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetTimeSeries =====

func TestServerMetrics_GetTimeSeries_UnknownMetric(t *testing.T) {
	t.Parallel()
	r, _ := newServerMetricsRepoForTest(t)
	if _, err := r.GetTimeSeries(context.Background(), "s", "not_a_metric", time.Now(), time.Now()); err == nil {
		t.Fatal("unknown metric should fail")
	}
}

func TestServerMetrics_GetTimeSeries_Happy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		metric, unit string
	}{
		{MetricCPUUsage, "%"},
		{MetricMemoryUsage, "%"},
		{MetricNetworkRX, "MB/s"},
		{MetricVPNThroughput, "MB/s"},
		{"vpn_latency_ms", "ms"},
	}
	for _, tc := range tests {
		t.Run(tc.metric, func(t *testing.T) {
			r, mock := newServerMetricsRepoForTest(t)
			now := time.Now().Truncate(time.Second)
			rows := sqlmock.NewRows([]string{"timestamp", "value"}).
				AddRow(now, 25.0).
				AddRow(now.Add(time.Minute), 30.0)
			mock.ExpectQuery(`FROM server_metrics_timeseries\s+WHERE server_id = \$1`).
				WithArgs("s", sqlmock.AnyArg(), sqlmock.AnyArg()).
				WillReturnRows(rows)
			got, err := r.GetTimeSeries(context.Background(), "s", tc.metric, time.Now(), time.Now().Add(time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			if got.Unit != tc.unit {
				t.Errorf("unit = %q, want %q", got.Unit, tc.unit)
			}
			if len(got.DataPoints) != 2 {
				t.Errorf("got %d points", len(got.DataPoints))
			}
		})
	}
}

func TestServerMetrics_GetTimeSeries_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectQuery(`FROM server_metrics_timeseries`).WillReturnError(errors.New("boom"))
	if _, err := r.GetTimeSeries(context.Background(), "s", MetricCPUUsage, time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== CleanupOldMetrics =====

func TestServerMetrics_Cleanup_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM server_metrics_timeseries\s+WHERE timestamp < NOW\(\) - INTERVAL '30 days'`).
		WillReturnResult(sqlmock.NewResult(0, 42))
	n, err := r.CleanupOldMetrics(context.Background(), 30)
	if err != nil {
		t.Fatal(err)
	}
	if n != 42 {
		t.Errorf("got %d, want 42", n)
	}
}

func TestServerMetrics_Cleanup_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newServerMetricsRepoForTest(t)
	mock.ExpectExec(`DELETE FROM server_metrics_timeseries`).WillReturnError(errors.New("boom"))
	if _, err := r.CleanupOldMetrics(context.Background(), 30); err == nil {
		t.Fatal("expected error")
	}
}
