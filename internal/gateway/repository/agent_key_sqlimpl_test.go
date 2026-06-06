package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestAgentKeySQL_InsertNewAgentKey verifies the new-key insert binds the
// agent id twice ($1 and the $3 inside the version subquery).
func TestAgentKeySQL_InsertNewAgentKey(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO agent_encryption_keys`).
		WithArgs("agentA", "ENC=", "agentA").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewAgentKeySQL(db).InsertNewAgentKey(context.Background(), "agentA", "ENC="); err != nil {
		t.Fatalf("InsertNewAgentKey: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentKeySQL_GetActiveKeyEncryptedRow verifies the active-key lookup
// returns the encrypted blob.
func TestAgentKeySQL_GetActiveKeyEncryptedRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT encryption_key_encrypted\s+FROM agent_encryption_keys\s+WHERE agent_id = \$1 AND is_active = true`).
		WithArgs("agentA").
		WillReturnRows(sqlmock.NewRows([]string{"encryption_key_encrypted"}).AddRow("ENC="))

	var k string
	if err := NewAgentKeySQL(db).GetActiveKeyEncryptedRow(context.Background(), "agentA").Scan(&k); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if k != "ENC=" {
		t.Errorf("got %q, want ENC=", k)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentKeySQL_DeactivateOldKeys verifies the deactivate write.
func TestAgentKeySQL_DeactivateOldKeys(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE agent_encryption_keys\s+SET is_active = false\s+WHERE agent_id = \$1 AND is_active = true`).
		WithArgs("agentA").
		WillReturnResult(sqlmock.NewResult(0, 2))

	if err := NewAgentKeySQL(db).DeactivateOldKeys(context.Background(), "agentA"); err != nil {
		t.Fatalf("DeactivateOldKeys: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestAgentKeySQL_InsertKeyAudit verifies the audit-trail insert binds its
// four values.
func TestAgentKeySQL_InsertKeyAudit(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`INSERT INTO agent_encryption_key_audit`).
		WithArgs("agentA", "created", 0, "{}").
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := NewAgentKeySQL(db).InsertKeyAudit(context.Background(), "agentA", "created", 0, "{}"); err != nil {
		t.Fatalf("InsertKeyAudit: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
