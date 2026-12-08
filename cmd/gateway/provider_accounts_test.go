package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
)

const paNumber = "1234567890123456"

var paAccountCols = []string{"id", "provider", "label", "enc", "hint", "expiry", "warned", "sync", "err"}
var paDeviceCols = []string{"acc", "label", "prov", "name", "pk", "v4", "v6", "created"}

func paStubRead(t *testing.T, info providercatalog.AccountInfo, err error) *int {
	t.Helper()
	orig := readProviderAccount
	t.Cleanup(func() { readProviderAccount = orig })
	calls := 0
	readProviderAccount = func(_ context.Context, _ providercatalog.AccountReader, number string) (providercatalog.AccountInfo, error) {
		calls++
		if number != paNumber {
			t.Errorf("decrypted number mismatch")
		}
		return info, err
	}
	return &calls
}

func TestSyncProviderAccounts(t *testing.T) {
	g, mock := pcGateway(t)
	enc := kdEncrypt(t, g, paNumber)
	paStubRead(t, providercatalog.AccountInfo{Expiry: time.Now().Add(400 * 24 * time.Hour), Devices: []providercatalog.AccountDevice{
		{Name: "fine alpaca", PublicKey: kdTestPub, IPv4: "10.64.1.2/32", IPv6: "fc00::1/128", Created: time.Now()}}}, nil)
	mock.ExpectQuery(`FROM provider_accounts ORDER BY`).WillReturnRows(sqlmock.NewRows(paAccountCols).
		AddRow(1, "mullvad", "17X", enc, "3456", nil, 0, nil, ""))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM provider_account_devices`).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`INSERT INTO provider_account_devices`).WithArgs(1, "fine alpaca", kdTestPub, "10.64.1.2/32", "fc00::1/128", sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE provider_accounts SET expiry`).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	mock.ExpectQuery(`FROM provider_account_devices d`).WillReturnRows(sqlmock.NewRows(paDeviceCols).
		AddRow(1, "17X", "mullvad", "fine alpaca", kdTestPub, "10.64.1.2/32", "fc00::1/128", nil))

	w := NewProviderCatalogWorker(g)
	inv := w.syncProviderAccounts(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if d, ok := inv.device(kdTestPub); !ok || d.IPv4 != "10.64.1.2/32" || !inv.complete["mullvad"] {
		t.Errorf("inventory %+v", inv)
	}
}

func TestSyncProviderAccounts_Failures(t *testing.T) {
	g, mock := pcGateway(t)
	enc := kdEncrypt(t, g, paNumber)
	paStubRead(t, providercatalog.AccountInfo{}, errors.New("mullvad account: /auth/v1/token answered HTTP 400"))
	mock.ExpectQuery(`FROM provider_accounts ORDER BY`).WillReturnRows(sqlmock.NewRows(paAccountCols).
		AddRow(1, "mullvad", "17X", enc, "3456", nil, 0, nil, "").
		AddRow(2, "mullvad", "bad", "not-encrypted", "0000", nil, 0, nil, "").
		AddRow(3, "nosuch", "x", enc, "0000", nil, 0, nil, ""))
	mock.ExpectExec(`SET last_error = \$1`).WithArgs("mullvad account: /auth/v1/token answered HTTP 400", 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET last_error = \$1`).WithArgs("account number cannot be decrypted", 2).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`SET last_error = \$1`).WithArgs("provider has no account interface", 3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM provider_account_devices d`).WillReturnRows(sqlmock.NewRows(paDeviceCols))
	w := NewProviderCatalogWorker(g)
	inv := w.syncProviderAccounts(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()))
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
	if inv == nil || inv.complete["mullvad"] {
		t.Errorf("a failed account must make the provider incomplete: %+v", inv)
	}

	// No accounts / list errors: no inventory.
	g2, mock2 := pcGateway(t)
	mock2.ExpectQuery(`FROM provider_accounts`).WillReturnRows(sqlmock.NewRows(paAccountCols))
	if NewProviderCatalogWorker(g2).syncProviderAccounts(context.Background(), repository.NewProviderCatalogSQL(g2.dbManager.GetDB())) != nil {
		t.Error("no accounts: nil inventory")
	}
	mock2.ExpectQuery(`FROM provider_accounts`).WillReturnError(sql.ErrConnDone)
	if NewProviderCatalogWorker(g2).syncProviderAccounts(context.Background(), repository.NewProviderCatalogSQL(g2.dbManager.GetDB())) != nil {
		t.Error("list error: nil inventory")
	}
	var nilInv *accountInventory
	if _, ok := nilInv.device("x"); ok {
		t.Error("nil inventory has no devices")
	}
}

func TestWarnAccountExpiry(t *testing.T) {
	g, mock := pcGateway(t)
	w := NewProviderCatalogWorker(g)
	repo := repository.NewProviderCatalogSQL(g.dbManager.GetDB())
	a := repository.ProviderAccount{ID: 1, Provider: "mullvad", Label: "17X"}
	ctx := context.Background()

	w.warnAccountExpiry(ctx, repo, a, time.Time{}) // unknown expiry: nothing

	mock.ExpectExec(`SET expiry_warned_days = \$1`).WithArgs(30, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	w.warnAccountExpiry(ctx, repo, a, time.Now().Add(20*24*time.Hour))

	a.ExpiryWarnedDays = 30
	w.warnAccountExpiry(ctx, repo, a, time.Now().Add(20*24*time.Hour)) // already warned at 30

	mock.ExpectExec(`SET expiry_warned_days = \$1`).WithArgs(7, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	w.warnAccountExpiry(ctx, repo, a, time.Now().Add(3*24*time.Hour))

	mock.ExpectExec(`SET expiry_warned_days = \$1`).WithArgs(0, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	w.warnAccountExpiry(ctx, repo, a, time.Now().Add(400*24*time.Hour)) // renewed: re-arm

	a.ExpiryWarnedDays = 0
	w.warnAccountExpiry(ctx, repo, a, time.Now().Add(400*24*time.Hour)) // far away, nothing
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func paInventory(complete bool, devices ...repository.AccountDeviceRow) *accountInventory {
	inv := &accountInventory{byKey: map[string]repository.AccountDeviceRow{}, complete: map[string]bool{"mullvad": complete}}
	for _, d := range devices {
		inv.byKey[d.PublicKey] = d
	}
	return inv
}

func TestAccountCheck(t *testing.T) {
	kdIsolate(t)
	reapplies := pcStubReapply(t)
	g, mock := pcGateway(t)
	w := NewProviderCatalogWorker(g)
	repo := repository.NewProviderCatalogSQL(g.dbManager.GetDB())
	ctx := context.Background()
	exit := repository.CatalogExit{ID: 7, Name: "DE-BER-MV-001", Active: true, EncPrivateKey: kdEncrypt(t, g, kdTestPriv), TunnelAddress: "10.9.9.9/32,fc00::9/128"}
	ci := repository.CatalogInterface{ID: 5, AgentID: "agent-1", Catalog: "mullvad"}
	dev := repository.AccountDeviceRow{AccountLabel: "17X", Name: "fine alpaca", PublicKey: kdTestPub, IPv4: "10.64.1.2/32", IPv6: "fc00::1/128"}
	n := 0

	if _, _, ok := w.accountCheck(ctx, repo, ci, exit, nil, &n); ok {
		t.Error("no inventory: nothing")
	}
	if _, _, ok := w.accountCheck(ctx, repo, ci, exit, paInventory(false), &n); ok {
		t.Error("incomplete inventory: an unknown key is not judged")
	}
	if st, note, _ := w.accountCheck(ctx, repo, ci, exit, paInventory(true), &n); st != catalogStatusKeyUnregistered || !strings.Contains(note, "j0DFrbaP") {
		t.Errorf("unregistered: %s %q", st, note)
	}
	if st, note, _ := w.accountCheck(ctx, repo, ci, exit, paInventory(true, dev), &n); st != catalogStatusAddressMismatch ||
		!strings.Contains(note, "10.64.1.2/32,fc00::1/128") || !strings.Contains(note, "fine alpaca") {
		t.Errorf("mismatch report-only: %s %q", st, note)
	}
	good := exit
	good.TunnelAddress = "10.64.1.2/32,fc00::5/128"
	if _, _, ok := w.accountCheck(ctx, repo, ci, good, paInventory(true, dev), &n); ok {
		t.Error("matching address: nothing")
	}

	ci.AutoFixAddress = true
	mock.ExpectExec(`UPDATE wireguard_peers SET wg_interface_ip = \$1`).WithArgs("10.64.1.2/32,fc00::1/128", 7, "10.9.9.9/32,fc00::9/128").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if st, note, _ := w.accountCheck(ctx, repo, ci, exit, paInventory(true, dev), &n); st != catalogStatusAddressUpdated || !strings.Contains(note, "corrected") {
		t.Errorf("auto fix: %s %q", st, note)
	}
	if *reapplies != 1 || n != 1 {
		t.Errorf("reapplies=%d counter=%d", *reapplies, n)
	}
	mock.ExpectExec(`UPDATE wireguard_peers SET wg_interface_ip`).WillReturnResult(sqlmock.NewResult(0, 0))
	if st, _, _ := w.accountCheck(ctx, repo, ci, exit, paInventory(true, dev), &n); st != catalogStatusAddressMismatch {
		t.Error("concurrent edit: report only")
	}
	n = providerCatalogMaxReapply
	if st, _, _ := w.accountCheck(ctx, repo, ci, exit, paInventory(true, dev), &n); st != catalogStatusAddressMismatch {
		t.Error("reapply cap reached: report only")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
	inactive := exit
	inactive.Active = false
	if _, _, ok := w.accountCheck(ctx, repo, ci, inactive, paInventory(true), &n); ok {
		t.Error("undeployed exit: nothing")
	}
}

func TestApplyKeyTotals(t *testing.T) {
	sums := applyKeyTotals([]catalogSummary{
		{InterfaceID: 1, KeyLoad: []catalogKeyLoad{{KeyPrefix: "AAA", Active: 10, Limit: 15}, {KeyPrefix: "BBB", Active: 3, Limit: 15}}},
		{InterfaceID: 2, KeyLoad: []catalogKeyLoad{{KeyPrefix: "AAA", Active: 7, Limit: 15}}},
		{InterfaceID: 3, KeyLoad: []catalogKeyLoad{{KeyPrefix: "BBB", Active: 1}}},
	})
	if k := sums[0].KeyLoad[0]; k.TotalActive != 17 || !k.OverTotal {
		t.Errorf("AAA on 1: %+v", k)
	}
	if k := sums[0].KeyLoad[1]; k.TotalActive != 4 || k.OverTotal {
		t.Errorf("BBB on 1: %+v", k)
	}
	if k := sums[2].KeyLoad[0]; k.TotalActive != 4 || k.OverTotal {
		t.Errorf("BBB without limit: %+v", k)
	}
}

func TestProviderAccountRequestValidate(t *testing.T) {
	ok := providerAccountRequest{Provider: " Mullvad ", Label: " 17X ", AccountNumber: "1234 5678 9012 3456"}
	if _, err := ok.validate(); err != nil || ok.Provider != "mullvad" || ok.Label != "17X" || ok.AccountNumber != paNumber {
		t.Errorf("valid request: %v %+v", err, ok)
	}
	for _, r := range []providerAccountRequest{
		{Provider: "nosuch", Label: "x", AccountNumber: paNumber},
		{Provider: "mullvad", Label: "", AccountNumber: paNumber},
		{Provider: "mullvad", Label: "a<b", AccountNumber: paNumber},
		{Provider: "mullvad", Label: "x", AccountNumber: "123"},
	} {
		if _, err := r.validate(); err == nil {
			t.Errorf("%+v must be rejected", r)
		}
	}
}

func TestHandleProviderAccountsAPI(t *testing.T) {
	orig := providerCatalog
	t.Cleanup(func() { providerCatalog = orig })
	api, mock := pcAPI(t)
	providerCatalog = NewProviderCatalogWorker(api.gateway)
	providerCatalog.summary[5] = catalogSummary{KeyLoad: []catalogKeyLoad{{KeyPrefix: keyPrefix(kdTestPub), TotalActive: 12}}}

	// create
	mock.ExpectQuery(`INSERT INTO provider_accounts`).WithArgs("mullvad", "17X", sqlmock.AnyArg(), "3456").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	rec := pcDo(api.HandleCreateProviderAccount, "POST", "", `{"provider":"mullvad","label":"17X","account_number":"1234 5678 9012 3456"}`)
	if rec.Code != 201 || strings.Contains(rec.Body.String(), paNumber) || !strings.Contains(rec.Body.String(), `"account_hint":"3456"`) {
		t.Fatalf("create: %d %s", rec.Code, rec.Body)
	}
	select {
	case <-providerCatalog.trigger:
	default:
		t.Error("adding an account must trigger a run")
	}
	if rec := pcDo(api.HandleCreateProviderAccount, "POST", "", `{"provider":"mullvad","label":"x","account_number":"1"}`); rec.Code != 400 {
		t.Errorf("invalid: %d", rec.Code)
	}
	if rec := pcDo(api.HandleCreateProviderAccount, "POST", "", `{`); rec.Code != 400 {
		t.Errorf("bad body: %d", rec.Code)
	}
	mock.ExpectQuery(`INSERT INTO provider_accounts`).WillReturnError(errors.New(`pq: duplicate key value violates unique constraint`))
	if rec := pcDo(api.HandleCreateProviderAccount, "POST", "", `{"provider":"mullvad","label":"17X","account_number":"`+paNumber+`"}`); rec.Code != 409 {
		t.Errorf("duplicate: %d", rec.Code)
	}
	mock.ExpectQuery(`INSERT INTO provider_accounts`).WillReturnError(sql.ErrConnDone)
	if rec := pcDo(api.HandleCreateProviderAccount, "POST", "", `{"provider":"mullvad","label":"18X","account_number":"`+paNumber+`"}`); rec.Code != 500 {
		t.Errorf("db error: %d", rec.Code)
	}

	// list
	mock.ExpectQuery(`FROM provider_accounts ORDER BY`).WillReturnRows(sqlmock.NewRows(paAccountCols).
		AddRow(4, "mullvad", "17X", "ENC-SECRET", "3456", time.Now(), 0, time.Now(), "").
		AddRow(5, "mullvad", "18X", "ENC-SECRET", "9999", nil, 0, nil, "HTTP 401"))
	mock.ExpectQuery(`FROM provider_account_devices d`).WillReturnRows(sqlmock.NewRows(paDeviceCols).
		AddRow(4, "17X", "mullvad", "fine alpaca", kdTestPub, "10.64.1.2/32", "", time.Now()))
	rec = pcDo(api.HandleListProviderAccounts, "GET", "", "")
	if rec.Code != 200 || strings.Contains(rec.Body.String(), "ENC-SECRET") {
		t.Fatalf("list: %d %s", rec.Code, rec.Body)
	}
	var resp struct {
		Accounts  []providerAccountItem `json:"accounts"`
		Providers []string              `json:"providers"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Accounts) != 2 || resp.Accounts[0].MaxDevices != 5 || len(resp.Accounts[0].Devices) != 1 ||
		resp.Accounts[0].Devices[0].ActiveExits != 12 || len(resp.Accounts[1].Devices) != 0 || resp.Providers[0] != "mullvad" {
		t.Errorf("list resp %+v", resp)
	}
	mock.ExpectQuery(`FROM provider_accounts`).WillReturnError(sql.ErrConnDone)
	if rec := pcDo(api.HandleListProviderAccounts, "GET", "", ""); rec.Code != 500 {
		t.Errorf("list error: %d", rec.Code)
	}
	mock.ExpectQuery(`FROM provider_accounts`).WillReturnRows(sqlmock.NewRows(paAccountCols))
	mock.ExpectQuery(`FROM provider_account_devices`).WillReturnError(sql.ErrConnDone)
	if rec := pcDo(api.HandleListProviderAccounts, "GET", "", ""); rec.Code != 500 {
		t.Errorf("device list error: %d", rec.Code)
	}

	// delete
	mock.ExpectExec(`DELETE FROM provider_accounts`).WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 1))
	if rec := pcDo(api.HandleDeleteProviderAccount, "DELETE", "4", ""); rec.Code != 200 {
		t.Errorf("delete: %d", rec.Code)
	}
	mock.ExpectExec(`DELETE FROM provider_accounts`).WillReturnResult(sqlmock.NewResult(0, 0))
	if rec := pcDo(api.HandleDeleteProviderAccount, "DELETE", "9", ""); rec.Code != 404 {
		t.Errorf("delete unknown: %d", rec.Code)
	}
	mock.ExpectExec(`DELETE FROM provider_accounts`).WillReturnError(sql.ErrConnDone)
	if rec := pcDo(api.HandleDeleteProviderAccount, "DELETE", "9", ""); rec.Code != 500 {
		t.Errorf("delete error: %d", rec.Code)
	}
	if rec := pcDo(api.HandleDeleteProviderAccount, "DELETE", "x", ""); rec.Code != 400 {
		t.Errorf("delete bad id: %d", rec.Code)
	}

	// sync: lifts the minimum read interval for this account
	mock.ExpectExec(`UPDATE provider_accounts SET last_sync_at = NULL WHERE id = \$1`).WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 1))
	if rec := pcDo(api.HandleSyncProviderAccount, "POST", "4", ""); rec.Code != 202 {
		t.Errorf("sync: %d", rec.Code)
	}
	mock.ExpectExec(`SET last_sync_at = NULL`).WillReturnResult(sqlmock.NewResult(0, 0))
	if rec := pcDo(api.HandleSyncProviderAccount, "POST", "8", ""); rec.Code != 404 {
		t.Errorf("sync unknown: %d", rec.Code)
	}
	mock.ExpectExec(`SET last_sync_at = NULL`).WillReturnError(sql.ErrConnDone)
	if rec := pcDo(api.HandleSyncProviderAccount, "POST", "8", ""); rec.Code != 500 {
		t.Errorf("sync error: %d", rec.Code)
	}
	if rec := pcDo(api.HandleSyncProviderAccount, "POST", "0", ""); rec.Code != 400 {
		t.Errorf("sync bad id: %d", rec.Code)
	}

	// encryption unavailable
	api.gateway.agentKeyManager = nil
	if rec := pcDo(api.HandleCreateProviderAccount, "POST", "", `{"provider":"mullvad","label":"17X","account_number":"`+paNumber+`"}`); rec.Code != 503 {
		t.Errorf("no key manager: %d", rec.Code)
	}
}

func TestKeyTotalsWithoutWorker(t *testing.T) {
	orig := providerCatalog
	t.Cleanup(func() { providerCatalog = orig })
	providerCatalog = nil
	if len(keyTotals()) != 0 {
		t.Error("no worker: empty totals")
	}
	if nullTime(sql.NullTime{}) != nil {
		t.Error("nullTime of invalid")
	}
}

func TestReadProviderAccountSeam(t *testing.T) {
	// The real seam forwards to the reader; an invalid number fails without
	// any request.
	m := providercatalog.Get("mullvad").(providercatalog.AccountReader)
	if _, err := readProviderAccount(context.Background(), m, "1"); err == nil {
		t.Error("invalid number must fail")
	}
}

func TestSyncProviderAccounts_MinInterval(t *testing.T) {
	g, mock := pcGateway(t)
	calls := paStubRead(t, providercatalog.AccountInfo{}, nil)
	recent := time.Now().Add(-5 * time.Minute)
	mock.ExpectQuery(`FROM provider_accounts ORDER BY`).WillReturnRows(sqlmock.NewRows(paAccountCols).
		AddRow(1, "mullvad", "17X", "E", "3456", nil, 0, recent, "").
		AddRow(2, "mullvad", "19X", "E", "1111", nil, 0, recent, "HTTP 429"))
	mock.ExpectQuery(`FROM provider_account_devices d`).WillReturnRows(sqlmock.NewRows(paDeviceCols).
		AddRow(1, "17X", "mullvad", "eager dove", kdTestPub, "10.67.85.10/32", "", nil))
	inv := NewProviderCatalogWorker(g).syncProviderAccounts(context.Background(), repository.NewProviderCatalogSQL(g.dbManager.GetDB()))
	if *calls != 0 {
		t.Errorf("accounts read %d times within the minimum interval", *calls)
	}
	if _, ok := inv.device(kdTestPub); !ok || inv.complete["mullvad"] {
		t.Errorf("stored devices must be used; a stored error keeps the provider incomplete: %+v", inv)
	}
	if !accountReadDue(repository.ProviderAccount{}, time.Now()) ||
		!accountReadDue(repository.ProviderAccount{LastSyncAt: sql.NullTime{Time: time.Now().Add(-20 * time.Minute), Valid: true}}, time.Now()) {
		t.Error("never read / long ago must be due")
	}
}
