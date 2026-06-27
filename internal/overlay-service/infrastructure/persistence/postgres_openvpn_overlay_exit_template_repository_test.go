package persistence

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/pkg/testutil"
)

func newValidExitTemplate() *entities.OpenVPNOverlayExitTemplate {
	return &entities.OpenVPNOverlayExitTemplate{
		ID:                  1,
		ProviderID:          2,
		TemplateName:        "eu-template",
		DefaultPort:         1194,
		DefaultProtocol:     "udp",
		PreferredCountries:  []string{"DE"},
		ExcludedCountries:   []string{},
		DefaultWeight:       100,
		RoutingMode:         "round_robin",
		FailoverEnabled:     true,
		FailoverThreshold:   3,
		HealthCheckInterval: 30,
		Autostart:           false,
		MaxAutostarted:      0,
		AutostartRegions:    []string{},
		MaxConnections:      1000,
		CreatedAt:           time.Now(),
		UpdatedAt:           time.Now(),
	}
}

func exitTemplateRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "provider_id", "template_name", "description",
		"default_port", "default_protocol",
		"cipher", "auth",
		"preferred_countries", "excluded_countries", "preferred_region",
		"default_weight", "routing_mode",
		"failover_enabled", "failover_threshold", "health_check_interval",
		"namespace_prefix", "veth_subnet_base",
		"autostart", "max_autostarted", "autostart_regions",
		"max_connections",
		"created_at", "updated_at", "created_by",
	}).AddRow(
		1, 2, "eu-template", nil,
		1194, "udp",
		nil, nil,
		"{DE}", "{}", nil,
		100, "round_robin",
		true, 3, 30,
		nil, nil,
		false, 0, "{}",
		1000,
		time.Now(), time.Now(), nil,
	)
}

func TestExitTemplateRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`INSERT INTO openvpn_overlay_exit_templates`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(55))

	tmpl := newValidExitTemplate()
	if err := repo.Create(context.Background(), tmpl); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if tmpl.ID != 55 {
		t.Fatalf("expected RETURNING id=55, got %d", tmpl.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`INSERT INTO openvpn_overlay_exit_templates`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidExitTemplate()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestExitTemplateRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	tmpl := newValidExitTemplate()
	tmpl.ProviderID = 0
	if err := repo.Create(context.Background(), tmpl); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestExitTemplateRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_exit_templates\s+WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(exitTemplateRows())

	tmpl, err := repo.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if tmpl.TemplateName != "eu-template" {
		t.Fatalf("unexpected template: %+v", tmpl)
	}
	if len(tmpl.PreferredCountries) != 1 || tmpl.PreferredCountries[0] != "DE" {
		t.Fatalf("unexpected preferred countries: %v", tmpl.PreferredCountries)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_GetByIDError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_exit_templates\s+WHERE id = \$1`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatalf("expected error")
	}
}

func TestExitTemplateRepo_GetByProviderID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`WHERE provider_id = \$1\s+ORDER BY template_name ASC`).
		WithArgs(2).
		WillReturnRows(exitTemplateRows())

	list, err := repo.GetByProviderID(context.Background(), 2)
	if err != nil {
		t.Fatalf("GetByProviderID: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 template, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_GetByName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`WHERE provider_id = \$1 AND template_name = \$2`).
		WithArgs(2, "eu-template").
		WillReturnRows(exitTemplateRows())

	tmpl, err := repo.GetByName(context.Background(), 2, "eu-template")
	if err != nil {
		t.Fatalf("GetByName: %v", err)
	}
	if tmpl == nil {
		t.Fatalf("expected template")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_ListAll(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_exit_templates\s+ORDER BY template_name ASC`).
		WillReturnRows(exitTemplateRows())

	list, err := repo.ListAll(context.Background())
	if err != nil {
		t.Fatalf("ListAll: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 template, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exit_templates SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidExitTemplate()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_exit_templates SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidExitTemplate()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestExitTemplateRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_exit_templates WHERE id = \$1`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), 1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_DeleteNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_exit_templates WHERE id = \$1`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Delete(context.Background(), 1); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestExitTemplateRepo_DeleteByProviderID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_exit_templates WHERE provider_id = \$1`).
		WithArgs(2).
		WillReturnResult(sqlmock.NewResult(0, 3))

	if err := repo.DeleteByProviderID(context.Background(), 2); err != nil {
		t.Fatalf("DeleteByProviderID: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_CountByProvider(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_overlay_exit_templates WHERE provider_id = \$1`).
		WithArgs(2).
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(4))

	n, err := repo.CountByProvider(context.Background(), 2)
	if err != nil {
		t.Fatalf("CountByProvider: %v", err)
	}
	if n != 4 {
		t.Fatalf("got %d, want 4", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_Exists(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`SELECT EXISTS\(SELECT 1 FROM openvpn_overlay_exit_templates WHERE id = \$1\)`).
		WithArgs(1).
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))

	exists, err := repo.Exists(context.Background(), 1)
	if err != nil {
		t.Fatalf("Exists: %v", err)
	}
	if !exists {
		t.Fatalf("expected exists=true")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestExitTemplateRepo_ExistsByName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayExitTemplateRepository(db)

	mock.ExpectQuery(`WHERE provider_id = \$1 AND template_name = \$2`).
		WithArgs(2, "eu-template").
		WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))

	exists, err := repo.ExistsByName(context.Background(), 2, "eu-template")
	if err != nil {
		t.Fatalf("ExistsByName: %v", err)
	}
	if exists {
		t.Fatalf("expected exists=false")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}
