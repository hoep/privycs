package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/pkg/testutil"
)

func newValidOpenVPNExit() *entities.OpenVPNOverlayExit {
	return &entities.OpenVPNOverlayExit{
		ID:                  1,
		ProviderID:          2,
		ExitName:            "AT-VIE-001",
		ServerHostname:      "vie.example.com",
		Port:                1194,
		Protocol:            "udp",
		IsActive:            true,
		HealthStatus:        value_objects.Healthy,
		ConsecutiveFailures: 0,
		MaxConnections:      1000,
		CurrentConnections:  0,
		Weight:              100,
		Autostart:           false,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
}

func openvpnExitRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "provider_id", "interface_id", "exit_name", "description",
		"server_hostname", "server_ip", "port", "protocol",
		"cipher", "auth", "auth_username", "auth_password_encrypted", "extra_config",
		"country_code", "country_name", "city", "region", "latitude", "longitude",
		"network_namespace", "veth_host", "veth_namespace", "veth_subnet", "tunnel_ip",
		"is_active", "health_status", "latency_ms", "last_health_check", "consecutive_failures",
		"bytes_received", "bytes_sent",
		"max_connections", "current_connections", "weight",
		"autostart", "config_hash",
		"created_at", "updated_at",
	}).AddRow(
		1, 2, nil, "AT-VIE-001", nil,
		"vie.example.com", nil, 1194, "udp",
		nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil, nil,
		nil, nil, nil, nil, nil,
		true, "healthy", nil, nil, 0,
		int64(0), int64(0),
		1000, 0, 100,
		false, nil,
		time.Now(), time.Now(),
	)
}

func TestOpenVPNExitRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`INSERT INTO openvpn_overlay_exits`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(77))

	exit := newValidOpenVPNExit()
	if err := repo.Create(context.Background(), exit); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if exit.ID != 77 {
		t.Fatalf("expected RETURNING id=77, got %d", exit.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`INSERT INTO openvpn_overlay_exits`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidOpenVPNExit()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOpenVPNExitRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	exit := newValidOpenVPNExit()
	exit.Port = 0
	if err := repo.Create(context.Background(), exit); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestOpenVPNExitRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_exits e\s+WHERE e.id = \$1`).
		WithArgs(1).
		WillReturnRows(openvpnExitRows())

	exit, err := repo.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if exit.ExitName != "AT-VIE-001" || exit.HealthStatus != value_objects.Healthy {
		t.Fatalf("unexpected exit: %+v", exit)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetByIDError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`WHERE e.id = \$1`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOpenVPNExitRepo_GetByProviderID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`WHERE e.provider_id = \$1 ORDER BY e.exit_name ASC`).
		WithArgs(2).
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetByProviderID(context.Background(), 2)
	if err != nil {
		t.Fatalf("GetByProviderID: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetByProviderAndName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`WHERE e.provider_id = \$1 AND e.exit_name = \$2`).
		WithArgs(2, "AT-VIE-001").
		WillReturnRows(openvpnExitRows())

	exit, err := repo.GetByProviderAndName(context.Background(), 2, "AT-VIE-001")
	if err != nil {
		t.Fatalf("GetByProviderAndName: %v", err)
	}
	if exit == nil {
		t.Fatalf("expected exit")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetActive(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`AND e.is_active = true ORDER BY e.exit_name ASC`).
		WithArgs(2).
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetActive(context.Background(), 2)
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetHealthy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`e.health_status = 'healthy' ORDER BY e.latency_ms ASC`).
		WithArgs(2).
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetHealthy(context.Background(), 2)
	if err != nil {
		t.Fatalf("GetHealthy: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetByCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`AND e.country_code = \$2`).
		WithArgs(2, "AT").
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetByCountry(context.Background(), 2, "AT")
	if err != nil {
		t.Fatalf("GetByCountry: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetByAgentID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`JOIN openvpn_overlay_providers p ON e.provider_id = p.id\s+WHERE p.agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetByAgentID(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("GetByAgentID: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetAutostart(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`AND e.autostart = true`).
		WithArgs("agent-1").
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetAutostart(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("GetAutostart: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetByNamespace(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`WHERE e.network_namespace = \$1`).
		WithArgs("ns-ovpn-AT-001").
		WillReturnRows(openvpnExitRows())

	exit, err := repo.GetByNamespace(context.Background(), "ns-ovpn-AT-001")
	if err != nil {
		t.Fatalf("GetByNamespace: %v", err)
	}
	if exit == nil {
		t.Fatalf("expected exit")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetByRegion(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`AND e.region = \$2`).
		WithArgs(2, "europe").
		WillReturnRows(openvpnExitRows())

	list, err := repo.GetByRegion(context.Background(), 2, "europe")
	if err != nil {
		t.Fatalf("GetByRegion: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 exit, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_GetLowestLatency(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`ORDER BY e.latency_ms ASC NULLS LAST\s+LIMIT 1`).
		WithArgs(2).
		WillReturnRows(openvpnExitRows())

	exit, err := repo.GetLowestLatency(context.Background(), 2)
	if err != nil {
		t.Fatalf("GetLowestLatency: %v", err)
	}
	if exit == nil {
		t.Fatalf("expected exit")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidOpenVPNExit()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidOpenVPNExit()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOpenVPNExitRepo_UpdateHealth(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET\s+health_status = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateHealth(context.Background(), 1, 42, value_objects.Healthy); err != nil {
		t.Fatalf("UpdateHealth: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_UpdateTrafficStats(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET bytes_received = \$2, bytes_sent = \$3`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateTrafficStats(context.Background(), 1, 100, 200); err != nil {
		t.Fatalf("UpdateTrafficStats: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_SetActive(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET is_active = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.SetActive(context.Background(), 1, true); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_SetNamespace(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET\s+network_namespace = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.SetNamespace(context.Background(), 1, "ns1", "v0", "v1", "10.201.0.0/30")
	if err != nil {
		t.Fatalf("SetNamespace: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_ClearNamespace(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET\s+network_namespace = ''`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.ClearNamespace(context.Background(), 1); err != nil {
		t.Fatalf("ClearNamespace: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_SetTunnelIP(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exits SET tunnel_ip = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.SetTunnelIP(context.Background(), 1, "10.8.0.5"); err != nil {
		t.Fatalf("SetTunnelIP: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_exits WHERE id = \$1`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), 1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_DeleteNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_exits WHERE id = \$1`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Delete(context.Background(), 1); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOpenVPNExitRepo_CountByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_overlay_exits WHERE provider_id = \$1`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(8))

	n, err := repo.CountByProvider(context.Background(), 2)
	if err != nil {
		t.Fatalf("CountByProvider: %v", err)
	}
	if n != 8 {
		t.Fatalf("got %d, want 8", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNExitRepo_CountActiveByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitRepository(db)

	mock.ExpectQuery(`WHERE provider_id = \$1 AND is_active = true`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	n, err := repo.CountActiveByProvider(context.Background(), 2)
	if err != nil {
		t.Fatalf("CountActiveByProvider: %v", err)
	}
	if n != 3 {
		t.Fatalf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
