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

var accountCols = []string{"id", "provider", "label", "enc", "hint", "expiry", "warned", "sync", "err"}

func TestProviderAccounts_ListGet(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	exp := time.Date(2028, 5, 1, 0, 0, 0, 0, time.UTC)
	mock.ExpectQuery(`FROM provider_accounts ORDER BY provider, label`).WillReturnRows(
		sqlmock.NewRows(accountCols).AddRow(1, "mullvad", "17X", "ENC", "3456", exp, 30, nil, ""))
	mock.ExpectQuery(`FROM provider_accounts WHERE id = \$1`).WithArgs(1).WillReturnRows(
		sqlmock.NewRows(accountCols).AddRow(1, "mullvad", "17X", "ENC", "3456", nil, 0, nil, "x"))
	repo := NewProviderCatalogSQL(db)
	got, err := repo.ListProviderAccounts(context.Background())
	if err != nil || len(got) != 1 || got[0].Label != "17X" || !got[0].Expiry.Time.Equal(exp) || got[0].ExpiryWarnedDays != 30 {
		t.Fatalf("list %+v err %v", got, err)
	}
	a, err := repo.GetProviderAccount(context.Background(), 1)
	if err != nil || a.LastError != "x" || a.Expiry.Valid {
		t.Fatalf("get %+v err %v", a, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestProviderAccounts_ListErrors(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM provider_accounts`).WillReturnError(errors.New("boom"))
	mock.ExpectQuery(`FROM provider_accounts`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	repo := NewProviderCatalogSQL(db)
	if _, err := repo.ListProviderAccounts(context.Background()); err == nil {
		t.Error("query error expected")
	}
	if _, err := repo.ListProviderAccounts(context.Background()); err == nil {
		t.Error("scan error expected")
	}
}

func TestProviderAccounts_CreateDelete(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`INSERT INTO provider_accounts`).WithArgs("mullvad", "17X", "ENC", "3456").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	mock.ExpectExec(`DELETE FROM provider_accounts WHERE id = \$1`).WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`DELETE FROM provider_accounts`).WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`DELETE FROM provider_accounts`).WillReturnError(errors.New("boom"))
	repo := NewProviderCatalogSQL(db)
	if id, err := repo.CreateProviderAccount(context.Background(), "mullvad", "17X", "ENC", "3456"); err != nil || id != 4 {
		t.Fatalf("create %d %v", id, err)
	}
	if ok, err := repo.DeleteProviderAccount(context.Background(), 4); !ok || err != nil {
		t.Errorf("delete %v %v", ok, err)
	}
	if ok, _ := repo.DeleteProviderAccount(context.Background(), 5); ok {
		t.Error("unknown id must report false")
	}
	if _, err := repo.DeleteProviderAccount(context.Background(), 6); err == nil {
		t.Error("exec error expected")
	}
}

func TestProviderAccounts_ReplaceDevices(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	exp := time.Date(2028, 5, 1, 0, 0, 0, 0, time.UTC)
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM provider_account_devices WHERE account_id = \$1`).WithArgs(1).WillReturnResult(sqlmock.NewResult(0, 3))
	mock.ExpectExec(`INSERT INTO provider_account_devices`).WithArgs(1, "fine alpaca", "PUB1", "10.64.1.2/32", "fc00::1/128", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE provider_accounts SET expiry = \$1, last_error = ''`).WithArgs(exp, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	repo := NewProviderCatalogSQL(db)
	err := repo.ReplaceAccountDevices(context.Background(), 1, exp, []AccountDeviceRow{
		{Name: "fine alpaca", PublicKey: "PUB1", IPv4: "10.64.1.2/32", IPv6: "fc00::1/128"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestProviderAccounts_ReplaceDevicesErrors(t *testing.T) {
	t.Parallel()
	for step := 0; step < 4; step++ {
		db, mock := testutil.NewSQLMock(t)
		boom := errors.New("boom")
		if step == 0 {
			mock.ExpectBegin().WillReturnError(boom)
		} else {
			mock.ExpectBegin()
			del := mock.ExpectExec(`DELETE FROM provider_account_devices`)
			if step == 1 {
				del.WillReturnError(boom)
			} else {
				del.WillReturnResult(sqlmock.NewResult(0, 0))
				ins := mock.ExpectExec(`INSERT INTO provider_account_devices`)
				if step == 2 {
					ins.WillReturnError(boom)
				} else {
					ins.WillReturnResult(sqlmock.NewResult(0, 1))
					mock.ExpectExec(`UPDATE provider_accounts`).WithArgs(nil, 1).WillReturnError(boom)
				}
			}
			mock.ExpectRollback()
		}
		err := NewProviderCatalogSQL(db).ReplaceAccountDevices(context.Background(), 1, time.Time{}, []AccountDeviceRow{{PublicKey: "P"}})
		if err == nil {
			t.Errorf("step %d: error expected", step)
		}
	}
}

func TestProviderAccounts_SyncErrorAndWarned(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE provider_accounts SET last_error = \$1`).WithArgs("HTTP 401", 2).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET expiry_warned_days = \$1`).WithArgs(7, 2).WillReturnResult(sqlmock.NewResult(0, 1))
	repo := NewProviderCatalogSQL(db)
	if err := repo.RecordAccountSyncError(context.Background(), 2, "HTTP 401"); err != nil {
		t.Error(err)
	}
	if err := repo.SetAccountExpiryWarned(context.Background(), 2, 7); err != nil {
		t.Error(err)
	}
}

func TestProviderAccounts_ListDevices(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM provider_account_devices d\s+JOIN provider_accounts a`).WillReturnRows(
		sqlmock.NewRows([]string{"acc", "label", "prov", "name", "pk", "v4", "v6", "created"}).
			AddRow(1, "17X", "mullvad", "fine alpaca", "PUB1", "10.64.1.2/32", "", nil))
	mock.ExpectQuery(`FROM provider_account_devices`).WillReturnError(sql.ErrConnDone)
	mock.ExpectQuery(`FROM provider_account_devices`).WillReturnRows(sqlmock.NewRows([]string{"acc"}).AddRow("x"))
	repo := NewProviderCatalogSQL(db)
	got, err := repo.ListAccountDevices(context.Background())
	if err != nil || len(got) != 1 || got[0].AccountLabel != "17X" || got[0].IPv4 != "10.64.1.2/32" {
		t.Fatalf("got %+v err %v", got, err)
	}
	if _, err := repo.ListAccountDevices(context.Background()); err == nil {
		t.Error("query error expected")
	}
	if _, err := repo.ListAccountDevices(context.Background()); err == nil {
		t.Error("scan error expected")
	}
}

func TestProviderAccounts_UpdateExitAddress(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers SET wg_interface_ip = \$1`).WithArgs("10.64.1.2/32", 7, "10.9.9.9/32").
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(errors.New("boom"))
	repo := NewProviderCatalogSQL(db)
	if ok, err := repo.UpdateExitAddress(context.Background(), 7, "10.9.9.9/32", "10.64.1.2/32"); !ok || err != nil {
		t.Errorf("update %v %v", ok, err)
	}
	if ok, _ := repo.UpdateExitAddress(context.Background(), 7, "x", "y"); ok {
		t.Error("concurrent edit must report false")
	}
	if _, err := repo.UpdateExitAddress(context.Background(), 7, "x", "y"); err == nil {
		t.Error("exec error expected")
	}
}

func TestProviderAccounts_MarkAccountDue(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE provider_accounts SET last_sync_at = NULL WHERE id = \$1`).WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET last_sync_at = NULL`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`SET last_sync_at = NULL`).WillReturnError(errors.New("boom"))
	repo := NewProviderCatalogSQL(db)
	if ok, err := repo.MarkAccountDue(context.Background(), 3); !ok || err != nil {
		t.Errorf("mark %v %v", ok, err)
	}
	if ok, _ := repo.MarkAccountDue(context.Background(), 4); ok {
		t.Error("unknown id must report false")
	}
	if _, err := repo.MarkAccountDue(context.Background(), 5); err == nil {
		t.Error("exec error expected")
	}
}
