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
