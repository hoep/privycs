//go:build integration

package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
)

// A REINDEX CONCURRENTLY that is interrupted leaves half-built indexes behind,
// for the TOAST table as well. Only those are removed: not the valid ones, and
// not an invalid index of the administrator.
func TestDropReindexLeftovers_Integration(t *testing.T) {
	_, db := newIntegrationGateway(t)
	ctx := context.Background()
	for _, q := range []string{
		`CREATE TABLE lo (id int PRIMARY KEY, v text)`,
		`CREATE INDEX lo_v ON lo (v)`,
		`CREATE INDEX lo_valid_ccnew ON lo (v)`,
		`CREATE INDEX lo_mine ON lo (v)`,
		`UPDATE pg_index SET indisvalid = false WHERE indexrelid = 'lo_mine'::regclass`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}

	// An open write makes the REINDEX wait until it is cancelled.
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`INSERT INTO lo VALUES (1, 'x')`); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := conn.ExecContext(ctx, `SET statement_timeout = '2s'`); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(ctx, `REINDEX TABLE CONCURRENTLY lo`); err == nil {
		t.Fatal("the REINDEX was not interrupted")
	}
	if _, err := conn.ExecContext(ctx, `RESET statement_timeout`); err != nil {
		t.Fatal(err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}

	count := func() (table, toast int) {
		t.Helper()
		if err := db.QueryRow(`SELECT COUNT(*) FILTER (WHERE n.nspname = 'public'), COUNT(*) FILTER (WHERE n.nspname = 'pg_toast')
			FROM pg_index i JOIN pg_class c ON c.oid = i.indexrelid JOIN pg_namespace n ON n.oid = c.relnamespace
			WHERE NOT i.indisvalid`).Scan(&table, &toast); err != nil {
			t.Fatal(err)
		}
		return table, toast
	}
	table, toast := count()
	if table < 2 || toast != 1 {
		t.Fatalf("leftovers to start from: %d and %d TOAST", table, toast)
	}
	// The first one listed is that of the TOAST table. When it cannot be
	// removed, the others still are, and the failure is reported.
	run := func(ctx context.Context, db *sql.DB, statement string) error {
		_, err := db.ExecContext(ctx, statement)
		return err
	}
	noToast := func(ctx context.Context, db *sql.DB, statement string) error {
		if strings.Contains(statement, "pg_toast.") {
			return errors.New("permission denied for schema pg_toast")
		}
		return run(ctx, db, statement)
	}
	if n, err := dropReindexLeftovers(ctx, db, noToast); err == nil || n != table-1 {
		t.Errorf("removed %d of %d, %v", n, table-1, err)
	}
	if n, err := dropReindexLeftovers(ctx, db, run); err != nil || n != toast {
		t.Errorf("removed %d of %d TOAST, %v", n, toast, err)
	}
	if table, toast = count(); table != 1 || toast != 0 {
		t.Errorf("left invalid: %d and %d TOAST, want only lo_mine", table, toast)
	}
	var valid int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pg_indexes WHERE tablename = 'lo'`).Scan(&valid); err != nil || valid != 4 {
		t.Errorf("indexes left on the table: %d, %v; want 4", valid, err)
	}
	if n, err := dropReindexLeftovers(ctx, db, run); err != nil || n != 0 {
		t.Errorf("second run: %d, %v", n, err)
	}
}
