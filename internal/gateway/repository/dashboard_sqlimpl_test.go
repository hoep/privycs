package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDashboardSQL_ListAgentGeoRows verifies the geo-map IP source query.
func TestDashboardSQL_ListAgentGeoRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id, COALESCE\(public_ipv4, ''\), COALESCE\(public_fqdn, ''\) FROM agent_configurations`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id", "public_ipv4", "public_fqdn"}).
			AddRow("agent-1", "203.0.113.5", "host.example"))

	rows, err := NewDashboardSQL(db).ListAgentGeoRows(context.Background())
	if err != nil {
		t.Fatalf("ListAgentGeoRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDashboardSQL_QueryBandwidthHistoryRows verifies the allowlist literals
// land in the SQL and the since arg binds.
func TestDashboardSQL_QueryBandwidthHistoryRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	since := time.Unix(1_700_000_000, 0)
	mock.ExpectQuery(`date_trunc\('hour', time\).*FROM network_metrics_5min\s+WHERE time > \$1`).
		WithArgs(since).
		WillReturnRows(sqlmock.NewRows([]string{"bucket", "rx", "tx"}).
			AddRow(since, int64(100), int64(200)))

	rows, err := NewDashboardSQL(db).QueryBandwidthHistoryRows(context.Background(), "hour", "network_metrics_5min", since)
	if err != nil {
		t.Fatalf("QueryBandwidthHistoryRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestDashboardSQL_ListInterfacesWithPeersRows verifies the interfaces+peers
// json_agg query hands rows back.
func TestDashboardSQL_ListInterfacesWithPeersRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM wireguard_interfaces wi.+LEFT JOIN wireguard_peers wp.+GROUP BY wi.id`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	rows, err := NewDashboardSQL(db).ListInterfacesWithPeersRows(context.Background())
	if err != nil {
		t.Fatalf("ListInterfacesWithPeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestDashboardSQL_ListActiveAgentConfigsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM agent_configurations\s+WHERE status IN \('active', 'decommissioned'\)\s+ORDER BY agent_id`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agentA"))

	rows, err := NewDashboardSQL(db).ListActiveAgentConfigsRows(context.Background())
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestDashboardSQL_GetLatestAgentHealthRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM agent_health_status\s+WHERE agent_id = \$1\s+ORDER BY time DESC\s+LIMIT 1`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"healthy"}).AddRow(3))

	var h int
	if err := NewDashboardSQL(db).GetLatestAgentHealthRow(context.Background(), "agentA").Scan(&h); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if h != 3 {
		t.Errorf("h = %d", h)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
