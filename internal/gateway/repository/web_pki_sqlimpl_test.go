package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestWebPKISQL_GetWebCARow verifies the latest-CA lookup returns the row.
func TestWebPKISQL_GetWebCARow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM web_pki_ca ORDER BY id DESC LIMIT 1`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

	var id int
	if err := NewWebPKISQL(db).GetWebCARow(context.Background()).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 1 {
		t.Errorf("got %d, want 1", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWebPKISQL_IncrementCASerialRow verifies the serial bump returns the
// new value.
func TestWebPKISQL_IncrementCASerialRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`UPDATE web_pki_ca SET serial_counter = serial_counter \+ 1\s+WHERE id = \$1 RETURNING serial_counter`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"serial_counter"}).AddRow(int64(7)))

	var serial int64
	if err := NewWebPKISQL(db).IncrementCASerialRow(context.Background(), 2).Scan(&serial); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if serial != 7 {
		t.Errorf("got %d, want 7", serial)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWebPKISQL_DeleteWebCert verifies the cert delete write.
func TestWebPKISQL_DeleteWebCert(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`DELETE FROM web_pki_certificates WHERE id = \$1`).
		WithArgs(9).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWebPKISQL(db).DeleteWebCert(context.Background(), 9); err != nil {
		t.Fatalf("DeleteWebCert: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestWebPKISQL_InsertWebCertRow verifies the cert insert returns its id.
func TestWebPKISQL_InsertWebCertRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`INSERT INTO web_pki_certificates`).
		WithArgs(2, "vpn.example", "CERT", "KEY", true, "2027-01-01").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))

	var id int
	if err := NewWebPKISQL(db).InsertWebCertRow(context.Background(), 2, "vpn.example", "CERT", "KEY", true, "2027-01-01").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 55 {
		t.Errorf("got %d, want 55", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
