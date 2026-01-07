package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/lib/pq"
)

// PostgresOpenVPNOverlayProviderRepository implements OpenVPNOverlayProviderRepository using PostgreSQL
type PostgresOpenVPNOverlayProviderRepository struct {
	db *sql.DB
}

// NewPostgresOpenVPNOverlayProviderRepository creates a new PostgreSQL repository instance
func NewPostgresOpenVPNOverlayProviderRepository(db *sql.DB) repositories.OpenVPNOverlayProviderRepository {
	return &PostgresOpenVPNOverlayProviderRepository{
		db: db,
	}
}

// Create creates a new OpenVPN overlay provider
func (r *PostgresOpenVPNOverlayProviderRepository) Create(
	ctx context.Context,
	provider *entities.OpenVPNOverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO openvpn_overlay_providers (
			agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3,
			$4, $5,
			$6, $7, $8,
			$9, $10, $11,
			$12, $13,
			$14, $15, $16,
			$17, $18,
			$19, $20, $21
		) RETURNING id`

	err := r.db.QueryRowContext(
		ctx, query,
		provider.AgentID, provider.Name, provider.Description,
		provider.ProviderType.String(), provider.AuthType.String(),
		provider.CACertificate, provider.ClientCertificate, provider.ClientKeyEncrypted,
		provider.TLSAuthKey, provider.TLSAuthDirection, provider.TLSCryptKey,
		provider.AuthUsername, provider.AuthPasswordEncrypted,
		provider.DefaultCipher, provider.DefaultAuth, provider.UseDCO,
		provider.ExtraOptions, provider.Enabled,
		provider.CreatedAt, provider.UpdatedAt, provider.CreatedBy,
	).Scan(&provider.ID)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("provider with this name already exists for agent")
			}
		}
		return fmt.Errorf("create provider failed: %w", err)
	}

	return nil
}

// GetByID retrieves an OpenVPN overlay provider by ID
func (r *PostgresOpenVPNOverlayProviderRepository) GetByID(
	ctx context.Context,
	id int,
) (*entities.OpenVPNOverlayProvider, error) {
	query := `
		SELECT id, agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		FROM openvpn_overlay_providers
		WHERE id = $1`

	return r.scanProvider(r.db.QueryRowContext(ctx, query, id))
}

// GetByAgentID retrieves all providers for a specific agent
func (r *PostgresOpenVPNOverlayProviderRepository) GetByAgentID(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayProvider, error) {
	query := `
		SELECT id, agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		FROM openvpn_overlay_providers
		WHERE agent_id = $1
		ORDER BY name ASC`

	return r.queryProviders(ctx, query, agentID)
}

// GetByAgentAndName retrieves a provider by agent and name
func (r *PostgresOpenVPNOverlayProviderRepository) GetByAgentAndName(
	ctx context.Context,
	agentID string,
	name string,
) (*entities.OpenVPNOverlayProvider, error) {
	query := `
		SELECT id, agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		FROM openvpn_overlay_providers
		WHERE agent_id = $1 AND name = $2`

	return r.scanProvider(r.db.QueryRowContext(ctx, query, agentID, name))
}

// GetEnabled retrieves all enabled providers for an agent
func (r *PostgresOpenVPNOverlayProviderRepository) GetEnabled(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayProvider, error) {
	query := `
		SELECT id, agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		FROM openvpn_overlay_providers
		WHERE agent_id = $1 AND enabled = true
		ORDER BY name ASC`

	return r.queryProviders(ctx, query, agentID)
}

// GetByType retrieves providers filtered by provider type
func (r *PostgresOpenVPNOverlayProviderRepository) GetByType(
	ctx context.Context,
	agentID string,
	providerType value_objects.OpenVPNProviderType,
) ([]*entities.OpenVPNOverlayProvider, error) {
	query := `
		SELECT id, agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		FROM openvpn_overlay_providers
		WHERE agent_id = $1 AND provider_type = $2
		ORDER BY name ASC`

	return r.queryProviders(ctx, query, agentID, providerType.String())
}

// CountByAgent counts providers for an agent
func (r *PostgresOpenVPNOverlayProviderRepository) CountByAgent(
	ctx context.Context,
	agentID string,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM openvpn_overlay_providers WHERE agent_id = $1",
		agentID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count providers failed: %w", err)
	}

	return count, nil
}

// Update updates an existing provider
func (r *PostgresOpenVPNOverlayProviderRepository) Update(
	ctx context.Context,
	provider *entities.OpenVPNOverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE openvpn_overlay_providers SET
			name = $2,
			description = $3,
			provider_type = $4,
			auth_type = $5,
			ca_certificate = $6,
			client_certificate = $7,
			client_key_encrypted = $8,
			tls_auth_key = $9,
			tls_auth_direction = $10,
			tls_crypt_key = $11,
			auth_username = $12,
			auth_password_encrypted = $13,
			default_cipher = $14,
			default_auth = $15,
			use_dco = $16,
			extra_options = $17,
			enabled = $18,
			updated_at = $19
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		provider.ID,
		provider.Name, provider.Description,
		provider.ProviderType.String(), provider.AuthType.String(),
		provider.CACertificate, provider.ClientCertificate, provider.ClientKeyEncrypted,
		provider.TLSAuthKey, provider.TLSAuthDirection, provider.TLSCryptKey,
		provider.AuthUsername, provider.AuthPasswordEncrypted,
		provider.DefaultCipher, provider.DefaultAuth, provider.UseDCO,
		provider.ExtraOptions, provider.Enabled,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update provider failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("provider not found")
	}

	return nil
}

// Delete deletes a provider (CASCADE deletes exits)
func (r *PostgresOpenVPNOverlayProviderRepository) Delete(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM openvpn_overlay_providers WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("delete provider failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("provider not found")
	}

	return nil
}

// SetEnabled updates the enabled status
func (r *PostgresOpenVPNOverlayProviderRepository) SetEnabled(
	ctx context.Context,
	id int,
	enabled bool,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE openvpn_overlay_providers SET enabled = $2, updated_at = $3 WHERE id = $1",
		id, enabled, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("set enabled failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("provider not found")
	}

	return nil
}

// ListAll retrieves all providers across all agents
func (r *PostgresOpenVPNOverlayProviderRepository) ListAll(
	ctx context.Context,
) ([]*entities.OpenVPNOverlayProvider, error) {
	query := `
		SELECT id, agent_id, name, description,
			provider_type, auth_type,
			ca_certificate, client_certificate, client_key_encrypted,
			tls_auth_key, tls_auth_direction, tls_crypt_key,
			auth_username, auth_password_encrypted,
			default_cipher, default_auth, use_dco,
			extra_options, enabled,
			created_at, updated_at, created_by
		FROM openvpn_overlay_providers
		ORDER BY name ASC`

	return r.queryProviders(ctx, query)
}

// scanProvider scans a single provider from a row
func (r *PostgresOpenVPNOverlayProviderRepository) scanProvider(row *sql.Row) (*entities.OpenVPNOverlayProvider, error) {
	provider := &entities.OpenVPNOverlayProvider{}
	var providerType, authType string

	err := row.Scan(
		&provider.ID, &provider.AgentID, &provider.Name, &provider.Description,
		&providerType, &authType,
		&provider.CACertificate, &provider.ClientCertificate, &provider.ClientKeyEncrypted,
		&provider.TLSAuthKey, &provider.TLSAuthDirection, &provider.TLSCryptKey,
		&provider.AuthUsername, &provider.AuthPasswordEncrypted,
		&provider.DefaultCipher, &provider.DefaultAuth, &provider.UseDCO,
		&provider.ExtraOptions, &provider.Enabled,
		&provider.CreatedAt, &provider.UpdatedAt, &provider.CreatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("provider not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan provider failed: %w", err)
	}

	provider.ProviderType = value_objects.OpenVPNProviderTypeFromString(providerType)
	provider.AuthType = value_objects.OpenVPNAuthTypeFromString(authType)

	return provider, nil
}

// queryProviders queries multiple providers
func (r *PostgresOpenVPNOverlayProviderRepository) queryProviders(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.OpenVPNOverlayProvider, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query providers failed: %w", err)
	}
	defer rows.Close()

	var providers []*entities.OpenVPNOverlayProvider
	for rows.Next() {
		provider := &entities.OpenVPNOverlayProvider{}
		var providerType, authType string

		err := rows.Scan(
			&provider.ID, &provider.AgentID, &provider.Name, &provider.Description,
			&providerType, &authType,
			&provider.CACertificate, &provider.ClientCertificate, &provider.ClientKeyEncrypted,
			&provider.TLSAuthKey, &provider.TLSAuthDirection, &provider.TLSCryptKey,
			&provider.AuthUsername, &provider.AuthPasswordEncrypted,
			&provider.DefaultCipher, &provider.DefaultAuth, &provider.UseDCO,
			&provider.ExtraOptions, &provider.Enabled,
			&provider.CreatedAt, &provider.UpdatedAt, &provider.CreatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("scan provider failed: %w", err)
		}

		provider.ProviderType = value_objects.OpenVPNProviderTypeFromString(providerType)
		provider.AuthType = value_objects.OpenVPNAuthTypeFromString(authType)
		providers = append(providers, provider)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return providers, nil
}
