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

func newValidOpenVPNProvider() *entities.OpenVPNOverlayProvider {
	user := "vpnuser"
	pass := "encpass"
	return &entities.OpenVPNOverlayProvider{
		ID:                    1,
		AgentID:               "agent-1",
		Name:                  "mullvad",
		ProviderType:          value_objects.Mullvad,
		AuthType:              value_objects.UserPass,
		CACertificate:         "-----BEGIN CERTIFICATE-----",
		AuthUsername:          &user,
		AuthPasswordEncrypted: &pass,
		DefaultPort:           1194,
		DefaultProtocol:       "udp",
		DefaultCipher:         "AES-256-GCM",
		DefaultAuth:           "SHA512",
		Enabled:               true,
		CreatedAt:             time.Now(),
		UpdatedAt:             time.Now(),
	}
}

func openvpnProviderRows() *sqlmock.Rows {
	return sqlmock.NewRows([]string{
		"id", "agent_id", "name", "description",
		"provider_type", "auth_type",
		"ca_certificate", "client_certificate", "client_key_encrypted",
		"tls_auth_key", "tls_auth_direction", "tls_crypt_key",
		"auth_username", "auth_password_encrypted",
		"default_cipher", "default_auth", "use_dco",
		"extra_options", "enabled",
		"created_at", "updated_at", "created_by",
	}).AddRow(
		1, "agent-1", "mullvad", nil,
		"mullvad", "userpass",
		"ca", nil, nil,
		nil, nil, nil,
		"vpnuser", "encpass",
		"AES-256-GCM", "SHA512", false,
		nil, true,
		time.Now(), time.Now(), nil,
	)
}

func TestOpenVPNProviderRepo_Create(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`INSERT INTO openvpn_overlay_providers`).
		WillReturnRows(sqlmock.NewRows([]string{"id"}).AddRow(42))

	p := newValidOpenVPNProvider()
	if err := repo.Create(context.Background(), p); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if p.ID != 42 {
		t.Fatalf("expected RETURNING id=42, got %d", p.ID)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_CreateError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`INSERT INTO openvpn_overlay_providers`).
		WillReturnError(errors.New("boom"))

	if err := repo.Create(context.Background(), newValidOpenVPNProvider()); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOpenVPNProviderRepo_CreateValidationFails(t *testing.T) {
	db, _ := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	p := newValidOpenVPNProvider()
	p.AgentID = ""
	if err := repo.Create(context.Background(), p); err == nil {
		t.Fatalf("expected validation error")
	}
}

func TestOpenVPNProviderRepo_GetByID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_providers\s+WHERE id = \$1`).
		WithArgs(1).
		WillReturnRows(openvpnProviderRows())

	p, err := repo.GetByID(context.Background(), 1)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if p.ProviderType != value_objects.Mullvad {
		t.Fatalf("unexpected provider type: %s", p.ProviderType)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_GetByIDError(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_providers\s+WHERE id = \$1`).
		WillReturnError(errors.New("boom"))

	if _, err := repo.GetByID(context.Background(), 1); err == nil {
		t.Fatalf("expected error")
	}
}

func TestOpenVPNProviderRepo_GetByAgentID(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`WHERE agent_id = \$1\s+ORDER BY name ASC`).
		WithArgs("agent-1").
		WillReturnRows(openvpnProviderRows())

	list, err := repo.GetByAgentID(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("GetByAgentID: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_GetByAgentAndName(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`WHERE agent_id = \$1 AND name = \$2`).
		WithArgs("agent-1", "mullvad").
		WillReturnRows(openvpnProviderRows())

	p, err := repo.GetByAgentAndName(context.Background(), "agent-1", "mullvad")
	if err != nil {
		t.Fatalf("GetByAgentAndName: %v", err)
	}
	if p == nil {
		t.Fatalf("expected provider")
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_GetEnabled(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`WHERE agent_id = \$1 AND enabled = true`).
		WithArgs("agent-1").
		WillReturnRows(openvpnProviderRows())

	list, err := repo.GetEnabled(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("GetEnabled: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_GetByType(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`WHERE agent_id = \$1 AND provider_type = \$2`).
		WithArgs("agent-1", "mullvad").
		WillReturnRows(openvpnProviderRows())

	list, err := repo.GetByType(context.Background(), "agent-1", value_objects.Mullvad)
	if err != nil {
		t.Fatalf("GetByType: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 provider, got %d", len(list))
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_CountByAgent(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`SELECT COUNT\(\*\) FROM openvpn_overlay_providers WHERE agent_id = \$1`).
		WithArgs("agent-1").
		WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(3))

	n, err := repo.CountByAgent(context.Background(), "agent-1")
	if err != nil {
		t.Fatalf("CountByAgent: %v", err)
	}
	if n != 3 {
		t.Fatalf("got %d, want 3", n)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_Update(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_providers SET`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Update(context.Background(), newValidOpenVPNProvider()); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_UpdateNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_providers SET`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Update(context.Background(), newValidOpenVPNProvider()); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOpenVPNProviderRepo_Delete(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_providers WHERE id = \$1`).
		WithArgs(1).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.Delete(context.Background(), 1); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_DeleteNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectExec(`DELETE FROM openvpn_overlay_providers`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.Delete(context.Background(), 1); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOpenVPNProviderRepo_SetEnabled(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_providers SET enabled = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.SetEnabled(context.Background(), 1, false); err != nil {
		t.Fatalf("SetEnabled: %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Errorf("expectations: %v", err)
	}
}

func TestOpenVPNProviderRepo_SetEnabledNotFound(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectExec(`UPDATE openvpn_overlay_providers SET enabled = \$2`).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.SetEnabled(context.Background(), 1, true); err == nil {
		t.Fatalf("expected not found error")
	}
}

func TestOpenVPNProviderRepo_ListAll(t *testing.T) {
	db, mock := testutil.NewSQLMock(t)
	repo := NewPostgresOpenVPNOverlayProviderRepository(db)

	mock.ExpectQuery(`FROM openvpn_overlay_providers\s+ORDER BY name ASC`).
		WillReturnRows(openvpnProviderRows())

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
