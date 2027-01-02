package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// The exit geo refresher reads and writes OpenVPN exits only: IPSec exits
// (ipsec_overlay_exits) were removed, so neither statement may name that table.
func TestWireGuardSQL_OverlayExitServerAddressesRows_OpenVPNOnly(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectQuery(`FROM openvpn_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "address", "geo"}).AddRow(4, "203.0.113.139", ""))

	rows, err := NewWireGuardSQL(db).OverlayExitServerAddressesRows(context.Background())
	if err != nil {
		t.Fatalf("OverlayExitServerAddressesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	sqlMustNotMatch(t, seen, `ipsec_overlay_exits`, "IPSec exits were removed")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetOverlayExitGeoCountry_OpenVPNOnly(t *testing.T) {
	db, mock, seen := newCapturingSQLMock(t)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET geo_country_code = \$1, geo_updated_at = NOW\(\) WHERE id = \$2`).
		WithArgs("RO", 4).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := NewWireGuardSQL(db).SetOverlayExitGeoCountry(context.Background(), 4, "RO"); err != nil {
		t.Fatalf("SetOverlayExitGeoCountry: %v", err)
	}
	sqlMustNotMatch(t, seen, `ipsec_overlay_exits`, "IPSec exits were removed")
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// A source peer without an enabled rule has nothing to remap: the pre-flight
// query returns no row and the upsert still runs (its src CTE is empty).
func TestWireGuardSQL_SyncPeerRoutingRuleToClone_NoSourceRule(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WITH clone_agent AS`).
		WithArgs(77, 9).
		WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(9, 88, 77, nil, nil).
		WillReturnResult(sqlmock.NewResult(0, 0))

	changed, err := NewWireGuardSQL(db).SyncPeerRoutingRuleToClone(context.Background(), 77, 88, 9)
	if err != nil || changed {
		t.Fatalf("changed=%v err=%v, want false nil", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// A failing remap query aborts the sync before any write.
func TestWireGuardSQL_SyncPeerRoutingRuleToClone_RemapError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	boom := errors.New("boom")
	mock.ExpectQuery(`WITH clone_agent AS`).
		WithArgs(77, 9).
		WillReturnError(boom)

	if _, err := NewWireGuardSQL(db).SyncPeerRoutingRuleToClone(context.Background(), 77, 88, 9); !errors.Is(err, boom) {
		t.Fatalf("err=%v, want boom", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// A failing upsert is reported, not swallowed.
func TestWireGuardSQL_SyncPeerRoutingRuleToClone_UpsertError(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	expectRemapExitBindings(mock, 77, 9)
	boom := errors.New("boom")
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(9, 88, 77, nil, nil).
		WillReturnError(boom)

	if _, err := NewWireGuardSQL(db).SyncPeerRoutingRuleToClone(context.Background(), 77, 88, 9); !errors.Is(err, boom) {
		t.Fatalf("err=%v, want boom", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
