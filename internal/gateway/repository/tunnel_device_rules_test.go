package repository

import (
	"context"
	"database/sql"
	"errors"
	"regexp"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/pkg/testutil"
)

// The devices of the three protocols number themselves independently, so every
// statement has to use the table of the protocol it was asked for.
func TestDeviceSite_ReadsTheTableOfTheProtocol(t *testing.T) {
	for protocol, table := range map[string]string{
		"wireguard": "wireguard_peers c JOIN wireguard_interfaces",
		"openvpn":   "openvpn_clients c JOIN openvpn_interfaces",
		"ipsec":     "ipsec_connections c JOIN ipsec_interfaces",
	} {
		db, mock := testutil.NewSQLMock(t)
		mock.ExpectQuery("FROM " + table).WithArgs(92).WillReturnRows(sqlmock.NewRows([]string{"agent", "provider"}).AddRow("site-1", 7))
		mock.ExpectQuery("FROM " + table).WithArgs(93).WillReturnError(sql.ErrNoRows)
		if site, provider, err := DeviceSite(context.Background(), db, protocol, 92); site != "site-1" || provider != 7 || err != nil {
			t.Errorf("%s: %q %d %v", protocol, site, provider, err)
		}
		if _, _, err := DeviceSite(context.Background(), db, protocol, 93); !errors.Is(err, sql.ErrNoRows) {
			t.Errorf("%s without a shield: %v", protocol, err)
		}
		if err := mock.ExpectationsWereMet(); err != nil {
			t.Errorf("%s: %v", protocol, err)
		}
	}
}

func TestIsSiteExit(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`(?s)SELECT EXISTS.*i.agent_id = \$2 AND i.interface_role = 'overlay_providers'`).WithArgs(5, "site-1").
		WillReturnRows(sqlmock.NewRows([]string{"ok"}).AddRow(true))
	if ok, err := IsSiteExit(context.Background(), db, 5, "site-1"); !ok || err != nil {
		t.Error(ok, err)
	}
}

func TestStoreTunnelRoundRobin_KeepsTheExit(t *testing.T) {
	for protocol, column := range map[string]string{"openvpn": "openvpn_client_id", "ipsec": "ipsec_connection_id"} {
		db, mock := testutil.NewSQLMock(t)
		mock.ExpectExec(`(?s)`+regexp.QuoteMeta("(server_interface_id, "+column+",")+`.*'`+protocol+`', 'wireguard', true\).*ON CONFLICT \(`+column+
			`\) WHERE `+column+` IS NOT NULL AND enabled = true DO UPDATE SET routing_policy = 'round_robin', [^']*round_robin_last_rotation = NULL, updated_at = NOW\(\)$`).
			WithArgs(7, 92, "asia", 600).WillReturnResult(sqlmock.NewResult(0, 1))
		if err := StoreTunnelRoundRobin(context.Background(), db, protocol, 92, 7, "asia", 600); err != nil {
			t.Errorf("%s: %v", protocol, err)
		}
	}
}

func TestSetOpenVPNClientExit(t *testing.T) {
	for protocol, set := range map[string]string{
		"wireguard": "SET routing_provider_peer_id = $2, openvpn_exit_id = NULL, exit_protocol = 'wireguard', updated_at",
		"openvpn":   "SET openvpn_exit_id = $2, routing_provider_peer_id = NULL, exit_protocol = 'openvpn', updated_at",
	} {
		db, mock := testutil.NewSQLMock(t)
		mock.ExpectExec(regexp.QuoteMeta(set)).WithArgs(92, 5).WillReturnResult(sqlmock.NewResult(0, 1))
		mock.ExpectExec(regexp.QuoteMeta(set)).WithArgs(93, 5).WillReturnResult(sqlmock.NewResult(0, 0))
		mock.ExpectExec(regexp.QuoteMeta(set)).WithArgs(94, 5).WillReturnError(errors.New("gone"))
		if ok, err := SetOpenVPNClientExit(context.Background(), db, 92, 5, protocol); !ok || err != nil {
			t.Errorf("%s: %v %v", protocol, ok, err)
		}
		if ok, err := SetOpenVPNClientExit(context.Background(), db, 93, 5, protocol); ok || err != nil {
			t.Errorf("%s without a rule: %v %v", protocol, ok, err)
		}
		if ok, err := SetOpenVPNClientExit(context.Background(), db, 94, 5, protocol); ok || err == nil {
			t.Errorf("%s: a failure was reported as stored", protocol)
		}
	}
}
