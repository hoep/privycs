package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/hoep/privycs/pkg/testutil"
)

// validWGKey is a 44-char base64 WireGuard key (43 chars + '=').
const validWGKey = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopq="

func newValidOverlayProvider() *entities.OverlayProvider {
	return &entities.OverlayProvider{
		ID:                      uuid.New(),
		ProviderName:            "mullvad",
		InterfaceName:           "wg-mullvad-de",
		ClientPrivateKey:        validWGKey,
		ClientAddress:           "10.70.23.254/32",
		ClientDNS:               []string{"10.64.0.1"},
		MTU:                     1420,
		PeerPublicKey:           validWGKey,
		PeerEndpoint:            "146.70.116.98:51820",
		PeerAllowedIPs:          []string{"0.0.0.0/0"},
		PeerPersistentKeepalive: 25,
		HealthStatus:            value_objects.Healthy,
		CreatedAt:               time.Now(),
		UpdatedAt:               time.Now(),
	}
}

func overlayProviderRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "provider_name", "country_code", "city",
		"interface_name", "client_private_key", "client_address", "client_dns",
		"peer_public_key", "peer_endpoint", "peer_preshared_key", "peer_allowed_ips",
		"peer_persistent_keepalive", "mtu",
		"config_source", "imported_by",
		"latency_ms", "last_health_check", "health_status",
		"created_at", "updated_at",
	}).AddRow(
		uuid.New(), "mullvad", nil, nil,
		"wg-mullvad-de", validWGKey, "10.70.23.254/32", "{10.64.0.1}",
		validWGKey, "146.70.116.98:51820", nil, "{0.0.0.0/0}",
		25, 1420,
		nil, nil,
		nil, nil, "healthy",
		time.Now(), time.Now(),
	)
}

func TestOverlayProviderRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_providers`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.Create(context.Background(), newValidOverlayProvider()); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_providers`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidOverlayProvider()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOverlayProviderRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	p := newValidOverlayProvider()
	p.ProviderName = ""
	if err := repo.Create(context.Background(), p); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestOverlayProviderRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	id := uuid.New()
	mock.ExpectQuery(`FROM overlay_providers\s+WHERE id = \$1`).
		WithArgs(id).
		WillReturnRows(overlayProviderRows())

	p, err := repo.GetByID(context.Background(), id)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if p.HealthStatus != value_objects.Healthy {
		t.Fatalf("unexpected health: %s", p.HealthStatus)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_GetByIDNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`FROM overlay_providers\s+WHERE id = \$1`).
		WillReturnError(errors.New("query error"))

	if _, err := repo.GetByID(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOverlayProviderRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`INNER JOIN server_routing_links srl`).
		WithArgs(3).
		WillReturnRows(overlayProviderRows())

	list, err := repo.GetByInterface(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetByInterface: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_GetHealthy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`health_status IN \('healthy', 'degraded'\)`).
		WithArgs(3).
		WillReturnRows(overlayProviderRows())

	list, err := repo.GetHealthy(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetHealthy: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_GetByCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`p.country_code = \$2`).
		WithArgs(3, "DE").
		WillReturnRows(overlayProviderRows())

	list, err := repo.GetByCountry(context.Background(), 3, "DE")
	if err != nil {
		t.Fatalf("GetByCountry: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_GetActive(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`INNER JOIN overlay_routing_policies rp`).
		WithArgs(3).
		WillReturnRows(overlayProviderRows())

	p, err := repo.GetActive(context.Background(), 3)
	if err != nil {
		t.Fatalf("GetActive: %v", err)
	}
	if p == nil {
		t.Fatalf("expected provider")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE overlay_providers SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidOverlayProvider()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE overlay_providers SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidOverlayProvider()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOverlayProviderRepo_UpdateHealthMetrics(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	id := uuid.New()
	mock.ExpectExec(`UPDATE overlay_providers SET\s+latency_ms = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	err := repo.UpdateHealthMetrics(context.Background(), id, 42, value_objects.Healthy)
	if err != nil {
		t.Fatalf("UpdateHealthMetrics: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_UpdateHealthMetricsNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE overlay_providers SET\s+latency_ms = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.UpdateHealthMetrics(context.Background(), uuid.New(), 1, value_objects.Degraded); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOverlayProviderRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	id := uuid.New()
	mock.ExpectExec(`DELETE FROM overlay_providers WHERE id = \$1`).
		WithArgs(id).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_DeleteNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`DELETE FROM overlay_providers`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Delete(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOverlayProviderRepo_CountByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM server_routing_links WHERE interface_id = \$1`).
		WithArgs(3).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(5))

	n, err := repo.CountByInterface(context.Background(), 3)
	if err != nil {
		t.Fatalf("CountByInterface: %v", err)
	}
	if n != 5 {
		t.Fatalf("got %d, want 5", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_ListAll(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectQuery(`FROM overlay_providers\s+ORDER BY provider_name ASC`).
		WillReturnRows(overlayProviderRows())

	list, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_LinkToInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	pid := uuid.New()
	mock.ExpectExec(`INSERT INTO server_routing_links`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.LinkToInterface(context.Background(), 3, pid, 0, nil); err != nil {
		t.Fatalf("LinkToInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_UnlinkFromInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	pid := uuid.New()
	mock.ExpectExec(`DELETE FROM server_routing_links WHERE interface_id = \$1 AND provider_id = \$2`).
		WithArgs(3, pid).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UnlinkFromInterface(context.Background(), 3, pid); err != nil {
		t.Fatalf("UnlinkFromInterface: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_UnlinkFromInterfaceNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`DELETE FROM server_routing_links`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.UnlinkFromInterface(context.Background(), 3, uuid.New()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOverlayProviderRepo_UpdateLinkPriority(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	pid := uuid.New()
	mock.ExpectExec(`UPDATE server_routing_links SET priority = \$3`).
		WithArgs(3, pid, 5).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.UpdateLinkPriority(context.Background(), 3, pid, 5); err != nil {
		t.Fatalf("UpdateLinkPriority: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_UpdateRoutingStrategy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	mock.ExpectExec(`INSERT INTO overlay_routing_policies`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.UpdateRoutingStrategy(context.Background(), 3, "manual", nil); err != nil {
		t.Fatalf("UpdateRoutingStrategy: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_GetLinkedInterfaces(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`SELECT interface_id FROM server_routing_links WHERE provider_id = \$1`).
		WithArgs(pid).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(1).AddRow(2))

	ids, err := repo.GetLinkedInterfaces(context.Background(), pid)
	if err != nil {
		t.Fatalf("GetLinkedInterfaces: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 ids, got %d", len(ids))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_SetActive(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`SELECT interface_id FROM server_routing_links WHERE provider_id = \$1`).
		WithArgs(pid).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}).AddRow(7))
	mock.ExpectExec(`INSERT INTO overlay_routing_policies`).
		WillReturnResult(sqlmock.NewResult(1, 1))

	if err := repo.SetActive(context.Background(), pid); err != nil {
		t.Fatalf("SetActive: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOverlayProviderRepo_SetActiveNoLinks(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	pid := uuid.New()
	mock.ExpectQuery(`SELECT interface_id FROM server_routing_links WHERE provider_id = \$1`).
		WithArgs(pid).
		WillReturnRows(sqlmock.NewRows([]string{"interface_id"}))

	if err := repo.SetActive(context.Background(), pid); err == nil {
		t.Fatalf("expected error for no links")
	}
}
