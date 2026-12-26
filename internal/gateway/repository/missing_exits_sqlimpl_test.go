package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

func TestListDevicesWithoutExit(t *testing.T) {
	t.Parallel()
	cols := []string{"id", "name", "interface_id", "agent_id", "endpoint", "virtual_ip", "virtual_ipv6"}
	for _, tc := range []struct {
		name, table string
		list        func(context.Context, *sql.DB) ([]DeviceWithoutExit, error)
		want        DeviceWithoutExit
	}{
		{"wireguard", `FROM wireguard_peers p`, ListWireGuardDevicesWithoutExit, DeviceWithoutExit{ID: 1, Name: "phone", InterfaceID: 2, AgentID: "site-1", Endpoint: "203.0.113.9"}},
		{"ipsec", `FROM ipsec_connections c`, ListIPSecDevicesWithoutExit, DeviceWithoutExit{ID: 1, Name: "phone", InterfaceID: 2, AgentID: "site-1", VirtualIP: "10.0.0.2", VirtualIPv6: "fd00::2"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = db.Close() }()
			w := tc.want
			mock.ExpectQuery(tc.table).WillReturnRows(sqlmock.NewRows(cols).AddRow(w.ID, w.Name, w.InterfaceID, w.AgentID, w.Endpoint, w.VirtualIP, w.VirtualIPv6))
			if got, err := tc.list(context.Background(), db); err != nil || len(got) != 1 || got[0] != w {
				t.Errorf("got %+v, %v", got, err)
			}
			mock.ExpectQuery(tc.table).WillReturnError(errors.New("down"))
			if _, err := tc.list(context.Background(), db); err == nil {
				t.Error("a failed query was not reported")
			}
			mock.ExpectQuery(tc.table).WillReturnRows(sqlmock.NewRows(cols).AddRow("x", "", 2, "a", "", "", ""))
			if _, err := tc.list(context.Background(), db); err == nil {
				t.Error("an unreadable row was not reported")
			}
		})
	}
}
