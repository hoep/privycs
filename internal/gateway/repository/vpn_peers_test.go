package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/pkg/testutil"
	"github.com/lib/pq"
)

func newVPNPeersRepoForTest(t *testing.T) (*VPNPeersRepository, sqlmock.Sqlmock) {
	t.Helper()
	db, mock := testutil.NewSQLMock(t)
	return NewVPNPeersRepository(db), mock
}

var vpnPeerReturnColumns = []string{
	"id", "peer_name", "user_id", "interface_id", "peer_type", "public_key", "preshared_key",
	"vpn_ip", "allowed_ips", "endpoint", "persistent_keepalive", "is_active", "last_handshake",
	"created_at", "updated_at", "created_by",
}

var vpnPeerJoinedColumns = []string{
	"id", "peer_name", "user_id", "interface_id", "peer_type", "public_key", "preshared_key",
	"vpn_ip", "allowed_ips", "endpoint", "persistent_keepalive", "is_active", "last_handshake",
	"created_at", "updated_at", "created_by", "user_email", "interface_name",
}

var vpnPeerListColumns = []string{
	"id", "peer_name", "user_id", "interface_id", "peer_type", "public_key", "preshared_key",
	"vpn_ip", "allowed_ips", "endpoint", "persistent_keepalive", "is_active", "last_handshake",
	"created_at", "updated_at", "user_email", "interface_name",
}

func vpnPeerRow(cols []string, id string) *sqlmock.Rows {
	now := time.Now().Truncate(time.Second)
	r := sqlmock.NewRows(cols)
	pubKey := "pk"
	psk := "psk"
	ep := "1.2.3.4:51820"
	by := "alice"
	uid := "uid-1"
	switch len(cols) {
	case 16:
		r.AddRow(id, "peer-1", &uid, 1, "wireguard", &pubKey, &psk, "10.0.0.5",
			pq.StringArray{"10.0.0.5/32"}, &ep, 25, true, nil, now, now, &by)
	case 17:
		r.AddRow(id, "peer-1", &uid, 1, "wireguard", &pubKey, &psk, "10.0.0.5",
			pq.StringArray{"10.0.0.5/32"}, &ep, 25, true, nil, now, now,
			"alice@example.com", "wg0")
	case 18:
		r.AddRow(id, "peer-1", &uid, 1, "wireguard", &pubKey, &psk, "10.0.0.5",
			pq.StringArray{"10.0.0.5/32"}, &ep, 25, true, nil, now, now, &by,
			"alice@example.com", "wg0")
	}
	return r
}

// ===== CreateVPNPeer =====

func TestVPNPeersRepo_Create_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO vpn_peers`).
		WillReturnRows(vpnPeerRow(vpnPeerReturnColumns, "p-1"))
	by := "alice"
	got, err := r.CreateVPNPeer(context.Background(), &CreateVPNPeerRequest{
		PeerName: "alice-laptop", InterfaceID: 1, VPNIP: "10.0.0.5",
		AllowedIPs: []string{"10.0.0.5/32"}, CreatedBy: &by,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "p-1" {
		t.Errorf("got %+v", got)
	}
}

func TestVPNPeersRepo_Create_InvalidPeerType(t *testing.T) {
	t.Parallel()
	r, _ := newVPNPeersRepoForTest(t)
	_, err := r.CreateVPNPeer(context.Background(), &CreateVPNPeerRequest{PeerType: "ipsec"})
	if err == nil {
		t.Fatal("invalid peer_type should be rejected")
	}
}

func TestVPNPeersRepo_Create_DuplicatePubKey(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO vpn_peers`).
		WillReturnError(&pq.Error{Code: "23505", Constraint: "unique_interface_public_key"})
	_, err := r.CreateVPNPeer(context.Background(), &CreateVPNPeerRequest{PeerName: "x"})
	if err == nil || !strings.Contains(err.Error(), "public key") {
		t.Errorf("err = %v", err)
	}
}

func TestVPNPeersRepo_Create_DuplicateVPNIP(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO vpn_peers`).
		WillReturnError(&pq.Error{Code: "23505", Constraint: "unique_interface_vpn_ip"})
	_, err := r.CreateVPNPeer(context.Background(), &CreateVPNPeerRequest{PeerName: "x", VPNIP: "10.0.0.5"})
	if err == nil || !strings.Contains(err.Error(), "already allocated") {
		t.Errorf("err = %v", err)
	}
}

func TestVPNPeersRepo_Create_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`INSERT INTO vpn_peers`).WillReturnError(errors.New("boom"))
	_, err := r.CreateVPNPeer(context.Background(), &CreateVPNPeerRequest{PeerName: "x"})
	if err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetVPNPeer =====

func TestVPNPeersRepo_GetVPNPeer_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers vp.*WHERE vp\.id = \$1`).
		WithArgs("p-1").
		WillReturnRows(vpnPeerRow(vpnPeerJoinedColumns, "p-1"))
	got, err := r.GetVPNPeer(context.Background(), "p-1")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "p-1" || got.UserEmail != "alice@example.com" {
		t.Errorf("got %+v", got)
	}
}

func TestVPNPeersRepo_GetVPNPeer_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers`).WillReturnError(errors.New("no rows in result set"))
	if _, err := r.GetVPNPeer(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== ListUserPeers / ListInterfacePeers =====

func TestVPNPeersRepo_ListUserPeers_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers vp.*WHERE vp\.user_id = \$1`).
		WithArgs("uid-1").
		WillReturnRows(vpnPeerRow(vpnPeerListColumns, "p-1"))
	got, err := r.ListUserPeers(context.Background(), "uid-1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestVPNPeersRepo_ListUserPeers_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers`).WillReturnError(errors.New("boom"))
	if _, err := r.ListUserPeers(context.Background(), "uid"); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNPeersRepo_ListInterfacePeers_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers vp.*WHERE vp\.interface_id = \$1`).
		WithArgs(1).
		WillReturnRows(vpnPeerRow(vpnPeerListColumns, "p-1"))
	got, err := r.ListInterfacePeers(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("got %d", len(got))
	}
}

func TestVPNPeersRepo_ListInterfacePeers_QueryError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers`).WillReturnError(errors.New("boom"))
	if _, err := r.ListInterfacePeers(context.Background(), 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateVPNPeer =====

func TestVPNPeersRepo_UpdateVPNPeer_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`UPDATE vpn_peers SET`).
		WillReturnRows(vpnPeerRow(vpnPeerReturnColumns, "p-1"))
	got, err := r.UpdateVPNPeer(context.Background(), "p-1", &CreateVPNPeerRequest{PeerName: "new"})
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "p-1" {
		t.Errorf("got %+v", got)
	}
}

func TestVPNPeersRepo_UpdateVPNPeer_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`UPDATE vpn_peers`).WillReturnError(errors.New("no rows in result set"))
	if _, err := r.UpdateVPNPeer(context.Background(), "x", &CreateVPNPeerRequest{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNPeersRepo_UpdateVPNPeer_DuplicatePubKey(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`UPDATE vpn_peers`).
		WillReturnError(&pq.Error{Code: "23505", Constraint: "unique_interface_public_key"})
	_, err := r.UpdateVPNPeer(context.Background(), "p-1", &CreateVPNPeerRequest{})
	if err == nil || !strings.Contains(err.Error(), "public key") {
		t.Errorf("err = %v", err)
	}
}

func TestVPNPeersRepo_UpdateVPNPeer_DuplicateVPNIP(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`UPDATE vpn_peers`).
		WillReturnError(&pq.Error{Code: "23505", Constraint: "unique_interface_vpn_ip"})
	_, err := r.UpdateVPNPeer(context.Background(), "p-1", &CreateVPNPeerRequest{VPNIP: "10.0.0.5"})
	if err == nil || !strings.Contains(err.Error(), "already allocated") {
		t.Errorf("err = %v", err)
	}
}

// ===== DeleteVPNPeer =====

func TestVPNPeersRepo_DeleteVPNPeer_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`DELETE FROM vpn_peers WHERE id`).
		WithArgs("p-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.DeleteVPNPeer(context.Background(), "p-1"); err != nil {
		t.Fatal(err)
	}
}

func TestVPNPeersRepo_DeleteVPNPeer_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`DELETE FROM vpn_peers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.DeleteVPNPeer(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNPeersRepo_DeleteVPNPeer_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`DELETE FROM vpn_peers`).WillReturnError(errors.New("boom"))
	if err := r.DeleteVPNPeer(context.Background(), "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateLastHandshake =====

func TestVPNPeersRepo_UpdateLastHandshake_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	now := time.Now()
	mock.ExpectExec(`UPDATE vpn_peers\s+SET last_handshake = \$1`).
		WithArgs(now, "p-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateLastHandshake(context.Background(), "p-1", now); err != nil {
		t.Fatal(err)
	}
}

func TestVPNPeersRepo_UpdateLastHandshake_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateLastHandshake(context.Background(), "x", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNPeersRepo_UpdateLastHandshake_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers`).WillReturnError(errors.New("boom"))
	if err := r.UpdateLastHandshake(context.Background(), "p", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== UpdateLastHandshakeByPublicKey =====

func TestVPNPeersRepo_UpdateLastHandshakeByPK_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers\s+SET last_handshake.*interface_id = \$2 AND public_key = \$3`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.UpdateLastHandshakeByPublicKey(context.Background(), 1, "pk", time.Now()); err != nil {
		t.Fatal(err)
	}
}

func TestVPNPeersRepo_UpdateLastHandshakeByPK_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.UpdateLastHandshakeByPublicKey(context.Background(), 1, "x", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNPeersRepo_UpdateLastHandshakeByPK_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers`).WillReturnError(errors.New("boom"))
	if err := r.UpdateLastHandshakeByPublicKey(context.Background(), 1, "x", time.Now()); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetUserVPNIP =====

func TestVPNPeersRepo_GetUserVPNIP_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`SELECT vpn_ip\s+FROM vpn_peers`).
		WithArgs("uid-1", 1).
		WillReturnRows(sqlmock.NewRows([]string{"vpn_ip"}).AddRow("10.0.0.5"))
	ip, err := r.GetUserVPNIP(context.Background(), "uid-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if ip != "10.0.0.5" {
		t.Errorf("got %q", ip)
	}
}

func TestVPNPeersRepo_GetUserVPNIP_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`SELECT vpn_ip`).WillReturnError(errors.New("no rows in result set"))
	if _, err := r.GetUserVPNIP(context.Background(), "uid", 1); err == nil {
		t.Fatal("expected error")
	}
}

// ===== GetPeerByPublicKey =====

func TestVPNPeersRepo_GetPeerByPublicKey_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers vp.*WHERE vp\.interface_id = \$1 AND vp\.public_key = \$2`).
		WithArgs(1, "pk").
		WillReturnRows(vpnPeerRow(vpnPeerJoinedColumns, "p-1"))
	got, err := r.GetPeerByPublicKey(context.Background(), 1, "pk")
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "p-1" {
		t.Errorf("got %+v", got)
	}
}

func TestVPNPeersRepo_GetPeerByPublicKey_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectQuery(`FROM vpn_peers`).WillReturnError(errors.New("no rows in result set"))
	if _, err := r.GetPeerByPublicKey(context.Background(), 1, "x"); err == nil {
		t.Fatal("expected error")
	}
}

// ===== SetPeerActive =====

func TestVPNPeersRepo_SetPeerActive_Happy(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers\s+SET is_active`).
		WithArgs(false, "p-1").
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := r.SetPeerActive(context.Background(), "p-1", false); err != nil {
		t.Fatal(err)
	}
}

func TestVPNPeersRepo_SetPeerActive_NotFound(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	if err := r.SetPeerActive(context.Background(), "x", true); err == nil {
		t.Fatal("expected error")
	}
}

func TestVPNPeersRepo_SetPeerActive_DBError(t *testing.T) {
	t.Parallel()
	r, mock := newVPNPeersRepoForTest(t)
	mock.ExpectExec(`UPDATE vpn_peers`).WillReturnError(errors.New("boom"))
	if err := r.SetPeerActive(context.Background(), "p", true); err == nil {
		t.Fatal("expected error")
	}
}
