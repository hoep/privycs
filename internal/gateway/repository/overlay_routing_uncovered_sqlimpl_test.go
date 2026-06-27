package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
)

// newOvrMock builds a regexp-matching sqlmock pair for OverlayRoutingSQL tests.
func newOvrMock(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	t.Helper()
	db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherRegexp))
	if err != nil {
		t.Fatalf("sqlmock.New: %v", err)
	}
	return db, mock
}

var errOvrBoom = errors.New("ovr boom")

// --- Exec wrappers --------------------------------------------------------

func TestOverlayRoutingSQL_DeleteBypassNetwork(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM overlay_bypass_networks WHERE id = \$1`).
		WithArgs(7).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewOverlayRoutingSQL(db).DeleteBypassNetwork(context.Background(), 7); err != nil {
		t.Fatalf("DeleteBypassNetwork: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_SetPeerOfflineHealth(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET health_status = 'offline'`).
		WithArgs(3).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewOverlayRoutingSQL(db).SetPeerOfflineHealth(context.Background(), 3); err != nil {
		t.Fatalf("SetPeerOfflineHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_UpdateProviderPeerMetadata(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET`).
		WithArgs("DE", "Berlin", 12.5, 9).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewOverlayRoutingSQL(db).UpdateProviderPeerMetadata(context.Background(), "DE", "Berlin", 12.5, 9); err != nil {
		t.Fatalf("UpdateProviderPeerMetadata: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_TouchPeerHealthCheck(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE wireguard_peers SET last_health_check = NOW\(\) WHERE id = \$1`).
		WithArgs(5).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewOverlayRoutingSQL(db).TouchPeerHealthCheck(context.Background(), 5); err != nil {
		t.Fatalf("TouchPeerHealthCheck: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_InsertClientAssignmentHistory(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`INSERT INTO overlay_endpoint_history`).
		WithArgs(1, "peer", 2, "exit", "ep", "DE", "lowest_latency", 11.0).
		WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewOverlayRoutingSQL(db).InsertClientAssignmentHistory(context.Background(), 1, "peer", 2, "exit", "ep", "DE", "lowest_latency", 11.0); err != nil {
		t.Fatalf("InsertClientAssignmentHistory: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_UpdateExitAssignment(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`UPDATE overlay_provider_interface_exits`).
		WithArgs(10, 20, true, "note", 4).WillReturnResult(sqlmock.NewResult(0, 1))
	if err := NewOverlayRoutingSQL(db).UpdateExitAssignment(context.Background(), 10, 20, true, "note", 4); err != nil {
		t.Fatalf("UpdateExitAssignment: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- RowsAffected Exec wrappers ------------------------------------------

func TestOverlayRoutingSQL_DeleteRoutingRuleByID(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE id = \$1`).
		WithArgs(6).WillReturnResult(sqlmock.NewResult(0, 2))
	n, err := NewOverlayRoutingSQL(db).DeleteRoutingRuleByID(context.Background(), 6)
	if err != nil {
		t.Fatalf("DeleteRoutingRuleByID: %v", err)
	}
	if n != 2 {
		t.Errorf("got %d, want 2", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_DeleteRoutingRuleByID_Error(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM peer_routing_rules WHERE id = \$1`).
		WithArgs(6).WillReturnError(errOvrBoom)
	if _, err := NewOverlayRoutingSQL(db).DeleteRoutingRuleByID(context.Background(), 6); !errors.Is(err, errOvrBoom) {
		t.Fatalf("expected errOvrBoom, got %v", err)
	}
}

func TestOverlayRoutingSQL_DeleteExitAssignment(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectExec(`DELETE FROM overlay_provider_interface_exits WHERE id = \$1`).
		WithArgs(8).WillReturnResult(sqlmock.NewResult(0, 1))
	n, err := NewOverlayRoutingSQL(db).DeleteExitAssignment(context.Background(), 8)
	if err != nil {
		t.Fatalf("DeleteExitAssignment: %v", err)
	}
	if n != 1 {
		t.Errorf("got %d, want 1", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- single-value scan helpers -------------------------------------------

func TestOverlayRoutingSQL_GetRegionForCountry(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT region_code FROM overlay_exit_regions`).
		WithArgs("DE").WillReturnRows(sqlmock.NewRows([]string{"region_code"}).AddRow("eu-central"))
	region, err := NewOverlayRoutingSQL(db).GetRegionForCountry(context.Background(), "DE")
	if err != nil {
		t.Fatalf("GetRegionForCountry: %v", err)
	}
	if region != "eu-central" {
		t.Errorf("got %q, want eu-central", region)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_InsertBypassNetwork(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO overlay_bypass_networks`).
		WithArgs(2, "10.0.0.0/24", "desc", 100).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))
	id, err := NewOverlayRoutingSQL(db).InsertBypassNetwork(context.Background(), 2, "10.0.0.0/24", "desc", 100)
	if err != nil {
		t.Fatalf("InsertBypassNetwork: %v", err)
	}
	if id != 55 {
		t.Errorf("got %d, want 55", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_GetProviderPeerInterfaceID(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT interface_id FROM overlay_provider_peers WHERE id = \$1`).
		WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(99))
	id, err := NewOverlayRoutingSQL(db).GetProviderPeerInterfaceID(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetProviderPeerInterfaceID: %v", err)
	}
	if id != 99 {
		t.Errorf("got %d, want 99", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_WGOverlayInterfaceExists(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM wireguard_interfaces WHERE id = \$1`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	ok, err := NewOverlayRoutingSQL(db).WGOverlayInterfaceExists(context.Background(), 4)
	if err != nil || !ok {
		t.Fatalf("WGOverlayInterfaceExists: ok=%v err=%v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_OpenVPNOverlayInterfaceExists(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM openvpn_interfaces WHERE id = \$1`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
	ok, err := NewOverlayRoutingSQL(db).OpenVPNOverlayInterfaceExists(context.Background(), 4)
	if err != nil || ok {
		t.Fatalf("OpenVPNOverlayInterfaceExists: ok=%v err=%v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_WGOverlayExitExists(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS\(\s*SELECT 1 FROM wireguard_peers p`).
		WithArgs("abc").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	ok, err := NewOverlayRoutingSQL(db).WGOverlayExitExists(context.Background(), "abc")
	if err != nil || !ok {
		t.Fatalf("WGOverlayExitExists: ok=%v err=%v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_OpenVPNOverlayExitExists(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM openvpn_overlay_exits WHERE id`).
		WithArgs("xyz").WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	ok, err := NewOverlayRoutingSQL(db).OpenVPNOverlayExitExists(context.Background(), "xyz")
	if err != nil || !ok {
		t.Fatalf("OpenVPNOverlayExitExists: ok=%v err=%v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ExitAssignmentExists(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM overlay_provider_interface_exits WHERE id = \$1`).
		WithArgs(2).WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
	ok, err := NewOverlayRoutingSQL(db).ExitAssignmentExists(context.Background(), 2)
	if err != nil || !ok {
		t.Fatalf("ExitAssignmentExists: ok=%v err=%v", ok, err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- *Row handoffs (scanned by caller) -----------------------------------

func TestOverlayRoutingSQL_CountClientsByProtocolRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM peer_routing_rules\s+WHERE enabled = true`).
		WillReturnRows(sqlmock.NewRows([]string{"wg", "ovpn"}).AddRow(int64(3), int64(1)))
	var wg, ovpn int64
	if err := NewOverlayRoutingSQL(db).CountClientsByProtocolRow(context.Background()).Scan(&wg, &ovpn); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if wg != 3 || ovpn != 1 {
		t.Errorf("unexpected scan: %d %d", wg, ovpn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_CountExitsByProtocolRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"wg", "ovpn"}).AddRow(int64(2), int64(4)))
	var wg, ovpn int64
	if err := NewOverlayRoutingSQL(db).CountExitsByProtocolRow(context.Background(), "agent-1").Scan(&wg, &ovpn); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if wg != 2 || ovpn != 4 {
		t.Errorf("unexpected scan: %d %d", wg, ovpn)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_CountActiveRoutingCombinationsRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`wg_to_wg`).
		WillReturnRows(sqlmock.NewRows([]string{"a", "b", "c", "d"}).
			AddRow(int64(1), int64(2), int64(3), int64(4)))
	var a, b, c, d int64
	if err := NewOverlayRoutingSQL(db).CountActiveRoutingCombinationsRow(context.Background()).Scan(&a, &b, &c, &d); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if a != 1 || d != 4 {
		t.Errorf("unexpected scan: %d %d %d %d", a, b, c, d)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_CountExitHealthCountsRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`as healthy`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"healthy", "unhealthy"}).AddRow(int64(5), int64(2)))
	var healthy, unhealthy int64
	if err := NewOverlayRoutingSQL(db).CountExitHealthCountsRow(context.Background(), "agent-1").Scan(&healthy, &unhealthy); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if healthy != 5 || unhealthy != 2 {
		t.Errorf("unexpected scan: %d %d", healthy, unhealthy)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_GetProviderPeerByIDRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_provider_peers\s+WHERE id = \$1`).
		WithArgs(7).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(7))
	var id int
	if err := NewOverlayRoutingSQL(db).GetProviderPeerByIDRow(context.Background(), 7).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 7 {
		t.Errorf("got %d, want 7", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_GetPeerNamespaceAndHealthRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT network_namespace, health_status FROM wireguard_peers WHERE id = \$1`).
		WithArgs(3).WillReturnRows(sqlmock.NewRows([]string{"ns", "health"}).AddRow("ns-1", "healthy"))
	var ns, health string
	if err := NewOverlayRoutingSQL(db).GetPeerNamespaceAndHealthRow(context.Background(), 3).Scan(&ns, &health); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if ns != "ns-1" || health != "healthy" {
		t.Errorf("unexpected scan: %s %s", ns, health)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_InsertExitAssignmentRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO overlay_provider_interface_exits`).
		WithArgs(1, "wireguard", "e1", "openvpn", 100, 100, true, "n", nil).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))
	var id int
	if err := NewOverlayRoutingSQL(db).InsertExitAssignmentRow(context.Background(), 1, "wireguard", "e1", "openvpn", 100, 100, true, "n", nil).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 42 {
		t.Errorf("got %d, want 42", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_SelectBestProviderPeerRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT get_best_provider_peer\(\$1, \$2, \$3\)`).
		WithArgs(2, "lowest_latency", "DE").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(11))
	var id int
	if err := NewOverlayRoutingSQL(db).SelectBestProviderPeerRow(context.Background(), 2, "lowest_latency", "DE").Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 11 {
		t.Errorf("got %d, want 11", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_GetExitPeerHistoryDetailsRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers WHERE id = \$1`).
		WithArgs(9).WillReturnRows(sqlmock.NewRows([]string{"peer_name", "endpoint", "country", "latency_ms"}).
		AddRow("p", "ep", "DE", 5.0))
	var name, endpoint, country string
	var lat float64
	if err := NewOverlayRoutingSQL(db).GetExitPeerHistoryDetailsRow(context.Background(), 9).Scan(&name, &endpoint, &country, &lat); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if name != "p" || country != "DE" {
		t.Errorf("unexpected scan: %s %s", name, country)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_UpsertRoutingRuleByPeerRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO peer_routing_rules .*peer_id`).
		WithArgs(1, 2, 3, "lowest_latency", 100).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(77))
	var id int
	if err := NewOverlayRoutingSQL(db).UpsertRoutingRuleByPeerRow(context.Background(), 1, 2, 3, "lowest_latency", 100).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 77 {
		t.Errorf("got %d, want 77", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_UpsertRoutingRuleByCountryRow(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`INSERT INTO peer_routing_rules .*peer_country_code`).
		WithArgs(1, "DE", 3, "lowest_latency", 100).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(88))
	var id int
	if err := NewOverlayRoutingSQL(db).UpsertRoutingRuleByCountryRow(context.Background(), 1, "DE", 3, "lowest_latency", 100).Scan(&id); err != nil {
		t.Fatalf("scan: %v", err)
	}
	if id != 88 {
		t.Errorf("got %d, want 88", id)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

// --- *Rows handoffs -------------------------------------------------------

func TestOverlayRoutingSQL_ExitsInRegionRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers p`).
		WithArgs(1, "eu").WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ExitsInRegionRows(context.Background(), 1, "eu")
	if err != nil {
		t.Fatalf("ExitsInRegionRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_BypassNetworksByInterfaceRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_bypass_networks\s+WHERE interface_id = \$1`).
		WithArgs(2).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).BypassNetworksByInterfaceRows(context.Background(), 2)
	if err != nil {
		t.Fatalf("BypassNetworksByInterfaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ExitsFromInterfacePoolRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_provider_interface_exits a`).
		WithArgs(3, "wireguard").WillReturnRows(sqlmock.NewRows([]string{"exit_id"}).AddRow("e1"))
	rows, err := NewOverlayRoutingSQL(db).ExitsFromInterfacePoolRows(context.Background(), 3, "wireguard")
	if err != nil {
		t.Fatalf("ExitsFromInterfacePoolRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_AvailableExitsForInterfaceWithRegionRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`LEFT JOIN overlay_exit_regions r`).
		WithArgs(4).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).AvailableExitsForInterfaceWithRegionRows(context.Background(), 4)
	if err != nil {
		t.Fatalf("AvailableExitsForInterfaceWithRegionRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_FindClientsOnUnhealthyExitsFnRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT \* FROM find_clients_on_unhealthy_exits\(\)`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).FindClientsOnUnhealthyExitsFnRows(context.Background())
	if err != nil {
		t.Fatalf("FindClientsOnUnhealthyExitsFnRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListProviderPeersRows_NoFilter(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_provider_peers\s+WHERE 1=1`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ListProviderPeersRows(context.Background(), ProviderPeerListFilter{})
	if err != nil {
		t.Fatalf("ListProviderPeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListProviderPeersRows_AllFilters(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`AND interface_id = \$1.*AND provider_country_code = \$2.*AND health_status = 'healthy'`).
		WithArgs("if-1", "DE").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ListProviderPeersRows(context.Background(), ProviderPeerListFilter{
		InterfaceID: "if-1", CountryCode: "DE", HealthyOnly: true,
	})
	if err != nil {
		t.Fatalf("ListProviderPeersRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListRoutingRulesByInterfaceRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM peer_routing_rules prr`).
		WithArgs(5).WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ListRoutingRulesByInterfaceRows(context.Background(), 5)
	if err != nil {
		t.Fatalf("ListRoutingRulesByInterfaceRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListProviderInterfacesMultiProtocolRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_interfaces i.*UNION ALL`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ListProviderInterfacesMultiProtocolRows(context.Background())
	if err != nil {
		t.Fatalf("ListProviderInterfacesMultiProtocolRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListOverlayProviderAgentIDsRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`SELECT DISTINCT i.agent_id`).
		WillReturnRows(sqlmock.NewRows([]string{"agent_id"}).AddRow("agent-1"))
	rows, err := NewOverlayRoutingSQL(db).ListOverlayProviderAgentIDsRows(context.Background())
	if err != nil {
		t.Fatalf("ListOverlayProviderAgentIDsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListExitAssignmentsRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_provider_interface_exits a`).
		WithArgs(1, "wireguard", true, false).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ListExitAssignmentsRows(context.Background(), 1, "wireguard", true, false)
	if err != nil {
		t.Fatalf("ListExitAssignmentsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListInterfacesForExitRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_provider_interface_exits a`).
		WithArgs("e1", "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(1))
	rows, err := NewOverlayRoutingSQL(db).ListInterfacesForExitRows(context.Background(), "e1", "wireguard")
	if err != nil {
		t.Fatalf("ListInterfacesForExitRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListAvailableWGExitsRows_NoAgent(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM wireguard_peers p.*interface_role = 'overlay_providers'`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("1"))
	rows, err := NewOverlayRoutingSQL(db).ListAvailableWGExitsRows(context.Background(), "")
	if err != nil {
		t.Fatalf("ListAvailableWGExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListAvailableWGExitsRows_WithAgent(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`AND i.agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("1"))
	rows, err := NewOverlayRoutingSQL(db).ListAvailableWGExitsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAvailableWGExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_UnifiedInterfacePoolExitsRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_provider_interface_exits a.*UNION ALL`).
		WithArgs(1, "wireguard").
		WillReturnRows(sqlmock.NewRows([]string{"exit_id"}).AddRow("e1"))
	rows, err := NewOverlayRoutingSQL(db).UnifiedInterfacePoolExitsRows(context.Background(), 1, "wireguard")
	if err != nil {
		t.Fatalf("UnifiedInterfacePoolExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_AvailableRegionsWithExitCountRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`FROM overlay_exit_regions r`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"region_code", "region_name", "exit_count"}).
			AddRow("eu", "Europe", int64(2)))
	rows, err := NewOverlayRoutingSQL(db).AvailableRegionsWithExitCountRows(context.Background(), 3)
	if err != nil {
		t.Fatalf("AvailableRegionsWithExitCountRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if !rows.Next() {
		t.Fatal("expected a row")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_FindClientsOnUnhealthyExitsRows(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`client_protocol.*UNION ALL`).
		WillReturnRows(sqlmock.NewRows([]string{"client_protocol"}).AddRow("wireguard"))
	rows, err := NewOverlayRoutingSQL(db).FindClientsOnUnhealthyExitsRows(context.Background())
	if err != nil {
		t.Fatalf("FindClientsOnUnhealthyExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayRoutingSQL_ListAvailableOpenVPNExitsRows_WithAgent(t *testing.T) {
	db, mock := newOvrMock(t)
	defer func() { _ = db.Close() }()
	mock.ExpectQuery(`JOIN openvpn_overlay_providers p ON e.provider_id = p.id WHERE p.agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow("1"))
	rows, err := NewOverlayRoutingSQL(db).ListAvailableOpenVPNExitsRows(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("ListAvailableOpenVPNExitsRows: %v", err)
	}
	defer func() { _ = rows.Close() }()
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
