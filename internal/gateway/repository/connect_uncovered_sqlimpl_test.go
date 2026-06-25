package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func newConnectMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// TestConnectSQL_DeleteEnrollmentToken covers happy path and exec error.
func TestConnectSQL_DeleteEnrollmentToken(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newConnectMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM connect_enrollment_tokens WHERE id = \$1`).
			WithArgs(7).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewConnectSQL(db).DeleteEnrollmentToken(context.Background(), 7); err != nil {
			t.Fatalf("DeleteEnrollmentToken: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newConnectMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM connect_enrollment_tokens`).
			WithArgs(7).
			WillReturnError(errors.New("boom"))

		if err := NewConnectSQL(db).DeleteEnrollmentToken(context.Background(), 7); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestConnectSQL_TouchClientCredentialLastUsed covers happy path and error.
func TestConnectSQL_TouchClientCredentialLastUsed(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newConnectMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE connect_client_credentials SET last_used_at = NOW`).
			WithArgs(42).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewConnectSQL(db).TouchClientCredentialLastUsed(context.Background(), 42); err != nil {
			t.Fatalf("TouchClientCredentialLastUsed: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newConnectMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE connect_client_credentials`).
			WithArgs(42).
			WillReturnError(errors.New("boom"))

		if err := NewConnectSQL(db).TouchClientCredentialLastUsed(context.Background(), 42); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestConnectEnrollmentSQL_SetPeerEnrollmentContext covers happy path and error.
func TestConnectEnrollmentSQL_SetPeerEnrollmentContext(t *testing.T) {
	args := []interface{}{"1.2.3.4", "10.0.0.0/24", 7}

	t.Run("happy", func(t *testing.T) {
		db, mock := newConnectMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE wireguard_peers\s+SET connected_ip`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewConnectEnrollmentSQL(db).SetPeerEnrollmentContext(context.Background(), args...); err != nil {
			t.Fatalf("SetPeerEnrollmentContext: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("error", func(t *testing.T) {
		db, mock := newConnectMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE wireguard_peers`).
			WillReturnError(errors.New("boom"))

		if err := NewConnectEnrollmentSQL(db).SetPeerEnrollmentContext(context.Background(), args...); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestConnectEnrollmentSQL_GetAgentIDByPeerRow verifies the peer->agent join.
func TestConnectEnrollmentSQL_GetAgentIDByPeerRow(t *testing.T) {
	db, mock := newConnectMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))

	var agentID string
	if err := NewConnectEnrollmentSQL(db).GetAgentIDByPeerRow(context.Background(), 7).Scan(&agentID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if agentID != "agent-1" {
		t.Errorf("agent_id = %q, want agent-1", agentID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestConnectEnrollmentSQL_GetAgentPublicEndpointRow verifies the endpoint read.
func TestConnectEnrollmentSQL_GetAgentPublicEndpointRow(t *testing.T) {
	db, mock := newConnectMock(t)
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM agent_configurations WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"public_fqdn", "public_ipv4"}).
			AddRow("a.example", "1.2.3.4"))

	var fqdn, ipv4 string
	err := NewConnectEnrollmentSQL(db).GetAgentPublicEndpointRow(context.Background(), "agent-1").Scan(&fqdn, &ipv4)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if fqdn != "a.example" || ipv4 != "1.2.3.4" {
		t.Errorf("got %q/%q, want a.example/1.2.3.4", fqdn, ipv4)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
