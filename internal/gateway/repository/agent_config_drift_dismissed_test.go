package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// A drift resolved as ignored or accepted with the same value stays
// dismissed; the next detection must not insert it again.
func TestAgentConfigDriftSQL_IsDriftDismissed(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`resolution = 'ignored' OR resolution LIKE 'accepted%'`).
		WithArgs("a1", "firewall_config", "extra", "iptables_rule", "INPUT/1", []byte(`"-A INPUT"`)).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	got, err := NewAgentConfigDriftSQL(db).IsDriftDismissed(context.Background(),
		"a1", "firewall_config", "extra", "iptables_rule", "INPUT/1", []byte(`"-A INPUT"`))
	if err != nil || !got {
		t.Fatalf("got %v, %v; want true, nil", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
