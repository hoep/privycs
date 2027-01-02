package main

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestEndpointIP(t *testing.T) {
	cases := map[string]string{
		"203.0.113.51:51820":    "203.0.113.51",
		"[2a03:1b20::1]:51820":  "2a03:1b20::1",
		"203.0.113.51":          "203.0.113.51",
		"vpn.example.net:51820": "",
		"":                      "",
	}
	for in, want := range cases {
		if got := endpointIP(in); got != want {
			t.Errorf("endpointIP(%q) = %q, want %q", in, got, want)
		}
	}
}

// Only changed countries are written; hostname endpoints and failed lookups
// leave the stored value alone.
func TestRefreshExitGeoCountries(t *testing.T) {
	g, mock := newAdminMutateTestGateway(t)
	db := g.dbManager.GetDB()
	mock.ExpectQuery(`FROM wireguard_peers p`).WillReturnRows(sqlmock.NewRows([]string{"id", "endpoint", "geo"}).
		AddRow(32858, "203.0.113.51:51820", "").    // new: RO
		AddRow(32904, "203.0.113.130:51820", "AT"). // unchanged
		AddRow(5, "vpn.example.net:51820", "").     // hostname: skipped
		AddRow(6, "198.51.100.1:51820", ""))        // lookup error: skipped
	mock.ExpectExec(`UPDATE wireguard_peers`).WithArgs("RO", 32858).WillReturnResult(sqlmock.NewResult(0, 1))
	// OpenVPN exits: server address 203.0.113.139 is geolocated RO (stub).
	mock.ExpectQuery(`FROM openvpn_overlay_exits`).WillReturnRows(sqlmock.NewRows([]string{"id", "address", "geo"}).
		AddRow(4, "203.0.113.139", ""))
	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET geo_country_code`).WithArgs("RO", 4).WillReturnResult(sqlmock.NewResult(0, 1))

	lookup := func(ip string) (string, error) {
		switch ip {
		case "203.0.113.51", "203.0.113.139":
			return "ro", nil
		case "203.0.113.130":
			return "AT", nil
		}
		return "", errors.New("not found")
	}
	n, err := refreshExitGeoCountries(context.Background(), db, lookup)
	if err != nil || n != 2 {
		t.Fatalf("changed=%d err=%v, want 2 nil (one WireGuard, one OpenVPN)", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
