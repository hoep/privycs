package repository

import (
	"context"
	"database/sql"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// Deleting an interface removes its digital-twin links, for each protocol.
func TestDeleteInterface_RemovesTwinLinks(t *testing.T) {
	cases := []struct {
		protocol string
		del      func(*testing.T, *sqlmockDB) error
		table    string
	}{
		{"wireguard", func(_ *testing.T, d *sqlmockDB) error {
			return (&WireGuardSQL{db: d.db}).DeleteInterface(context.Background(), 7)
		}, "wireguard_interfaces"},
		{"openvpn", func(_ *testing.T, d *sqlmockDB) error {
			return (&OpenVPNSQL{db: d.db}).DeleteInterface(context.Background(), 7)
		}, "openvpn_interfaces"},
		{"ipsec", func(_ *testing.T, d *sqlmockDB) error {
			return (&IPSecSQL{db: d.db}).DeleteInterface(context.Background(), 7)
		}, "ipsec_interfaces"},
	}
	for _, c := range cases {
		t.Run(c.protocol, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			mock.ExpectExec(regexp.QuoteMeta("DELETE FROM " + c.table + " WHERE id = $1")).
				WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(regexp.QuoteMeta("DELETE FROM interface_twins WHERE protocol = $1 AND (source_interface_id = $2 OR clone_interface_id = $2)")).
				WithArgs(c.protocol, 7).WillReturnResult(sqlmock.NewResult(0, 1))
			if err := c.del(t, &sqlmockDB{db: db}); err != nil {
				t.Fatal(err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatalf("twin links not removed: %v", err)
			}
		})
	}
}

type sqlmockDB struct{ db *sql.DB }
