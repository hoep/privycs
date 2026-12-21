package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"
)

func TestSiteToSiteSQL_SetLinkTuning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE site_to_site_links SET mtu = \$1, persistent_keepalive = \$2 WHERE id = \$3`).
		WithArgs(1380, 15, "l1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewSiteToSiteSQL(db).SetLinkTuning(context.Background(), "l1", 1380, 15); err != nil {
		t.Fatalf("SetLinkTuning: %v", err)
	}
	// Before the migration the columns are missing: nothing is stored, no error.
	mock.ExpectExec(`UPDATE site_to_site_links SET mtu`).WillReturnError(&pq.Error{Code: "42703"})
	if err := NewSiteToSiteSQL(db).SetLinkTuning(context.Background(), "l1", 1380, 15); err != nil {
		t.Fatalf("missing columns must be tolerated: %v", err)
	}
}

func TestSiteToSiteSQL_ListLinkTuning(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id::text, mtu, persistent_keepalive FROM site_to_site_links`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "mtu", "persistent_keepalive"}).AddRow("l1", 1380, nil))
	got, err := NewSiteToSiteSQL(db).ListLinkTuning(context.Background())
	if err != nil || got["l1"] != [2]int{1380, 0} {
		t.Fatalf("got %v, %v", got, err)
	}
	mock.ExpectQuery(`SELECT id::text, mtu`).WillReturnError(&pq.Error{Code: "42703"})
	if got, err := NewSiteToSiteSQL(db).ListLinkTuning(context.Background()); err != nil || len(got) != 0 {
		t.Fatalf("missing columns: got %v, %v", got, err)
	}
}
