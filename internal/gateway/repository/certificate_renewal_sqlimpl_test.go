package repository

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

// Every query passes its values and reports a database error to the caller.
func TestCertificateRenewalSQL(t *testing.T) {
	ctx, down, at := context.Background(), errors.New("down"), time.Now()
	later := at.Add(time.Hour)
	for name, tc := range map[string]struct {
		query string
		args  []driver.Value
		call  func(r *CertificateRenewalSQL) (*sql.Rows, error)
	}{
		"due": {`cert.expires_at < \$1`, []driver.Value{at},
			func(r *CertificateRenewalSQL) (*sql.Rows, error) { return r.ListIPSecDueRows(ctx, at) }},
		"presenting interfaces": {`local_cert_id = \$1`, []driver.Value{7},
			func(r *CertificateRenewalSQL) (*sql.Rows, error) { return r.ListInterfacesPresentingCertRows(ctx, 7) }},
		"replaced ipsec": {`cur.id = old.renewed_to_id`, []driver.Value{at, later},
			func(r *CertificateRenewalSQL) (*sql.Rows, error) { return r.ListReplacedIPSecRows(ctx, at, later) }},
		"replaced openvpn": {`previous_certificate_pem`, []driver.Value{at},
			func(r *CertificateRenewalSQL) (*sql.Rows, error) { return r.ListReplacedOpenVPNRows(ctx, at) }},
	} {
		t.Run(name, func(t *testing.T) {
			db, mock := newIPSecMock(t)
			mock.ExpectQuery(tc.query).WithArgs(tc.args...).WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow(5))
			if got, err := firstInt(tc.call(NewCertificateRenewalSQL(db))); err != nil || got != 5 {
				t.Errorf("got %v, %v", got, err)
			}
			mock.ExpectQuery(tc.query).WillReturnError(down)
			if _, err := firstInt(tc.call(NewCertificateRenewalSQL(db))); !errors.Is(err, down) {
				t.Errorf("a failed query returned %v", err)
			}
		})
	}
	for name, tc := range map[string]struct {
		args []driver.Value
		call func(r *CertificateRenewalSQL) error
	}{
		"link":         {[]driver.Value{3, 9}, func(r *CertificateRenewalSQL) error { return r.LinkRenewedIPSecCertificate(ctx, 3, 9) }},
		"set previous": {[]driver.Value{3, "pem"}, func(r *CertificateRenewalSQL) error { return r.SetPreviousOpenVPNCertificate(ctx, 3, "pem") }},
		"server": {[]driver.Value{3, "pem", "key"}, func(r *CertificateRenewalSQL) error {
			return r.SetOpenVPNServerCertificate(ctx, 3, "pem", "key")
		}},
		"copy previous": {[]driver.Value{3, 9}, func(r *CertificateRenewalSQL) error { return r.CopyPreviousOpenVPNCertificate(ctx, 3, 9) }},
	} {
		t.Run(name, func(t *testing.T) {
			db, mock := newIPSecMock(t)
			mock.ExpectExec(`UPDATE `).WithArgs(tc.args...).WillReturnResult(sqlmock.NewResult(0, 1))
			mock.ExpectExec(`UPDATE `).WillReturnError(down)
			if err := tc.call(NewCertificateRenewalSQL(db)); err != nil {
				t.Error(err)
			}
			if err := tc.call(NewCertificateRenewalSQL(db)); !errors.Is(err, down) {
				t.Errorf("a failed update returned %v", err)
			}
		})
	}
	t.Run("previous certificate", func(t *testing.T) {
		db, mock := newIPSecMock(t)
		r := NewCertificateRenewalSQL(db)
		mock.ExpectQuery(`previous_certificate_pem`).WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"v"}).AddRow("pem"))
		mock.ExpectQuery(`previous_certificate_pem`).WillReturnError(sql.ErrNoRows)
		mock.ExpectQuery(`previous_certificate_pem`).WillReturnError(down)
		if got, err := r.PreviousOpenVPNCertificate(ctx, 3); got != "pem" || err != nil {
			t.Errorf("got %q, %v", got, err)
		}
		if got, err := r.PreviousOpenVPNCertificate(ctx, 4); got != "" || err != nil {
			t.Errorf("unknown client: %q, %v", got, err)
		}
		if _, err := r.PreviousOpenVPNCertificate(ctx, 5); !errors.Is(err, down) {
			t.Errorf("a failed query returned %v", err)
		}
	})
}
