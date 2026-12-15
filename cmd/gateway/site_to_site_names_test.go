package main

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestS2SEndBaseName(t *testing.T) {
	cases := []struct{ link, side, want string }{
		{"HQ-to-Branch", "a", "wg_HQ_to_Branch"},
		{"HQ-to-Branch", "b", "wg_Branch_to_HQ"},
		{"FSN to US", "a", "wg_FSN_to_US"},
		{"FSN to US", "b", "wg_US_to_FSN"},
		{"office", "a", "wg_office"},
		{"office", "b", "wg_office_b"},
		{"DC1-DC3", "b", "wg_DC1_DC3_b"},
	}
	for _, c := range cases {
		if got := s2sEndBaseName(c.link, c.side); got != c.want {
			t.Errorf("s2sEndBaseName(%q, %q) = %q, want %q", c.link, c.side, got, c.want)
		}
		if got := s2sEndBaseName(c.link, c.side); len(got) > 15 {
			t.Errorf("%q is longer than 15 characters", got)
		}
	}
}

// Both ends get different names, and a name in use gets a free variant.
func TestS2SNewEndNames_UniqueAndDistinct(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	cols := []string{"protocol", "id", "agent_id", "interface_name"}
	mock.ExpectQuery("UNION ALL").WithArgs("wg_HQ_to_Branch").
		WillReturnRows(sqlmock.NewRows(cols).AddRow("wireguard", 9, "x", "wg_HQ_to_Branch"))
	mock.ExpectQuery("UNION ALL").WithArgs("wg_HQ_to_Bran2").
		WillReturnRows(sqlmock.NewRows(cols))
	mock.ExpectQuery("UNION ALL").WithArgs("wg_Branch_to_HQ").
		WillReturnRows(sqlmock.NewRows(cols))
	a, b := s2sNewEndNames(context.Background(), db, "HQ-to-Branch")
	if a != "wg_HQ_to_Bran2" || b != "wg_Branch_to_HQ" {
		t.Fatalf("got %q / %q", a, b)
	}
}
