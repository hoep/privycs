package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestOpenVPNSQL_InsertTrafficTimeseries(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)INSERT INTO openvpn_traffic_timeseries.+ON CONFLICT \(time, agent_id, interface_name, common_name\) DO UPDATE`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	vals := make([]interface{}, 12)
	for i := range vals {
		vals[i] = i
	}
	if err := NewOpenVPNSQL(db).InsertTrafficTimeseries(context.Background(), vals...); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNSQL_SetClientAssignedIPv6IfEmpty(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`(?s)UPDATE openvpn_clients\s+SET assigned_ipv6 = \$1, updated_at = NOW\(\)\s+WHERE certificate_cn = \$2\s+AND \(assigned_ipv6 IS NULL OR assigned_ipv6 = ''\)`).
		WithArgs("fd00::1", "cnA").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewOpenVPNSQL(db).SetClientAssignedIPv6IfEmpty(context.Background(), "fd00::1", "cnA")
	if err != nil {
		t.Fatalf("err: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("RowsAffected = %d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
