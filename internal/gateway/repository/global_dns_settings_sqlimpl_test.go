package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestGlobalDNSSettingsSQL_PropagatePortAndBindMode verifies the global->per
// agent propagation UPDATE binds port and bind_mode.
func TestGlobalDNSSettingsSQL_PropagatePortAndBindMode(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE dns_configurations SET coredns_port = \$1, bind_mode = \$2`).
		WithArgs(8053, "single").
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := NewGlobalDNSSettingsSQL(db).PropagatePortAndBindMode(context.Background(), 8053, "single"); err != nil {
		t.Fatalf("PropagatePortAndBindMode: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
