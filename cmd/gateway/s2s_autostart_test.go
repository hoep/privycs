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

type autostartCall struct {
	id                 int
	autostart, systemd bool
}

func recordAutostartState(calls *[]autostartCall) setWGAutostartState {
	return func(_ context.Context, id int, autostart, systemd bool) error {
		*calls = append(*calls, autostartCall{id, autostart, systemd})
		return nil
	}
}

// sendFailingFor fails set_interface_autostart for one interface name.
func sendFailingFor(failName string, sent *[]string) agentCommandFunc {
	return func(agentID, command string, args map[string]interface{}, _ time.Duration) (map[string]interface{}, error) {
		name, _ := args["interface_name"].(string)
		*sent = append(*sent, agentID+"/"+command+"/"+name)
		if name == failName {
			return nil, errors.New("agent command failed: boom")
		}
		return map[string]interface{}{"success": true}, nil
	}
}

func TestEnableWGAutostart_SiteFirstThenRow(t *testing.T) {
	var sent []string
	var states []autostartCall
	err := enableWGAutostart(context.Background(), sendFailingFor("", &sent), recordAutostartState(&states), "site-a", 4, "wg_A_to_B", true)
	if err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent[0] != "site-a/set_interface_autostart/wg_A_to_B" {
		t.Fatalf("unexpected commands: %v", sent)
	}
	if len(states) != 1 || states[0] != (autostartCall{4, true, true}) {
		t.Fatalf("row not updated: %v", states)
	}
}

func TestEnableWGAutostart_SiteRefusesNoRowChange(t *testing.T) {
	var sent []string
	var states []autostartCall
	err := enableWGAutostart(context.Background(), sendFailingFor("wg_A_to_B", &sent), recordAutostartState(&states), "site-a", 4, "wg_A_to_B", false)
	if err == nil || len(states) != 0 {
		t.Fatalf("a refused command must not change the row: err=%v states=%v", err, states)
	}
}

// First run: the list is seeded from the S2S links, this site's interfaces are
// enabled, the other site's stay pending.
func TestRepairS2SAutostart_SeedsAndEnablesOwnSite(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(s2sAutostartRepairKey).WillReturnError(sql.ErrNoRows)
	mock.ExpectQuery(`FROM site_to_site_links l`).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4).AddRow(9))
	mock.ExpectExec(`INSERT INTO system_config`).WithArgs(s2sAutostartRepairKey, "[4,9]").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id = ANY`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "obfuscation_enabled"}).
			AddRow(4, "site-a", "wg_A_to_B", false).
			AddRow(9, "site-b", "wg_B_to_A", false))
	mock.ExpectExec(`INSERT INTO system_config`).WithArgs(s2sAutostartRepairKey, "[9]").WillReturnResult(sqlmock.NewResult(0, 1))

	var sent []string
	var states []autostartCall
	if err := repairS2SAutostart(context.Background(), db, sendFailingFor("", &sent), recordAutostartState(&states), "site-a"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 1 || sent[0] != "site-a/set_interface_autostart/wg_A_to_B" {
		t.Fatalf("only this site's interface may be enabled: %v", sent)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// Later run: a failed command keeps the id, an id whose interface was deleted
// is dropped.
func TestRepairS2SAutostart_KeepsFailedDropsDeleted(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(s2sAutostartRepairKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("[4,5,7]"))
	mock.ExpectQuery(`FROM wireguard_interfaces WHERE id = ANY`).WillReturnRows(
		sqlmock.NewRows([]string{"id", "agent_id", "interface_name", "obfuscation_enabled"}).
			AddRow(4, "site-a", "wg_ok", false).
			AddRow(5, "site-a", "wg_fails", true))
	mock.ExpectExec(`INSERT INTO system_config`).WithArgs(s2sAutostartRepairKey, "[5]").WillReturnResult(sqlmock.NewResult(0, 1))

	var sent []string
	var states []autostartCall
	if err := repairS2SAutostart(context.Background(), db, sendFailingFor("wg_fails", &sent), recordAutostartState(&states), "site-a"); err != nil {
		t.Fatal(err)
	}
	if len(states) != 1 || states[0].id != 4 {
		t.Fatalf("only the enabled interface may be recorded: %v", states)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

// An empty list is never seeded again, so autostart an operator turns off
// later is left alone.
func TestRepairS2SAutostart_EmptyListIsFinal(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`SELECT value FROM system_config WHERE key`).WithArgs(s2sAutostartRepairKey).
		WillReturnRows(sqlmock.NewRows([]string{"value"}).AddRow("[]"))

	var sent []string
	if err := repairS2SAutostart(context.Background(), db, sendFailingFor("", &sent), recordAutostartState(&[]autostartCall{}), "site-a"); err != nil {
		t.Fatal(err)
	}
	if len(sent) != 0 {
		t.Fatalf("nothing may be sent: %v", sent)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
