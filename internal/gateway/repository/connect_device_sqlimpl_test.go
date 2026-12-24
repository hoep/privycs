package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestConnectDeviceQueries(t *testing.T) {
	ctx := context.Background()
	db, mock := testutil.NewSQLMock(t)
	repo := NewConnectEnrollmentSQL(db)

	mock.ExpectQuery(`SELECT EXISTS`).WithArgs("site", "connect-laptop").
		WillReturnRows(sqlmock.NewRows([]string{"taken"}).AddRow(true))
	if taken, err := repo.DeviceNameTaken(ctx, "site", "connect-laptop"); err != nil || !taken {
		t.Errorf("DeviceNameTaken: %v %v", taken, err)
	}

	mock.ExpectExec(`GREATEST\(use_count - 1, 0\)`).WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.ReleaseTokenUse(ctx, 3); err != nil {
		t.Error(err)
	}

	mock.ExpectExec(`UPDATE openvpn_clients SET connect_peer_id`).WithArgs(9, 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := repo.LinkOpenVPNClient(ctx, 4, 9); err != nil {
		t.Error(err)
	}

	mock.ExpectQuery(`FROM openvpn_clients WHERE connect_peer_id`).WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"protocol", "id"}).AddRow("openvpn", 4))
	rows, err := repo.ListDeviceClientsRows(ctx, 9)
	if err != nil {
		t.Fatal(err)
	}
	if !rows.Next() || rows.Err() != nil {
		t.Error("no client")
	}
	_ = rows.Close()

	for name, run := range map[string]func() error{
		"sync": func() error { return repo.SyncDeviceClients(ctx, 9) },
		"move": func() error { return repo.MoveDeviceClients(ctx, 9, 10) },
	} {
		mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(`UPDATE ipsec_connections`).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := run(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		mock.ExpectExec(`UPDATE openvpn_clients`).WillReturnError(errors.New("gone"))
		if err := run(); err == nil {
			t.Errorf("%s: a failed update must be reported", name)
		}
	}

	mock.ExpectQuery(`FROM connect_client_credentials c`).WithArgs(9).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d", "e"}).AddRow("split", "", false, "", false))
	var tunnel, dns, routes string
	var router, nat bool
	if err := repo.GetDeviceTokenRow(ctx, 9).Scan(&tunnel, &dns, &router, &routes, &nat); err != nil || tunnel != "split" {
		t.Errorf("token: %q %v", tunnel, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Error(err)
	}
}

func TestShieldConnectionSQL_GetShieldClientSiteRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`interface_role = 'overlay_clients'`).WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id", "agent_id"}).AddRow(2, "site"))
	var id int
	var agent string
	if err := NewShieldConnectionSQL(db).GetShieldClientSiteRow(context.Background(), 5).Scan(&id, &agent); err != nil || id != 2 || agent != "site" {
		t.Errorf("%d %q %v", id, agent, err)
	}
}
