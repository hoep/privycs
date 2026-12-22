package main

import (
	"context"
	"reflect"
	"strings"
	"testing"

	sqlmock "github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
)

// Tests for site_to_site_rollback.go.

func s2sRollbackHandler(t *testing.T) (*SiteToSiteWizardHandler, sqlmock.Sqlmock, *AgentKeyManager) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	km := NewAgentKeyManager(nil, "k")
	gw := &Gateway{connectionPool: &ConnectionPoolManager{currentDB: db}, agentKeyManager: km}
	return &SiteToSiteWizardHandler{gateway: gw}, mock, km
}

func TestS2SRollback_splitCSVNonEmpty(t *testing.T) {
	cases := map[string][]string{
		"":                            nil,
		" , ,":                        nil,
		"10.0.0.0/24":                 {"10.0.0.0/24"},
		" 10.0.0.0/24 ,,10.1.0.0/16 ": {"10.0.0.0/24", "10.1.0.0/16"},
	}
	for in, want := range cases {
		if got := splitCSVNonEmpty(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitCSVNonEmpty(%q) = %#v, want %#v", in, got, want)
		}
	}
}

const s2sKeysSQL = `SELECT private_key_encrypted, public_key FROM wireguard_interfaces WHERE id = \$1 AND agent_id = \$2`

func TestS2SRollback_existingLinkKeys(t *testing.T) {
	h, mock, km := s2sRollbackHandler(t)
	priv, pub, err := generateWGKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	sealed, err := km.EncryptKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	_, otherPub, err := generateWGKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	cols := []string{"private_key_encrypted", "public_key"}

	// matching public key
	mock.ExpectQuery(s2sKeysSQL).WithArgs(4, "agent-a").WillReturnRows(sqlmock.NewRows(cols).AddRow(sealed, pub))
	keys, ok := h.existingLinkKeys(context.Background(), "agent-a", 4)
	if !ok || keys.priv != priv || keys.pub != pub {
		t.Fatalf("matching key: ok=%v keys=%+v", ok, keys)
	}

	// public key does not belong to the private key
	mock.ExpectQuery(s2sKeysSQL).WithArgs(4, "agent-a").WillReturnRows(sqlmock.NewRows(cols).AddRow(sealed, otherPub))
	if _, ok := h.existingLinkKeys(context.Background(), "agent-a", 4); ok {
		t.Fatal("mismatching public key must not be ok")
	}

	// empty private key
	mock.ExpectQuery(s2sKeysSQL).WithArgs(4, "agent-a").WillReturnRows(sqlmock.NewRows(cols).AddRow(nil, pub))
	if _, ok := h.existingLinkKeys(context.Background(), "agent-a", 4); ok {
		t.Fatal("missing private key must not be ok")
	}

	// no row
	mock.ExpectQuery(s2sKeysSQL).WithArgs(4, "agent-a").WillReturnRows(sqlmock.NewRows(cols))
	if _, ok := h.existingLinkKeys(context.Background(), "agent-a", 4); ok {
		t.Fatal("no row must not be ok")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

const (
	s2sPrevSQL   = `SELECT link_name, COALESCE\(site_a_subnet, ''\), site_a_lan_networks`
	s2sTuningSQL = `SELECT id::text, mtu, persistent_keepalive FROM site_to_site_links WHERE mtu IS NOT NULL OR persistent_keepalive IS NOT NULL`
)

var s2sPrevCols = []string{"link_name", "site_a_subnet", "site_a_lan_networks", "site_b_subnet", "site_b_lan_networks", "server_side"}

func TestS2SRollback_previousLinkRequestDefaults(t *testing.T) {
	h, mock, _ := s2sRollbackHandler(t)
	mock.ExpectQuery(s2sPrevSQL).WithArgs("L1").WillReturnRows(sqlmock.NewRows(s2sPrevCols).
		AddRow("hq-branch", "10.9.0.1/24", "192.168.1.0/24, 192.168.2.0/24", "10.9.0.2/24", nil, nil))
	mock.ExpectQuery(s2sTuningSQL).WillReturnRows(sqlmock.NewRows([]string{"id", "mtu", "persistent_keepalive"}).
		AddRow("other-link", 1380, 10))

	prev, err := h.previousLinkRequest(context.Background(), "L1")
	if err != nil {
		t.Fatal(err)
	}
	if prev.LinkName != "hq-branch" || prev.SiteA.Subnet != "10.9.0.1/24" || prev.SiteB.Subnet != "10.9.0.2/24" {
		t.Fatalf("fields: %+v", prev)
	}
	if !reflect.DeepEqual(prev.SiteA.LANNetworks, []string{"192.168.1.0/24", "192.168.2.0/24"}) || prev.SiteB.LANNetworks != nil {
		t.Fatalf("lan networks: %#v / %#v", prev.SiteA.LANNetworks, prev.SiteB.LANNetworks)
	}
	if prev.ServerSide != "a" || prev.MTU != 1420 || prev.PersistentKeepalive != 25 {
		t.Fatalf("defaults: side=%q mtu=%d ka=%d", prev.ServerSide, prev.MTU, prev.PersistentKeepalive)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}

func TestS2SRollback_previousLinkRequestStoredTuning(t *testing.T) {
	h, mock, _ := s2sRollbackHandler(t)
	mock.ExpectQuery(s2sPrevSQL).WithArgs("L1").WillReturnRows(sqlmock.NewRows(s2sPrevCols).
		AddRow("l", "", "", "", "", "b"))
	mock.ExpectQuery(s2sTuningSQL).WillReturnRows(sqlmock.NewRows([]string{"id", "mtu", "persistent_keepalive"}).
		AddRow("L1", 1380, nil))

	prev, err := h.previousLinkRequest(context.Background(), "L1")
	if err != nil {
		t.Fatal(err)
	}
	if prev.ServerSide != "b" || prev.MTU != 1380 || prev.PersistentKeepalive != 25 {
		t.Fatalf("got side=%q mtu=%d ka=%d", prev.ServerSide, prev.MTU, prev.PersistentKeepalive)
	}
}

func TestS2SRollback_previousLinkRequestNoRow(t *testing.T) {
	h, mock, _ := s2sRollbackHandler(t)
	mock.ExpectQuery(s2sPrevSQL).WithArgs("missing").WillReturnRows(sqlmock.NewRows(s2sPrevCols))
	if _, err := h.previousLinkRequest(context.Background(), "missing"); err == nil {
		t.Fatal("expected an error for a missing link")
	}
}

func TestS2SRollback_removeFailedLinkSide(t *testing.T) {
	h, _, _ := s2sRollbackHandler(t)
	if err := h.removeFailedLinkSide(context.Background(), nil, "  ", "wg-s2s", 3); err != nil {
		t.Fatalf("empty agent id: %v", err)
	}
	if err := h.removeFailedLinkSide(context.Background(), nil, "agent-a", "", 3); err != nil {
		t.Fatalf("empty interface name: %v", err)
	}
	err := h.removeFailedLinkSide(context.Background(), nil, "agent-a", "wg-s2s", 3)
	if err == nil || !strings.Contains(err.Error(), "offline") {
		t.Fatalf("nil agent: expected offline error, got %v", err)
	}
}
