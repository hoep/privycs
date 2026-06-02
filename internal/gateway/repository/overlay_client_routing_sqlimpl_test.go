package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// TestOverlayClientRoutingSQL_GetDefaultOverlayProviderInterfaceRow verifies
// the default provider-interface lookup.
func TestOverlayClientRoutingSQL_GetDefaultOverlayProviderInterfaceRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_interfaces\s+WHERE interface_role = 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))

	var id int
	if err := NewOverlayClientRoutingSQL(db).GetDefaultOverlayProviderInterfaceRow(context.Background()).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 3 {
		t.Errorf("got %d, want 3", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayClientRoutingSQL_GetPeerRoutingRuleByIPSecRow verifies the IPSec
// variant guards on ipsec_connection_id.
func TestOverlayClientRoutingSQL_GetPeerRoutingRuleByIPSecRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`WHERE prr.ipsec_connection_id = \$1 AND prr.enabled = true`).
		WithArgs(7).
		WillReturnRows(sqlmock.NewRows([]string{"policy", "region", "interval", "idx", "provider", "name"}).
			AddRow("lowest_latency", "", 300, 0, 0, ""))

	var policy, region, name string
	var interval, idx, provider int
	err = NewOverlayClientRoutingSQL(db).GetPeerRoutingRuleByIPSecRow(context.Background(), 7).
		Scan(&policy, &region, &interval, &idx, &provider, &name)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if policy != "lowest_latency" {
		t.Errorf("got %q", policy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// TestOverlayClientRoutingSQL_GetPeerGeoInfoRow verifies the peer geo read.
func TestOverlayClientRoutingSQL_GetPeerGeoInfoRow(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	defer func() { _ = db.Close() }()

	mock.ExpectQuery(`FROM wireguard_peers\s+WHERE id = \$1`).
		WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"ip", "cc", "city", "lat", "lon", "rtt"}).
			AddRow("1.2.3.4", "DE", "Berlin", 52.5, 13.4, 12.3))

	var ip, cc, city string
	var lat, lon, rtt float64
	err = NewOverlayClientRoutingSQL(db).GetPeerGeoInfoRow(context.Background(), 9).
		Scan(&ip, &cc, &city, &lat, &lon, &rtt)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if cc != "DE" {
		t.Errorf("got %q", cc)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
