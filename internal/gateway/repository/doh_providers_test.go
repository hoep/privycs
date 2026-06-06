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

var dohProviderColumns = []string{
	"id", "provider_name", "ip_or_cidr", "protocol", "port",
	"description", "category", "enabled", "is_builtin", "created_at", "updated_at",
}

// ===== ListDohProviders =====

func TestDohProvidersRepo_List_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	now := time.Now().Truncate(time.Second)
	rows := sqlmock.NewRows(dohProviderColumns).
		AddRow(1, "Cloudflare", "1.1.1.1", "https", 443, "Public DoH", "public", true, true, now, now).
		AddRow(2, "Google", "8.8.8.8", "https", 443, "Public DoH", "public", true, true, now, now)
	mock.ExpectQuery(`FROM doh_providers\s+ORDER BY category`).
		WillReturnRows(rows)
	list, err := r.ListDohProviders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Errorf("got %d, want 2", len(list))
	}
}

func TestDohProvidersRepo_List_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectQuery(`FROM doh_providers`).WillReturnError(errors.New("boom"))
	if _, err := r.ListDohProviders(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDohProvidersRepo_List_ScanError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	// Wrong-type port to force scan failure.
	rows := sqlmock.NewRows(dohProviderColumns).
		AddRow(1, "x", "1.1.1.1", "https", "not-int", "d", "c", true, false, time.Now(), time.Now())
	mock.ExpectQuery(`FROM doh_providers`).WillReturnRows(rows)
	if _, err := r.ListDohProviders(context.Background()); err == nil {
		t.Fatal("expected scan error")
	}
}

// ===== ListEnabledDohProviders =====

func TestDohProvidersRepo_ListEnabled_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	rows := sqlmock.NewRows([]string{"ip_or_cidr"}).
		AddRow("1.1.1.1").
		AddRow("8.8.8.8")
	mock.ExpectQuery(`FROM doh_providers\s+WHERE enabled = true`).
		WillReturnRows(rows)
	ips, err := r.ListEnabledDohProviders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ips) != 2 || ips[0] != "1.1.1.1" {
		t.Errorf("got %v", ips)
	}
}

func TestDohProvidersRepo_ListEnabled_QueryError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectQuery(`FROM doh_providers`).WillReturnError(errors.New("boom"))
	if _, err := r.ListEnabledDohProviders(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== CreateDohProvider =====

func TestDohProvidersRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`INSERT INTO doh_providers`).
		WithArgs("custom", "10.0.0.1", "https", 443, "test", "custom", true).
		WillReturnRows(sqlmock.NewRows(dohProviderColumns).
			AddRow(5, "custom", "10.0.0.1", "https", 443, "test", "custom", true, false, now, now))
	got, err := r.CreateDohProvider(context.Background(), &DohProvider{
		ProviderName: "custom",
		IPOrCIDR:     "10.0.0.1",
		Protocol:     "https",
		Port:         443,
		Description:  "test",
		Category:     "custom",
		Enabled:      true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != 5 || got.ProviderName != "custom" {
		t.Errorf("got %+v", got)
	}
}

func TestDohProvidersRepo_Create_AppliesDefaults(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	now := time.Now().Truncate(time.Second)
	// Empty Protocol/Port/Category should be replaced with defaults.
	mock.ExpectQuery(`INSERT INTO doh_providers`).
		WithArgs("custom", "10.0.0.1", "both", 443, "", "custom", false).
		WillReturnRows(sqlmock.NewRows(dohProviderColumns).
			AddRow(6, "custom", "10.0.0.1", "both", 443, "", "custom", false, false, now, now))
	got, err := r.CreateDohProvider(context.Background(), &DohProvider{
		ProviderName: "custom",
		IPOrCIDR:     "10.0.0.1",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Protocol != "both" || got.Port != 443 || got.Category != "custom" {
		t.Errorf("defaults not applied: %+v", got)
	}
}

func TestDohProvidersRepo_Create_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectQuery(`INSERT INTO doh_providers`).
		WillReturnError(errors.New("constraint"))
	if _, err := r.CreateDohProvider(context.Background(), &DohProvider{ProviderName: "x", IPOrCIDR: "1.2.3.4"}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateDohProvider =====

func TestDohProvidersRepo_Update_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	now := time.Now().Truncate(time.Second)
	mock.ExpectQuery(`UPDATE doh_providers\s+SET`).
		WithArgs(5, "new-name", "10.0.0.2", "https", 8443, "new desc", "custom", false).
		WillReturnRows(sqlmock.NewRows(dohProviderColumns).
			AddRow(5, "new-name", "10.0.0.2", "https", 8443, "new desc", "custom", false, false, now, now))
	got, err := r.UpdateDohProvider(context.Background(), 5, &DohProvider{
		ProviderName: "new-name",
		IPOrCIDR:     "10.0.0.2",
		Protocol:     "https",
		Port:         8443,
		Description:  "new desc",
		Category:     "custom",
		Enabled:      false,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ProviderName != "new-name" {
		t.Errorf("got %+v", got)
	}
}

func TestDohProvidersRepo_Update_NotFound(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectQuery(`UPDATE doh_providers`).
		WillReturnError(sql.ErrNoRows)
	_, err := r.UpdateDohProvider(context.Background(), 99, &DohProvider{})
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestDohProvidersRepo_Update_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectQuery(`UPDATE doh_providers`).WillReturnError(errors.New("boom"))
	if _, err := r.UpdateDohProvider(context.Background(), 1, &DohProvider{}); err == nil {
		t.Fatal("expected error")
	}
}

// ===== DeleteDohProvider =====

func TestDohProvidersRepo_Delete_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectExec(`DELETE FROM doh_providers WHERE id = \$1 AND is_builtin = false`).
		WithArgs(5).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteDohProvider(context.Background(), 5); err != nil {
		t.Fatal(err)
	}
}

func TestDohProvidersRepo_Delete_NotFoundOrBuiltin(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectExec(`DELETE FROM doh_providers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteDohProvider(context.Background(), 99); err == nil {
		t.Fatal("expected error")
	}
}

func TestDohProvidersRepo_Delete_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectExec(`DELETE FROM doh_providers`).WillReturnError(errors.New("boom"))
	if err := r.DeleteDohProvider(context.Background(), 5); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ResetDohProviders =====

func TestDohProvidersRepo_Reset_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM doh_providers WHERE is_builtin = false`).
		WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`UPDATE doh_providers SET enabled = true.*WHERE is_builtin = true`).
		WillReturnResult(sqlmock.NewResult(0, 10))
	mock.ExpectCommit()
	if err := r.ResetDohProviders(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestDohProvidersRepo_Reset_BeginError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectBegin().WillReturnError(errors.New("tx begin failed"))
	if err := r.ResetDohProviders(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDohProvidersRepo_Reset_DeleteError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM doh_providers`).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if err := r.ResetDohProviders(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDohProvidersRepo_Reset_UpdateError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM doh_providers`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE doh_providers`).WillReturnError(errors.New("boom"))
	mock.ExpectRollback()
	if err := r.ResetDohProviders(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestDohProvidersRepo_Reset_CommitError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	r := NewDohProvidersRepository(db)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM doh_providers`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE doh_providers`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit().WillReturnError(errors.New("commit failed"))
	if err := r.ResetDohProviders(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}
