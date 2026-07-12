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

// The mobile-profile projection must carry the interface's OWN public_cert_domain,
// taken from the id-joined ipsec_interfaces row (ii). ipsec_interfaces is unique on
// (agent_id, interface_name) only, and a twinned interface keeps the SOURCE's
// interface_name on the target agent -- so any by-name lookup of the cert hostname is
// ambiguous and can hand a twin the SOURCE's domain. Guard the column's presence and
// its ii. qualifier.
func TestIPSecSQL_GetMobileProfileConnectionRow_ProjectsInterfacePublicCertDomain(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)COALESCE\(ii\.public_cert_domain, ''\).+FROM ipsec_connections ic\s+JOIN ipsec_interfaces ii ON ic\.interface_id = ii\.id.+WHERE ic\.id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"public_cert_domain"}).AddRow("ipsshield1.vpn3.example.com"))

	var certDomain string
	if err := NewIPSecSQL(db).GetMobileProfileConnectionRow(context.Background(), 7).Scan(&certDomain); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if certDomain != "ipsshield1.vpn3.example.com" {
		t.Errorf("public_cert_domain = %q", certDomain)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
