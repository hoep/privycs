package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecMetricsSQL_UpsertIPSecTrafficTimeseries verifies the 12-param
// per-connection traffic upsert.
func TestIPSecMetricsSQL_UpsertIPSecTrafficTimeseries(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO ipsec_traffic_timeseries.*ON CONFLICT \(time, agent_id, interface_name, connection_name\) DO UPDATE`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := make([]interface{}, 12)
	for i := range args {
		args[i] = i
	}
	if err := NewIPSecMetricsSQL(db).UpsertIPSecTrafficTimeseries(context.Background(), args...); err != nil {
		t.Fatalf("UpsertIPSecTrafficTimeseries: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecMetricsSQL_UpdateIPSecConnectionBytes verifies the live byte-counter
// update binds (in, out, iface, remoteID).
func TestIPSecMetricsSQL_UpdateIPSecConnectionBytes(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_connections SET\s+bytes_in = \$1,\s+bytes_out = \$2`).
		WithArgs(int64(100), int64(200), "ipsec0", "user@id").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewIPSecMetricsSQL(db).UpdateIPSecConnectionBytes(context.Background(),
		int64(100), int64(200), "ipsec0", "user@id")
	if err != nil {
		t.Fatalf("UpdateIPSecConnectionBytes: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecMetricsSQL_UpsertIPSecInterfaceMetricsTimeseries verifies the
// 9-param per-interface aggregate upsert.
func TestIPSecMetricsSQL_UpsertIPSecInterfaceMetricsTimeseries(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO ipsec_interface_metrics_timeseries.*ON CONFLICT \(time, agent_id, interface_name\) DO UPDATE`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	args := make([]interface{}, 9)
	for i := range args {
		args[i] = i
	}
	if err := NewIPSecMetricsSQL(db).UpsertIPSecInterfaceMetricsTimeseries(context.Background(), args...); err != nil {
		t.Fatalf("UpsertIPSecInterfaceMetricsTimeseries: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
