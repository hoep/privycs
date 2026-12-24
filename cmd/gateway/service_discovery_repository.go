package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/lib/pq"
)

// Service represents a network service in the catalog
type Service struct {
	ID                        int        `json:"id"`
	NetworkID                 string     `json:"network_id"`
	ServiceName               string     `json:"service_name"`
	Description               string     `json:"description"`
	Protocol                  string     `json:"protocol"`
	Port                      int        `json:"port"`
	InternalIP                string     `json:"internal_ip"`
	HealthCheckType           string     `json:"health_check_type"`
	HealthCheckPath           string     `json:"health_check_path,omitempty"`
	HealthCheckSkipTLS        bool       `json:"health_check_skip_tls"`
	HealthCheckIntervalSecs   int        `json:"health_check_interval_seconds"`
	HealthCheckTimeoutSecs    int        `json:"health_check_timeout_seconds"`
	HealthStatus              string     `json:"health_status"`
	HealthLastCheckedAt       *time.Time `json:"health_last_checked_at,omitempty"`
	HealthLastError           string     `json:"health_last_error,omitempty"`
	HealthConsecutiveFailures int        `json:"health_consecutive_failures"`
	DNSName                   string     `json:"dns_name"`
	IsActive                  bool       `json:"is_active"`
	Tags                      []string   `json:"tags"`
	// OpenWithoutRules lets everyone in while the network has no access rule.
	OpenWithoutRules bool      `json:"open_without_rules"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
	CreatedBy        *int      `json:"created_by,omitempty"`
	// Joined fields
	NetworkName string `json:"network_name,omitempty"`
	NetworkCIDR string `json:"network_cidr,omitempty"`
}

// ServiceHealthEntry represents a single health check result
type ServiceHealthEntry struct {
	ID             int64     `json:"id"`
	ServiceID      int       `json:"service_id"`
	AgentID        string    `json:"agent_id"`
	Status         string    `json:"status"`
	ResponseTimeMs *int      `json:"response_time_ms,omitempty"`
	ErrorMessage   string    `json:"error_message,omitempty"`
	CheckedAt      time.Time `json:"checked_at"`
}

// ServiceDashboardStats holds aggregated stats for the dashboard
type ServiceDashboardStats struct {
	TotalServices  int `json:"total_services"`
	HealthyCount   int `json:"healthy_count"`
	UnhealthyCount int `json:"unhealthy_count"`
	DegradedCount  int `json:"degraded_count"`
	UnknownCount   int `json:"unknown_count"`
	NetworkCount   int `json:"network_count"`
}

// ServiceDiscoveryRepository handles database operations for services
type ServiceDiscoveryRepository struct {
	db *sql.DB
}

// NewServiceDiscoveryRepository creates a new repository
func NewServiceDiscoveryRepository(db *sql.DB) *ServiceDiscoveryRepository {
	return &ServiceDiscoveryRepository{db: db}
}

// CreateService inserts a new service and auto-generates its DNS name
func (r *ServiceDiscoveryRepository) CreateService(ctx context.Context, svc *Service) (int, error) {
	if svc.DNSName == "" {
		svc.DNSName = r.defaultDNSName(ctx, svc)
	}

	if svc.Tags == nil {
		svc.Tags = []string{}
	}

	var id int
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO services (
			network_id, service_name, description, protocol, port, internal_ip,
			health_check_type, health_check_path, health_check_skip_tls, health_check_interval_seconds,
			health_check_timeout_seconds, dns_name, is_active, tags, created_by, open_without_rules
		) VALUES ($1, $2, $3, $4, $5, $6::inet, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id
	`, svc.NetworkID, svc.ServiceName, svc.Description, svc.Protocol,
		svc.Port, svc.InternalIP, svc.HealthCheckType, svc.HealthCheckPath, svc.HealthCheckSkipTLS,
		svc.HealthCheckIntervalSecs, svc.HealthCheckTimeoutSecs,
		svc.DNSName, svc.IsActive, pq.Array(svc.Tags), svc.CreatedBy, svc.OpenWithoutRules,
	).Scan(&id)
	if err != nil {
		return 0, serviceWriteError("create", err)
	}

	logger.Info("Service created: id=%d name=%q dns=%s network=%s", id, svc.ServiceName, svc.DNSName, svc.NetworkID)
	return id, nil
}

// defaultDNSName builds the DNS name of a service from its name, its network and
// the primary domain suffix.
func (r *ServiceDiscoveryRepository) defaultDNSName(ctx context.Context, svc *Service) string {
	networkName := r.getNetworkName(ctx, svc.NetworkID)
	suffix := "privycs.internal"
	if settings, err := GetGlobalDNSSettings(ctx, r.db); err == nil && len(settings.DomainSuffixes) > 0 {
		suffix = settings.DomainSuffixes[0]
	}
	return generateDNSNameWithSuffix(svc.ServiceName, networkName, suffix)
}

// GetService returns a single service by ID with network info
func (r *ServiceDiscoveryRepository) GetService(ctx context.Context, id int) (*Service, error) {
	svc := &Service{}
	var networkName, networkCIDR sql.NullString
	var healthLastCheckedAt sql.NullTime
	var healthLastError sql.NullString
	var createdBy sql.NullInt64
	var tags []string

	err := r.db.QueryRowContext(ctx, `
		SELECT s.id, s.network_id, s.service_name, s.description, s.protocol, s.port,
		       host(s.internal_ip), s.health_check_type, COALESCE(s.health_check_path, ''),
		       COALESCE(s.health_check_skip_tls, false),
		       s.health_check_interval_seconds, s.health_check_timeout_seconds,
		       s.health_status, s.health_last_checked_at, s.health_last_error,
		       s.health_consecutive_failures, s.dns_name, s.is_active, s.tags,
		       s.created_at, s.updated_at, s.created_by, s.open_without_rules,
		       n.network_name, n.network_cidr::text
		FROM services s
		LEFT JOIN networks n ON s.network_id = n.id
		WHERE s.id = $1
	`, id).Scan(
		&svc.ID, &svc.NetworkID, &svc.ServiceName, &svc.Description,
		&svc.Protocol, &svc.Port, &svc.InternalIP, &svc.HealthCheckType,
		&svc.HealthCheckPath, &svc.HealthCheckSkipTLS, &svc.HealthCheckIntervalSecs, &svc.HealthCheckTimeoutSecs,
		&svc.HealthStatus, &healthLastCheckedAt, &healthLastError,
		&svc.HealthConsecutiveFailures, &svc.DNSName, &svc.IsActive, pq.Array(&tags),
		&svc.CreatedAt, &svc.UpdatedAt, &createdBy, &svc.OpenWithoutRules,
		&networkName, &networkCIDR,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errServiceNotFound
		}
		return nil, fmt.Errorf("failed to get service: %w", err)
	}

	if healthLastCheckedAt.Valid {
		svc.HealthLastCheckedAt = &healthLastCheckedAt.Time
	}
	if healthLastError.Valid {
		svc.HealthLastError = healthLastError.String
	}
	if createdBy.Valid {
		v := int(createdBy.Int64)
		svc.CreatedBy = &v
	}
	if networkName.Valid {
		svc.NetworkName = networkName.String
	}
	if networkCIDR.Valid {
		svc.NetworkCIDR = networkCIDR.String
	}
	if tags != nil {
		svc.Tags = tags
	} else {
		svc.Tags = []string{}
	}

	return svc, nil
}

// ListServices returns all services with optional filters
func (r *ServiceDiscoveryRepository) ListServices(ctx context.Context, networkID, healthStatus, search string) ([]Service, error) {
	query := `
		SELECT s.id, s.network_id, s.service_name, s.description, s.protocol, s.port,
		       host(s.internal_ip), s.health_check_type, COALESCE(s.health_check_path, ''),
		       COALESCE(s.health_check_skip_tls, false),
		       s.health_check_interval_seconds, s.health_check_timeout_seconds,
		       s.health_status, s.health_last_checked_at, s.health_last_error,
		       s.health_consecutive_failures, s.dns_name, s.is_active, s.tags,
		       s.created_at, s.updated_at, s.created_by, s.open_without_rules,
		       n.network_name, n.network_cidr::text
		FROM services s
		LEFT JOIN networks n ON s.network_id = n.id
		WHERE s.is_active = true
	`
	var args []interface{}
	argIdx := 1

	if networkID != "" {
		query += fmt.Sprintf(" AND s.network_id = $%d", argIdx)
		args = append(args, networkID)
		argIdx++
	}
	if healthStatus != "" {
		query += fmt.Sprintf(" AND s.health_status = $%d", argIdx)
		args = append(args, healthStatus)
		argIdx++
	}
	if search != "" {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += fmt.Sprintf(" AND (s.service_name ILIKE $%d OR s.dns_name ILIKE $%d OR s.description ILIKE $%d)", argIdx, argIdx, argIdx)
		args = append(args, "%"+search+"%")
	}

	query += " ORDER BY s.service_name ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		svc := Service{}
		var networkName, networkCIDR, healthLastError sql.NullString
		var healthLastCheckedAt sql.NullTime
		var createdBy sql.NullInt64
		var tags []string

		err := rows.Scan(
			&svc.ID, &svc.NetworkID, &svc.ServiceName, &svc.Description,
			&svc.Protocol, &svc.Port, &svc.InternalIP, &svc.HealthCheckType,
			&svc.HealthCheckPath, &svc.HealthCheckSkipTLS, &svc.HealthCheckIntervalSecs, &svc.HealthCheckTimeoutSecs,
			&svc.HealthStatus, &healthLastCheckedAt, &healthLastError,
			&svc.HealthConsecutiveFailures, &svc.DNSName, &svc.IsActive, pq.Array(&tags),
			&svc.CreatedAt, &svc.UpdatedAt, &createdBy, &svc.OpenWithoutRules,
			&networkName, &networkCIDR,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to read a service: %w", err)
		}

		if healthLastCheckedAt.Valid {
			svc.HealthLastCheckedAt = &healthLastCheckedAt.Time
		}
		if healthLastError.Valid {
			svc.HealthLastError = healthLastError.String
		}
		if createdBy.Valid {
			v := int(createdBy.Int64)
			svc.CreatedBy = &v
		}
		if networkName.Valid {
			svc.NetworkName = networkName.String
		}
		if networkCIDR.Valid {
			svc.NetworkCIDR = networkCIDR.String
		}
		if tags != nil {
			svc.Tags = tags
		} else {
			svc.Tags = []string{}
		}

		services = append(services, svc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list services: %w", err)
	}

	if services == nil {
		services = []Service{}
	}
	return services, nil
}

// UpdateService updates a service record. What is known about its health is
// forgotten when something else is checked from now on.
func (r *ServiceDiscoveryRepository) UpdateService(ctx context.Context, id int, svc *Service) error {
	if svc.Tags == nil {
		svc.Tags = []string{}
	}

	result, err := r.db.ExecContext(ctx, `
		UPDATE services SET
			service_name = $2, description = $3, protocol = $4, port = $5,
			internal_ip = $6::inet, health_check_type = $7, health_check_path = $8,
			health_check_interval_seconds = $9, health_check_timeout_seconds = $10,
			tags = $11, dns_name = $12, health_check_skip_tls = $13, open_without_rules = $14, updated_at = NOW(),
			health_status = CASE WHEN c.changed THEN 'unknown' ELSE health_status END,
			health_last_error = CASE WHEN c.changed THEN NULL ELSE health_last_error END,
			health_consecutive_failures = CASE WHEN c.changed THEN 0 ELSE health_consecutive_failures END
		FROM (
			SELECT id AS changed_id, $7 = 'none' OR (protocol, port, internal_ip, health_check_type,
				COALESCE(health_check_path, ''), COALESCE(health_check_skip_tls, false))
				IS DISTINCT FROM ($4, $5, $6::inet, $7, $8, $13) AS changed
			FROM services WHERE id = $1
		) c
		WHERE id = $1 AND id = c.changed_id AND is_active
	`, id, svc.ServiceName, svc.Description, svc.Protocol, svc.Port,
		svc.InternalIP, svc.HealthCheckType, svc.HealthCheckPath,
		svc.HealthCheckIntervalSecs, svc.HealthCheckTimeoutSecs,
		pq.Array(svc.Tags), svc.DNSName, svc.HealthCheckSkipTLS, svc.OpenWithoutRules,
	)
	if err != nil {
		return serviceWriteError("update", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errServiceNotFound
	}
	return nil
}

// DeleteService soft-deletes a service
func (r *ServiceDiscoveryRepository) DeleteService(ctx context.Context, id int) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE services SET is_active = false, updated_at = NOW() WHERE id = $1 AND is_active = true
	`, id)
	if err != nil {
		return fmt.Errorf("failed to delete service: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return errServiceNotFound
	}
	return nil
}

// GetServicesByNetwork returns all active services for a network
func (r *ServiceDiscoveryRepository) GetServicesByNetwork(ctx context.Context, networkID string) ([]Service, error) {
	return r.ListServices(ctx, networkID, "", "")
}

// GetDashboardStats returns aggregated stats for the service dashboard
func (r *ServiceDiscoveryRepository) GetDashboardStats(ctx context.Context) (*ServiceDashboardStats, error) {
	stats := &ServiceDashboardStats{}
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(*) FILTER (WHERE health_status = 'healthy') AS healthy,
			COUNT(*) FILTER (WHERE health_status = 'unhealthy') AS unhealthy,
			COUNT(*) FILTER (WHERE health_status = 'degraded') AS degraded,
			COUNT(*) FILTER (WHERE health_status = 'unknown') AS unknown,
			COUNT(DISTINCT network_id) AS networks
		FROM services
		WHERE is_active = true
	`).Scan(&stats.TotalServices, &stats.HealthyCount, &stats.UnhealthyCount,
		&stats.DegradedCount, &stats.UnknownCount, &stats.NetworkCount)
	if err != nil {
		return nil, fmt.Errorf("failed to get dashboard stats: %w", err)
	}
	return stats, nil
}

// ServiceHealth is what the results of all sites amount to.
type ServiceHealth struct {
	Status              string
	Error               string
	ConsecutiveFailures int
}

// RecordHealthResult records the result of one site and updates the status of
// the service. Not every site can reach every service, so a service is healthy
// as long as one of them reaches it: a failure counts only if no other site had
// a success in the same round, and one round counts as one failure however many
// sites report it. Returns nil if the service is no longer checked.
func (r *ServiceDiscoveryRepository) RecordHealthResult(ctx context.Context, serviceID int, agentID, status string, responseMs *int, errMsg string) (*ServiceHealth, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()

	// The row lock puts the sites' answers in order.
	health := &ServiceHealth{}
	var interval int
	var sameRound bool
	err = tx.QueryRowContext(ctx, `
		SELECT health_status, COALESCE(health_last_error, ''), health_consecutive_failures, health_check_interval_seconds,
		       COALESCE(health_last_checked_at > NOW() - make_interval(secs => health_check_interval_seconds / 2.0), false)
		FROM services
		WHERE id = $1 AND is_active AND health_check_type <> 'none'
		FOR UPDATE
	`, serviceID).Scan(&health.Status, &health.Error, &health.ConsecutiveFailures, &interval, &sameRound)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to read service health: %w", err)
	}

	if _, err := tx.ExecContext(ctx, `
		INSERT INTO service_health_history (service_id, agent_id, status, response_time_ms, error_message)
		VALUES ($1, $2, $3, $4, $5)
	`, serviceID, agentID, status, responseMs, errMsg); err != nil {
		return nil, fmt.Errorf("failed to record health result: %w", err)
	}

	if status == "healthy" {
		*health = ServiceHealth{Status: "healthy"}
	} else {
		var reachedElsewhere bool
		if err := tx.QueryRowContext(ctx, `
			SELECT EXISTS (
				SELECT 1 FROM service_health_history
				WHERE service_id = $1 AND agent_id <> $2 AND status = 'healthy'
				  AND checked_at > NOW() - make_interval(secs => $3 * 1.5)
			)
		`, serviceID, agentID, interval).Scan(&reachedElsewhere); err != nil {
			return nil, fmt.Errorf("failed to compare the sites: %w", err)
		}
		if !reachedElsewhere {
			if !sameRound || health.ConsecutiveFailures == 0 {
				health.ConsecutiveFailures++
			}
			health.Error = errMsg
			health.Status = "degraded" // 1-2 failures; from the third on it is down
			if health.ConsecutiveFailures >= 3 {
				health.Status = "unhealthy"
			}
		}
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE services SET
			health_status = $2,
			health_last_checked_at = NOW(),
			health_last_error = NULLIF($3, ''),
			health_consecutive_failures = $4,
			updated_at = NOW()
		WHERE id = $1
	`, serviceID, health.Status, health.Error, health.ConsecutiveFailures); err != nil {
		return nil, fmt.Errorf("failed to update service health status: %w", err)
	}

	return health, tx.Commit()
}

// GetHealthHistory returns recent health check history for a service
func (r *ServiceDiscoveryRepository) GetHealthHistory(ctx context.Context, serviceID, limit int) ([]ServiceHealthEntry, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT id, service_id, agent_id, status, response_time_ms, error_message, checked_at
		FROM service_health_history
		WHERE service_id = $1
		ORDER BY checked_at DESC
		LIMIT $2
	`, serviceID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get health history: %w", err)
	}
	defer rows.Close()

	var entries []ServiceHealthEntry
	for rows.Next() {
		var e ServiceHealthEntry
		var responseMs sql.NullInt64
		var errMsg sql.NullString

		err := rows.Scan(&e.ID, &e.ServiceID, &e.AgentID, &e.Status, &responseMs, &errMsg, &e.CheckedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to read a health history row: %w", err)
		}

		if responseMs.Valid {
			v := int(responseMs.Int64)
			e.ResponseTimeMs = &v
		}
		if errMsg.Valid {
			e.ErrorMessage = errMsg.String
		}

		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the health history: %w", err)
	}

	if entries == nil {
		entries = []ServiceHealthEntry{}
	}
	return entries, nil
}

// GetAllActiveServicesForDNS returns all active services with DNS names for syncing
func (r *ServiceDiscoveryRepository) GetAllActiveServicesForDNS(ctx context.Context) ([]Service, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.dns_name, host(s.internal_ip), s.health_status, s.protocol
		FROM services s
		WHERE s.is_active = true AND s.dns_name IS NOT NULL AND s.dns_name != ''
		ORDER BY s.dns_name
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get DNS services: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var svc Service
		err := rows.Scan(&svc.ID, &svc.DNSName, &svc.InternalIP, &svc.HealthStatus, &svc.Protocol)
		if err != nil {
			return nil, fmt.Errorf("failed to read a service: %w", err)
		}
		services = append(services, svc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the services: %w", err)
	}

	if services == nil {
		services = []Service{}
	}
	return services, nil
}

// GetAllActiveServicesForNginx returns active services with full info needed for Nginx reverse proxy config
func (r *ServiceDiscoveryRepository) GetAllActiveServicesForNginx(ctx context.Context) ([]Service, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, s.dns_name, host(s.internal_ip), s.port, s.protocol, s.service_name, s.network_id::text
		FROM services s
		WHERE s.is_active = true AND s.dns_name IS NOT NULL AND s.dns_name != ''
		ORDER BY s.dns_name
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get services for nginx: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var svc Service
		err := rows.Scan(&svc.ID, &svc.DNSName, &svc.InternalIP, &svc.Port, &svc.Protocol, &svc.ServiceName, &svc.NetworkID)
		if err != nil {
			return nil, fmt.Errorf("failed to read a service: %w", err)
		}
		services = append(services, svc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the services: %w", err)
	}

	if services == nil {
		services = []Service{}
	}
	return services, nil
}

// GetServicesForHealthCheck returns services that need health checking, with check details
func (r *ServiceDiscoveryRepository) GetServicesForHealthCheck(ctx context.Context) ([]Service, error) {
	rows, err := r.db.QueryContext(ctx, `
		SELECT s.id, host(s.internal_ip), s.port, s.health_check_type,
		       COALESCE(s.health_check_path, ''), s.health_check_timeout_seconds, s.protocol,
		       COALESCE(s.health_check_skip_tls, false), s.health_check_interval_seconds
		FROM services s
		WHERE s.is_active = true AND s.health_check_type != 'none'
		ORDER BY s.id
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to get services for health check: %w", err)
	}
	defer rows.Close()

	var services []Service
	for rows.Next() {
		var svc Service
		err := rows.Scan(&svc.ID, &svc.InternalIP, &svc.Port, &svc.HealthCheckType,
			&svc.HealthCheckPath, &svc.HealthCheckTimeoutSecs, &svc.Protocol,
			&svc.HealthCheckSkipTLS, &svc.HealthCheckIntervalSecs)
		if err != nil {
			return nil, fmt.Errorf("failed to read a service: %w", err)
		}
		services = append(services, svc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to read the services: %w", err)
	}

	if services == nil {
		services = []Service{}
	}
	return services, nil
}

// getNetworkName returns the network name for DNS name generation
func (r *ServiceDiscoveryRepository) getNetworkName(ctx context.Context, networkID string) string {
	var name string
	err := r.db.QueryRowContext(ctx, `SELECT network_name FROM networks WHERE id = $1`, networkID).Scan(&name)
	if err != nil {
		return "default"
	}
	return name
}

// generateDNSName creates a DNS-safe name: {service}.{network}.{domain_suffix}
// Uses the primary domain suffix from global DNS settings.
func generateDNSName(serviceName, networkName string) string {
	return generateDNSNameWithSuffix(serviceName, networkName, "")
}

// generateDNSNameWithSuffix creates a DNS-safe name with an explicit domain suffix.
// If suffix is empty, falls back to reading from global DNS settings.
func generateDNSNameWithSuffix(serviceName, networkName, suffix string) string {
	service := sanitizeDNSLabel(serviceName)
	network := sanitizeDNSLabel(networkName)
	if suffix == "" {
		suffix = "privycs.internal"
	}
	return fmt.Sprintf("%s.%s.%s", service, network, suffix)
}

// sanitizeDNSLabel converts a string to a valid DNS label
var dnsUnsafe = regexp.MustCompile(`[^a-z0-9-]`)

func sanitizeDNSLabel(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	s = dnsUnsafe.ReplaceAllString(s, "")
	s = strings.Trim(s, "-")
	if s == "" {
		s = "unknown"
	}
	// DNS labels max 63 chars
	if len(s) > 63 {
		s = s[:63]
	}
	return s
}
