package main

import (
	"context"
	"database/sql"
	"regexp"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// UcBkScopeMockDB returns a sqlmock-backed *sql.DB using regexp query matching so
// backup-scope DB helpers can be driven without a live PostgreSQL instance.
func UcBkScopeMockDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db, mock
}

// TestUcBkScopeIsValidBackupScope covers every recognized scope plus rejects.
func TestUcBkScopeIsValidBackupScope(t *testing.T) {
	valid := []string{
		backupScopeFull, backupScopeStandard,
		backupScopeLast1w, backupScopeLast1m, backupScopeLast1y,
	}
	for _, s := range valid {
		if !isValidBackupScope(s) {
			t.Errorf("isValidBackupScope(%q) = false, want true", s)
		}
	}
	invalid := []string{"", "FULL", "last_2w", "partial", "standard ", "last1w"}
	for _, s := range invalid {
		if isValidBackupScope(s) {
			t.Errorf("isValidBackupScope(%q) = true, want false", s)
		}
	}
}

// TestUcBkScopeScopeWindowDays covers the day-window mapping for every branch.
func TestUcBkScopeScopeWindowDays(t *testing.T) {
	cases := map[string]int{
		backupScopeLast1w:   7,
		backupScopeLast1m:   30,
		backupScopeLast1y:   365,
		backupScopeFull:     0,
		backupScopeStandard: 0,
		"garbage":           0,
		"":                  0,
	}
	for scope, want := range cases {
		if got := scopeWindowDays(scope); got != want {
			t.Errorf("scopeWindowDays(%q) = %d, want %d", scope, got, want)
		}
	}
}

// TestUcBkScopeShSingleQuote covers plain and embedded-quote escaping.
func TestUcBkScopeShSingleQuote(t *testing.T) {
	cases := map[string]string{
		"":         "''",
		"plain":    "'plain'",
		"a b":      "'a b'",
		"o'brien":  `'o'\''brien'`,
		"'":        `''\'''`,
		"a'b'c":    `'a'\''b'\''c'`,
		"/tmp/x.g": "'/tmp/x.g'",
	}
	for in, want := range cases {
		if got := shSingleQuote(in); got != want {
			t.Errorf("shSingleQuote(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestUcBkScopeSafeSQLIdentRegexp documents/verifies the identifier guard used
// by the dump helpers.
func TestUcBkScopeSafeSQLIdentRegexp(t *testing.T) {
	ok := []string{"agent_logs", "metrics_1min", "a", "t123", "_x"}
	for _, s := range ok {
		if !safeSQLIdent.MatchString(s) {
			t.Errorf("safeSQLIdent should match %q", s)
		}
	}
	bad := []string{"", "Agent", "a b", "a;drop", "a-b", "públic", "a.b", "a'"}
	for _, s := range bad {
		if safeSQLIdent.MatchString(s) {
			t.Errorf("safeSQLIdent should NOT match %q", s)
		}
	}
	// Sanity: safeSQLIdent is the exact expected pattern.
	if safeSQLIdent.String() != regexp.MustCompile(`^[a-z0-9_]+$`).String() {
		t.Errorf("unexpected safeSQLIdent pattern %q", safeSQLIdent.String())
	}
}

// TestUcBkScopeDBBackupPrefixesLocal covers the local peer-auth branch, the
// name-sanitization fallback, and all host aliases treated as local.
func TestUcBkScopeDBBackupPrefixesLocal(t *testing.T) {
	for _, host := range []string{"", "localhost", "127.0.0.1", "::1", "  LOCALHOST  "} {
		cfg := DatabaseConfig{Host: host, Name: "privycs"}
		pgDump, psql, remote := dbBackupPrefixes(cfg)
		if remote {
			t.Errorf("host %q: remote = true, want false", host)
		}
		if pgDump != "sudo -u postgres pg_dump -d privycs" {
			t.Errorf("host %q: pgDump = %q", host, pgDump)
		}
		if psql != "sudo -u postgres psql -d privycs -X" {
			t.Errorf("host %q: psql = %q", host, psql)
		}
	}

	// Invalid DB name falls back to "privycs".
	cfg := DatabaseConfig{Host: "localhost", Name: "bad name;DROP"}
	pgDump, _, _ := dbBackupPrefixes(cfg)
	if !strings.HasSuffix(pgDump, "-d privycs") {
		t.Errorf("invalid name should fall back to privycs, got %q", pgDump)
	}
}

// TestUcBkScopeDBBackupPrefixesRemote covers the TCP/remote branch including the
// default-port fallback and single-quote embedding of host/username.
func TestUcBkScopeDBBackupPrefixesRemote(t *testing.T) {
	cfg := DatabaseConfig{
		Host:     "db.example.com",
		Port:     6543,
		Name:     "privycs",
		Username: "app_user",
	}
	pgDump, psql, remote := dbBackupPrefixes(cfg)
	if !remote {
		t.Fatal("remote = false, want true")
	}
	wantConn := " -h 'db.example.com' -p 6543 -U 'app_user' -d privycs"
	if pgDump != "pg_dump"+wantConn {
		t.Errorf("pgDump = %q", pgDump)
	}
	if psql != "psql"+wantConn+" -X" {
		t.Errorf("psql = %q", psql)
	}

	// Non-positive port -> default 5432.
	cfg2 := DatabaseConfig{Host: "10.0.0.9", Port: 0, Name: "privycs", Username: "u"}
	pgDump2, _, _ := dbBackupPrefixes(cfg2)
	if !strings.Contains(pgDump2, "-p 5432") {
		t.Errorf("expected default port 5432, got %q", pgDump2)
	}
}

// TestUcBkScopeConfiguredBackupScopeNilDB covers the nil-guard early return.
func TestUcBkScopeConfiguredBackupScopeNilDB(t *testing.T) {
	if got := configuredBackupScope(context.Background(), nil); got != backupScopeFull {
		t.Errorf("nil db: got %q, want %q", got, backupScopeFull)
	}
}

// TestUcBkScopeConfiguredBackupScopeValid covers reading a valid persisted scope.
func TestUcBkScopeConfiguredBackupScopeValid(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	mock.ExpectQuery("SELECT COALESCE\\(backup_db_scope").
		WillReturnRows(sqlmock.NewRows([]string{"scope"}).AddRow(backupScopeLast1m))
	if got := configuredBackupScope(context.Background(), db); got != backupScopeLast1m {
		t.Errorf("got %q, want %q", got, backupScopeLast1m)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestUcBkScopeConfiguredBackupScopeInvalidValueFallsBack covers an unrecognized
// persisted value (defaults back to full).
func TestUcBkScopeConfiguredBackupScopeInvalidValueFallsBack(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	mock.ExpectQuery("SELECT COALESCE\\(backup_db_scope").
		WillReturnRows(sqlmock.NewRows([]string{"scope"}).AddRow("not_a_scope"))
	if got := configuredBackupScope(context.Background(), db); got != backupScopeFull {
		t.Errorf("invalid persisted value: got %q, want %q", got, backupScopeFull)
	}
}

// TestUcBkScopeConfiguredBackupScopeQueryError covers the read-error fallback.
func TestUcBkScopeConfiguredBackupScopeQueryError(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	mock.ExpectQuery("SELECT COALESCE\\(backup_db_scope").
		WillReturnError(sql.ErrConnDone)
	if got := configuredBackupScope(context.Background(), db); got != backupScopeFull {
		t.Errorf("query error: got %q, want %q", got, backupScopeFull)
	}
}

// TestUcBkScopeOperationalBulkTables covers row scanning, the safeSQLIdent skip
// for a bad table name, and the ts-column reset for a bad column name.
func TestUcBkScopeOperationalBulkTables(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	rows := sqlmock.NewRows([]string{"relname", "ts_col"}).
		AddRow("agent_logs", "created_at").
		AddRow("traffic_metrics", "time").
		AddRow("no_ts_metrics", "").
		AddRow("bad name", "time").       // skipped: table not a safe ident
		AddRow("weird_metric", "Bad Col") // kept, but ts reset to ""
	mock.ExpectQuery("FROM pg_class").WillReturnRows(rows)

	got, err := operationalBulkTables(context.Background(), db)
	if err != nil {
		t.Fatalf("operationalBulkTables: %v", err)
	}
	want := []bulkTable{
		{table: "agent_logs", tsCol: "created_at"},
		{table: "traffic_metrics", tsCol: "time"},
		{table: "no_ts_metrics", tsCol: ""},
		{table: "weird_metric", tsCol: ""},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d tables (%v), want %d (%v)", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

// TestUcBkScopeOperationalBulkTablesQueryError covers the query-error branch.
func TestUcBkScopeOperationalBulkTablesQueryError(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	mock.ExpectQuery("FROM pg_class").WillReturnError(sql.ErrConnDone)
	if _, err := operationalBulkTables(context.Background(), db); err == nil {
		t.Fatal("expected error, got nil")
	}
}

// TestUcBkScopeBuildDBBackupCommandFull covers the full-scope path (no bulk
// query issued) and the invalid-scope -> full fallback.
func TestUcBkScopeBuildDBBackupCommandFull(t *testing.T) {
	db, _ := UcBkScopeMockDB(t)
	cfg := DatabaseConfig{Host: "localhost", Name: "privycs"}

	for _, scope := range []string{backupScopeFull, "unknown_scope"} {
		cmd, err := buildDBBackupCommand(context.Background(), db, cfg, scope, "/tmp/out.sql.gz")
		if err != nil {
			t.Fatalf("scope %q: %v", scope, err)
		}
		if !strings.Contains(cmd, "set -o pipefail;") {
			t.Errorf("scope %q: missing pipefail: %q", scope, cmd)
		}
		if !strings.Contains(cmd, "--format=plain --clean --if-exists") {
			t.Errorf("scope %q: missing pg_dump flags: %q", scope, cmd)
		}
		if !strings.Contains(cmd, "gzip > '/tmp/out.sql.gz'") {
			t.Errorf("scope %q: missing gzip redirect: %q", scope, cmd)
		}
		if strings.Contains(cmd, "--exclude-table-data") {
			t.Errorf("scope %q: full scope should not exclude tables: %q", scope, cmd)
		}
	}
}

// TestUcBkScopeBuildDBBackupCommandStandard covers the standard scope: bulk
// tables excluded, no windowed re-append.
func TestUcBkScopeBuildDBBackupCommandStandard(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	rows := sqlmock.NewRows([]string{"relname", "ts_col"}).
		AddRow("agent_logs", "created_at").
		AddRow("no_ts_metrics", "")
	mock.ExpectQuery("FROM pg_class").WillReturnRows(rows)

	cfg := DatabaseConfig{Host: "localhost", Name: "privycs"}
	cmd, err := buildDBBackupCommand(context.Background(), db, cfg, backupScopeStandard, "/tmp/o.gz")
	if err != nil {
		t.Fatalf("buildDBBackupCommand: %v", err)
	}
	if !strings.Contains(cmd, "--exclude-table-data='agent_logs'") {
		t.Errorf("missing agent_logs exclude: %q", cmd)
	}
	if !strings.Contains(cmd, "--exclude-table-data='no_ts_metrics'") {
		t.Errorf("missing no_ts_metrics exclude: %q", cmd)
	}
	if strings.Contains(cmd, "\\copy") || strings.Contains(cmd, "COPY public.") {
		t.Errorf("standard scope should not re-append windowed data: %q", cmd)
	}
}

// TestUcBkScopeBuildDBBackupCommandLastWindow covers a last_* scope: bulk tables
// excluded AND a windowed COPY re-append emitted only for tables with a ts col.
func TestUcBkScopeBuildDBBackupCommandLastWindow(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	rows := sqlmock.NewRows([]string{"relname", "ts_col"}).
		AddRow("agent_logs", "created_at").
		AddRow("no_ts_metrics", "")
	mock.ExpectQuery("FROM pg_class").WillReturnRows(rows)

	cfg := DatabaseConfig{Host: "localhost", Name: "privycs"}
	cmd, err := buildDBBackupCommand(context.Background(), db, cfg, backupScopeLast1w, "/tmp/o.gz")
	if err != nil {
		t.Fatalf("buildDBBackupCommand: %v", err)
	}
	// Both tables excluded from the base dump.
	if !strings.Contains(cmd, "--exclude-table-data='agent_logs'") ||
		!strings.Contains(cmd, "--exclude-table-data='no_ts_metrics'") {
		t.Errorf("missing exclude-table-data: %q", cmd)
	}
	// Windowed re-append only for the table WITH a ts column.
	if !strings.Contains(cmd, "COPY public.agent_logs FROM stdin;") {
		t.Errorf("expected windowed COPY for agent_logs: %q", cmd)
	}
	if !strings.Contains(cmd, "7 days") {
		t.Errorf("expected 7-day window interval: %q", cmd)
	}
	if !strings.Contains(cmd, "WHERE created_at > now()") {
		t.Errorf("expected ts-column predicate: %q", cmd)
	}
	if strings.Contains(cmd, "COPY public.no_ts_metrics") {
		t.Errorf("no_ts_metrics has no ts col; should not be re-appended: %q", cmd)
	}
	// Appends concatenated gzip members.
	if !strings.Contains(cmd, "gzip >> '/tmp/o.gz'") {
		t.Errorf("expected gzip append member: %q", cmd)
	}
}

// TestUcBkScopeBuildDBBackupCommandBulkQueryError covers propagation of the bulk
// query error for a non-full scope.
func TestUcBkScopeBuildDBBackupCommandBulkQueryError(t *testing.T) {
	db, mock := UcBkScopeMockDB(t)
	mock.ExpectQuery("FROM pg_class").WillReturnError(sql.ErrConnDone)
	cfg := DatabaseConfig{Host: "localhost", Name: "privycs"}
	if _, err := buildDBBackupCommand(context.Background(), db, cfg, backupScopeStandard, "/tmp/o.gz"); err == nil {
		t.Fatal("expected error from bulk query, got nil")
	}
}
