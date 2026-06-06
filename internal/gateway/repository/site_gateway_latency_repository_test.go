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

func newLatencyRepoForTest(t *testing.T) (*SiteGatewayLatencyRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewSiteGatewayLatencyRepository(func() *sql.DB { return db }), mock
}

func validLatency() *SiteGatewayLatency {
	return &SiteGatewayLatency{
		Timestamp: time.Now(), AgentID: "agent-1", GatewayID: "gw-1", Hostname: "gw",
		LatencyMS: 25.5, PacketsSent: 10, PacketsReceived: 10,
		MeasurementType: "ping", MeasurementDurationMS: 100, MeasurementSuccess: true,
		Protocol: "icmp",
	}
}

// ===== Insert =====

func TestLatencyRepo_Insert_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectExec(`INSERT INTO site_gateway_latency`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	if err := r.Insert(context.Background(), validLatency()); err != nil {
		t.Fatal(err)
	}
}

func TestLatencyRepo_Insert_ValidationError(t *testing.T) {
	t.Parallel()
	r, _ := newLatencyRepoForTest(t)
	if err := r.Insert(context.Background(), &SiteGatewayLatency{}); err == nil {
		t.Fatal("empty struct should fail validation")
	}
}

func TestLatencyRepo_Insert_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectExec(`INSERT INTO site_gateway_latency`).WillReturnError(errors.New("boom"))
	if err := r.Insert(context.Background(), validLatency()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== InsertBatch =====

func TestLatencyRepo_InsertBatch_Empty(t *testing.T) {
	t.Parallel()
	r, _ := newLatencyRepoForTest(t)
	if err := r.InsertBatch(context.Background(), nil); err != nil {
		t.Errorf("nil batch should not err: %v", err)
	}
	if err := r.InsertBatch(context.Background(), []*SiteGatewayLatency{}); err != nil {
		t.Errorf("empty batch should not err: %v", err)
	}
}

func TestLatencyRepo_InsertBatch_ValidationError(t *testing.T) {
	t.Parallel()
	r, _ := newLatencyRepoForTest(t)
	if err := r.InsertBatch(context.Background(), []*SiteGatewayLatency{{}}); err == nil {
		t.Fatal("invalid entry should fail")
	}
}

func TestLatencyRepo_InsertBatch_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO site_gateway_latency`)
	mock.ExpectExec(`INSERT INTO site_gateway_latency`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectExec(`INSERT INTO site_gateway_latency`).
		WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()
	if err := r.InsertBatch(context.Background(), []*SiteGatewayLatency{validLatency(), validLatency()}); err != nil {
		t.Fatal(err)
	}
}

func TestLatencyRepo_InsertBatch_BeginError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectBegin().WillReturnError(errors.New("tx failed"))
	if err := r.InsertBatch(context.Background(), []*SiteGatewayLatency{validLatency()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestLatencyRepo_InsertBatch_PrepareError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO site_gateway_latency`).WillReturnError(errors.New("prepare"))
	mock.ExpectRollback()
	if err := r.InsertBatch(context.Background(), []*SiteGatewayLatency{validLatency()}); err == nil {
		t.Fatal("expected error")
	}
}

func TestLatencyRepo_InsertBatch_ExecError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectBegin()
	mock.ExpectPrepare(`INSERT INTO site_gateway_latency`)
	mock.ExpectExec(`INSERT INTO site_gateway_latency`).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if err := r.InsertBatch(context.Background(), []*SiteGatewayLatency{validLatency()}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatestByAgentAndServer =====

var latencyCols = []string{
	"timestamp", "agent_id", "gateway_id", "hostname",
	"latency_ms", "min_latency_ms", "max_latency_ms", "avg_latency_ms", "jitter_ms",
	"packet_loss_percent", "packets_sent", "packets_received",
	"measurement_type", "measurement_duration_ms", "measurement_success",
	"error_message", "gateway_endpoint", "protocol",
}

func TestLatencyRepo_GetLatest_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM site_gateway_latency\s+WHERE agent_id = \$1 AND gateway_id = \$2`).
		WithArgs("a", "g").
		WillReturnRows(sqlmock.NewRows(latencyCols).AddRow(
			now, "a", "g", "host", 25.0, 20.0, 30.0, 25.0, 1.0,
			0.0, 10, 10, "ping", 100, true, "", "", "icmp",
		))
	got, err := r.GetLatestByAgentAndServer(context.Background(), "a", "g")
	if err != nil {
		t.Fatal(err)
	}
	if got.LatencyMS != 25.0 {
		t.Errorf("got %+v", got)
	}
}

func TestLatencyRepo_GetLatest_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectQuery(`FROM site_gateway_latency`).WillReturnError(sql.ErrNoRows)
	got, err := r.GetLatestByAgentAndServer(context.Background(), "a", "g")
	if err != nil {
		t.Errorf("not-found swallowed: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestLatencyRepo_GetLatest_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectQuery(`FROM site_gateway_latency`).WillReturnError(errors.New("boom"))
	if _, err := r.GetLatestByAgentAndServer(context.Background(), "a", "g"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatestByAgent =====

func TestLatencyRepo_GetLatestByAgent_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	now := time.Now()
	cols := []string{"gateway_id", "hostname", "last_update", "latency_ms",
		"avg_latency_ms", "jitter_ms", "packet_loss_percent", "measurement_count"}
	mock.ExpectQuery(`SELECT DISTINCT ON \(gateway_id\)`).
		WithArgs("a").
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow("g1", "h1", now, 25.0, 25.0, 1.0, 0.0, 1).
			AddRow("g2", "h2", now, 50.0, 50.0, 2.0, 0.5, 1))
	got, err := r.GetLatestByAgent(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d", len(got))
	}
	if got[0].Quality == "" {
		t.Error("Quality not set")
	}
}

func TestLatencyRepo_GetLatestByAgent_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectQuery(`DISTINCT ON`).WillReturnError(errors.New("boom"))
	if _, err := r.GetLatestByAgent(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetLatencyHistory =====

func TestLatencyRepo_GetLatencyHistory_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`SELECT\s+timestamp,\s+latency_ms,\s+packet_loss_percent\s+FROM site_gateway_latency`).
		WithArgs("a", "g", sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnRows(sqlmock.NewRows([]string{"timestamp", "latency_ms", "packet_loss_percent"}).
			AddRow(now, 25.0, 0.0).
			AddRow(now.Add(time.Minute), 30.0, 0.1))
	mock.ExpectQuery(`SELECT hostname FROM site_gateway_latency`).
		WithArgs("a", "g").
		WillReturnRows(sqlmock.NewRows([]string{"hostname"}).AddRow("gateway-1"))
	got, err := r.GetLatencyHistory(context.Background(), "a", "g", now.Add(-time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if len(got.DataPoints) != 2 {
		t.Errorf("got %d datapoints", len(got.DataPoints))
	}
	if got.MinLatency != 25.0 || got.MaxLatency != 30.0 {
		t.Errorf("min/max wrong: %+v", got)
	}
	if got.AvgLatency != 27.5 {
		t.Errorf("avg = %v, want 27.5", got.AvgLatency)
	}
	if got.Hostname != "gateway-1" {
		t.Errorf("hostname not set")
	}
}

func TestLatencyRepo_GetLatencyHistory_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectQuery(`FROM site_gateway_latency`).WillReturnError(errors.New("boom"))
	if _, err := r.GetLatencyHistory(context.Background(), "a", "g", time.Now(), time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestLatencyRepo_GetLatencyHistory_EmptyResult(t *testing.T) {
	t.Parallel()
	r, mock := newLatencyRepoForTest(t)
	mock.ExpectQuery(`SELECT\s+timestamp,\s+latency_ms`).
		WillReturnRows(sqlmock.NewRows([]string{"timestamp", "latency_ms", "packet_loss_percent"}))
	got, err := r.GetLatencyHistory(context.Background(), "a", "g", time.Now(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.DataPoints) != 0 {
		t.Errorf("expected empty")
	}
	if got.AvgLatency != 0 {
		t.Error("empty result should yield 0 avg")
	}
}

// ===== toNullFloat64 =====

func TestToNullFloat64(t *testing.T) {
	t.Parallel()
	if n := toNullFloat64(0); n.Valid {
		t.Error("zero should be NULL")
	}
	if n := toNullFloat64(25.5); !n.Valid || n.Float64 != 25.5 {
		t.Errorf("non-zero should be valid: %+v", n)
	}
}
