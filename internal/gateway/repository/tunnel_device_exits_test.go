package repository

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

func TestListTunnelDevices(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	cols := []string{"rule", "protocol", "id", "name", "agent", "interface", "address", "country", "ip", "ip6",
		"policy", "preference", "region", "due", "index",
		"exit", "exit_protocol", "exit_name", "latency", "down", "exit_interface", "provider", "provider_protocol"}
	mock.ExpectQuery(`FROM openvpn_clients c.*UNION ALL.*FROM ipsec_connections c`).
		WillReturnRows(sqlmock.NewRows(cols).
			AddRow(1, "openvpn", 7, "tablet", "site", "ovn", "198.51.100.7", "AT", "10.94.0.2", "fd00::2",
				"geo_nearest", "any", "europe", true, 2, 9100, "wireguard", "FIRST", 12.5, true, 901, 901, "wireguard"))
	got, err := ListTunnelDevices(context.Background(), db)
	if err != nil {
		t.Fatal(err)
	}
	want := []TunnelDevice{{RuleID: 1, Protocol: "openvpn", ID: 7, Name: "tablet", AgentID: "site", InterfaceName: "ovn",
		RealAddress: "198.51.100.7", Country: "AT", VirtualIP: "10.94.0.2", VirtualIPv6: "fd00::2",
		Policy: "geo_nearest", Preference: "any", Region: "europe", Due: true, Index: 2,
		ExitID: 9100, ExitProtocol: "wireguard", ExitName: "FIRST", ExitLatency: 12.5, ExitDown: true, ExitInterfaceID: 901,
		ProviderID: 901, ProviderProtocol: "wireguard"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}

	mock.ExpectQuery(`FROM openvpn_clients`).WillReturnRows(sqlmock.NewRows(cols[:1]).AddRow(1))
	if _, err := ListTunnelDevices(context.Background(), db); err == nil {
		t.Error("an unreadable row must be reported")
	}
	mock.ExpectQuery(`FROM openvpn_clients`).WillReturnError(errors.New("gone"))
	if _, err := ListTunnelDevices(context.Background(), db); err == nil {
		t.Error("a failed query must be reported")
	}
}

func TestListWorkingExits(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	cols := []string{"id", "name", "country", "latency", "regions"}
	for protocol, table := range map[string]string{"wireguard": "wireguard_peers", "openvpn": "openvpn_overlay_exits"} {
		mock.ExpectQuery(`FROM ` + table).WithArgs(5).
			WillReturnRows(sqlmock.NewRows(cols).AddRow(3, "VIENNA", "AT", 9, "{europe}"))
		got, err := ListWorkingExits(context.Background(), db, 5, protocol)
		if err != nil {
			t.Fatal(err)
		}
		if want := []ProviderExit{{ID: 3, Name: "VIENNA", Country: "AT", Latency: 9, Regions: []string{"europe"}}}; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: %+v", protocol, got)
		}
	}
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnRows(sqlmock.NewRows(cols[:1]).AddRow(1))
	if _, err := ListWorkingExits(context.Background(), db, 5, "wireguard"); err == nil {
		t.Error("an unreadable row must be reported")
	}
	mock.ExpectQuery(`FROM wireguard_peers`).WillReturnError(errors.New("gone"))
	if _, err := ListWorkingExits(context.Background(), db, 5, "wireguard"); err == nil {
		t.Error("a failed query must be reported")
	}
}

func TestStampRuleRotation(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectExec(`UPDATE peer_routing_rules`).WithArgs(4, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := StampRuleRotation(context.Background(), db, 4, 1); err != nil {
		t.Error(err)
	}
}
