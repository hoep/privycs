package main

import (
	"context"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/lib/pq"

	"github.com/hoep/privycs/pkg/testutil"
)

func TestApplyIPSecLoadedConns_OnlyActiveInactiveRows(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE ipsec_interfaces\s+SET status = CASE WHEN interface_name = ANY\(\$2\).*status IN \('active', 'inactive'\)`).
		WithArgs("site-1", pq.Array([]string{"ips-office"})).
		WillReturnResult(sqlmock.NewResult(0, 2))
	n, err := applyIPSecLoadedConns(context.Background(), db, "site-1", []string{"ips-office"})
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
