package repository

import (
	"context"
	"database/sql/driver"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestIPSecSQL_InsertClonedConnectionRow verifies the 24-param clone insert
// returns the new connection id and passes encrypted blobs through opaquely.
// device_type and server_networks are carried explicitly so a cloned 'connect'
// enrollment connection does not silently become a 'mobile' one.
func TestIPSecSQL_InsertClonedConnectionRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	vals := []driver.Value{
		7, "twin-conn", "remote@id", "keyid", "203.0.113.5", 500,
		"", "", "tunnel", "none", "none", "clear",
		"psk", nil, "ENCRYPTED_PSK_BLOB", "eapid", "ENCRYPTED_EAP_BLOB",
		"", "", false, "user-1", "",
		"connect", "{10.0.0.0/24}",
	}
	args := make([]interface{}, len(vals))
	for i, v := range vals {
		args[i] = v
	}

	mock.ExpectQuery(`INSERT INTO ipsec_connections`).
		WithArgs(vals...).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(99))

	var newID int
	if err := NewIPSecSQL(db).InsertClonedConnectionRow(context.Background(), args...).Scan(&newID); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if newID != 99 {
		t.Errorf("got %d, want 99", newID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_CopyConnectionBypassNetworks verifies the bypass copy write.
func TestIPSecSQL_CopyConnectionBypassNetworks(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO ipsec_bypass_networks`).
		WithArgs(99, 7).
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := NewIPSecSQL(db).CopyConnectionBypassNetworks(context.Background(), 99, 7); err != nil {
		t.Fatalf("CopyConnectionBypassNetworks: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestIPSecSQL_ListConnectionSecretsRows verifies the secret-list reader for
// the cross-agent re-seal pass (blobs only -- no decryption in the repo).
func TestIPSecSQL_ListConnectionSecretsRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM ipsec_connections WHERE interface_id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id", "psk_encrypted", "eap_password_encrypted"}).
			AddRow(1, "BLOB_A", "BLOB_B"))

	rows, err := NewIPSecSQL(db).ListConnectionSecretsRows(context.Background(), 3)
	if err != nil {
		t.Fatalf("ListConnectionSecretsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
