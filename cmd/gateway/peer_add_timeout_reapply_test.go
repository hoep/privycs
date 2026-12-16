package main

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"

	"github.com/hoep/privycs/pkg/testutil"
)

func TestPeerReapplyAllowed_Fence(t *testing.T) {
	live := &peerReapplyRow{agentID: "site-1"}
	if !peerReapplyAllowed(live, "site-1") {
		t.Fatal("a live row on the same site must be repeated")
	}
	if peerReapplyAllowed(&peerReapplyRow{agentID: "site-1", pending: true}, "site-1") {
		t.Fatal("a peer being deleted must not be added again")
	}
	if peerReapplyAllowed(&peerReapplyRow{agentID: "site-2"}, "site-1") {
		t.Fatal("a peer that belongs to another site now must not be sent here")
	}
	if peerReapplyAllowed(nil, "site-1") {
		t.Fatal("a deleted peer must not be added again")
	}
}

func TestLoadPeerReapplyRow_BuildsPayloadFromRow(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers p\s+JOIN wireguard_interfaces i`).WithArgs(7).WillReturnRows(
		sqlmock.NewRows([]string{"agent_id", "interface_name", "obf", "public_key", "allowed_ips", "endpoint", "keepalive", "psk", "wg_ip", "pending"}).
			AddRow("site-1", "wg0", true, "PUB", "10.0.0.2/32, fd00::2/128", "", 25, "ENC", "10.0.0.2/32", false))
	row, err := loadPeerReapplyRow(context.Background(), db, 7)
	if err != nil {
		t.Fatal(err)
	}
	if row.agentID != "site-1" || row.payload.InterfaceName != "wg0" || !row.obfuscated || row.psk != "ENC" ||
		!reflect.DeepEqual(row.payload.AllowedIPs, []string{"10.0.0.2/32", "fd00::2/128"}) || row.payload.PersistentKeepalive != 25 {
		t.Fatalf("unexpected row: %+v", row)
	}
	if row.payload.WgInterfaceIP != "10.0.0.2/32" {
		t.Fatalf("a stored tunnel address must be used as is, got %q", row.payload.WgInterfaceIP)
	}
	if row.payload.PresharedKey != "" {
		t.Fatal("the payload must not carry the stored (encrypted) key; it is decrypted only when sent")
	}
}

func TestLoadPeerReapplyRow_Gone(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.ExpectQuery(`FROM wireguard_peers p`).WithArgs(9).WillReturnError(sql.ErrNoRows)
	if _, err := loadPeerReapplyRow(context.Background(), db, 9); !errors.Is(err, errPeerGone) {
		t.Fatalf("want errPeerGone, got %v", err)
	}
}

func TestCommandTracker_TimeoutHookRuns(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	mock.MatchExpectationsInOrder(false)
	for i := 0; i < 4; i++ {
		mock.ExpectExec(`.`).WillReturnResult(sqlmock.NewResult(0, 1))
	}
	ct := NewCommandTracker(db)
	var got *Command
	ct.SetTimeoutHook(func(c *Command) { got = c })
	cmd := NewCommand(CommandTypePeerAdd, CommandPayload{}, "site-1", "u", "admin")
	ct.mu.Lock()
	ct.commands[cmd.ID] = cmd
	ct.mu.Unlock()
	_ = ct.handleTimeout(context.Background(), cmd.ID)
	if got == nil || got.ID != cmd.ID {
		t.Fatal("the timeout hook must see the timed-out command")
	}
}

func TestTunnelAddressFromAllowedIPs(t *testing.T) {
	cases := map[string][]string{
		"10.18.0.3/32,fd42:18::3/128": {"10.18.0.3/32", "fd42:18::3/128"},
		"10.100.50.254/32":            {"10.100.50.254/32", "192.168.40.0/24"},
		"192.168.40.0/24":             {"192.168.40.0/24"},
		"":                            nil,
	}
	for want, in := range cases {
		if got := tunnelAddressFromAllowedIPs(in); got != want {
			t.Errorf("%v: got %q want %q", in, got, want)
		}
	}
}
