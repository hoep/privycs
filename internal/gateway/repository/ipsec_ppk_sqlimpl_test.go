package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func ppkRepo(t *testing.T) (*IPSecSQL, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return NewIPSecSQL(db), mock
}

// GUARANTEE: a write that hits no row is an error, never a silent no-op: a
// PPK the caller believes stored but is not would leave the client without
// its key while the profile carries one.
func TestIPSecPPKWritesRequireOneRow(t *testing.T) {
	r, mock := ppkRepo(t)
	ctx := context.Background()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET pq_safe`).WithArgs(1, true, false).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE ipsec_connections SET ppk_id`).WithArgs(2, "ppk-x", "enc").WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE ipsec_connections AS c`).WithArgs(3, 4).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectExec(`UPDATE ipsec_connections AS c`).WithArgs(3, 4).WillReturnResult(sqlmock.NewResult(0, 1))

	if err := r.SetInterfacePPKPolicy(ctx, 1, true, false); err == nil {
		t.Error("SetInterfacePPKPolicy: 0 rows accepted")
	}
	if err := r.SetConnectionPPK(ctx, 2, "ppk-x", "enc"); err == nil {
		t.Error("SetConnectionPPK: 0 rows accepted")
	}
	if err := r.CopyConnectionPPK(ctx, 3, 4); err == nil {
		t.Error("CopyConnectionPPK: 0 rows accepted")
	}
	if err := r.CopyConnectionPPK(ctx, 3, 4); err != nil {
		t.Errorf("CopyConnectionPPK: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: the policy, the clients still without a key, the stored keys
// and the counts are read per interface.
func TestIPSecPPKReads(t *testing.T) {
	r, mock := ppkRepo(t)
	ctx := context.Background()
	mock.ExpectQuery(`SELECT COALESCE\(pq_safe, false\)`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c"}).AddRow(true, true, false))
	mock.ExpectQuery(`SELECT id FROM ipsec_connections`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(8).AddRow(9))
	mock.ExpectQuery(`SELECT id, ppk_id, ppk_secret_encrypted FROM ipsec_connections`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "p", "s"}).AddRow(7, "ppk-a", "enc-a"))
	mock.ExpectQuery(`SELECT COUNT\(\*\)`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"t", "w"}).AddRow(3, 1))

	p, err := r.GetInterfacePPKPolicy(ctx, 5)
	if err != nil || !p.PQSafe || !p.Required || p.IsRunning {
		t.Fatalf("policy = %+v, %v", p, err)
	}
	ids, err := r.ListConnectionsWithoutPPK(ctx, 5)
	if err != nil || len(ids) != 2 || ids[0] != 8 {
		t.Fatalf("missing = %v, %v", ids, err)
	}
	stored, err := r.ListInterfacePPKs(ctx, 5)
	if err != nil || len(stored) != 1 || stored[0] != (StoredIPSecPPK{ConnectionID: 7, PPKID: "ppk-a", SecretEncrypted: "enc-a"}) {
		t.Fatalf("stored = %+v, %v", stored, err)
	}
	total, with, err := r.CountInterfacePPKs(ctx, 5)
	if err != nil || total != 3 || with != 1 {
		t.Fatalf("count = %d/%d, %v", with, total, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// GUARANTEE: database errors (query, scan, exec, rows-affected) reach the
// caller; none is turned into an empty result or a success.
func TestIPSecPPKErrorsPropagate(t *testing.T) {
	r, mock := ppkRepo(t)
	ctx := context.Background()
	boom := sqlmock.ErrCancelled

	mock.ExpectExec(`UPDATE ipsec_interfaces SET pq_safe`).WillReturnError(boom)
	mock.ExpectExec(`UPDATE ipsec_connections SET ppk_id`).WillReturnError(boom)
	mock.ExpectExec(`UPDATE ipsec_connections AS c`).WillReturnError(boom)
	mock.ExpectExec(`UPDATE ipsec_connections AS c`).WillReturnResult(sqlmock.NewErrorResult(boom))
	mock.ExpectQuery(`SELECT id FROM ipsec_connections`).WillReturnError(boom)
	mock.ExpectQuery(`SELECT id FROM ipsec_connections`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("not-int"))
	mock.ExpectQuery(`SELECT id, ppk_id, ppk_secret_encrypted`).WillReturnError(boom)
	mock.ExpectQuery(`SELECT id, ppk_id, ppk_secret_encrypted`).WillReturnRows(sqlmock.NewRows([]string{"id", "p", "s"}).AddRow("x", "p", "s"))

	if r.SetInterfacePPKPolicy(ctx, 1, true, true) == nil {
		t.Error("SetInterfacePPKPolicy: exec error lost")
	}
	if r.SetConnectionPPK(ctx, 1, "p", "s") == nil {
		t.Error("SetConnectionPPK: exec error lost")
	}
	if r.CopyConnectionPPK(ctx, 1, 2) == nil {
		t.Error("CopyConnectionPPK: exec error lost")
	}
	if r.CopyConnectionPPK(ctx, 1, 2) == nil {
		t.Error("CopyConnectionPPK: rows-affected error lost")
	}
	if _, err := r.ListConnectionsWithoutPPK(ctx, 1); err == nil {
		t.Error("ListConnectionsWithoutPPK: query error lost")
	}
	if _, err := r.ListConnectionsWithoutPPK(ctx, 1); err == nil {
		t.Error("ListConnectionsWithoutPPK: scan error lost")
	}
	if _, err := r.ListInterfacePPKs(ctx, 1); err == nil {
		t.Error("ListInterfacePPKs: query error lost")
	}
	if _, err := r.ListInterfacePPKs(ctx, 1); err == nil {
		t.Error("ListInterfacePPKs: scan error lost")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
