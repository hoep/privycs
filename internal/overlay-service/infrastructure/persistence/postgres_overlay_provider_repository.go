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

// Create creates a new overlay provider (routing interface)
func (r *PostgresOverlayProviderRepository) Create(
	ctx context.Context,
	provider *entities.OverlayProvider,
) error {
	if err := provider.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO overlay_providers (
			id, provider_name, country_code, city,
			interface_name, client_private_key, client_address, client_dns,
			peer_public_key, peer_endpoint, peer_preshared_key, peer_allowed_ips,
			peer_persistent_keepalive, mtu,
			config_source, imported_by,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12,
			$13, $14,
			$15, $16,
			$17, $18, $19,
			$20, $21
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		provider.ID, provider.ProviderName,
		provider.CountryCode, provider.City,
		provider.InterfaceName, provider.ClientPrivateKey,
		provider.ClientAddress, pq.Array(provider.ClientDNS),
		provider.PeerPublicKey, provider.PeerEndpoint,
		provider.PeerPresharedKey, pq.Array(provider.PeerAllowedIPs),
		provider.PeerPersistentKeepalive, provider.MTU,
		provider.ConfigSource, provider.ImportedBy,
		provider.LatencyMs, provider.LastHealthCheck, provider.HealthStatus.String(),
		provider.CreatedAt, provider.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("provider with interface_name or peer_public_key already exists")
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
		SELECT id, provider_name, country_code, city,
			interface_name, client_private_key, client_address, client_dns,
			peer_public_key, peer_endpoint, peer_preshared_key, peer_allowed_ips,
			peer_persistent_keepalive, mtu,
			config_source, imported_by,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		WHERE id = $1`

	provider := &entities.OverlayProvider{}
	var healthStatus string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&provider.ID, &provider.ProviderName,
		&provider.CountryCode, &provider.City,
		&provider.InterfaceName, &provider.ClientPrivateKey,
		&provider.ClientAddress, pq.Array(&provider.ClientDNS),
		&provider.PeerPublicKey, &provider.PeerEndpoint,
		&provider.PeerPresharedKey, pq.Array(&provider.PeerAllowedIPs),
		&provider.PeerPersistentKeepalive, &provider.MTU,
		&provider.ConfigSource, &provider.ImportedBy,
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

// GetByInterface retrieves all providers assigned to a server interface
func (r *PostgresOverlayProviderRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT p.id, p.provider_name, p.country_code, p.city,
			p.interface_name, p.client_private_key, p.client_address, p.client_dns,
			p.peer_public_key, p.peer_endpoint, p.peer_preshared_key, p.peer_allowed_ips,
			p.peer_persistent_keepalive, p.mtu,
			p.config_source, p.imported_by,
			p.latency_ms, p.last_health_check, p.health_status,
			p.created_at, p.updated_at
		FROM overlay_providers p
		INNER JOIN server_routing_links srl ON p.id = srl.provider_id
		WHERE srl.interface_id = $1
		ORDER BY srl.priority ASC, p.created_at DESC`

	return r.queryProviders(ctx, query, interfaceID)
}

// GetHealthy retrieves all healthy and enabled providers for a server interface
func (r *PostgresOverlayProviderRepository) GetHealthy(
	ctx context.Context,
	interfaceID int,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT p.id, p.provider_name, p.country_code, p.city,
			p.interface_name, p.client_private_key, p.client_address, p.client_dns,
			p.peer_public_key, p.peer_endpoint, p.peer_preshared_key, p.peer_allowed_ips,
			p.peer_persistent_keepalive, p.mtu,
			p.config_source, p.imported_by,
			p.latency_ms, p.last_health_check, p.health_status,
			p.created_at, p.updated_at
		FROM overlay_providers p
		INNER JOIN server_routing_links srl ON p.id = srl.provider_id
		WHERE srl.interface_id = $1
		  AND srl.enabled = true
		  AND p.health_status IN ('healthy', 'degraded')
		ORDER BY p.latency_ms ASC NULLS LAST`

	return r.queryProviders(ctx, query, interfaceID)
}

// GetByCountry retrieves providers filtered by country code for a server interface
func (r *PostgresOverlayProviderRepository) GetByCountry(
	ctx context.Context,
	interfaceID int,
	countryCode string,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT p.id, p.provider_name, p.country_code, p.city,
			p.interface_name, p.client_private_key, p.client_address, p.client_dns,
			p.peer_public_key, p.peer_endpoint, p.peer_preshared_key, p.peer_allowed_ips,
			p.peer_persistent_keepalive, p.mtu,
			p.config_source, p.imported_by,
			p.latency_ms, p.last_health_check, p.health_status,
			p.created_at, p.updated_at
		FROM overlay_providers p
		INNER JOIN server_routing_links srl ON p.id = srl.provider_id
		WHERE srl.interface_id = $1
		  AND p.country_code = $2
		ORDER BY p.latency_ms ASC NULLS LAST`

	return r.queryProviders(ctx, query, interfaceID, countryCode)
}

// GetActive retrieves the currently active provider from routing policy
func (r *PostgresOverlayProviderRepository) GetActive(
	ctx context.Context,
	interfaceID int,
) (*entities.OverlayProvider, error) {
	query := `
		SELECT p.id, p.provider_name, p.country_code, p.city,
			p.interface_name, p.client_private_key, p.client_address, p.client_dns,
			p.peer_public_key, p.peer_endpoint, p.peer_preshared_key, p.peer_allowed_ips,
			p.peer_persistent_keepalive, p.mtu,
			p.config_source, p.imported_by,
			p.latency_ms, p.last_health_check, p.health_status,
			p.created_at, p.updated_at
		FROM overlay_providers p
		INNER JOIN overlay_routing_policies rp ON p.id = rp.current_routing_interface_id
		WHERE rp.interface_id = $1
		LIMIT 1`

	provider := &entities.OverlayProvider{}
	var healthStatus string

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(
		&provider.ID, &provider.ProviderName,
		&provider.CountryCode, &provider.City,
		&provider.InterfaceName, &provider.ClientPrivateKey,
		&provider.ClientAddress, pq.Array(&provider.ClientDNS),
		&provider.PeerPublicKey, &provider.PeerEndpoint,
		&provider.PeerPresharedKey, pq.Array(&provider.PeerAllowedIPs),
		&provider.PeerPersistentKeepalive, &provider.MTU,
		&provider.ConfigSource, &provider.ImportedBy,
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
			interface_name = $5,
			client_private_key = $6,
			client_address = $7,
			client_dns = $8,
			peer_public_key = $9,
			peer_endpoint = $10,
			peer_preshared_key = $11,
			peer_allowed_ips = $12,
			peer_persistent_keepalive = $13,
			mtu = $14,
			config_source = $15,
			imported_by = $16,
			latency_ms = $17,
			last_health_check = $18,
			health_status = $19,
			updated_at = $20
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		provider.ID,
		provider.ProviderName, provider.CountryCode, provider.City,
		provider.InterfaceName, provider.ClientPrivateKey,
		provider.ClientAddress, pq.Array(provider.ClientDNS),
		provider.PeerPublicKey, provider.PeerEndpoint,
		provider.PeerPresharedKey, pq.Array(provider.PeerAllowedIPs),
		provider.PeerPersistentKeepalive, provider.MTU,
		provider.ConfigSource, provider.ImportedBy,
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

// SetActive updates the routing policy to set current active provider
func (r *PostgresOverlayProviderRepository) SetActive(
	ctx context.Context,
	providerID uuid.UUID,
) error {
	// Get the provider to find which interfaces it's linked to
	linkedInterfaces, err := r.GetLinkedInterfaces(ctx, providerID)
	if err != nil {
		return fmt.Errorf("get linked interfaces failed: %w", err)
	}

	if len(linkedInterfaces) == 0 {
		return fmt.Errorf("provider not linked to any interface")
	}

	// Update routing policy for the first linked interface
	// (In practice, UI should specify which interface)
	interfaceID := linkedInterfaces[0]

	query := `
		INSERT INTO overlay_routing_policies (interface_id, current_routing_interface_id, updated_at)
		VALUES ($1, $2, $3)
		ON CONFLICT (interface_id) DO UPDATE SET
			current_routing_interface_id = EXCLUDED.current_routing_interface_id,
			updated_at = EXCLUDED.updated_at`

	_, err = r.db.ExecContext(ctx, query, interfaceID, providerID, time.Now())
	if err != nil {
		return fmt.Errorf("set active provider failed: %w", err)
	}

	return nil
}

// Delete deletes an overlay provider (CASCADE deletes links)
func (r *PostgresOverlayProviderRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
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

// CountByInterface counts providers linked to a server interface
func (r *PostgresOverlayProviderRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM server_routing_links WHERE interface_id = $1`,
		interfaceID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count providers failed: %w", err)
	}

	return count, nil
}

// ListAll retrieves all routing interfaces from global pool
func (r *PostgresOverlayProviderRepository) ListAll(
	ctx context.Context,
) ([]*entities.OverlayProvider, error) {
	query := `
		SELECT id, provider_name, country_code, city,
			interface_name, client_private_key, client_address, client_dns,
			peer_public_key, peer_endpoint, peer_preshared_key, peer_allowed_ips,
			peer_persistent_keepalive, mtu,
			config_source, imported_by,
			latency_ms, last_health_check, health_status,
			created_at, updated_at
		FROM overlay_providers
		ORDER BY provider_name ASC, country_code ASC`

	return r.queryProviders(ctx, query)
}

// LinkToInterface creates a link in server_routing_links table
func (r *PostgresOverlayProviderRepository) LinkToInterface(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
	priority int,
	addedBy *string,
) error {
	query := `
		INSERT INTO server_routing_links (
			interface_id, provider_id, priority, enabled, added_by, added_at
		) VALUES ($1, $2, $3, true, $4, $5)`

	_, err := r.db.ExecContext(
		ctx, query,
		interfaceID, providerID, priority, addedBy, time.Now(),
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("link already exists")
			}
		}
		return fmt.Errorf("link to interface failed: %w", err)
	}

	return nil
}

// UnlinkFromInterface removes link from server_routing_links
func (r *PostgresOverlayProviderRepository) UnlinkFromInterface(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM server_routing_links WHERE interface_id = $1 AND provider_id = $2`,
		interfaceID, providerID,
	)
	if err != nil {
		return fmt.Errorf("unlink from interface failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("link not found")
	}

	return nil
}

// UpdateLinkPriority updates the priority of an existing link
func (r *PostgresOverlayProviderRepository) UpdateLinkPriority(
	ctx context.Context,
	interfaceID int,
	providerID uuid.UUID,
	priority int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE server_routing_links SET priority = $3 WHERE interface_id = $1 AND provider_id = $2`,
		interfaceID, providerID, priority,
	)
	if err != nil {
		return fmt.Errorf("update link priority failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("link not found")
	}

	return nil
}

// UpdateRoutingStrategy updates routing strategy in overlay_routing_policies
func (r *PostgresOverlayProviderRepository) UpdateRoutingStrategy(
	ctx context.Context,
	interfaceID int,
	strategy string,
	currentProviderID *uuid.UUID,
) error {
	query := `
		INSERT INTO overlay_routing_policies (
			interface_id, routing_strategy, current_routing_interface_id, updated_at
		) VALUES ($1, $2, $3, $4)
		ON CONFLICT (interface_id) DO UPDATE SET
			routing_strategy = EXCLUDED.routing_strategy,
			current_routing_interface_id = EXCLUDED.current_routing_interface_id,
			updated_at = EXCLUDED.updated_at`

	_, err := r.db.ExecContext(
		ctx, query,
		interfaceID, strategy, currentProviderID, time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update routing strategy failed: %w", err)
	}

	return nil
}

// GetLinkedInterfaces retrieves all server interfaces linked to a provider
func (r *PostgresOverlayProviderRepository) GetLinkedInterfaces(
	ctx context.Context,
	providerID uuid.UUID,
) ([]int, error) {
	query := `SELECT interface_id FROM server_routing_links WHERE provider_id = $1 ORDER BY interface_id`

	rows, err := r.db.QueryContext(ctx, query, providerID)
	if err != nil {
		return nil, fmt.Errorf("get linked interfaces failed: %w", err)
	}
	defer rows.Close()

	var interfaces []int
	for rows.Next() {
		var interfaceID int
		if err := rows.Scan(&interfaceID); err != nil {
			return nil, fmt.Errorf("scan interface_id failed: %w", err)
		}
		interfaces = append(interfaces, interfaceID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return interfaces, nil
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
			&provider.ID, &provider.ProviderName,
			&provider.CountryCode, &provider.City,
			&provider.InterfaceName, &provider.ClientPrivateKey,
			&provider.ClientAddress, pq.Array(&provider.ClientDNS),
			&provider.PeerPublicKey, &provider.PeerEndpoint,
			&provider.PeerPresharedKey, pq.Array(&provider.PeerAllowedIPs),
			&provider.PeerPersistentKeepalive, &provider.MTU,
			&provider.ConfigSource, &provider.ImportedBy,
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
