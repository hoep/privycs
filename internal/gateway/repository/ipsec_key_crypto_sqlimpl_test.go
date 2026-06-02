package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestIPSecSQL_GetCAAgentIDRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT agent_id FROM ipsec_certificate_authorities WHERE id = \$1`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agentA"))

	var a string
	if err := NewIPSecSQL(db).GetCAAgentIDRow(context.Background(), 4).Scan(&a); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if a != "agentA" {
		t.Errorf("agent = %q", a)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListCAEncryptedKeysRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT id, agent_id, COALESCE\(ca_key_encrypted, ''\) FROM ipsec_certificate_authorities`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "ca_key_encrypted"}).AddRow(1, "agentA", "ENC"))

	rows, err := NewIPSecSQL(db).ListCAEncryptedKeysRows(context.Background())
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

func TestIPSecSQL_SetCAEncryptedKey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE ipsec_certificate_authorities SET ca_key_encrypted = \$1 WHERE id = \$2`).
		WithArgs("ENC", 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewIPSecSQL(db).SetCAEncryptedKey(context.Background(), "ENC", 7); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListCertEncryptedKeysRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_certificates c\s+JOIN ipsec_certificate_authorities ca ON c.ca_id = ca.id`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "private_key_encrypted"}).AddRow(2, "agentB", "ENC"))

	rows, err := NewIPSecSQL(db).ListCertEncryptedKeysRows(context.Background())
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

func TestIPSecSQL_GetMobileProfileConnectionRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM ipsec_connections ic\s+JOIN ipsec_interfaces ii.+WHERE ic.id = \$1`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"connection_name"}).AddRow("conn1"))

	var name string
	if err := NewIPSecSQL(db).GetMobileProfileConnectionRow(context.Background(), 5).Scan(&name); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "conn1" {
		t.Errorf("name = %q", name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
