package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// ===== GetWGPeerHealthByName =====

func TestPeerHealthSQL_GetWGPeerHealthByName_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(health_status, 'unknown'\)\s+FROM wireguard_peers\s+WHERE peer_name = \$1`).
		WithArgs("peer-1", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"health_status"}).AddRow("healthy"))

	got, err := NewPeerHealthSQL(db).GetWGPeerHealthByName(context.Background(), "peer-1", "agent-1")
	if err != nil {
		t.Fatalf("GetWGPeerHealthByName: %v", err)
	}
	if got != "healthy" {
		t.Errorf("status = %q, want healthy", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_GetWGPeerHealthByName_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(errors.New("boom"))
	if _, err := NewPeerHealthSQL(db).GetWGPeerHealthByName(context.Background(), "p", "a"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetWGPeerHealthByID =====

func TestPeerHealthSQL_GetWGPeerHealthByID_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(health_status, 'unknown'\) FROM wireguard_peers WHERE id = \$1`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"health_status"}).AddRow("degraded"))

	got, err := NewPeerHealthSQL(db).GetWGPeerHealthByID(context.Background(), 7)
	if err != nil {
		t.Fatalf("GetWGPeerHealthByID: %v", err)
	}
	if got != "degraded" {
		t.Errorf("status = %q, want degraded", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_GetWGPeerHealthByID_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers WHERE id = \$1`).WillReturnError(errors.New("boom"))
	if _, err := NewPeerHealthSQL(db).GetWGPeerHealthByID(context.Background(), 7); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetOpenVPNExitHealthByName =====

func TestPeerHealthSQL_GetOpenVPNExitHealthByName_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM openvpn_overlay_exits WHERE exit_name = \$1`).
		WithArgs("exit-1").
		WillReturnRows(sqlmock.NewRows([]string{"health_status"}).AddRow("healthy"))

	got, err := NewPeerHealthSQL(db).GetOpenVPNExitHealthByName(context.Background(), "exit-1")
	if err != nil {
		t.Fatalf("GetOpenVPNExitHealthByName: %v", err)
	}
	if got != "healthy" {
		t.Errorf("status = %q, want healthy", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_GetOpenVPNExitHealthByName_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM openvpn_overlay_exits`).WillReturnError(errors.New("boom"))
	if _, err := NewPeerHealthSQL(db).GetOpenVPNExitHealthByName(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetIPSecExitHealthByName =====

func TestPeerHealthSQL_GetIPSecExitHealthByName_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits WHERE exit_name = \$1`).
		WithArgs("ike-1").
		WillReturnRows(sqlmock.NewRows([]string{"health_status"}).AddRow("unreachable"))

	got, err := NewPeerHealthSQL(db).GetIPSecExitHealthByName(context.Background(), "ike-1")
	if err != nil {
		t.Fatalf("GetIPSecExitHealthByName: %v", err)
	}
	if got != "unreachable" {
		t.Errorf("status = %q, want unreachable", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_GetIPSecExitHealthByName_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM ipsec_overlay_exits`).WillReturnError(errors.New("boom"))
	if _, err := NewPeerHealthSQL(db).GetIPSecExitHealthByName(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateWGPeerHealthByName =====

func TestPeerHealthSQL_UpdateWGPeerHealthByName_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers\s+SET health_status = \$1`).
		WithArgs("healthy", true, 12.5, "peer-1", "agent-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	res, err := NewPeerHealthSQL(db).UpdateWGPeerHealthByName(context.Background(), "agent-1", "peer-1", "healthy", true, 12.5)
	if err != nil {
		t.Fatalf("UpdateWGPeerHealthByName: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("rows affected = %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_UpdateWGPeerHealthByName_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(errors.New("boom"))
	if _, err := NewPeerHealthSQL(db).UpdateWGPeerHealthByName(context.Background(), "a", "p", "healthy", false, 0); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateWGPeerHealthByID =====

func TestPeerHealthSQL_UpdateWGPeerHealthByID_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers\s+SET health_status = \$1`).
		WithArgs("degraded", false, 3.0, 7).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerHealthSQL(db).UpdateWGPeerHealthByID(context.Background(), 7, "degraded", false, 3.0); err != nil {
		t.Fatalf("UpdateWGPeerHealthByID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_UpdateWGPeerHealthByID_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE wireguard_peers`).WillReturnError(errors.New("boom"))
	if err := NewPeerHealthSQL(db).UpdateWGPeerHealthByID(context.Background(), 7, "x", false, 0); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateOpenVPNExitHealth =====

func TestPeerHealthSQL_UpdateOpenVPNExitHealth_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE openvpn_overlay_exits\s+SET health_status = \$1`).
		WithArgs("healthy", "exit-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerHealthSQL(db).UpdateOpenVPNExitHealth(context.Background(), "exit-1", "healthy"); err != nil {
		t.Fatalf("UpdateOpenVPNExitHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_UpdateOpenVPNExitHealth_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE openvpn_overlay_exits`).WillReturnError(errors.New("boom"))
	if err := NewPeerHealthSQL(db).UpdateOpenVPNExitHealth(context.Background(), "x", "y"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateIPSecExitHealth =====

func TestPeerHealthSQL_UpdateIPSecExitHealth_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE ipsec_overlay_exits\s+SET health_status = \$1`).
		WithArgs("healthy", "ike-1").
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewPeerHealthSQL(db).UpdateIPSecExitHealth(context.Background(), "ike-1", "healthy"); err != nil {
		t.Fatalf("UpdateIPSecExitHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_UpdateIPSecExitHealth_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE ipsec_overlay_exits`).WillReturnError(errors.New("boom"))
	if err := NewPeerHealthSQL(db).UpdateIPSecExitHealth(context.Background(), "x", "y"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetWGProviderPeerKey =====

func TestPeerHealthSQL_GetWGProviderPeerKey_Happy(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT p\.id, p\.interface_id,\s+COALESCE\(NULLIF\(p\.private_key_encrypted, ''\), i\.private_key_encrypted, ''\)\s+FROM wireguard_peers p\s+JOIN wireguard_interfaces i`).
		WithArgs("AT-VIE-MV-001", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_id", "private_key_encrypted"}).AddRow(7, 3, "enc"))

	id, iface, enc, err := NewPeerHealthSQL(db).GetWGProviderPeerKey(context.Background(), "agent-1", "AT-VIE-MV-001")
	if err != nil {
		t.Fatalf("GetWGProviderPeerKey: %v", err)
	}
	if id != 7 || iface != 3 || enc != "enc" {
		t.Errorf("got (%d, %d, %q), want (7, 3, \"enc\")", id, iface, enc)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestPeerHealthSQL_GetWGProviderPeerKey_DBError(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnError(errors.New("boom"))
	if _, _, _, err := NewPeerHealthSQL(db).GetWGProviderPeerKey(context.Background(), "a", "p"); err == nil {
		t.Fatal("expected error")
	}
}

func TestPeerHealthSQL_GetWGPeerCatalogStatus(t *testing.T) {
	t.Parallel()
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT COALESCE\(catalog_status, ''\)\s+FROM wireguard_peers\s+WHERE peer_name = \$1`).
		WithArgs("DE-BER-1", "agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"catalog_status"}).AddRow("identity_mismatch"))
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(errors.New("boom"))
	repo := NewPeerHealthSQL(db)
	if got, err := repo.GetWGPeerCatalogStatus(context.Background(), "agent-1", "DE-BER-1"); err != nil || got != "identity_mismatch" {
		t.Fatalf("got %q err %v", got, err)
	}
	if _, err := repo.GetWGPeerCatalogStatus(context.Background(), "agent-1", "x"); err == nil {
		t.Error("expected error")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
