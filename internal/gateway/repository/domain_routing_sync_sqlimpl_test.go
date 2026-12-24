package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestDomainRoutingSyncSQL_GetLearnedIPsRow verifies the learned-IPs read
// binds the group id and returns the JSON column.
func TestDomainRoutingSyncSQL_GetLearnedIPsRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`(?s)FROM domain_routing_learned_ips.*last_seen >`).
		WithArgs(5, learnedIPLifetime).
		WillReturnRows(sqlmock.NewRows([]string{"learned_ips"}).AddRow(`["1.2.3.4"]`))

	var learned sql.NullString
	err = NewDomainRoutingSyncSQL(db).GetLearnedIPsRow(context.Background(), 5).Scan(&learned)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if !learned.Valid || learned.String != `["1.2.3.4"]` {
		t.Errorf("got %q (valid=%v)", learned.String, learned.Valid)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestDomainRoutingSyncSQL_DeleteExpiredLearnedIPs(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM domain_routing_learned_ips`).WithArgs(learnedIPLifetime).WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`DELETE FROM domain_routing_learned_ips`).WillReturnError(sql.ErrConnDone)
	r := NewDomainRoutingSyncSQL(db)
	if n, err := r.DeleteExpiredLearnedIPs(context.Background()); err != nil || n != 3 {
		t.Errorf("%d %v", n, err)
	}
	if _, err := r.DeleteExpiredLearnedIPs(context.Background()); err == nil {
		t.Error("error swallowed")
	}
}
