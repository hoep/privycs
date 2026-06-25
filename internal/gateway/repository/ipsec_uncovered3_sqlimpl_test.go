package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

func newIPSecMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

// --- simple getters / setters ---------------------------------------------

func TestIPSecSQL_GetInterfaceNameByID(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT interface_name FROM ipsec_interfaces WHERE id`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"interface_name"}).AddRow("ipsec0"))
	name, err := NewIPSecSQL(db).GetInterfaceNameByID(context.Background(), 3)
	if err != nil || name != "ipsec0" {
		t.Fatalf("got name=%q err=%v", name, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetInterfaceActiveAndRunning(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET status = 'active', is_running = true`).
		WithArgs(4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetInterfaceActiveAndRunning(context.Background(), 4); err != nil {
		t.Fatalf("SetInterfaceActiveAndRunning: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetConnectionEncryptedPSK(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections SET psk_encrypted`).
		WithArgs("blob", 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetConnectionEncryptedPSK(context.Background(), 5, "blob"); err != nil {
		t.Fatalf("SetConnectionEncryptedPSK: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SetConnectionEncryptedEAPPassword(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections SET eap_password_encrypted`).
		WithArgs("blob", 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).SetConnectionEncryptedEAPPassword(context.Background(), 5, "blob"); err != nil {
		t.Fatalf("SetConnectionEncryptedEAPPassword: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfaceCAID(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT ca_id FROM ipsec_interfaces WHERE id`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"ca_id"}).AddRow(9))
	caID, err := NewIPSecSQL(db).GetInterfaceCAID(context.Background(), 4)
	if err != nil || !caID.Valid || caID.Int64 != 9 {
		t.Fatalf("got caID=%+v err=%v", caID, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteConnection(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_connections WHERE id`).
		WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).DeleteConnection(context.Background(), 5); err != nil {
		t.Fatalf("DeleteConnection: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteConnectionByOwner(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_connections WHERE id = \$1 AND user_id`).
		WithArgs(5, "user-1").WillReturnResult(sqlmock.NewResult(0, 1))
	res, err := NewIPSecSQL(db).DeleteConnectionByOwner(context.Background(), 5, "user-1")
	if err != nil {
		t.Fatalf("DeleteConnectionByOwner: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- twin sync methods (high statement count) ------------------------------

func TestIPSecSQL_SyncConnectionFieldsToClone(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections AS c SET`).
		WithArgs(2, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	changed, err := NewIPSecSQL(db).SyncConnectionFieldsToClone(context.Background(), 1, 2)
	if err != nil || !changed {
		t.Fatalf("got changed=%v err=%v", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SyncConnectionFieldsToClone_NoChange(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections AS c SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))
	changed, err := NewIPSecSQL(db).SyncConnectionFieldsToClone(context.Background(), 1, 2)
	if err != nil || changed {
		t.Fatalf("got changed=%v err=%v", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SyncConnectionFieldsToClone_Error(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	wantErr := errors.New("sync failed")
	mock.ExpectExec(`UPDATE ipsec_connections AS c SET`).WillReturnError(wantErr)
	if _, err := NewIPSecSQL(db).SyncConnectionFieldsToClone(context.Background(), 1, 2); !errors.Is(err, wantErr) {
		t.Fatalf("expected error, got %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SyncInterfaceFieldsToClone(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces AS c SET`).
		WithArgs(2, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	changed, err := NewIPSecSQL(db).SyncInterfaceFieldsToClone(context.Background(), 1, 2)
	if err != nil || !changed {
		t.Fatalf("got changed=%v err=%v", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SyncBypassNetworksToClone_NoDiff(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS`).
		WithArgs(1, 2).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	changed, err := NewIPSecSQL(db).SyncBypassNetworksToClone(context.Background(), 1, 2)
	if err != nil || changed {
		t.Fatalf("got changed=%v err=%v", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_SyncBypassNetworksToClone_Diff(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS`).
		WithArgs(1, 2).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	mock.ExpectBegin()
	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks WHERE connection_id`).
		WithArgs(2).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`INSERT INTO ipsec_bypass_networks`).
		WithArgs(2, 1).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	changed, err := NewIPSecSQL(db).SyncBypassNetworksToClone(context.Background(), 1, 2)
	if err != nil || !changed {
		t.Fatalf("got changed=%v err=%v", changed, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_RevokeCertsOnCloneCAByCN(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_certificates`).
		WithArgs(3, "client.example", "superseded").
		WillReturnResult(sqlmock.NewResult(0, 2))
	n, err := NewIPSecSQL(db).RevokeCertsOnCloneCAByCN(context.Background(), 3, "client.example", "superseded")
	if err != nil || n != 2 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_RepointConnectionsToCloneCert(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections SET remote_cert_id`).
		WithArgs(55, int64(40)).WillReturnResult(sqlmock.NewResult(0, 3))
	n, err := NewIPSecSQL(db).RepointConnectionsToCloneCert(context.Background(), 55, 40)
	if err != nil || n != 3 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- row-handoff and RETURNING-row methods ---------------------------------

func TestIPSecSQL_InsertInterfaceRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_interfaces`).
		WillReturnRows(sqlmock.NewRows([]string{"id", "created_at", "updated_at"}).
			AddRow(7, time.Now(), time.Now()))
	args := make([]interface{}, 36)
	var id int
	var createdAt, updatedAt time.Time
	if err := NewIPSecSQL(db).InsertInterfaceRow(context.Background(), args...).Scan(&id, &createdAt, &updatedAt); err != nil {
		t.Fatalf("InsertInterfaceRow scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_UpdateInterfacePartial(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))
	args := make([]interface{}, 25)
	res, err := NewIPSecSQL(db).UpdateInterfacePartial(context.Background(), args...)
	if err != nil {
		t.Fatalf("UpdateInterfacePartial: %v", err)
	}
	if n, _ := res.RowsAffected(); n != 1 {
		t.Errorf("got rows=%d", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListTwinEntitiesByInterfaceRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_connections WHERE interface_id`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"id", "name", "remote_id"}).
			AddRow(1, "conn", "remote@example"))
	rows, err := NewIPSecSQL(db).ListTwinEntitiesByInterfaceRows(context.Background(), 4)
	if err != nil {
		t.Fatalf("ListTwinEntitiesByInterfaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_EnumerateCloneCAIDsByTwinChainRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_interfaces si`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"ca_id"}).AddRow(9))
	rows, err := NewIPSecSQL(db).EnumerateCloneCAIDsByTwinChainRows(context.Background(), 3)
	if err != nil {
		t.Fatalf("EnumerateCloneCAIDsByTwinChainRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_EnumerateCloneCAsWithAgentByTwinChainRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`JOIN ipsec_certificate_authorities cca`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"ca_id", "agent_id"}).AddRow(9, "agent-1"))
	rows, err := NewIPSecSQL(db).EnumerateCloneCAsWithAgentByTwinChainRows(context.Background(), 3)
	if err != nil {
		t.Fatalf("EnumerateCloneCAsWithAgentByTwinChainRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FindLastRevokedCloneCertRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificates`).
		WithArgs(3, "client.example").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88))
	var id int
	if err := NewIPSecSQL(db).FindLastRevokedCloneCertRow(context.Background(), 3, "client.example").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 88 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertCloneCertificateRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_certificates`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(101))
	var id int
	err := NewIPSecSQL(db).InsertCloneCertificateRow(context.Background(), 3, "cn", "client", "serial", "pem", "enc",
		sql.NullString{String: "fp", Valid: true}, sql.NullTime{Time: time.Now(), Valid: true}, sql.NullTime{Time: time.Now(), Valid: true}).Scan(&id)
	if err != nil {
		t.Fatalf("InsertCloneCertificateRow scan: %v", err)
	}
	if id != 101 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_CountEnabledInterfacesByAgent(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM ipsec_interfaces`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(2))
	n, err := NewIPSecSQL(db).CountEnabledInterfacesByAgent(context.Background(), "agent-1")
	if err != nil || n != 2 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_FirstEnabledInterfaceByAgentRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_interfaces`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "ike", "esp"}).
			AddRow(1, "ipsec0", "aes256gcm16-sha384-ecp384", "aes256gcm16-sha384"))
	var id int
	var name, ike, esp string
	err := NewIPSecSQL(db).FirstEnabledInterfaceByAgentRow(context.Background(), "agent-1").Scan(&id, &name, &ike, &esp)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 1 || name != "ipsec0" {
		t.Errorf("got id=%d name=%s", id, name)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertConnectConnectionRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_connections`).
		WithArgs(1, "conn-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	var id int
	if err := NewIPSecSQL(db).InsertConnectConnectionRow(context.Background(), 1, "conn-1").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 42 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteIPSecRoutingRulesByConnection(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM peer_routing_rules`).
		WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 1))
	n, err := NewIPSecSQL(db).DeleteIPSecRoutingRulesByConnection(context.Background(), 5)
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertIPSecRoutingRuleViaInterfaceRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO peer_routing_rules`).
		WithArgs(5, 6, "shielded").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
	var id int
	if err := NewIPSecSQL(db).InsertIPSecRoutingRuleViaInterfaceRow(context.Background(), 5, 6, "shielded").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 11 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertIPSecRoutingRuleFallbackRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_interfaces wi`).
		WithArgs(5, 6, "shielded").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(12))
	var id int
	if err := NewIPSecSQL(db).InsertIPSecRoutingRuleFallbackRow(context.Background(), 5, 6, "shielded").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 12 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_InsertBypassNetworkWithPriorityRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO ipsec_bypass_networks`).
		WithArgs(5, "10.0.0.0/8", "lan", 100, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(77))
	var id int
	err := NewIPSecSQL(db).InsertBypassNetworkWithPriorityRow(context.Background(), 5, "10.0.0.0/8", "lan", 100, "bypass").Scan(&id)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 77 {
		t.Errorf("got id=%d", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_DeleteBypassNetworkByIDAndConnection(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM ipsec_bypass_networks`).
		WithArgs(77, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	n, err := NewIPSecSQL(db).DeleteBypassNetworkByIDAndConnection(context.Background(), 77, 5)
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListEnabledBypassNetworksByTypeRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_bypass_networks`).
		WithArgs(5, "bypass").
		WillReturnRows(sqlmock.NewRows([]string{"network"}).AddRow("10.0.0.0/8"))
	rows, err := NewIPSecSQL(db).ListEnabledBypassNetworksByTypeRows(context.Background(), 5, "bypass")
	if err != nil {
		t.Fatalf("ListEnabledBypassNetworksByTypeRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- cert / CA repoint exec methods ---------------------------------------

func TestIPSecSQL_RepointCertRefOnConnectionRemote(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_connections SET remote_cert_id`).
		WithArgs(10, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).RepointCertRefOnConnectionRemote(context.Background(), 10, 5); err != nil {
		t.Fatalf("RepointCertRefOnConnectionRemote: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_RepointCertRefOnInterfaceLocal(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET local_cert_id`).
		WithArgs(10, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).RepointCertRefOnInterfaceLocal(context.Background(), 10, 5); err != nil {
		t.Fatalf("RepointCertRefOnInterfaceLocal: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_RepointCertRefOnInterfaceRemote(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE ipsec_interfaces SET remote_cert_id`).
		WithArgs(10, 5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewIPSecSQL(db).RepointCertRefOnInterfaceRemote(context.Background(), 10, 5); err != nil {
		t.Fatalf("RepointCertRefOnInterfaceRemote: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- filter-builder count/list methods (cover helper + method) -------------

func TestIPSecSQL_CountOverlayProvidersFiltered(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_providers p WHERE 1=1`).
		WithArgs("agent-1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))
	n, err := NewIPSecSQL(db).CountOverlayProvidersFiltered(context.Background(),
		IPSecOverlayProviderListFilter{AgentID: "agent-1", ProviderType: "wireguard"})
	if err != nil || n != 3 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListOverlayProvidersRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewIPSecSQL(db).ListOverlayProvidersRows(context.Background(),
		IPSecOverlayProviderListFilter{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("ListOverlayProvidersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_CountCertificateAuthoritiesFiltered(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca WHERE 1=1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(1))
	n, err := NewIPSecSQL(db).CountCertificateAuthoritiesFiltered(context.Background(),
		IPSecCAListFilter{AgentID: "agent-1"})
	if err != nil || n != 1 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListCertificateAuthoritiesRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca`).
		WithArgs(10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewIPSecSQL(db).ListCertificateAuthoritiesRows(context.Background(),
		IPSecCAListFilter{Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("ListCertificateAuthoritiesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_CountCertificatesFiltered(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificates WHERE ca_id`).
		WithArgs(3, "client").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))
	n, err := NewIPSecSQL(db).CountCertificatesFiltered(context.Background(),
		IPSecCertificateListFilter{CAID: 3, CertificateType: "client"})
	if err != nil || n != 4 {
		t.Fatalf("got n=%d err=%v", n, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_ListCertificatesRows(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificates c`).
		WithArgs(3, 10, 0).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewIPSecSQL(db).ListCertificatesRows(context.Background(),
		IPSecCertificateListFilter{CAID: 3, Limit: 10, Offset: 0})
	if err != nil {
		t.Fatalf("ListCertificatesRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected one row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- ID-keyed row reads ----------------------------------------------------

func TestIPSecSQL_GetOverlayProviderByIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_providers p`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	var id int
	if err := NewIPSecSQL(db).GetOverlayProviderByIDRow(context.Background(), 1).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetCertificateAuthorityByIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificate_authorities ca`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(3))
	var id int
	if err := NewIPSecSQL(db).GetCertificateAuthorityByIDRow(context.Background(), 3).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetCertificateByIDRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_certificates c`).
		WithArgs(5).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(5))
	var id int
	if err := NewIPSecSQL(db).GetCertificateByIDRow(context.Background(), 5).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetOverlayExitDetailsRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_overlay_exits`).
		WithArgs(6).
		WillReturnRows(sqlmock.NewRows([]string{"exit_name", "network_namespace", "is_active"}).
			AddRow("exit-1", "ns-1", true))
	var name, ns string
	var active bool
	if err := NewIPSecSQL(db).GetOverlayExitDetailsRow(context.Background(), 6).Scan(&name, &ns, &active); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "exit-1" || !active {
		t.Errorf("got name=%s active=%v", name, active)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestIPSecSQL_GetInterfaceForCloneTargetRow(t *testing.T) {
	db, mock := newIPSecMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM ipsec_interfaces WHERE id`).
		WithArgs(4).
		WillReturnRows(sqlmock.NewRows([]string{"id", "interface_name", "agent_id", "addr", "role"}).
			AddRow(4, "ipsec0", "agent-1", "", "server"))
	var id int
	var name, agentID, addr, role string
	err := NewIPSecSQL(db).GetInterfaceForCloneTargetRow(context.Background(), 4).Scan(&id, &name, &agentID, &addr, &role)
	if err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 4 || role != "server" {
		t.Errorf("got id=%d role=%s", id, role)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
