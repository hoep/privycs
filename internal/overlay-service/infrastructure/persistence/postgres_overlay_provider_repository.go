package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
	"github.com/lib/pq"
)

// PostgresOverlayProviderRepository implements OverlayProviderRepository using PostgreSQL
type PostgresOverlayProviderRepository struct {
	db *sql.DB
}

// NewPostgresOverlayProviderRepository creates a new PostgreSQL repository instance
func NewPostgresOverlayProviderRepository(db *sql.DB) repositories.OverlayProviderRepository {
	return &PostgresOverlayProviderRepository{
		db: db,
	}
}

// Create creates a new overlay provider
func (r *PostgresOverlayProviderRepository) Create(
	ctx context.Context,
	provider *entities.OverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO overlay_providers (
			id, interface_id, provider_name, country_code, city,
			endpoint, public_key, preshared_key, allowed_ips, persistent_keepalive,
			config_source, is_active, enabled,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5,
			$6, $7, $8, $9, $10,
			$11, $12, $13,
			$14, $15, $16,
			$17, $18
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		provider.ID, provider.InterfaceID, provider.ProviderName,
		provider.CountryCode, provider.City,
		provider.Endpoint, provider.PublicKey, provider.PresharedKey,
		provider.AllowedIPs, provider.PersistentKeepalive,
		provider.ConfigSource, provider.IsActive, provider.Enabled,
		provider.LatencyMs, provider.LastHealthCheck, provider.HealthStatus.String(),
		provider.CreatedAt, provider.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return fmt.Errorf("provider with endpoint already exists")
			}
			if pqErr.Code == "23503" {
				return fmt.Errorf("interface not found")
			}
		}
		return fmt.Errorf("create provider failed: %w", err)
	}

	return nil
}

// GetByID retrieves an overlay provider by ID
func (r *PostgresOverlayProviderRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*entities.OverlayProvider, error) {
	query := `
		SELECT id, interface_id, provider_name, country_code, city,
			endpoint, public_key, preshared_key, allowed_ips, persistent_keepalive,
			config_source, is_active, enabled,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		WHERE id = $1`

	provider := &entities.OverlayProvider{}
	var healthStatus string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&provider.ID, &provider.InterfaceID, &provider.ProviderName,
		&provider.CountryCode, &provider.City,
		&provider.Endpoint, &provider.PublicKey, &provider.PresharedKey,
		&provider.AllowedIPs, &provider.PersistentKeepalive,
		&provider.ConfigSource, &provider.IsActive, &provider.Enabled,
		&provider.LatencyMs, &provider.LastHealthCheck, &healthStatus,
		&provider.CreatedAt, &provider.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("provider not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get provider by id failed: %w", err)
	}

	provider.HealthStatus = value_objects.HealthStatus(healthStatus)
	return provider, nil
}

// GetByInterface retrieves all providers for an interface
func (r *PostgresOverlayProviderRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT id, interface_id, provider_name, country_code, city,
			endpoint, public_key, preshared_key, allowed_ips, persistent_keepalive,
			config_source, is_active, enabled,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		WHERE interface_id = $1
		ORDER BY created_at DESC`

	return r.queryProviders(ctx, query, interfaceID)
}

// GetHealthy retrieves all healthy providers for an interface
func (r *PostgresOverlayProviderRepository) GetHealthy(
	ctx context.Context,
	interfaceID int,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT id, interface_id, provider_name, country_code, city,
			endpoint, public_key, preshared_key, allowed_ips, persistent_keepalive,
			config_source, is_active, enabled,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		WHERE interface_id = $1
		  AND enabled = true
		  AND health_status IN ('healthy', 'degraded')
		ORDER BY latency_ms ASC NULLS LAST`

	return r.queryProviders(ctx, query, interfaceID)
}

// GetByCountry retrieves providers filtered by country code
func (r *PostgresOverlayProviderRepository) GetByCountry(
	ctx context.Context,
	interfaceID int,
	countryCode string,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT id, interface_id, provider_name, country_code, city,
			endpoint, public_key, preshared_key, allowed_ips, persistent_keepalive,
			config_source, is_active, enabled,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		WHERE interface_id = $1
		  AND country_code = $2
		ORDER BY latency_ms ASC NULLS LAST`

	return r.queryProviders(ctx, query, interfaceID, countryCode)
}

// GetActive retrieves the currently active provider for an interface
func (r *PostgresOverlayProviderRepository) GetActive(
	ctx context.Context,
	interfaceID int,
) (*entities.OverlayProvider, error) {
	query := `
		SELECT id, interface_id, provider_name, country_code, city,
			endpoint, public_key, preshared_key, allowed_ips, persistent_keepalive,
			config_source, is_active, enabled,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		WHERE interface_id = $1 AND is_active = true
		LIMIT 1`

	provider := &entities.OverlayProvider{}
	var healthStatus string

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(
		&provider.ID, &provider.InterfaceID, &provider.ProviderName,
		&provider.CountryCode, &provider.City,
		&provider.Endpoint, &provider.PublicKey, &provider.PresharedKey,
		&provider.AllowedIPs, &provider.PersistentKeepalive,
		&provider.ConfigSource, &provider.IsActive, &provider.Enabled,
		&provider.LatencyMs, &provider.LastHealthCheck, &healthStatus,
		&provider.CreatedAt, &provider.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active provider failed: %w", err)
	}

	provider.HealthStatus = value_objects.HealthStatus(healthStatus)
	return provider, nil
}

// Update updates an existing overlay provider
func (r *PostgresOverlayProviderRepository) Update(
	ctx context.Context,
	provider *entities.OverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE overlay_providers SET
			provider_name = $2,
			country_code = $3,
			city = $4,
			endpoint = $5,
			public_key = $6,
			preshared_key = $7,
			allowed_ips = $8,
			persistent_keepalive = $9,
			config_source = $10,
			is_active = $11,
			enabled = $12,
			latency_ms = $13,
			last_health_check = $14,
			health_status = $15,
			updated_at = $16
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		provider.ID,
		provider.ProviderName, provider.CountryCode, provider.City,
		provider.Endpoint, provider.PublicKey, provider.PresharedKey,
		provider.AllowedIPs, provider.PersistentKeepalive,
		provider.ConfigSource, provider.IsActive, provider.Enabled,
		provider.LatencyMs, provider.LastHealthCheck, provider.HealthStatus.String(),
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

// UpdateHealthMetrics updates only health status and latency
func (r *PostgresOverlayProviderRepository) UpdateHealthMetrics(
	ctx context.Context,
	id uuid.UUID,
	latency int,
	status value_objects.HealthStatus,
) error {
	query := `
		UPDATE overlay_providers SET
			latency_ms = $2,
			health_status = $3,
			last_health_check = $4,
			updated_at = $5
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(
		ctx, query,
		id, latency, status.String(), now, now,
	)

	if err != nil {
		return fmt.Errorf("update health metrics failed: %w", err)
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

// SetActive marks one provider as active, deactivates all others
func (r *PostgresOverlayProviderRepository) SetActive(
	ctx context.Context,
	providerID uuid.UUID,
) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback()

	var interfaceID int
	err = tx.QueryRowContext(
		ctx,
		"SELECT interface_id FROM overlay_providers WHERE id = $1",
		providerID,
	).Scan(&interfaceID)

	if err == sql.ErrNoRows {
		return fmt.Errorf("provider not found")
	}
	if err != nil {
		return fmt.Errorf("get interface_id failed: %w", err)
	}

	_, err = tx.ExecContext(
		ctx,
		"UPDATE overlay_providers SET is_active = false WHERE interface_id = $1",
		interfaceID,
	)
	if err != nil {
		return fmt.Errorf("deactivate providers failed: %w", err)
	}

	result, err := tx.ExecContext(
		ctx,
		"UPDATE overlay_providers SET is_active = true WHERE id = $1",
		providerID,
	)
	if err != nil {
		return fmt.Errorf("activate provider failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("provider not found")
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %w", err)
	}

	return nil
}

// Delete deletes an overlay provider
func (r *PostgresOverlayProviderRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	var isActive bool
	err := r.db.QueryRowContext(
		ctx,
		"SELECT is_active FROM overlay_providers WHERE id = $1",
		id,
	).Scan(&isActive)

	if err == sql.ErrNoRows {
		return fmt.Errorf("provider not found")
	}
	if err != nil {
		return fmt.Errorf("check active status failed: %w", err)
	}

	if isActive {
		return fmt.Errorf("cannot delete active provider")
	}

	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM overlay_providers WHERE id = $1",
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

// CountByInterface counts providers for an interface
func (r *PostgresOverlayProviderRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM overlay_providers WHERE interface_id = $1",
		interfaceID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count providers failed: %w", err)
	}

	return count, nil
}

// queryProviders is a helper method to query multiple providers
func (r *PostgresOverlayProviderRepository) queryProviders(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.OverlayProvider, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query providers failed: %w", err)
	}
	defer rows.Close()

	providers := []*entities.OverlayProvider{}
	for rows.Next() {
		provider := &entities.OverlayProvider{}
		var healthStatus string

		err := rows.Scan(
			&provider.ID, &provider.InterfaceID, &provider.ProviderName,
			&provider.CountryCode, &provider.City,
			&provider.Endpoint, &provider.PublicKey, &provider.PresharedKey,
			&provider.AllowedIPs, &provider.PersistentKeepalive,
			&provider.ConfigSource, &provider.IsActive, &provider.Enabled,
			&provider.LatencyMs, &provider.LastHealthCheck, &healthStatus,
			&provider.CreatedAt, &provider.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan provider failed: %w", err)
		}

		provider.HealthStatus = value_objects.HealthStatus(healthStatus)
		providers = append(providers, provider)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return providers, nil
}
