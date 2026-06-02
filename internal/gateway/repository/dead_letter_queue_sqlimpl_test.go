package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDeadLetterQueueSQL_CancelEntry verifies the cancel UPDATE binds the
// entry id and sets the cancelled status.
func TestDeadLetterQueueSQL_CancelEntry(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectExec(`UPDATE dead_letter_queue\s+SET status = 'cancelled',\s+resolved_at = NOW\(\),\s+updated_at = NOW\(\)\s+WHERE id = \$1`).
		WithArgs("11111111-2222-3333-4444-555555555555").
		WillReturnResult(sqlmock.NewResult(0, 1))

	err = NewDeadLetterQueueSQL(db).CancelEntry(context.Background(), "11111111-2222-3333-4444-555555555555")
	if err != nil {
		t.Fatalf("CancelEntry: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
