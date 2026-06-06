package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestPeerBypassNetworksSQL_ListEnabledNetworksRows verifies the enabled
// bypass-network read filters on peer + enabled and binds the peer id.
func TestPeerBypassNetworksSQL_ListEnabledNetworksRows(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`SELECT network::text\s+FROM peer_bypass_networks\s+WHERE peer_id = \$1 AND enabled = true\s+ORDER BY priority DESC, network ASC`).
		WithArgs(11).
		WillReturnRows(sqlmock.NewRows([]string{"network"}).
			AddRow("10.0.0.0/8").AddRow("192.168.0.0/16"))

	rows, err := NewPeerBypassNetworksSQL(db).ListEnabledNetworksRows(context.Background(), 11)
	if err != nil {
		t.Fatalf("ListEnabledNetworksRows: %v", err)
	}
	defer func() { _ = rows.Close() }()

	var got []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan: %v", err)
		}
		got = append(got, n)
	}
	if len(got) != 2 {
		t.Errorf("got %d rows, want 2", len(got))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
