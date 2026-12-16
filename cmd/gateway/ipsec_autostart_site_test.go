package main

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/pkg/testutil"
)

func TestSetIPSecAutostartOnSite_SiteThenRow(t *testing.T) {
	var sent []string
	var rows []bool
	send := func(agentID, command string, args map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
		sent = append(sent, agentID+"/"+command)
		if args["interface_name"] != "ips-office" || args["autostart"] != false {
			t.Fatalf("unexpected args %v", args)
		}
		return map[string]interface{}{"success": true}, nil
	}
	setDB := func(_ context.Context, id int, on bool) error { rows = append(rows, on); return nil }

	if err := setIPSecAutostartOnSite(context.Background(), send, setDB, "site-1", 7, "ips-office", false); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent[0] != "site-1/ipsec_set_autostart" || len(rows) != 1 || rows[0] {
		t.Fatalf("sent=%v rows=%v", sent, rows)
	}
}

func TestSetIPSecAutostartOnSite_SiteRefusesRowUnchanged(t *testing.T) {
	send := func(string, string, map[string]interface{}, time.Duration) (map[string]interface{}, error) {
		return nil, errors.New("agent command failed: boom")
	}
	setDB := func(context.Context, int, bool) error { t.Fatal("row must not change"); return nil }
	if err := setIPSecAutostartOnSite(context.Background(), send, setDB, "site-1", 7, "x", true); err == nil {
		t.Fatal("want an error")
	}
}

func TestApplyIPSecAutostartTruthOnce_RunsOnce(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(ipsecAutostartTruthKey).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec(`UPDATE ipsec_interfaces SET autostart = true`).WillReturnResult(sqlmock.NewResult(0, 2))
	mock.ExpectExec(`INSERT INTO system_config`).WithArgs(ipsecAutostartTruthKey, "1").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := applyIPSecAutostartTruthOnce(context.Background(), db); err != nil {
		t.Fatal(err)
	}

	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(ipsecAutostartTruthKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("1"))
	if err := applyIPSecAutostartTruthOnce(context.Background(), db); err != nil {
		t.Fatal(err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("second run must only read the marker: %v", err)
	}
}
