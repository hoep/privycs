package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// DNS CONFIGURATION CRUD OPERATIONS
// =============================================================================

// CreateDNSConfig creates a new DNS configuration for an Agent/Site
func (r *DNSRepository) CreateDNSConfig(ctx context.Context, req *CreateDNSConfigRequest, createdBy *string) (*DNSConfiguration, error) {
	upstreamServersJSON, err := json.Marshal(req.UpstreamServers)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal upstream_servers: %w", err)
	}

	customZones := req.CustomZones
	if customZones == nil {
		customZones = []DNSZone{}
	}
	customZonesJSON, err := json.Marshal(customZones)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal custom_zones: %w", err)
	}

	searchDomains := req.SearchDomains
	if searchDomains == nil {
		searchDomains = []string{}
	}
	searchDomainsJSON, err := json.Marshal(searchDomains)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal search_domains: %w", err)
	}

	// Apply defaults
	cacheEnabled := getBoolDefault(req.CacheEnabled, true)
	cacheTTLSeconds := getIntDefault(req.CacheTTLSeconds, 300)
	dnssecEnabled := getBoolDefault(req.DNSSECEnabled, true)
	loggingEnabled := getBoolDefault(req.LoggingEnabled, true)
	logQueries := getBoolDefault(req.LogQueries, false)
	// No bind mode given: the new site takes the global one (internal when
	// there is none). The column default used to be "all", which made every
	// new site's CoreDNS answer on its public IPs.
	var bindMode *string
	if req.BindMode != nil && *req.BindMode != "" {
		bindMode = req.BindMode
	}

	query := `
		INSERT INTO dns_configurations (
			agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, bind_mode, created_by
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9,
		        COALESCE($10::varchar, (SELECT bind_mode FROM global_dns_settings WHERE id = 1), 'internal'), $11)
		RETURNING id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
	`

	return r.scanCreateResult(ctx, query,
		req.AgentID, upstreamServersJSON, cacheEnabled, cacheTTLSeconds,
		dnssecEnabled, loggingEnabled, logQueries,
		customZonesJSON, searchDomainsJSON, bindMode, createdBy,
	)
}

// GetDNSConfigByAgentID retrieves the DNS configuration for a specific Agent/Site
func (r *DNSRepository) GetDNSConfigByAgentID(ctx context.Context, agentID string) (*DNSConfiguration, error) {
	query := `
		SELECT id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
		FROM dns_configurations
		WHERE agent_id = $1
	`
	return r.scanSingleConfig(ctx, query, agentID)
}

// GetDNSConfigByID retrieves a DNS configuration by its ID
func (r *DNSRepository) GetDNSConfigByID(ctx context.Context, configID int) (*DNSConfiguration, error) {
	query := `
		SELECT id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
		FROM dns_configurations
		WHERE id = $1
	`
	return r.scanSingleConfig(ctx, query, configID)
}

// ListAllDNSConfigs returns all DNS configurations
func (r *DNSRepository) ListAllDNSConfigs(ctx context.Context) ([]DNSConfiguration, error) {
	query := `
		SELECT id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
		FROM dns_configurations
		ORDER BY agent_id ASC
	`
	return r.scanConfigList(ctx, query)
}

// ListActiveDNSConfigs returns all active DNS configurations
func (r *DNSRepository) ListActiveDNSConfigs(ctx context.Context) ([]DNSConfiguration, error) {
	query := `
		SELECT id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
		FROM dns_configurations
		WHERE is_active = true
		ORDER BY agent_id ASC
	`
	return r.scanConfigList(ctx, query)
}

// ListPendingSyncDNSConfigs returns all DNS configurations that need syncing
func (r *DNSRepository) ListPendingSyncDNSConfigs(ctx context.Context) ([]DNSConfiguration, error) {
	query := `
		SELECT id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
		FROM dns_configurations
		WHERE is_active = true AND sync_status IN ('pending', 'failed')
		ORDER BY updated_at ASC
	`
	return r.scanConfigList(ctx, query)
}

// EnsureDNSConfigExists creates a DNS config row with defaults if one doesn't exist for the agent.
// No upstreams = automatic (the agent's discovered resolvers).
func (r *DNSRepository) EnsureDNSConfigExists(ctx context.Context, agentID string, createdBy *string) {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO dns_configurations (agent_id, upstream_servers, bind_mode, created_by)
		VALUES ($1, '[]'::jsonb, COALESCE((SELECT bind_mode FROM global_dns_settings WHERE id = 1), 'internal'), $2)
		ON CONFLICT (agent_id) DO NOTHING`, agentID, createdBy)
	if err != nil {
		logger.Info("[DNS] Warning: auto-create DNS config for %s failed: %v", agentID, err)
	}
}

// UpdateDNSConfig updates an existing DNS configuration
func (r *DNSRepository) UpdateDNSConfig(ctx context.Context, agentID string, req *UpdateDNSConfigRequest, updatedBy *string) (*DNSConfiguration, error) {
	setClauses := []string{}
	args := []interface{}{}
	argIndex := 1

	if req.UpstreamServers != nil {
		upstreamJSON, err := json.Marshal(*req.UpstreamServers)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal upstream_servers: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("upstream_servers = $%d", argIndex))
		args = append(args, upstreamJSON)
		argIndex++
	}

	// Add optional fields to update
	argIndex = addOptionalBoolClause(req.CacheEnabled, "cache_enabled", &setClauses, &args, argIndex)
	argIndex = addOptionalIntClause(req.CacheTTLSeconds, "cache_ttl_seconds", &setClauses, &args, argIndex)
	argIndex = addOptionalIntClause(req.CacheMaxSize, "cache_max_size", &setClauses, &args, argIndex)
	argIndex = addOptionalBoolClause(req.DNSSECEnabled, "dnssec_enabled", &setClauses, &args, argIndex)
	argIndex = addOptionalBoolClause(req.LoggingEnabled, "logging_enabled", &setClauses, &args, argIndex)
	argIndex = addOptionalBoolClause(req.LogQueries, "log_queries", &setClauses, &args, argIndex)
	argIndex = addOptionalStringClause(req.BindMode, "bind_mode", &setClauses, &args, argIndex)
	argIndex = addOptionalBoolClause(req.IsActive, "is_active", &setClauses, &args, argIndex)
	argIndex = addOptionalIntClause(req.CoreDNSPort, "coredns_port", &setClauses, &args, argIndex)
	argIndex = addOptionalIntClause(req.CoreDNSPrometheusPort, "coredns_prometheus_port", &setClauses, &args, argIndex)
	argIndex = addOptionalIntClause(req.CoreDNSHealthPort, "coredns_health_port", &setClauses, &args, argIndex)

	if req.CustomZones != nil {
		zonesJSON, err := json.Marshal(*req.CustomZones)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal custom_zones: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("custom_zones = $%d", argIndex))
		args = append(args, zonesJSON)
		argIndex++
	}

	if req.SearchDomains != nil {
		domainsJSON, err := json.Marshal(*req.SearchDomains)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal search_domains: %w", err)
		}
		setClauses = append(setClauses, fmt.Sprintf("search_domains = $%d", argIndex))
		args = append(args, domainsJSON)
		argIndex++
	}

	// Always set updated_by and sync_status
	setClauses = append(setClauses, fmt.Sprintf("updated_by = $%d", argIndex))
	args = append(args, updatedBy)
	argIndex++

	setClauses = append(setClauses, fmt.Sprintf("sync_status = $%d", argIndex))
	args = append(args, "pending")
	argIndex++

	args = append(args, agentID)

	if len(setClauses) == 2 {
		return nil, fmt.Errorf("no fields to update")
	}

	query := fmt.Sprintf(`
		UPDATE dns_configurations SET %s WHERE agent_id = $%d
		RETURNING id, agent_id, upstream_servers, cache_enabled, cache_ttl_seconds,
			cache_max_size, dnssec_enabled, logging_enabled, log_queries,
			custom_zones, search_domains, coredns_port, coredns_prometheus_port,
			coredns_health_port, bind_mode, is_active, sync_status, last_sync_at,
			last_sync_error, config_version, created_at, updated_at, created_by, updated_by
	`, joinSetClauses(setClauses), argIndex)

	return r.scanCreateResultWithArgs(ctx, query, args)
}

// DeleteDNSConfig deletes a DNS configuration
func (r *DNSRepository) DeleteDNSConfig(ctx context.Context, agentID string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM dns_configurations WHERE agent_id = $1`, agentID)
	if err != nil {
		return fmt.Errorf("failed to delete DNS configuration: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("DNS configuration not found for agent: %s", agentID)
	}
	return nil
}

// =============================================================================
// SYNC STATUS OPERATIONS
// =============================================================================

// UpdateSyncStatus updates the sync status of a DNS configuration
func (r *DNSRepository) UpdateSyncStatus(ctx context.Context, agentID string, status string, syncError *string) error {
	var query string
	var args []interface{}

	if syncError != nil {
		query = `UPDATE dns_configurations SET sync_status = $1, last_sync_at = CURRENT_TIMESTAMP, last_sync_error = $2 WHERE agent_id = $3`
		args = []interface{}{status, *syncError, agentID}
	} else {
		query = `UPDATE dns_configurations SET sync_status = $1, last_sync_at = CURRENT_TIMESTAMP, last_sync_error = NULL WHERE agent_id = $2`
		args = []interface{}{status, agentID}
	}

	result, err := r.db.ExecContext(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("failed to update sync status: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("DNS configuration not found for agent: %s", agentID)
	}
	return nil
}

// MarkSyncStarted marks the sync as started
func (r *DNSRepository) MarkSyncStarted(ctx context.Context, agentID string) error {
	return r.UpdateSyncStatus(ctx, agentID, "syncing", nil)
}

// MarkSyncCompleted marks the sync as completed successfully
func (r *DNSRepository) MarkSyncCompleted(ctx context.Context, agentID string) error {
	return r.UpdateSyncStatus(ctx, agentID, "synced", nil)
}

// MarkSyncFailed marks the sync as failed with an error message
func (r *DNSRepository) MarkSyncFailed(ctx context.Context, agentID string, errorMsg string) error {
	return r.UpdateSyncStatus(ctx, agentID, "failed", &errorMsg)
}

// MarkSyncStartedAtVersion sets "syncing" only while the row still has the
// version the push payload was built from. false = the configuration changed
// since it was read; that payload is stale and must not be sent (the newer
// one is pending and the sync worker delivers it).
//
// Every UPDATE bumps config_version (trigger update_dns_config_timestamp), so
// the version identifies the exact row state.
func (r *DNSRepository) MarkSyncStartedAtVersion(ctx context.Context, agentID string, version int) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE dns_configurations SET sync_status = 'syncing', last_sync_at = CURRENT_TIMESTAMP, last_sync_error = NULL
		  WHERE agent_id = $1 AND config_version = $2`, agentID, version)
	if err != nil {
		return false, fmt.Errorf("failed to mark sync started: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// FinishSync records the agent's answer to a push -- only while the row is
// still "syncing". A save after the push set it back to "pending"; an ack for
// the older push must not turn that into "synced", or the newer configuration
// is never delivered (seen 2026-12-18: a DNSSEC change saved one second after
// a reconnect sync was marked synced and never reached the site).
// Returns false when the ack was for an older push.
func (r *DNSRepository) FinishSync(ctx context.Context, agentID, status string, syncError *string) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE dns_configurations SET sync_status = $1, last_sync_at = CURRENT_TIMESTAMP, last_sync_error = $2
		  WHERE agent_id = $3 AND sync_status = 'syncing'`, status, syncError, agentID)
	if err != nil {
		return false, fmt.Errorf("failed to record sync result: %w", err)
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

func (r *DNSRepository) scanSingleConfig(ctx context.Context, query string, arg interface{}) (*DNSConfiguration, error) {
	var config DNSConfiguration
	var upstreamServersDB, customZonesDB, searchDomainsDB []byte
	var lastSyncAt sql.NullTime
	var lastSyncError, createdBy, updatedBy sql.NullString

	err := r.db.QueryRowContext(ctx, query, arg).Scan(
		&config.ID, &config.AgentID, &upstreamServersDB, &config.CacheEnabled,
		&config.CacheTTLSeconds, &config.CacheMaxSize, &config.DNSSECEnabled,
		&config.LoggingEnabled, &config.LogQueries, &customZonesDB, &searchDomainsDB,
		&config.CoreDNSPort, &config.CoreDNSPrometheusPort, &config.CoreDNSHealthPort,
		&config.BindMode, &config.IsActive, &config.SyncStatus, &lastSyncAt,
		&lastSyncError, &config.ConfigVersion, &config.CreatedAt, &config.UpdatedAt,
		&createdBy, &updatedBy,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get DNS configuration: %w", err)
	}

	return unmarshalConfig(&config, upstreamServersDB, customZonesDB, searchDomainsDB, lastSyncAt, lastSyncError, createdBy, updatedBy)
}

func (r *DNSRepository) scanConfigList(ctx context.Context, query string, args ...interface{}) ([]DNSConfiguration, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list DNS configurations: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var configs []DNSConfiguration
	for rows.Next() {
		var config DNSConfiguration
		var upstreamServersDB, customZonesDB, searchDomainsDB []byte
		var lastSyncAt sql.NullTime
		var lastSyncError, createdBy, updatedBy sql.NullString

		err := rows.Scan(
			&config.ID, &config.AgentID, &upstreamServersDB, &config.CacheEnabled,
			&config.CacheTTLSeconds, &config.CacheMaxSize, &config.DNSSECEnabled,
			&config.LoggingEnabled, &config.LogQueries, &customZonesDB, &searchDomainsDB,
			&config.CoreDNSPort, &config.CoreDNSPrometheusPort, &config.CoreDNSHealthPort,
			&config.BindMode, &config.IsActive, &config.SyncStatus, &lastSyncAt,
			&lastSyncError, &config.ConfigVersion, &config.CreatedAt, &config.UpdatedAt,
			&createdBy, &updatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan DNS configuration: %w", err)
		}

		cfg, err := unmarshalConfig(&config, upstreamServersDB, customZonesDB, searchDomainsDB, lastSyncAt, lastSyncError, createdBy, updatedBy)
		if err != nil {
			return nil, err
		}
		configs = append(configs, *cfg)
	}
	return configs, rows.Err()
}

func (r *DNSRepository) scanCreateResult(ctx context.Context, query string, args ...interface{}) (*DNSConfiguration, error) {
	var config DNSConfiguration
	var upstreamServersDB, customZonesDB, searchDomainsDB []byte
	var lastSyncAt sql.NullTime
	var lastSyncError, updatedBy sql.NullString

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&config.ID, &config.AgentID, &upstreamServersDB, &config.CacheEnabled,
		&config.CacheTTLSeconds, &config.CacheMaxSize, &config.DNSSECEnabled,
		&config.LoggingEnabled, &config.LogQueries, &customZonesDB, &searchDomainsDB,
		&config.CoreDNSPort, &config.CoreDNSPrometheusPort, &config.CoreDNSHealthPort,
		&config.BindMode, &config.IsActive, &config.SyncStatus, &lastSyncAt,
		&lastSyncError, &config.ConfigVersion, &config.CreatedAt, &config.UpdatedAt,
		&config.CreatedBy, &updatedBy,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create DNS configuration: %w", err)
	}

	return unmarshalConfig(&config, upstreamServersDB, customZonesDB, searchDomainsDB, lastSyncAt, lastSyncError, sql.NullString{}, updatedBy)
}

func (r *DNSRepository) scanCreateResultWithArgs(ctx context.Context, query string, args []interface{}) (*DNSConfiguration, error) {
	var config DNSConfiguration
	var upstreamServersDB, customZonesDB, searchDomainsDB []byte
	var lastSyncAt sql.NullTime
	var lastSyncError, createdBy, updatedBy sql.NullString

	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&config.ID, &config.AgentID, &upstreamServersDB, &config.CacheEnabled,
		&config.CacheTTLSeconds, &config.CacheMaxSize, &config.DNSSECEnabled,
		&config.LoggingEnabled, &config.LogQueries, &customZonesDB, &searchDomainsDB,
		&config.CoreDNSPort, &config.CoreDNSPrometheusPort, &config.CoreDNSHealthPort,
		&config.BindMode, &config.IsActive, &config.SyncStatus, &lastSyncAt,
		&lastSyncError, &config.ConfigVersion, &config.CreatedAt, &config.UpdatedAt,
		&createdBy, &updatedBy,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("DNS configuration not found")
		}
		return nil, fmt.Errorf("failed to update DNS configuration: %w", err)
	}

	return unmarshalConfig(&config, upstreamServersDB, customZonesDB, searchDomainsDB, lastSyncAt, lastSyncError, createdBy, updatedBy)
}

func unmarshalConfig(config *DNSConfiguration, upstreamDB, customDB, searchDB []byte, lastSync sql.NullTime, lastErr, created, updated sql.NullString) (*DNSConfiguration, error) {
	if err := json.Unmarshal(upstreamDB, &config.UpstreamServers); err != nil {
		return nil, fmt.Errorf("failed to unmarshal upstream_servers: %w", err)
	}
	if err := json.Unmarshal(customDB, &config.CustomZones); err != nil {
		return nil, fmt.Errorf("failed to unmarshal custom_zones: %w", err)
	}
	if err := json.Unmarshal(searchDB, &config.SearchDomains); err != nil {
		return nil, fmt.Errorf("failed to unmarshal search_domains: %w", err)
	}

	if lastSync.Valid {
		config.LastSyncAt = &lastSync.Time
	}
	if lastErr.Valid {
		config.LastSyncError = &lastErr.String
	}
	if created.Valid {
		config.CreatedBy = &created.String
	}
	if updated.Valid {
		config.UpdatedBy = &updated.String
	}
	return config, nil
}

func getBoolDefault(ptr *bool, def bool) bool {
	if ptr != nil {
		return *ptr
	}
	return def
}

func getIntDefault(ptr *int, def int) int {
	if ptr != nil {
		return *ptr
	}
	return def
}

func getStringDefault(ptr *string, def string) string {
	if ptr != nil {
		return *ptr
	}
	return def
}

func addOptionalBoolClause(val *bool, col string, clauses *[]string, args *[]interface{}, idx int) int {
	if val != nil {
		*clauses = append(*clauses, fmt.Sprintf("%s = $%d", col, idx))
		*args = append(*args, *val)
		return idx + 1
	}
	return idx
}

func addOptionalIntClause(val *int, col string, clauses *[]string, args *[]interface{}, idx int) int {
	if val != nil {
		*clauses = append(*clauses, fmt.Sprintf("%s = $%d", col, idx))
		*args = append(*args, *val)
		return idx + 1
	}
	return idx
}

func addOptionalStringClause(val *string, col string, clauses *[]string, args *[]interface{}, idx int) int {
	if val != nil {
		*clauses = append(*clauses, fmt.Sprintf("%s = $%d", col, idx))
		*args = append(*args, *val)
		return idx + 1
	}
	return idx
}
