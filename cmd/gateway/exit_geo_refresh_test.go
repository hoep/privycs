package main

import (
	"context"
	"errors"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
)

func TestEndpointIP(t *testing.T) {
	cases := map[string]string{
		"135.136.51.2:51820":    "135.136.51.2",
		"[2a03:1b20::1]:51820":  "2a03:1b20::1",
		"135.136.51.2":          "135.136.51.2",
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
		AddRow(32858, "135.136.51.2:51820", "").    // new: RO
		AddRow(32904, "185.24.11.130:51820", "AT"). // unchanged
		AddRow(5, "vpn.example.net:51820", "").     // hostname: skipped
		AddRow(6, "198.51.100.1:51820", ""))        // lookup error: skipped
	mock.ExpectExec(`UPDATE wireguard_peers`).WithArgs("RO", 32858).WillReturnResult(sqlmock.NewResult(0, 1))

	lookup := func(ip string) (string, error) {
		switch ip {
		case "135.136.51.2":
			return "ro", nil
		case "185.24.11.130":
			return "AT", nil
		}
		return "", errors.New("not found")
	}
	n, err := refreshExitGeoCountries(context.Background(), db, lookup)
	if err != nil || n != 1 {
		t.Fatalf("changed=%d err=%v, want 1 nil", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
