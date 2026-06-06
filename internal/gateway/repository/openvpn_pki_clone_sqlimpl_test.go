package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOpenVPNSQL_GetOpenVPNCAForCloneRow verifies the source-CA load returns
// the stored (opaque) key blob alongside the cert.
func TestOpenVPNSQL_GetOpenVPNCAForCloneRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM openvpn_certificate_authorities WHERE id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"name", "agent_id", "ca_cert", "ca_key_encrypted", "crl"}).
			AddRow("ca", "agent-1", "CERT_PEM", "ENC_KEY_BLOB", nil))

	var name, agentID, cert, key string
	var crl interface{}
	err = NewOpenVPNSQL(db).GetOpenVPNCAForCloneRow(context.Background(), 3).
		Scan(&name, &agentID, &cert, &key, &crl)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if key != "ENC_KEY_BLOB" {
		t.Errorf("got key %q", key)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_InsertClonedOpenVPNCARow verifies the verbatim clone binds
// name/agent/key/srcID and returns the new id.
func TestOpenVPNSQL_InsertClonedOpenVPNCARow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO openvpn_certificate_authorities`).
		WithArgs("ca (twin 3)", "agent-2", "REENC_KEY", 3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(77))

	var newID int
	err = NewOpenVPNSQL(db).
		InsertClonedOpenVPNCARow(context.Background(), "ca (twin 3)", "agent-2", "REENC_KEY", 3).
		Scan(&newID)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if newID != 77 {
		t.Errorf("got %d, want 77", newID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOpenVPNSQL_RepointOpenVPNInterfaceCA verifies the ca_id repoint write.
func TestOpenVPNSQL_RepointOpenVPNInterfaceCA(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE openvpn_interfaces SET ca_id = \$1 WHERE id = \$2`).
		WithArgs(77, 9).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewOpenVPNSQL(db).RepointOpenVPNInterfaceCA(context.Background(), 77, 9); err != nil {
		t.Fatalf("RepointOpenVPNInterfaceCA: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
