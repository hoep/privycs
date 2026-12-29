package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// The behaviour of these queries is covered against a real database in
// cmd/gateway (TestIPSecClientLifecycle_Integration); here only what each
// function does with the answer.
func TestIPSecSQL_ClientAccess(t *testing.T) {
	ctx := context.Background()
	down := errors.New("connection lost")
	one := func(v ...interface{}) *sqlmock.Rows {
		cols := []string{"a", "b", "c"}[:len(v)]
		rows := sqlmock.NewRows(cols)
		switch len(v) {
		case 1:
			rows.AddRow(v[0])
		case 2:
			rows.AddRow(v[0], v[1])
		case 3:
			rows.AddRow(v[0], v[1], v[2])
		}
		return rows
	}

	for _, tc := range []struct {
		name  string
		query string
		args  []interface{}
		rows  *sqlmock.Rows
		call  func(r *IPSecSQL) (interface{}, error)
		want  interface{}
	}{
		{"count other clients", `COUNT\(\*\) FROM ipsec_connections`, []interface{}{7, 3}, one(2),
			func(r *IPSecSQL) (interface{}, error) { return r.CountOtherConnectionsWithCertificate(ctx, 7, 3) }, 2},
		{"only revoked", `bool_and\(cert.revoked\)`, []interface{}{"site", "alice"}, one(true),
			func(r *IPSecSQL) (interface{}, error) { return r.IdentityOnlyRevoked(ctx, "site", "alice") }, true},
		{"unknown identity", `bool_and\(cert.revoked\)`, []interface{}{"site", "alice"}, one(nil),
			func(r *IPSecSQL) (interface{}, error) { return r.IdentityOnlyRevoked(ctx, "site", "alice") }, false},
		{"owned", `user_id = \$2`, []interface{}{3, "u1"}, one(true),
			func(r *IPSecSQL) (interface{}, error) { return r.IsConnectionOwnedBy(ctx, 3, "u1") }, true},
		{"usable certificate", `i.ca_id = cert.ca_id`, []interface{}{4, 7}, one(false),
			func(r *IPSecSQL) (interface{}, error) { return r.IsUsableClientCertificate(ctx, 4, 7) }, false},
		{"serial", `serial_number`, []interface{}{7}, one(2, "4711"),
			func(r *IPSecSQL) (interface{}, error) {
				ca, serial, err := r.GetCertificateSerial(ctx, 7)
				if err == nil && ca != 2 {
					t.Errorf("CA %d", ca)
				}
				return serial, err
			}, "4711"},
		{"session", `FROM ipsec_connections c`, []interface{}{3}, one("ips0"),
			func(r *IPSecSQL) (interface{}, error) {
				var name string
				err := r.GetClientSessionRow(ctx, 3).Scan(&name)
				return name, err
			}, "ips0"},
		{"client of an EAP user", `JOIN ipsec_connections c`, []interface{}{9}, one(3),
			func(r *IPSecSQL) (interface{}, error) { return r.FindClientOfEAPUser(ctx, 9) }, 3},
		{"clients for EAP users", `INSERT INTO ipsec_connections`, []interface{}{4}, one(4),
			func(r *IPSecSQL) (interface{}, error) {
				added, err := r.AddClientsForEAPUsers(ctx, 4)
				return added[4], err
			}, 1},
		{"credential names of a site", `FROM ipsec_certificates cert`, []interface{}{"site"}, one(2, true, "CA"),
			func(r *IPSecSQL) (interface{}, error) {
				rows, err := r.ListSiteCredentialNamesRows(ctx, "site")
				if err != nil {
					return "", err
				}
				defer func() { _ = rows.Close() }()
				var id int
				var isCA bool
				var name string
				rows.Next()
				err = rows.Scan(&id, &isCA, &name)
				return name, err
			}, "CA"},
		{"conflict", `LOWER\(remote_id\)`, []interface{}{4, 3, "bob", "bob@x"}, one("Bob", "", true),
			func(r *IPSecSQL) (interface{}, error) {
				var name, id string
				var sameName bool
				err := r.FindConflictingClientRow(ctx, 4, 3, "bob", "bob@x").Scan(&name, &id, &sameName)
				return name, err
			}, "Bob"},
		{"clients of a certificate", `WHERE remote_cert_id = \$1`, []interface{}{7}, one(3),
			func(r *IPSecSQL) (interface{}, error) {
				rows, err := r.ListConnectionIDsWithCertificateRows(ctx, 7)
				return firstInt(rows, err)
			}, 3},
		{"certificates of a site", `FROM ipsec_certificate_authorities ca`, []interface{}{"site"}, one(5),
			func(r *IPSecSQL) (interface{}, error) {
				rows, err := r.ListSiteCertificatesForCRLRows(ctx, "site")
				return firstInt(rows, err)
			}, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock := newIPSecMock(t)
			args := make([]driver.Value, len(tc.args))
			for i, a := range tc.args {
				args[i] = a
			}
			mock.ExpectQuery(tc.query).WithArgs(args...).WillReturnRows(tc.rows)
			if got, err := tc.call(NewIPSecSQL(db)); err != nil || got != tc.want {
				t.Errorf("got %v, %v; want %v", got, err, tc.want)
			}
			mock.ExpectQuery(tc.query).WillReturnError(down)
			if _, err := tc.call(NewIPSecSQL(db)); !errors.Is(err, down) {
				t.Errorf("a failed query returned %v", err)
			}
		})
	}

	for name, call := range map[string]func(r *IPSecSQL) error{
		"copy expiry":      func(r *IPSecSQL) error { return r.CopyConnectionExpiry(ctx, 9, 3) },
		"reactivate":       func(r *IPSecSQL) error { return r.ReactivateCertificateLike(ctx, 9, 3) },
		"link certificate": func(r *IPSecSQL) error { return r.SetConnectionCertificate(ctx, 3, 9) },
	} {
		t.Run(name, func(t *testing.T) {
			db, mock := newIPSecMock(t)
			mock.ExpectExec(`UPDATE ipsec_`).WithArgs(9, 3).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(`UPDATE ipsec_`).WillReturnError(down)
			if err := call(NewIPSecSQL(db)); err != nil {
				t.Error(err)
			}
			if err := call(NewIPSecSQL(db)); !errors.Is(err, down) {
				t.Errorf("a failed update returned %v", err)
			}
		})
	}
}

func firstInt(rows *sql.Rows, err error) (interface{}, error) {
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var n int
	for rows.Next() {
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
	}
	return n, rows.Err()
}

func TestIPSecSQL_DeleteEAPUserOfClient(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }()
	r := NewIPSecSQL(db)
	mock.ExpectExec(`DELETE FROM ipsec_eap_users u`).WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	if n, err := r.DeleteEAPUserOfClient(context.Background(), 3); err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	mock.ExpectExec(`DELETE FROM ipsec_eap_users u`).WithArgs(3).WillReturnError(errors.New("connection lost"))
	if _, err := r.DeleteEAPUserOfClient(context.Background(), 3); err == nil {
		t.Fatal("error swallowed")
	}
}
