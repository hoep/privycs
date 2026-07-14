package persistence

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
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

// THE overlay_providers TABLE DOES NOT EXIST.
//
// It was dropped by migrations/historical/072_drop_obsolete_overlay_providers.sql (verified
// empty first, so no data was lost). Live check:
//
//	SELECT relname, relkind FROM pg_class WHERE relname='overlay_providers';  -- 0 rows
//
// Every test below previously asserted that a statement against that table SUCCEEDS. They
// were green only because sqlmock matches the SQL as TEXT and never contacts PostgreSQL,
// which answers each of these calls with:
//
//	pq: relation "overlay_providers" does not exist
//
// The helper that fabricated a 21-column overlay_providers row is gone with them: it
// described a relation that has no columns because it has no existence, and keeping it would
// invite the same false confidence.
//
// The repository now fails loudly and precisely on these methods instead of issuing a
// statement the database is guaranteed to reject. entities.OverlayProvider needs a uuid key
// and PLAINTEXT WireGuard keys; the live schema stores exits as integer-keyed wireguard_peers
// with ENCRYPTED key material, so no honest mapping exists without an owner-level entity
// change. These tests now pin that contract -- and, just as importantly, pin that NO SQL is
// emitted, so nobody "repairs" a method by pointing it at a table whose rows it would
// misinterpret.
//
// The link/policy methods further down (server_routing_links, overlay_routing_policies) touch
// tables that DO exist; their tests are unchanged and still exercise real SQL.

// providerBackedMethods is every method whose only backing relation was overlay_providers.
// Each must return the unsupported error and must not touch the database.
func providerBackedMethods(
	repo repositories.OverlayProviderRepository,
) map[string]func(context.Context) error {
	return map[string]func(context.Context) error{
		"Create": func(ctx context.Context) error {
			return repo.Create(ctx, newValidOverlayProvider())
		},
		"GetByID": func(ctx context.Context) error {
			_, err := repo.GetByID(ctx, uuid.New())
			return err
		},
		"GetByInterface": func(ctx context.Context) error {
			_, err := repo.GetByInterface(ctx, 3)
			return err
		},
		"GetHealthy": func(ctx context.Context) error {
			_, err := repo.GetHealthy(ctx, 3)
			return err
		},
		"GetByCountry": func(ctx context.Context) error {
			_, err := repo.GetByCountry(ctx, 3, "DE")
			return err
		},
		"GetActive": func(ctx context.Context) error {
			_, err := repo.GetActive(ctx, 3)
			return err
		},
		"Update": func(ctx context.Context) error {
			return repo.Update(ctx, newValidOverlayProvider())
		},
		"UpdateHealthMetrics": func(ctx context.Context) error {
			return repo.UpdateHealthMetrics(ctx, uuid.New(), 42, value_objects.Healthy)
		},
		"Delete": func(ctx context.Context) error {
			return repo.Delete(ctx, uuid.New())
		},
		"ListAll": func(ctx context.Context) error {
			_, err := repo.ListAll(ctx)
			return err
		},
	}
}

// TestOverlayProviderRepo_DroppedTableMethodsReportUnsupported covers Create, GetByID,
// GetByInterface, GetHealthy, GetByCountry, GetActive, Update, UpdateHealthMetrics, Delete
// and ListAll -- the ten methods that used to read or write overlay_providers.
func TestOverlayProviderRepo_DroppedTableMethodsReportUnsupported(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	for name, call := range providerBackedMethods(repo) {
		t.Run(name, func(t *testing.T) {
			err := call(context.Background())
			if err == nil {
				t.Fatalf("%s must report unsupported: overlay_providers does not exist", name)
			}
			if !strings.Contains(err.Error(), "not supported") {
				t.Errorf("%s: error should say the operation is unsupported, got: %v", name, err)
			}
			if !strings.Contains(err.Error(), "overlay_providers") {
				t.Errorf("%s: error should name the dropped table, got: %v", name, err)
			}
			// No expectations are registered, so sqlmock fails on ANY statement. This is the
			// load-bearing assertion: these methods must not reach the database at all.
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Errorf("%s must not issue SQL: %v", name, err)
			}
		})
	}
}

// TestOverlayProviderRepo_Create pins that Create rejects the write rather than reporting a
// phantom success to POST /api/v1/overlay/providers/import.
func TestOverlayProviderRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	err := repo.Create(context.Background(), newValidOverlayProvider())
	if err == nil {
		t.Fatalf("expected Create to report unsupported")
	}
	if !strings.Contains(err.Error(), "not supported") {
		t.Errorf("unexpected error: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Create must not issue SQL: %v", err)
	}
}

// TestOverlayProviderRepo_CreateError kept as the negative-path name it always had: a Create
// on a dropped table is itself the error path.
func TestOverlayProviderRepo_CreateError(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if err := repo.Create(context.Background(), newValidOverlayProvider()); err == nil {
		t.Fatalf("expected error")
	}
}

// TestOverlayProviderRepo_CreateValidationFails pins that entity validation still runs BEFORE
// the unsupported-table error, so a malformed provider is reported as malformed.
func TestOverlayProviderRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	p := newValidOverlayProvider()
	p.ProviderName = ""
	err := repo.Create(context.Background(), p)
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("validation must be reported before the dropped-table error, got: %v", err)
	}
}

func TestOverlayProviderRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	p, err := repo.GetByID(context.Background(), uuid.New())
	if err == nil {
		t.Fatalf("expected GetByID to report unsupported")
	}
	if p != nil {
		t.Errorf("expected nil provider, got %+v", p)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("GetByID must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_GetByIDNotFound(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if _, err := repo.GetByID(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOverlayProviderRepo_GetByInterface(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	list, err := repo.GetByInterface(context.Background(), 3)
	if err == nil {
		t.Fatalf("expected GetByInterface to report unsupported")
	}
	if list != nil {
		t.Errorf("expected nil list, got %+v", list)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("GetByInterface must not issue SQL: %v", err)
	}
}

// TestOverlayProviderRepo_GetHealthy matters beyond the others: OverlaySelector and
// ProviderRotationWorker call it, which is why automatic overlay-exit rotation has never
// selected anything.
func TestOverlayProviderRepo_GetHealthy(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	list, err := repo.GetHealthy(context.Background(), 3)
	if err == nil {
		t.Fatalf("expected GetHealthy to report unsupported")
	}
	if list != nil {
		t.Errorf("expected nil list, got %+v", list)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("GetHealthy must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_GetByCountry(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if _, err := repo.GetByCountry(context.Background(), 3, "DE"); err == nil {
		t.Fatalf("expected GetByCountry to report unsupported")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("GetByCountry must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_GetActive(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if _, err := repo.GetActive(context.Background(), 3); err == nil {
		t.Fatalf("expected GetActive to report unsupported")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("GetActive must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if err := repo.Update(context.Background(), newValidOverlayProvider()); err == nil {
		t.Fatalf("expected Update to report unsupported")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Update must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_UpdateNotFound(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if err := repo.Update(context.Background(), newValidOverlayProvider()); err == nil {
		t.Fatalf("expected error")
	}
}

// TestOverlayProviderRepo_UpdateHealthMetrics pins why OverlayHealthWorker never recorded a
// health result. The real per-peer health writer is
// cmd/gateway/database_metrics_writer_health.go, which updates wireguard_peers directly.
func TestOverlayProviderRepo_UpdateHealthMetrics(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	err := repo.UpdateHealthMetrics(context.Background(), uuid.New(), 42, value_objects.Healthy)
	if err == nil {
		t.Fatalf("expected UpdateHealthMetrics to report unsupported")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("UpdateHealthMetrics must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_UpdateHealthMetricsNotFound(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	err := repo.UpdateHealthMetrics(context.Background(), uuid.New(), 1, value_objects.Degraded)
	if err == nil {
		t.Fatalf("expected error")
	}
}

func TestOverlayProviderRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if err := repo.Delete(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected Delete to report unsupported")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("Delete must not issue SQL: %v", err)
	}
}

func TestOverlayProviderRepo_DeleteNotFound(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	if err := repo.Delete(context.Background(), uuid.New()); err == nil {
		t.Fatalf("expected error")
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

// TestOverlayProviderRepo_ListAll pins that ListAll reports unsupported.
//
// Note the provider list the UI actually renders does NOT come through here:
// OverlayProviderAPIHandler.HandleListProviders calls
// repository.NewWireGuardSQL(...).ListOverlayProvidersRows(), which reads wireguard_peers and
// returns HTTP 200 today. This method backs ListOverlayProvidersUseCase and
// HandleListRoutingInterfaces.
func TestOverlayProviderRepo_ListAll(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOverlayProviderRepository(db)

	list, err := repo.ListAll(context.Background())
	if err == nil {
		t.Fatalf("expected ListAll to report unsupported")
	}
	if list != nil {
		t.Errorf("expected nil list, got %+v", list)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("ListAll must not issue SQL: %v", err)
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
