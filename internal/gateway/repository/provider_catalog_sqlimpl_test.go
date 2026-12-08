package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestProviderCatalogSQL_ListCatalogInterfaces(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE interface_role = 'overlay_providers' AND provider_catalog <> ''`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "provider_catalog", "auto", "max", "fix"}).
			AddRow(3, "agent-1", "wgVPNProviders1", "mullvad", true, 16, true))
	got, err := NewProviderCatalogSQL(db).ListCatalogInterfaces(context.Background())
	if err != nil || len(got) != 1 || got[0].Catalog != "mullvad" || !got[0].AutoUpdateEndpoint || got[0].MaxConnectionsPerKey != 16 || !got[0].AutoFixAddress {
		t.Fatalf("got %+v err %v", got, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestProviderCatalogSQL_ListCatalogInterfaces_Errors(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_interfaces`).WillReturnError(errors.New("boom"))
	if _, err := NewProviderCatalogSQL(db).ListCatalogInterfaces(context.Background()); err == nil {
		t.Error("query error expected")
	}
	db2, mock2 := testutil.NewSQLMock(t)
	mock2.ExpectQuery(`FROM wireguard_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := NewProviderCatalogSQL(db2).ListCatalogInterfaces(context.Background()); err == nil {
		t.Error("scan error expected")
	}
}

func TestProviderCatalogSQL_ListCatalogExits(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i ON i\.id = p\.interface_id\s+WHERE p\.interface_id = \$1 .*AND NOT p\.catalog_excluded`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "pk", "ep", "active", "enc", "addr"}).
			AddRow(7, "AT-VIE-MV-101", "SRV", "1.2.3.4:51820", true, "enc", "10.64.1.2/32"))
	got, err := NewProviderCatalogSQL(db).ListCatalogExits(context.Background(), 3)
	if err != nil || len(got) != 1 || got[0].Name != "AT-VIE-MV-101" || !got[0].Active || got[0].EncPrivateKey != "enc" || got[0].TunnelAddress != "10.64.1.2/32" {
		t.Fatalf("got %+v err %v", got, err)
	}
	db2, mock2 := testutil.NewSQLMock(t)
	mock2.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(errors.New("boom"))
	if _, err := NewProviderCatalogSQL(db2).ListCatalogExits(context.Background(), 3); err == nil {
		t.Error("query error expected")
	}
	db3, mock3 := testutil.NewSQLMock(t)
	mock3.ExpectQuery(`FROM wireguard_peers p`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := NewProviderCatalogSQL(db3).ListCatalogExits(context.Background(), 3); err == nil {
		t.Error("scan error expected")
	}
}

func TestProviderCatalogSQL_SetExitCatalogStatus(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers\s+SET catalog_status = \$1, catalog_note = \$2, catalog_checked_at = NOW\(\)`).
		WithArgs("ok", "", 7).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewProviderCatalogSQL(db).SetExitCatalogStatus(context.Background(), 7, "ok", ""); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestProviderCatalogSQL_UpdateExitEndpoint(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers\s+SET endpoint = \$1, updated_at = NOW\(\)\s+WHERE id = \$2 AND endpoint = \$3`).
		WithArgs("5.6.7.8:51820", 7, "1.2.3.4:51820").WillReturnResult(sqlmock.NewResult(0, 1))
	ok, err := NewProviderCatalogSQL(db).UpdateExitEndpoint(context.Background(), 7, "1.2.3.4:51820", "5.6.7.8:51820")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	db2, mock2 := testutil.NewSQLMock(t)
	mock2.ExpectExec(`UPDATE wireguard_peers`).WillReturnResult(sqlmock.NewResult(0, 0))
	if ok, _ := NewProviderCatalogSQL(db2).UpdateExitEndpoint(context.Background(), 7, "a", "b"); ok {
		t.Error("no row changed must report false")
	}
	db3, mock3 := testutil.NewSQLMock(t)
	mock3.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(errors.New("boom"))
	if _, err := NewProviderCatalogSQL(db3).UpdateExitEndpoint(context.Background(), 7, "a", "b"); err == nil {
		t.Error("exec error expected")
	}
}

func TestProviderCatalogSQL_GetCatalogSettings(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE id = \$1 AND interface_role = 'overlay_providers'`).WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "provider_catalog", "auto", "max", "fix"}).
			AddRow(3, "agent-1", "wgVPNProviders1", "", false, 0, false))
	got, err := NewProviderCatalogSQL(db).GetCatalogSettings(context.Background(), 3)
	if err != nil || got.InterfaceName != "wgVPNProviders1" {
		t.Fatalf("got %+v err %v", got, err)
	}
}

func TestProviderCatalogSQL_UpdateCatalogSettings(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_interfaces\s+SET provider_catalog = \$1, catalog_auto_update_endpoint = \$2, max_connections_per_key = \$3`).
		WithArgs("mullvad", true, 16, true, 3).WillReturnResult(sqlmock.NewResult(0, 1))
	ok, err := NewProviderCatalogSQL(db).UpdateCatalogSettings(context.Background(), 3, "mullvad", true, 16, true)
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	db2, mock2 := testutil.NewSQLMock(t)
	mock2.ExpectExec(`UPDATE wireguard_interfaces`).WillReturnError(errors.New("boom"))
	if _, err := NewProviderCatalogSQL(db2).UpdateCatalogSettings(context.Background(), 3, "", false, 0, false); err == nil {
		t.Error("exec error expected")
	}
}

func TestProviderCatalogSQL_ListExitCatalogStatus(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`WHERE i\.interface_role = 'overlay_providers' AND p\.catalog_status <> ''`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "iface", "agent", "status", "note", "at"}).
			AddRow(7, "FR-BOD-MV-001", 3, "agent-1", "endpoint_updated", "x", nil))
	got, err := NewProviderCatalogSQL(db).ListExitCatalogStatus(context.Background())
	if err != nil || len(got) != 1 || got[0].Status != "endpoint_updated" {
		t.Fatalf("got %+v err %v", got, err)
	}
	db2, mock2 := testutil.NewSQLMock(t)
	mock2.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(errors.New("boom"))
	if _, err := NewProviderCatalogSQL(db2).ListExitCatalogStatus(context.Background()); err == nil {
		t.Error("query error expected")
	}
	db3, mock3 := testutil.NewSQLMock(t)
	mock3.ExpectQuery(`FROM wireguard_peers p`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("x"))
	if _, err := NewProviderCatalogSQL(db3).ListExitCatalogStatus(context.Background()); err == nil {
		t.Error("scan error expected")
	}
}

func TestProviderCatalogSQL_SetExitCatalogExcluded(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers p\s+SET catalog_excluded = \$1, catalog_status = \$2`).
		WithArgs(true, "excluded", 7, 3).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE wireguard_peers p`).
		WithArgs(false, "", 7, 3).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE wireguard_peers p`).WillReturnError(errors.New("boom"))
	repo := NewProviderCatalogSQL(db)
	if ok, err := repo.SetExitCatalogExcluded(context.Background(), 3, 7, true); err != nil || !ok {
		t.Fatalf("exclude: ok=%v err=%v", ok, err)
	}
	if ok, err := repo.SetExitCatalogExcluded(context.Background(), 3, 7, false); err != nil || ok {
		t.Fatalf("include of foreign exit: ok=%v err=%v", ok, err)
	}
	if _, err := repo.SetExitCatalogExcluded(context.Background(), 3, 7, true); err == nil {
		t.Error("exec error expected")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}
