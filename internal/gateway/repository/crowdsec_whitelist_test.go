package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func newWhitelistRepoForTest(t *testing.T) (*WhitelistRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewWhitelistRepository(func() *sql.DB { return db }), mock
}

var whitelistColumns = []string{
	"id", "agent_id", "ip_address", "cidr_notation", "whitelist_type",
	"reason", "created_by", "created_at", "updated_at", "is_active",
	"source", "sync_status",
}

// ===== CreateEntry =====

func TestWhitelistRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO crowdsec_whitelist`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, now, now))
	e := &WhitelistEntry{
		AgentID:       "agent-1",
		CIDRNotation:  "10.0.0.0/24",
		WhitelistType: "subnet",
		IsActive:      true,
	}
	if err := r.CreateEntry(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	if e.ID != 1 {
		t.Errorf("ID not set: %d", e.ID)
	}
	if e.Source == nil || *e.Source != "gateway" {
		t.Errorf("default Source not applied: %+v", e.Source)
	}
	if e.SyncStatus == nil || *e.SyncStatus != "pending" {
		t.Errorf("default SyncStatus not applied: %+v", e.SyncStatus)
	}
}

func TestWhitelistRepo_Create_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO crowdsec_whitelist`).
		WillReturnError(errors.New("boom"))
	if err := r.CreateEntry(context.Background(), &WhitelistEntry{AgentID: "a"}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetActiveEntries / GetAllEntries =====

func TestWhitelistRepo_GetActiveEntries_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(whitelistColumns).
		AddRow(1, "agent-1", "10.0.0.1/32", "10.0.0.1/32", "ip",
			nil, nil, now, nil, true, nil, nil).
		AddRow(2, "agent-1", "10.0.0.0/24", "10.0.0.0/24", "subnet",
			nil, nil, now, nil, true, nil, nil)
	mock.ExpectQuery(`FROM crowdsec_whitelist\s+WHERE agent_id = \$1 AND is_active = true`).
		WithArgs("agent-1").
		WillReturnRows(rows)
	got, err := r.GetActiveEntries(context.Background(), "agent-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Errorf("got %d, want 2", len(got))
	}
}

func TestWhitelistRepo_GetActiveEntries_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if _, err := r.GetActiveEntries(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_GetAllEntries_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	rows := sqlmock.NewRows(whitelistColumns)
	mock.ExpectQuery(`FROM crowdsec_whitelist\s+WHERE agent_id = \$1 AND is_active = true`).
		WithArgs("a").
		WillReturnRows(rows)
	if _, err := r.GetAllEntries(context.Background(), "a"); err != nil {
		t.Fatal(err)
	}
}

func TestWhitelistRepo_GetAllEntries_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if _, err := r.GetAllEntries(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetEntryByID =====

func TestWhitelistRepo_GetByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM crowdsec_whitelist\s+WHERE id = \$1`).
		WithArgs(int64(5)).
		WillReturnRows(sqlmock.NewRows(whitelistColumns).
			AddRow(5, "a", "10.0.0.1/32", "10.0.0.1/32", "ip", nil, nil, now, nil, true, nil, nil))
	got, err := r.GetEntryByID(context.Background(), 5)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 5 {
		t.Error("ID mismatch")
	}
}

func TestWhitelistRepo_GetByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist`).
		WithArgs(int64(99)).
		WillReturnError(sql.ErrNoRows)
	if _, err := r.GetEntryByID(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_GetByID_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if _, err := r.GetEntryByID(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateEntry =====

func TestWhitelistRepo_Update_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE crowdsec_whitelist\s+SET cidr_notation`).
		WithArgs("10.0.0.0/16", "subnet", nil, int64(5), "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"updated_at"}).AddRow(now))
	e := &WhitelistEntry{ID: 5, AgentID: "agent-1", CIDRNotation: "10.0.0.0/16", WhitelistType: "subnet"}
	if err := r.UpdateEntry(context.Background(), e); err != nil {
		t.Fatal(err)
	}
}

func TestWhitelistRepo_Update_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`UPDATE crowdsec_whitelist`).
		WillReturnError(sql.ErrNoRows)
	if err := r.UpdateEntry(context.Background(), &WhitelistEntry{ID: 5, AgentID: "a"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_Update_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`UPDATE crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if err := r.UpdateEntry(context.Background(), &WhitelistEntry{ID: 5, AgentID: "a"}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateEntrySource =====

func TestWhitelistRepo_UpdateSource_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	// updated_at must stay: it decides whether a sync confirms the entry.
	mock.ExpectExec(`^UPDATE crowdsec_whitelist SET source = \$1 WHERE id = \$2$`).
		WithArgs("agent", int64(5)).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateEntrySource(context.Background(), 5, "agent"); err != nil {
		t.Fatal(err)
	}
}

func TestWhitelistRepo_UpdateSource_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_whitelist`).WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateEntrySource(context.Background(), 5, "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_UpdateSource_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if err := r.UpdateEntrySource(context.Background(), 5, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteEntry / DeleteEntryByID =====

func TestWhitelistRepo_DeleteEntry_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`DELETE FROM crowdsec_whitelist\s+WHERE agent_id = \$1 AND ip_address = \$2`).
		WithArgs("a", "1.2.3.4").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteEntry(context.Background(), "a", "1.2.3.4"); err != nil {
		t.Fatal(err)
	}
}

func TestWhitelistRepo_DeleteEntry_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`DELETE FROM crowdsec_whitelist`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteEntry(context.Background(), "a", "1.2.3.4"); err == nil {
		t.Fatal("expected not-found error")
	}
}

func TestWhitelistRepo_DeleteEntry_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`DELETE FROM crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if err := r.DeleteEntry(context.Background(), "a", "1.2.3.4"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_DeleteByID_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`DELETE FROM crowdsec_whitelist\s+WHERE id = \$1 AND agent_id = \$2`).
		WithArgs(int64(5), "a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteEntryByID(context.Background(), 5, "a"); err != nil {
		t.Fatal(err)
	}
}

func TestWhitelistRepo_DeleteByID_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`DELETE FROM crowdsec_whitelist`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteEntryByID(context.Background(), 5, "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_DeleteByID_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`DELETE FROM crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if err := r.DeleteEntryByID(context.Background(), 5, "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== Sync Status =====

func TestWhitelistRepo_GetSyncStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`FROM crowdsec_whitelist_sync\s+WHERE agent_id = \$1`).
		WithArgs("a").
		WillReturnRows(sqlmock.NewRows([]string{
			"id", "agent_id", "last_sync_at", "sync_status", "sync_error",
			"entries_count", "parser_verified", "created_at", "updated_at",
		}).AddRow(1, "a", now, "synced", nil, 5, true, now, nil))
	got, err := r.GetSyncStatus(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.EntriesCount != 5 {
		t.Errorf("got %+v", got)
	}
}

func TestWhitelistRepo_GetSyncStatus_NoRows(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist_sync`).
		WillReturnError(sql.ErrNoRows)
	got, err := r.GetSyncStatus(context.Background(), "a")
	if err != nil {
		t.Errorf("not-found swallowed: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestWhitelistRepo_GetSyncStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`FROM crowdsec_whitelist_sync`).WillReturnError(errors.New("boom"))
	if _, err := r.GetSyncStatus(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_UpsertSyncStatus_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO crowdsec_whitelist_sync`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(1, now, now))
	s := &WhitelistSyncStatus{AgentID: "a", SyncStatus: "synced", EntriesCount: 5}
	if err := r.CreateOrUpdateSyncStatus(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	if s.ID != 1 {
		t.Errorf("ID not set")
	}
}

func TestWhitelistRepo_UpsertSyncStatus_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO crowdsec_whitelist_sync`).WillReturnError(errors.New("boom"))
	if err := r.CreateOrUpdateSyncStatus(context.Background(), &WhitelistSyncStatus{AgentID: "a"}); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_UpdateSyncStatusField_Allowed(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_whitelist_sync\s+SET sync_status`).
		WithArgs("synced", "a").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateSyncStatusField(context.Background(), "a", "sync_status", "synced"); err != nil {
		t.Fatal(err)
	}
}

func TestWhitelistRepo_UpdateSyncStatusField_Disallowed(t *testing.T) {
	t.Parallel()
	r, _ := newWhitelistRepoForTest(t)
	if err := r.UpdateSyncStatusField(context.Background(), "a", "drop_table", "yes"); err == nil {
		t.Fatal("disallowed field should be rejected")
	}
}

func TestWhitelistRepo_UpdateSyncStatusField_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_whitelist_sync`).
		WillReturnError(errors.New("boom"))
	if err := r.UpdateSyncStatusField(context.Background(), "a", "sync_status", "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetActiveEntriesCount =====

func TestWhitelistRepo_GetActiveCount_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM crowdsec_whitelist WHERE agent_id`).
		WithArgs("a").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(7))
	n, err := r.GetActiveEntriesCount(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}
	if n != 7 {
		t.Errorf("got %d", n)
	}
}

func TestWhitelistRepo_GetActiveCount_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectQuery(`SELECT COUNT`).WillReturnError(errors.New("boom"))
	if _, err := r.GetActiveEntriesCount(context.Background(), "a"); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_MarkEntriesSynced(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	asOf := time.Unix(1_800_000_000, 0)
	// The cutoff is what keeps an entry added mid-flight 'pending'; pin it.
	mock.ExpectExec(`UPDATE crowdsec_whitelist\s+SET sync_status = 'synced'.*COALESCE\(updated_at, created_at\) <= \$2`).
		WithArgs("a", asOf).
		WillReturnResult(sqlmock.NewResult(0, 3))
	n, err := r.MarkEntriesSynced(context.Background(), "a", asOf)
	if err != nil {
		t.Fatal(err)
	}
	if n != 3 {
		t.Errorf("marked = %d, want 3", n)
	}
}

func TestWhitelistRepo_MarkEntriesSynced_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_whitelist`).WillReturnError(errors.New("boom"))
	if _, err := r.MarkEntriesSynced(context.Background(), "a", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestWhitelistRepo_MarkEntriesSynced_RowsAffectedError(t *testing.T) {
	t.Parallel()
	r, mock := newWhitelistRepoForTest(t)
	mock.ExpectExec(`UPDATE crowdsec_whitelist`).
		WillReturnResult(sqlmock.NewErrorResult(errors.New("no count")))
	if _, err := r.MarkEntriesSynced(context.Background(), "a", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// A result that cannot be read must not pass for a changed entry.
func TestWhitelistRepo_UnknownResultIsAnError(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(*WhitelistRepository) error{
		"source": func(r *WhitelistRepository) error { return r.UpdateEntrySource(context.Background(), 5, "manual") },
		"delete": func(r *WhitelistRepository) error { return r.DeleteEntry(context.Background(), "a", "192.0.2.1") },
		"synced": func(r *WhitelistRepository) error {
			_, err := r.MarkEntriesSynced(context.Background(), "a", time.Now())
			return err
		},
	} {
		r, mock := newWhitelistRepoForTest(t)
		mock.ExpectExec(`crowdsec_whitelist`).WillReturnResult(sqlmock.NewErrorResult(errors.New("boom")))
		if change(r) == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}
