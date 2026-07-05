package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// dnsSyncSourceCols mirrors the 14 columns scanned by scanSource in the same
// order they appear in dnsSyncSourceColumns.
var dnsSyncSourceCols = []string{
	"id", "agent_id", "type", "url", "username",
	"credential_encrypted", "priority", "enabled", "sync_interval_seconds",
	"last_sync_at", "last_sync_status", "last_error",
	"created_at", "updated_at",
}

func newDNSSyncMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

func dnsSyncSourceRow() *sqlmock.Rows {
	now := time.Now()
	return sqlmock.NewRows(dnsSyncSourceCols).AddRow(
		7, "agent-1", "adguard", "https://dns.example", "admin",
		"cipher", 10, true, 300,
		now, "ok", "",
		now, now,
	)
}

// TestDNSSyncRepository_ListSources covers the happy path (one source scanned
// and fields asserted), the query-error path, and the row scan-error path.
func TestDNSSyncRepository_ListSources(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources\s+WHERE agent_id = \$1`).
			WithArgs("agent-1").
			WillReturnRows(dnsSyncSourceRow())

		sources, err := NewDNSSyncRepository(db).ListSources(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("ListSources: %v", err)
		}
		if len(sources) != 1 {
			t.Fatalf("len = %d, want 1", len(sources))
		}
		s := sources[0]
		if s.ID != 7 || s.AgentID != "agent-1" || s.Type != "adguard" {
			t.Errorf("unexpected source: %+v", s)
		}
		if !s.HasCredentials {
			t.Errorf("HasCredentials = false, want true (credential set)")
		}
		if s.LastSyncAt == nil {
			t.Errorf("LastSyncAt = nil, want non-nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewDNSSyncRepository(db).ListSources(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("scan error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		// Wrong column count forces a scan error inside scanSource.
		mock.ExpectQuery(`FROM dns_sync_sources`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))

		if _, err := NewDNSSyncRepository(db).ListSources(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected scan error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_GetSource covers happy path, not-found mapping, and a
// generic query error.
func TestDNSSyncRepository_GetSource(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources WHERE id = \$1`).
			WithArgs(7).
			WillReturnRows(dnsSyncSourceRow())

		s, err := NewDNSSyncRepository(db).GetSource(context.Background(), 7)
		if err != nil {
			t.Fatalf("GetSource: %v", err)
		}
		if s.ID != 7 || s.URL != "https://dns.example" {
			t.Errorf("unexpected source: %+v", s)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources WHERE id = \$1`).
			WithArgs(99).
			WillReturnError(sql.ErrNoRows)

		_, err := NewDNSSyncRepository(db).GetSource(context.Background(), 99)
		if err == nil || err.Error() != "not found" {
			t.Fatalf("err = %v, want \"not found\"", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources WHERE id = \$1`).
			WithArgs(7).
			WillReturnError(errors.New("boom"))

		if _, err := NewDNSSyncRepository(db).GetSource(context.Background(), 7); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_ListEnabledSources covers happy path and query error.
func TestDNSSyncRepository_ListEnabledSources(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources\s+WHERE enabled = true`).
			WillReturnRows(dnsSyncSourceRow())

		sources, err := NewDNSSyncRepository(db).ListEnabledSources(context.Background())
		if err != nil {
			t.Fatalf("ListEnabledSources: %v", err)
		}
		if len(sources) != 1 || sources[0].Enabled != true {
			t.Errorf("unexpected sources: %+v", sources)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("query error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_sync_sources\s+WHERE enabled = true`).
			WillReturnError(errors.New("boom"))

		if _, err := NewDNSSyncRepository(db).ListEnabledSources(context.Background()); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_CreateSource covers happy path and insert error.
func TestDNSSyncRepository_CreateSource(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		now := time.Now()
		mock.ExpectQuery(`INSERT INTO dns_sync_sources`).
			WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
				AddRow(42, now, now))

		in := &DNSSyncSource{AgentID: "agent-1", Type: "pihole", URL: "https://pi"}
		out, err := NewDNSSyncRepository(db).CreateSource(context.Background(), in, "secret")
		if err != nil {
			t.Fatalf("CreateSource: %v", err)
		}
		if out.ID != 42 {
			t.Errorf("ID = %d, want 42", out.ID)
		}
		if !out.HasCredentials || out.CredentialEncrypted != "secret" {
			t.Errorf("credential not propagated: %+v", out)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("insert error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`INSERT INTO dns_sync_sources`).
			WillReturnError(errors.New("dup"))

		in := &DNSSyncSource{AgentID: "agent-1", Type: "pihole", URL: "https://pi"}
		if _, err := NewDNSSyncRepository(db).CreateSource(context.Background(), in, ""); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_UpdateSource covers both branches (credential and
// non-credential), the not-found mapping, and an exec error.
func TestDNSSyncRepository_UpdateSource(t *testing.T) {
	repoSource := &DNSSyncSource{Type: "adguard", URL: "https://u", Priority: 1, Enabled: true, SyncIntervalSeconds: 60}

	t.Run("with credential happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE dns_sync_sources\s+SET type = \$2.*credential_encrypted`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewDNSSyncRepository(db).UpdateSource(context.Background(), 7, repoSource, true, "newsecret"); err != nil {
			t.Fatalf("UpdateSource: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("without credential happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE dns_sync_sources`).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewDNSSyncRepository(db).UpdateSource(context.Background(), 7, repoSource, false, ""); err != nil {
			t.Fatalf("UpdateSource: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE dns_sync_sources`).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := NewDNSSyncRepository(db).UpdateSource(context.Background(), 7, repoSource, false, "")
		if err == nil || err.Error() != "not found" {
			t.Fatalf("err = %v, want \"not found\"", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("exec error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE dns_sync_sources`).
			WillReturnError(errors.New("boom"))

		if err := NewDNSSyncRepository(db).UpdateSource(context.Background(), 7, repoSource, true, "x"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_DeleteSource covers happy path, not-found, and error.
func TestDNSSyncRepository_DeleteSource(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM dns_sync_sources WHERE id = \$1`).
			WithArgs(7).
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewDNSSyncRepository(db).DeleteSource(context.Background(), 7); err != nil {
			t.Fatalf("DeleteSource: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("not found", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM dns_sync_sources WHERE id = \$1`).
			WithArgs(7).
			WillReturnResult(sqlmock.NewResult(0, 0))

		err := NewDNSSyncRepository(db).DeleteSource(context.Background(), 7)
		if err == nil || err.Error() != "not found" {
			t.Fatalf("err = %v, want \"not found\"", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("exec error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`DELETE FROM dns_sync_sources`).
			WithArgs(7).
			WillReturnError(errors.New("boom"))

		if err := NewDNSSyncRepository(db).DeleteSource(context.Background(), 7); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_UpdateSourceSyncStatus covers happy path and error.
func TestDNSSyncRepository_UpdateSourceSyncStatus(t *testing.T) {
	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE dns_sync_sources\s+SET last_sync_at = now`).
			WithArgs(7, "ok", "").
			WillReturnResult(sqlmock.NewResult(0, 1))

		if err := NewDNSSyncRepository(db).UpdateSourceSyncStatus(context.Background(), 7, "ok", ""); err != nil {
			t.Fatalf("UpdateSourceSyncStatus: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("exec error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectExec(`UPDATE dns_sync_sources\s+SET last_sync_at = now`).
			WithArgs(7, "error", "fail").
			WillReturnError(errors.New("boom"))

		if err := NewDNSSyncRepository(db).UpdateSourceSyncStatus(context.Background(), 7, "error", "fail"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_UpsertSourceRecords covers the transactional happy path
// (with one record skipped for an empty domain), the begin error, and an insert
// error mid-transaction.
func TestDNSSyncRepository_UpsertSourceRecords(t *testing.T) {
	records := []DNSSyncedRecord{
		{Domain: "Example.COM ", RecordType: "A", Value: "1.2.3.4"},
		{Domain: "   ", RecordType: "A", Value: "skip"}, // skipped (blank)
		{Domain: "two.example", RecordType: "CNAME", Value: "two.target", IsWildcard: true},
	}

	t.Run("happy", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM dns_synced_records WHERE source_id = \$1`).
			WithArgs(5).
			WillReturnResult(sqlmock.NewResult(0, 2))
		// domain is lower-cased and trimmed before insert.
		mock.ExpectExec(`INSERT INTO dns_synced_records`).
			WithArgs("agent-1", 5, "example.com", "A", "1.2.3.4", false).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectExec(`INSERT INTO dns_synced_records`).
			WithArgs("agent-1", 5, "two.example", "CNAME", "two.target", true).
			WillReturnResult(sqlmock.NewResult(1, 1))
		mock.ExpectCommit()

		if err := NewDNSSyncRepository(db).UpsertSourceRecords(context.Background(), "agent-1", 5, records); err != nil {
			t.Fatalf("UpsertSourceRecords: %v", err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("begin error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectBegin().WillReturnError(errors.New("no tx"))

		if err := NewDNSSyncRepository(db).UpsertSourceRecords(context.Background(), "agent-1", 5, records); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("insert error rolls back", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectBegin()
		mock.ExpectExec(`DELETE FROM dns_synced_records`).
			WithArgs(5).
			WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec(`INSERT INTO dns_synced_records`).
			WillReturnError(errors.New("constraint"))
		mock.ExpectRollback()

		if err := NewDNSSyncRepository(db).UpsertSourceRecords(context.Background(), "agent-1", 5, records); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDNSSyncRepository_ListMergedRecordsForAgent covers the full merge path:
// candidates are loaded, then domain-routing patterns are loaded and any
// covered domain is excluded. Also covers the candidate-query error and the
// routing-query error.
func TestDNSSyncRepository_ListMergedRecordsForAgent(t *testing.T) {
	t.Run("happy with routing exclusion", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_synced_records rec`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"domain", "record_type", "value", "is_wildcard", "id"}).
				AddRow("keep.example", "A", "1.1.1.1", false, 1).
				AddRow("a.routed.example", "A", "2.2.2.2", false, 1))
		// routing pattern "routed.example" covers "a.routed.example".
		mock.ExpectQuery(`FROM domain_routing_rules rule`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"domain_pattern"}).
				AddRow("routed.example"))

		out, err := NewDNSSyncRepository(db).ListMergedRecordsForAgent(context.Background(), "agent-1")
		if err != nil {
			t.Fatalf("ListMergedRecordsForAgent: %v", err)
		}
		if len(out) != 1 || out[0].Domain != "keep.example" {
			t.Fatalf("merged = %+v, want only keep.example", out)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("candidate query error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_synced_records rec`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewDNSSyncRepository(db).ListMergedRecordsForAgent(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("routing query error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		mock.ExpectQuery(`FROM dns_synced_records rec`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"domain", "record_type", "value", "is_wildcard", "id"}).
				AddRow("keep.example", "A", "1.1.1.1", false, 1))
		mock.ExpectQuery(`FROM domain_routing_rules rule`).
			WithArgs("agent-1").
			WillReturnError(errors.New("boom"))

		if _, err := NewDNSSyncRepository(db).ListMergedRecordsForAgent(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})

	t.Run("candidate scan error", func(t *testing.T) {
		db, mock := newDNSSyncMock(t)
		defer func() { _ = db.Close() }()

		// Single-column rows force a scan error in the 4-dest Scan.
		mock.ExpectQuery(`FROM dns_synced_records rec`).
			WithArgs("agent-1").
			WillReturnRows(sqlmock.NewRows([]string{"domain"}).AddRow("x"))

		if _, err := NewDNSSyncRepository(db).ListMergedRecordsForAgent(context.Background(), "agent-1"); err == nil {
			t.Fatal("expected scan error, got nil")
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("expectations: %v", err)
		}
	})
}

// TestDomainCoveredByRouting exercises the pure matching helpers directly:
// exact, suffix, wildcard normalization, and the empty-domain fast path.
func TestDomainCoveredByRouting(t *testing.T) {
	cases := []struct {
		domain   string
		patterns []string
		want     bool
	}{
		{"example.com", []string{"example.com"}, true},
		{"a.example.com", []string{"example.com"}, true},
		{"a.example.com", []string{"*.example.com"}, true},
		{"example.com", []string{"other.com"}, false},
		{"", []string{"example.com"}, false},
		{"example.com.", []string{"example.com"}, true},
		{"example.com", []string{"", "   "}, false},
	}
	for _, c := range cases {
		if got := domainCoveredByRouting(c.domain, c.patterns); got != c.want {
			t.Errorf("domainCoveredByRouting(%q, %v) = %v, want %v", c.domain, c.patterns, got, c.want)
		}
	}
}
