package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/hoep/privycs/internal/overlay-service/domain/value_objects"
)

// PostgresOpenVPNOverlayExitRepository implements OpenVPNOverlayExitRepository using PostgreSQL
type PostgresOpenVPNOverlayExitRepository struct {
	db *sql.DB
}

// NewPostgresOpenVPNOverlayExitRepository creates a new PostgreSQL repository instance
func NewPostgresOpenVPNOverlayExitRepository(db *sql.DB) repositories.OpenVPNOverlayExitRepository {
	return &PostgresOpenVPNOverlayExitRepository{
		db: db,
	}
}

// Create creates a new OpenVPN overlay exit
func (r *PostgresOpenVPNOverlayExitRepository) Create(
	ctx context.Context,
	exit *entities.OpenVPNOverlayExit,
) error {
	if err := exit.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO openvpn_overlay_exits (
			provider_id, interface_id, exit_name, description,
			server_hostname, server_ip, port, protocol,
			cipher, auth, auth_username, auth_password_encrypted, extra_config,
			country_code, country_name, city, region, latitude, longitude,
			network_namespace, veth_host, veth_namespace, veth_subnet, tunnel_ip,
			is_active, health_status, latency_ms, last_health_check, consecutive_failures,
			bytes_received, bytes_sent,
			max_connections, current_connections, weight,
			autostart, config_hash,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12, $13,
			$14, $15, $16, $17, $18, $19,
			$20, $21, $22, $23, $24,
			$25, $26, $27, $28, $29,
			$30, $31,
			$32, $33, $34,
			$35, $36,
			$37, $38
		) RETURNING id`

	err := r.db.QueryRowContext(
		ctx, query,
		exit.ProviderID, exit.InterfaceID, exit.ExitName, exit.Description,
		exit.ServerHostname, exit.ServerIP, exit.Port, exit.Protocol,
		exit.Cipher, exit.Auth, exit.AuthUsername, exit.AuthPasswordEncrypted, exit.ExtraConfig,
		exit.CountryCode, exit.CountryName, exit.City, exit.Region, exit.Latitude, exit.Longitude,
		exit.NetworkNamespace, exit.VethHost, exit.VethNamespace, exit.VethSubnet, exit.TunnelIP,
		exit.IsActive, exit.HealthStatus.String(), exit.LatencyMs, exit.LastHealthCheck, exit.ConsecutiveFailures,
		exit.BytesReceived, exit.BytesSent,
		exit.MaxConnections, exit.CurrentConnections, exit.Weight,
		exit.Autostart, exit.ConfigHash,
		exit.CreatedAt, exit.UpdatedAt,
	).Scan(&exit.ID)

	if err != nil {
		return fmt.Errorf("create exit failed: %w", err)
	}

	return nil
}

// GetByID retrieves an exit by ID
func (r *PostgresOpenVPNOverlayExitRepository) GetByID(
	ctx context.Context,
	id int,
) (*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.id = $1"
	return r.scanExit(r.db.QueryRowContext(ctx, query, id))
}

// GetByProviderID retrieves all exits for a provider
func (r *PostgresOpenVPNOverlayExitRepository) GetByProviderID(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.provider_id = $1 ORDER BY e.exit_name ASC"
	return r.queryExits(ctx, query, providerID)
}

// GetByProviderAndName retrieves an exit by provider and name
func (r *PostgresOpenVPNOverlayExitRepository) GetByProviderAndName(
	ctx context.Context,
	providerID int,
	exitName string,
) (*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.provider_id = $1 AND e.exit_name = $2"
	return r.scanExit(r.db.QueryRowContext(ctx, query, providerID, exitName))
}

// GetActive retrieves all active exits for a provider
func (r *PostgresOpenVPNOverlayExitRepository) GetActive(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.provider_id = $1 AND e.is_active = true ORDER BY e.exit_name ASC"
	return r.queryExits(ctx, query, providerID)
}

// GetHealthy retrieves all healthy exits for a provider
func (r *PostgresOpenVPNOverlayExitRepository) GetHealthy(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.provider_id = $1 AND e.is_active = true AND e.health_status = 'healthy' ORDER BY e.latency_ms ASC NULLS LAST"
	return r.queryExits(ctx, query, providerID)
}

// GetByCountry retrieves exits by country code
func (r *PostgresOpenVPNOverlayExitRepository) GetByCountry(
	ctx context.Context,
	providerID int,
	countryCode string,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.provider_id = $1 AND e.country_code = $2 ORDER BY e.city ASC, e.exit_name ASC"
	return r.queryExits(ctx, query, providerID, countryCode)
}

// GetByAgentID retrieves all exits for an agent (across all providers)
func (r *PostgresOpenVPNOverlayExitRepository) GetByAgentID(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + `
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1
		ORDER BY e.exit_name ASC`
	return r.queryExits(ctx, query, agentID)
}

// GetAutostart retrieves exits with autostart enabled for an agent
func (r *PostgresOpenVPNOverlayExitRepository) GetAutostart(
	ctx context.Context,
	agentID string,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + `
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.agent_id = $1 AND e.autostart = true
		ORDER BY e.exit_name ASC`
	return r.queryExits(ctx, query, agentID)
}

// GetByNamespace retrieves an exit by its namespace name
func (r *PostgresOpenVPNOverlayExitRepository) GetByNamespace(
	ctx context.Context,
	namespace string,
) (*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.network_namespace = $1"
	return r.scanExit(r.db.QueryRowContext(ctx, query, namespace))
}

// GetByRegion retrieves exits by region code
func (r *PostgresOpenVPNOverlayExitRepository) GetByRegion(
	ctx context.Context,
	providerID int,
	regionCode string,
) ([]*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + " WHERE e.provider_id = $1 AND e.region = $2 ORDER BY e.city ASC, e.exit_name ASC"
	return r.queryExits(ctx, query, providerID, regionCode)
}

// GetLowestLatency retrieves the exit with lowest latency
func (r *PostgresOpenVPNOverlayExitRepository) GetLowestLatency(
	ctx context.Context,
	providerID int,
) (*entities.OpenVPNOverlayExit, error) {
	query := r.selectQuery() + `
		WHERE e.provider_id = $1 AND e.is_active = true AND e.health_status = 'healthy'
		ORDER BY e.latency_ms ASC NULLS LAST
		LIMIT 1`
	return r.scanExit(r.db.QueryRowContext(ctx, query, providerID))
}

// Update updates an exit
func (r *PostgresOpenVPNOverlayExitRepository) Update(
	ctx context.Context,
	exit *entities.OpenVPNOverlayExit,
) error {
	if err := exit.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE openvpn_overlay_exits SET
			exit_name = $2,
			description = $3,
			server_hostname = $4,
			server_ip = $5,
			port = $6,
			protocol = $7,
			cipher = $8,
			auth = $9,
			auth_username = $10,
			auth_password_encrypted = $11,
			extra_config = $12,
			country_code = $13,
			country_name = $14,
			city = $15,
			region = $16,
			latitude = $17,
			longitude = $18,
			network_namespace = $19,
			veth_host = $20,
			veth_namespace = $21,
			veth_subnet = $22,
			tunnel_ip = $23,
			is_active = $24,
			health_status = $25,
			latency_ms = $26,
			last_health_check = $27,
			consecutive_failures = $28,
			bytes_received = $29,
			bytes_sent = $30,
			max_connections = $31,
			current_connections = $32,
			weight = $33,
			autostart = $34,
			config_hash = $35,
			updated_at = $36
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		exit.ID,
		exit.ExitName, exit.Description,
		exit.ServerHostname, exit.ServerIP, exit.Port, exit.Protocol,
		exit.Cipher, exit.Auth, exit.AuthUsername, exit.AuthPasswordEncrypted, exit.ExtraConfig,
		exit.CountryCode, exit.CountryName, exit.City, exit.Region, exit.Latitude, exit.Longitude,
		exit.NetworkNamespace, exit.VethHost, exit.VethNamespace, exit.VethSubnet, exit.TunnelIP,
		exit.IsActive, exit.HealthStatus.String(), exit.LatencyMs, exit.LastHealthCheck, exit.ConsecutiveFailures,
		exit.BytesReceived, exit.BytesSent,
		exit.MaxConnections, exit.CurrentConnections, exit.Weight,
		exit.Autostart, exit.ConfigHash,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update exit failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// UpdateHealth updates health status and latency
func (r *PostgresOpenVPNOverlayExitRepository) UpdateHealth(
	ctx context.Context,
	id int,
	latencyMs int,
	status value_objects.HealthStatus,
) error {
	now := time.Now()
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE openvpn_overlay_exits SET
			health_status = $2,
			latency_ms = $3,
			last_health_check = $4,
			updated_at = $5
		WHERE id = $1`,
		id, status.String(), latencyMs, now, now,
	)
	if err != nil {
		return fmt.Errorf("update health failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// UpdateTrafficStats updates traffic counters
func (r *PostgresOpenVPNOverlayExitRepository) UpdateTrafficStats(
	ctx context.Context,
	id int,
	bytesRx, bytesTx int64,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE openvpn_overlay_exits SET bytes_received = $2, bytes_sent = $3, updated_at = $4 WHERE id = $1",
		id, bytesRx, bytesTx, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("update traffic stats failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// SetActive sets the active status
func (r *PostgresOpenVPNOverlayExitRepository) SetActive(
	ctx context.Context,
	id int,
	isActive bool,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE openvpn_overlay_exits SET is_active = $2, updated_at = $3 WHERE id = $1",
		id, isActive, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("set active failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// SetNamespace updates namespace configuration
func (r *PostgresOpenVPNOverlayExitRepository) SetNamespace(
	ctx context.Context,
	id int,
	namespace, vethHost, vethNs, vethSubnet string,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE openvpn_overlay_exits SET
			network_namespace = $2, veth_host = $3, veth_namespace = $4, veth_subnet = $5, updated_at = $6
		WHERE id = $1`,
		id, namespace, vethHost, vethNs, vethSubnet, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("set namespace failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// ClearNamespace clears namespace configuration
//
// veth_subnet is a CIDR column, not text. Assigning the empty string to it made
// Postgres coerce that empty string to cidr during parse analysis, so the
// statement raised
//
//	ERROR:  invalid input syntax for type cidr: ""
//
// on EVERY call -- at parse time, before any row was touched. The two callers
// (websocket_openvpn_overlay_handlers.go, on an exit going inactive) only log the
// error and continue, so the failure was silent: a deactivated OpenVPN overlay exit
// kept its stale namespace/veth state forever. The empty-string "cleared" value has
// no cidr spelling; NULL is the one the column already models (VethSubnet is a
// *string, so readers scan NULL without complaint).
func (r *PostgresOpenVPNOverlayExitRepository) ClearNamespace(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE openvpn_overlay_exits SET
			network_namespace = '', veth_host = '', veth_namespace = '', veth_subnet = NULL, tunnel_ip = '', updated_at = $2
		WHERE id = $1`,
		id, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("clear namespace failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// SetTunnelIP updates the assigned tunnel IP
func (r *PostgresOpenVPNOverlayExitRepository) SetTunnelIP(
	ctx context.Context,
	id int,
	tunnelIP string,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"UPDATE openvpn_overlay_exits SET tunnel_ip = $2, updated_at = $3 WHERE id = $1",
		id, tunnelIP, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("set tunnel ip failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// Delete deletes an exit
func (r *PostgresOpenVPNOverlayExitRepository) Delete(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM openvpn_overlay_exits WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("delete exit failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit not found")
	}

	return nil
}

// CountByProvider counts exits for a provider
func (r *PostgresOpenVPNOverlayExitRepository) CountByProvider(
	ctx context.Context,
	providerID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM openvpn_overlay_exits WHERE provider_id = $1",
		providerID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count exits failed: %w", err)
	}

	return count, nil
}

// CountActiveByProvider counts active exits for a provider
func (r *PostgresOpenVPNOverlayExitRepository) CountActiveByProvider(
	ctx context.Context,
	providerID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM openvpn_overlay_exits WHERE provider_id = $1 AND is_active = true",
		providerID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count active exits failed: %w", err)
	}

	return count, nil
}

// selectQuery returns the base SELECT query
func (r *PostgresOpenVPNOverlayExitRepository) selectQuery() string {
	return `
		SELECT e.id, e.provider_id, e.interface_id, e.exit_name, e.description,
			e.server_hostname, e.server_ip, e.port, e.protocol,
			e.cipher, e.auth, e.auth_username, e.auth_password_encrypted, e.extra_config,
			e.country_code, e.country_name, e.city, e.region, e.latitude, e.longitude,
			e.network_namespace, e.veth_host, e.veth_namespace, e.veth_subnet, e.tunnel_ip,
			e.is_active, e.health_status, e.latency_ms, e.last_health_check, e.consecutive_failures,
			e.bytes_received, e.bytes_sent,
			e.max_connections, e.current_connections, e.weight,
			e.autostart, e.config_hash,
			e.created_at, e.updated_at
		FROM openvpn_overlay_exits e`
}

// scanExit scans a single exit from a row
func (r *PostgresOpenVPNOverlayExitRepository) scanExit(row *sql.Row) (*entities.OpenVPNOverlayExit, error) {
	exit := &entities.OpenVPNOverlayExit{}
	var healthStatus string

	err := row.Scan(
		&exit.ID, &exit.ProviderID, &exit.InterfaceID, &exit.ExitName, &exit.Description,
		&exit.ServerHostname, &exit.ServerIP, &exit.Port, &exit.Protocol,
		&exit.Cipher, &exit.Auth, &exit.AuthUsername, &exit.AuthPasswordEncrypted, &exit.ExtraConfig,
		&exit.CountryCode, &exit.CountryName, &exit.City, &exit.Region, &exit.Latitude, &exit.Longitude,
		&exit.NetworkNamespace, &exit.VethHost, &exit.VethNamespace, &exit.VethSubnet, &exit.TunnelIP,
		&exit.IsActive, &healthStatus, &exit.LatencyMs, &exit.LastHealthCheck, &exit.ConsecutiveFailures,
		&exit.BytesReceived, &exit.BytesSent,
		&exit.MaxConnections, &exit.CurrentConnections, &exit.Weight,
		&exit.Autostart, &exit.ConfigHash,
		&exit.CreatedAt, &exit.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("exit not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan exit failed: %w", err)
	}

	exit.HealthStatus = value_objects.HealthStatus(healthStatus)

	return exit, nil
}

// queryExits queries multiple exits
func (r *PostgresOpenVPNOverlayExitRepository) queryExits(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.OpenVPNOverlayExit, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query exits failed: %w", err)
	}
	defer rows.Close()

	var exits []*entities.OpenVPNOverlayExit
	for rows.Next() {
		exit := &entities.OpenVPNOverlayExit{}
		var healthStatus string

		err := rows.Scan(
			&exit.ID, &exit.ProviderID, &exit.InterfaceID, &exit.ExitName, &exit.Description,
			&exit.ServerHostname, &exit.ServerIP, &exit.Port, &exit.Protocol,
			&exit.Cipher, &exit.Auth, &exit.AuthUsername, &exit.AuthPasswordEncrypted, &exit.ExtraConfig,
			&exit.CountryCode, &exit.CountryName, &exit.City, &exit.Region, &exit.Latitude, &exit.Longitude,
			&exit.NetworkNamespace, &exit.VethHost, &exit.VethNamespace, &exit.VethSubnet, &exit.TunnelIP,
			&exit.IsActive, &healthStatus, &exit.LatencyMs, &exit.LastHealthCheck, &exit.ConsecutiveFailures,
			&exit.BytesReceived, &exit.BytesSent,
			&exit.MaxConnections, &exit.CurrentConnections, &exit.Weight,
			&exit.Autostart, &exit.ConfigHash,
			&exit.CreatedAt, &exit.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan exit failed: %w", err)
		}

		exit.HealthStatus = value_objects.HealthStatus(healthStatus)
		exits = append(exits, exit)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return exits, nil
}
