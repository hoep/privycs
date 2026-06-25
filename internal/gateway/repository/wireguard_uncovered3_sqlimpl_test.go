package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// newWGMock builds a regexp-matching sqlmock pair for WireGuardSQL tests.
func newWGMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

var errWG3 = errors.New("wg3 boom")

// --- interface exec setters ------------------------------------------------

func TestWireGuardSQL_SetInterfaceStatus(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_interfaces SET status`).
		WithArgs("active", 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetInterfaceStatus(context.Background(), 4, "active"); err != nil {
		t.Fatalf("SetInterfaceStatus: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetInterfaceSystemdEnabled(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_interfaces SET systemd_enabled`).
		WithArgs(true, 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetInterfaceSystemdEnabled(context.Background(), 4, true); err != nil {
		t.Fatalf("SetInterfaceSystemdEnabled: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeleteInterface(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM wireguard_interfaces WHERE id`).
		WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).DeleteInterface(context.Background(), 4); err != nil {
		t.Fatalf("DeleteInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetInterfaceAddress(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_interfaces SET address`).
		WithArgs("10.8.0.1/24", 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetInterfaceAddress(context.Background(), 4, "10.8.0.1/24"); err != nil {
		t.Fatalf("SetInterfaceAddress: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetInterfaceAutostartByName(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_interfaces SET autostart = true`).
		WithArgs("agent-1", "wg0").WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetInterfaceAutostartByName(context.Background(), "agent-1", "wg0"); err != nil {
		t.Fatalf("SetInterfaceAutostartByName: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- interface scalar getters ----------------------------------------------

func TestWireGuardSQL_GetInterfaceIDByNameAndAgent(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id FROM wireguard_interfaces WHERE interface_name`).
		WithArgs("wg0", "agent-1").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(4))
	id, err := NewWireGuardSQL(db).GetInterfaceIDByNameAndAgent(context.Background(), "wg0", "agent-1")
	if err != nil || id != 4 {
		t.Fatalf("got id=%d err=%v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceIDByNameAndAgent_NoRows(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT id FROM wireguard_interfaces WHERE interface_name`).
		WithArgs("wg0", "agent-1").WillReturnError(sql.ErrNoRows)
	id, err := NewWireGuardSQL(db).GetInterfaceIDByNameAndAgent(context.Background(), "wg0", "agent-1")
	if err != nil || id != 0 {
		t.Fatalf("got id=%d err=%v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_IsInterfaceObfuscationEnabled(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`obfuscation_enabled`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"e"}).AddRow(true))
	enabled, err := NewWireGuardSQL(db).IsInterfaceObfuscationEnabled(context.Background(), 4)
	if err != nil || !enabled {
		t.Fatalf("got enabled=%v err=%v", enabled, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceAddress(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT address FROM wireguard_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"address"}).AddRow("10.8.0.1/24"))
	addr, err := NewWireGuardSQL(db).GetInterfaceAddress(context.Background(), 4)
	if err != nil || addr.String != "10.8.0.1/24" {
		t.Fatalf("got addr=%v err=%v", addr, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceName(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT interface_name FROM wireguard_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"name"}).AddRow("wg0"))
	name, err := NewWireGuardSQL(db).GetInterfaceName(context.Background(), 4)
	if err != nil || name != "wg0" {
		t.Fatalf("got name=%s err=%v", name, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceOverlayProviderID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT overlay_provider_interface_id FROM wireguard_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(int64(7)))
	id, err := NewWireGuardSQL(db).GetInterfaceOverlayProviderID(context.Background(), 4)
	if err != nil || !id.Valid || id.Int64 != 7 {
		t.Fatalf("got id=%v err=%v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceAgentID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT agent_id FROM wireguard_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))
	agentID, err := NewWireGuardSQL(db).GetInterfaceAgentID(context.Background(), 4)
	if err != nil || agentID != "agent-1" {
		t.Fatalf("got agent=%s err=%v", agentID, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceRole(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COALESCE\(interface_role`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("server"))
	role, err := NewWireGuardSQL(db).GetInterfaceRole(context.Background(), 4)
	if err != nil || role != "server" {
		t.Fatalf("got role=%s err=%v", role, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetInterfaceRoleRaw(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT interface_role FROM wireguard_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"role"}).AddRow("server"))
	role, err := NewWireGuardSQL(db).GetInterfaceRoleRaw(context.Background(), 4)
	if err != nil || !role.Valid || role.String != "server" {
		t.Fatalf("got role=%v err=%v", role, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountInterfacesOnAgentByPort(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_interfaces WHERE agent_id`).
		WithArgs("agent-1", 51820).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	n, err := NewWireGuardSQL(db).CountInterfacesOnAgentByPort(context.Background(), "agent-1", 51820)
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountInterfacesOnAgentByName(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_interfaces WHERE agent_id`).
		WithArgs("agent-1", "wg0").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(2))
	n, err := NewWireGuardSQL(db).CountInterfacesOnAgentByName(context.Background(), "agent-1", "wg0")
	if err != nil || n != 2 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountInterfacesWithOverlayProvider(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_interfaces WHERE overlay_provider_interface_id`).
		WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(3))
	n, err := NewWireGuardSQL(db).CountInterfacesWithOverlayProvider(context.Background(), 7)
	if err != nil || n != 3 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountInterfacesByName(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_interfaces WHERE interface_name`).
		WithArgs("wg0").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	n, err := NewWireGuardSQL(db).CountInterfacesByName(context.Background(), "wg0")
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_ListInterfaceAllowedIPs(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT allowed_ips FROM wireguard_peers`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"allowed_ips"}).AddRow("10.8.0.2/32").AddRow("10.8.0.3/32"))
	ips, err := NewWireGuardSQL(db).ListInterfaceAllowedIPs(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListInterfaceAllowedIPs: %v", err)
	}
	if len(ips) != 2 || ips[0] != "10.8.0.2/32" {
		t.Errorf("got %v", ips)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_ListInterfaceAllowedIPs_QueryError(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT allowed_ips FROM wireguard_peers`).
		WithArgs(4).WillReturnError(errWG3)
	if _, err := NewWireGuardSQL(db).ListInterfaceAllowedIPs(context.Background(), 4); !errors.Is(err, errWG3) {
		t.Fatalf("expected error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- peer exec setters / deletes -------------------------------------------

func TestWireGuardSQL_SetPeerCountryCode(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET country_code`).
		WithArgs("US", 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerCountryCode(context.Background(), 9, "US"); err != nil {
		t.Fatalf("SetPeerCountryCode: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeletePeersByInterfaceID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE interface_id`).
		WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 3))
	if err := NewWireGuardSQL(db).DeletePeersByInterfaceID(context.Background(), 4); err != nil {
		t.Fatalf("DeletePeersByInterfaceID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeletePeer(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE id`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewWireGuardSQL(db).DeletePeer(context.Background(), 9)
	if err != nil {
		t.Fatalf("DeletePeer: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerEncryptedPrivateKey(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET private_key_encrypted`).
		WithArgs("enc", 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerEncryptedPrivateKey(context.Background(), 9, "enc"); err != nil {
		t.Fatalf("SetPeerEncryptedPrivateKey: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerEncryptedPresharedKey(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET preshared_key_encrypted`).
		WithArgs("enc", 9).WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewWireGuardSQL(db).SetPeerEncryptedPresharedKey(context.Background(), 9, "enc")
	if err != nil {
		t.Fatalf("SetPeerEncryptedPresharedKey: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerEncryptedKeys(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET private_key_encrypted = \$1, preshared_key_encrypted`).
		WithArgs("enc1", "enc2", 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerEncryptedKeys(context.Background(), 9, "enc1", "enc2"); err != nil {
		t.Fatalf("SetPeerEncryptedKeys: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerInConfigFile(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET in_config_file`).
		WithArgs(true, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerInConfigFile(context.Background(), 9, true); err != nil {
		t.Fatalf("SetPeerInConfigFile: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerDNSOnly(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET dns_only`).
		WithArgs(true, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerDNSOnly(context.Background(), 9, true); err != nil {
		t.Fatalf("SetPeerDNSOnly: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_ClearPeerObfuscationOverrides(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET obfuscation_overrides = NULL`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).ClearPeerObfuscationOverrides(context.Background(), 9); err != nil {
		t.Fatalf("ClearPeerObfuscationOverrides: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerObfuscationOverrides(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET obfuscation_overrides`).
		WithArgs(`{"jc":4}`, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerObfuscationOverrides(context.Background(), 9, []byte(`{"jc":4}`)); err != nil {
		t.Fatalf("SetPeerObfuscationOverrides: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeletePeerByOwner(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM wireguard_peers WHERE id = \$1 AND user_id`).
		WithArgs(9, "user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewWireGuardSQL(db).DeletePeerByOwner(context.Background(), 9, "user-1")
	if err != nil {
		t.Fatalf("DeletePeerByOwner: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeletePeerBypassNetworks(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM peer_bypass_networks WHERE peer_id`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 2))
	if err := NewWireGuardSQL(db).DeletePeerBypassNetworks(context.Background(), 9); err != nil {
		t.Fatalf("DeletePeerBypassNetworks: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeletePeerRoutingRules(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE peer_id`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).DeletePeerRoutingRules(context.Background(), 9); err != nil {
		t.Fatalf("DeletePeerRoutingRules: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_DeleteConnectClientCredentials(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM connect_client_credentials WHERE peer_id`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).DeleteConnectClientCredentials(context.Background(), 9); err != nil {
		t.Fatalf("DeleteConnectClientCredentials: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_UnmarkPeerPendingDeletion(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET pending_deletion = false`).
		WithArgs(9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).UnmarkPeerPendingDeletion(context.Background(), 9); err != nil {
		t.Fatalf("UnmarkPeerPendingDeletion: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerGeoInfo(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs("1.2.3.4", "US", "NYC", 40.7, -74.0, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerGeoInfo(context.Background(), 9, "1.2.3.4", "US", "NYC", 40.7, -74.0); err != nil {
		t.Fatalf("SetPeerGeoInfo: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerRTT(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET client_rtt_ms`).
		WithArgs(12.5, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerRTT(context.Background(), 9, 12.5); err != nil {
		t.Fatalf("SetPeerRTT: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- peer scalar getters / counts ------------------------------------------

func TestWireGuardSQL_GetPeerInterfaceID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT interface_id FROM wireguard_peers WHERE id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(4))
	id, err := NewWireGuardSQL(db).GetPeerInterfaceID(context.Background(), 9)
	if err != nil || id != 4 {
		t.Fatalf("got id=%d err=%v", id, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetPeerName(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT peer_name FROM wireguard_peers WHERE id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"peer_name"}).AddRow("laptop"))
	name, err := NewWireGuardSQL(db).GetPeerName(context.Background(), 9)
	if err != nil || name != "laptop" {
		t.Fatalf("got name=%s err=%v", name, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetPeerUserID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COALESCE\(user_id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"user_id"}).AddRow("user-1"))
	uid, err := NewWireGuardSQL(db).GetPeerUserID(context.Background(), 9)
	if err != nil || uid != "user-1" {
		t.Fatalf("got uid=%s err=%v", uid, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountPeersByInterfaceID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_peers WHERE interface_id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(5))
	n, err := NewWireGuardSQL(db).CountPeersByInterfaceID(context.Background(), 4)
	if err != nil || n != 5 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_PeerExists(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_peers WHERE id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	exists, err := NewWireGuardSQL(db).PeerExists(context.Background(), 9)
	if err != nil || !exists {
		t.Fatalf("got exists=%v err=%v", exists, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountPeersByPublicKeyOnInterface(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`COUNT\(\*\) FROM wireguard_peers WHERE interface_id = \$1 AND public_key`).
		WithArgs(4, "pubkey").WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(0))
	n, err := NewWireGuardSQL(db).CountPeersByPublicKeyOnInterface(context.Background(), 4, "pubkey")
	if err != nil || n != 0 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerGeoInfoWithoutIP(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers`).
		WithArgs("US", "NYC", 40.7, -74.0, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).SetPeerGeoInfoWithoutIP(context.Background(), 9, "US", "NYC", 40.7, -74.0); err != nil {
		t.Fatalf("SetPeerGeoInfoWithoutIP: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetPeerLastSeenAndCountry(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"ip", "cc"}).AddRow("1.2.3.4", "US"))
	ip, cc, err := NewWireGuardSQL(db).GetPeerLastSeenAndCountry(context.Background(), 9)
	if err != nil || ip.String != "1.2.3.4" || cc.String != "US" {
		t.Fatalf("got ip=%v cc=%v err=%v", ip, cc, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetPeerRTT(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT client_rtt_ms FROM wireguard_peers WHERE id`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"rtt"}).AddRow(12.5))
	rtt, err := NewWireGuardSQL(db).GetPeerRTT(context.Background(), 9)
	if err != nil || !rtt.Valid || rtt.Float64 != 12.5 {
		t.Fatalf("got rtt=%v err=%v", rtt, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_SetPeerRoutingProviderManual(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE peer_routing_rules`).
		WithArgs(7, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewWireGuardSQL(db).SetPeerRoutingProviderManual(context.Background(), 9, 7)
	if err != nil {
		t.Fatalf("SetPeerRoutingProviderManual: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_InsertManualPeerRoutingRule(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO peer_routing_rules`).
		WithArgs(1, 9, 7).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).InsertManualPeerRoutingRule(context.Background(), 1, 9, 7); err != nil {
		t.Fatalf("InsertManualPeerRoutingRule: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_AdvanceRoundRobinRotation(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE peer_routing_rules`).
		WithArgs(2, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewWireGuardSQL(db).AdvanceRoundRobinRotation(context.Background(), 5, 2); err != nil {
		t.Fatalf("AdvanceRoundRobinRotation: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_GetRoundRobinConfigByPeerRow(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM peer_routing_rules`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"id", "region", "interval", "idx", "last"}).
		AddRow(1, "eu", 300, 0, nil))
	var id, interval, idx int
	var region string
	var last interface{}
	err := NewWireGuardSQL(db).GetRoundRobinConfigByPeerRow(context.Background(), 9).Scan(&id, &region, &interval, &idx, &last)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_ManualExitForPeerRow(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM peer_routing_rules prr`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cc", "city", "lat"}).
		AddRow(7, "exit", "US", nil, nil))
	var id int
	var name, cc string
	var city, lat interface{}
	err := NewWireGuardSQL(db).ManualExitForPeerRow(context.Background(), 9).Scan(&id, &name, &cc, &city, &lat)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 || name != "exit" {
		t.Errorf("got id=%d name=%s", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_LowestLatencyExitForInterfaceRow(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"id", "name", "cc", "city", "lat"}).
		AddRow(7, "exit", "US", nil, 12.5))
	var id int
	var name, cc string
	var city, lat interface{}
	err := NewWireGuardSQL(db).LowestLatencyExitForInterfaceRow(context.Background(), 4).Scan(&id, &name, &cc, &city, &lat)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestWireGuardSQL_CountOverlayClientPeersByID(t *testing.T) {
	db, mock := newWGMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"n"}).AddRow(1))
	n, err := NewWireGuardSQL(db).CountOverlayClientPeersByID(context.Background(), 9)
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
