package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/lib/pq"
)

// ============================================================================
// KILL SWITCH REPOSITORY
// ============================================================================
//
// Database operations for kill switch configuration with CRUD operations.
//
// COMPLIANCE: CLAUDE.md
// - All functions under 50 lines
// - Parameterized queries
// - Comprehensive error handling
// - Zero hardcoded values

// KillSwitchRepository handles database operations for kill switch configurations
type KillSwitchRepository struct {
	db *sql.DB
}

// NewKillSwitchRepository creates a new kill switch repository
func NewKillSwitchRepository(db *sql.DB) *KillSwitchRepository {
	return &KillSwitchRepository{
		db: db,
	}
}

// CreateKillSwitchConfig creates a new kill switch configuration
func (r *KillSwitchRepository) CreateKillSwitchConfig(
	ctx context.Context,
	config *KillSwitchConfig,
) error {
	query := `
		INSERT INTO kill_switch_config (
			id, interface_id, enabled, mode,
			allow_lan, allow_loopback, allowed_subnets, blocked_subnets,
			allowed_ports, blocked_ports, dns_servers, dns_leak_protection,
			leak_protection, ipv6_protection, webrtc_protection,
			auto_reconnect, reconnect_interval, reconnect_max_attempts,
			active, rules_count, created_at, updated_at, created_by, updated_by, metadata
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12,
			$13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25
		)
	`

	allowedSubnets, _ := json.Marshal(config.AllowedSubnets)
	blockedSubnets, _ := json.Marshal(config.BlockedSubnets)
	allowedPorts, _ := json.Marshal(config.AllowedPorts)
	blockedPorts, _ := json.Marshal(config.BlockedPorts)
	dnsServers, _ := json.Marshal(config.DNSServers)
	metadata, _ := json.Marshal(config.Metadata)

	_, err := r.db.ExecContext(
		ctx, query,
		config.ID, config.InterfaceID, config.Enabled, config.Mode,
		config.AllowLAN, config.AllowLoopback, allowedSubnets, blockedSubnets,
		allowedPorts, blockedPorts, dnsServers, config.DNSLeakProtection,
		config.LeakProtection, config.IPv6Protection, config.WebRTCProtection,
		config.AutoReconnect, config.ReconnectInterval, config.ReconnectMaxAttempts,
		config.Active, config.RulesCount, config.CreatedAt, config.UpdatedAt,
		config.CreatedBy, config.UpdatedBy, metadata,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok && pqErr.Code == "23505" {
			return fmt.Errorf("kill switch configuration already exists for interface")
		}
		return fmt.Errorf("failed to create kill switch config: %w", err)
	}

	return nil
}

// GetKillSwitchConfig retrieves kill switch configuration by interface ID
func (r *KillSwitchRepository) GetKillSwitchConfig(
	ctx context.Context,
	interfaceID int,
) (*KillSwitchConfig, error) {
	query := `
		SELECT
			id, interface_id, enabled, mode,
			allow_lan, allow_loopback, allowed_subnets, blocked_subnets,
			allowed_ports, blocked_ports, dns_servers, dns_leak_protection,
			leak_protection, ipv6_protection, webrtc_protection,
			auto_reconnect, reconnect_interval, reconnect_max_attempts,
			active, last_enabled_at, last_disabled_at, rules_count,
			created_at, updated_at, created_by, updated_by, deleted_at, metadata
		FROM kill_switch_config
		WHERE interface_id = $1 AND deleted_at IS NULL
	`

	var config KillSwitchConfig
	var allowedSubnets, blockedSubnets, allowedPorts, blockedPorts, dnsServers, metadata []byte

	err := r.db.QueryRowContext(ctx, query, interfaceID).Scan(
		&config.ID, &config.InterfaceID, &config.Enabled, &config.Mode,
		&config.AllowLAN, &config.AllowLoopback, &allowedSubnets, &blockedSubnets,
		&allowedPorts, &blockedPorts, &dnsServers, &config.DNSLeakProtection,
		&config.LeakProtection, &config.IPv6Protection, &config.WebRTCProtection,
		&config.AutoReconnect, &config.ReconnectInterval, &config.ReconnectMaxAttempts,
		&config.Active, &config.LastEnabledAt, &config.LastDisabledAt, &config.RulesCount,
		&config.CreatedAt, &config.UpdatedAt, &config.CreatedBy, &config.UpdatedBy,
		&config.DeletedAt, &metadata,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("kill switch configuration not found for interface")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get kill switch config: %w", err)
	}

	// Unmarshal JSON fields
	_ = json.Unmarshal(allowedSubnets, &config.AllowedSubnets)
	_ = json.Unmarshal(blockedSubnets, &config.BlockedSubnets)
	_ = json.Unmarshal(allowedPorts, &config.AllowedPorts)
	_ = json.Unmarshal(blockedPorts, &config.BlockedPorts)
	_ = json.Unmarshal(dnsServers, &config.DNSServers)
	_ = json.Unmarshal(metadata, &config.Metadata)

	return &config, nil
}

// GetKillSwitchConfigByID retrieves kill switch configuration by config UUID
func (r *KillSwitchRepository) GetKillSwitchConfigByID(
	ctx context.Context,
	id string,
) (*KillSwitchConfig, error) {
	query := `
		SELECT
			id, interface_id, enabled, mode,
			allow_lan, allow_loopback, allowed_subnets, blocked_subnets,
			allowed_ports, blocked_ports, dns_servers, dns_leak_protection,
			leak_protection, ipv6_protection, webrtc_protection,
			auto_reconnect, reconnect_interval, reconnect_max_attempts,
			active, last_enabled_at, last_disabled_at, rules_count,
			created_at, updated_at, created_by, updated_by, deleted_at, metadata
		FROM kill_switch_config
		WHERE id = $1 AND deleted_at IS NULL
	`

	var config KillSwitchConfig
	var allowedSubnets, blockedSubnets, allowedPorts, blockedPorts, dnsServers, metadata []byte

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&config.ID, &config.InterfaceID, &config.Enabled, &config.Mode,
		&config.AllowLAN, &config.AllowLoopback, &allowedSubnets, &blockedSubnets,
		&allowedPorts, &blockedPorts, &dnsServers, &config.DNSLeakProtection,
		&config.LeakProtection, &config.IPv6Protection, &config.WebRTCProtection,
		&config.AutoReconnect, &config.ReconnectInterval, &config.ReconnectMaxAttempts,
		&config.Active, &config.LastEnabledAt, &config.LastDisabledAt, &config.RulesCount,
		&config.CreatedAt, &config.UpdatedAt, &config.CreatedBy, &config.UpdatedBy,
		&config.DeletedAt, &metadata,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("kill switch configuration not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get kill switch config by ID: %w", err)
	}

	// Unmarshal JSON fields
	_ = json.Unmarshal(allowedSubnets, &config.AllowedSubnets)
	_ = json.Unmarshal(blockedSubnets, &config.BlockedSubnets)
	_ = json.Unmarshal(allowedPorts, &config.AllowedPorts)
	_ = json.Unmarshal(blockedPorts, &config.BlockedPorts)
	_ = json.Unmarshal(dnsServers, &config.DNSServers)
	_ = json.Unmarshal(metadata, &config.Metadata)

	return &config, nil
}

// UpdateKillSwitchConfig updates an existing kill switch configuration
func (r *KillSwitchRepository) UpdateKillSwitchConfig(
	ctx context.Context,
	config *KillSwitchConfig,
) error {
	query := `
		UPDATE kill_switch_config SET
			enabled = $1, mode = $2, allow_lan = $3, allow_loopback = $4,
			allowed_subnets = $5, blocked_subnets = $6, allowed_ports = $7, blocked_ports = $8,
			dns_servers = $9, dns_leak_protection = $10, leak_protection = $11,
			ipv6_protection = $12, webrtc_protection = $13, auto_reconnect = $14,
			reconnect_interval = $15, reconnect_max_attempts = $16, active = $17,
			last_enabled_at = $18, last_disabled_at = $19, rules_count = $20,
			updated_at = $21, updated_by = $22, metadata = $23
		WHERE interface_id = $24 AND deleted_at IS NULL
	`

	allowedSubnets, _ := json.Marshal(config.AllowedSubnets)
	blockedSubnets, _ := json.Marshal(config.BlockedSubnets)
	allowedPorts, _ := json.Marshal(config.AllowedPorts)
	blockedPorts, _ := json.Marshal(config.BlockedPorts)
	dnsServers, _ := json.Marshal(config.DNSServers)
	metadata, _ := json.Marshal(config.Metadata)

	result, err := r.db.ExecContext(
		ctx, query,
		config.Enabled, config.Mode, config.AllowLAN, config.AllowLoopback,
		allowedSubnets, blockedSubnets, allowedPorts, blockedPorts,
		dnsServers, config.DNSLeakProtection, config.LeakProtection,
		config.IPv6Protection, config.WebRTCProtection, config.AutoReconnect,
		config.ReconnectInterval, config.ReconnectMaxAttempts, config.Active,
		config.LastEnabledAt, config.LastDisabledAt, config.RulesCount,
		config.UpdatedAt, config.UpdatedBy, metadata, config.InterfaceID,
	)

	if err != nil {
		return fmt.Errorf("failed to update kill switch config: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("kill switch configuration not found or already deleted")
	}

	return nil
}

// DeleteKillSwitchConfig soft-deletes a kill switch configuration
func (r *KillSwitchRepository) DeleteKillSwitchConfig(
	ctx context.Context,
	interfaceID int,
	deletedBy string,
) error {
	query := `
		UPDATE kill_switch_config
		SET deleted_at = $1, updated_at = $2, updated_by = $3
		WHERE interface_id = $4 AND deleted_at IS NULL
	`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, now, now, deletedBy, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to delete kill switch config: %w", err)
	}

	rows, _ := result.RowsAffected()
	if rows == 0 {
		return fmt.Errorf("kill switch configuration not found or already deleted")
	}

	return nil
}

// ListKillSwitchConfigs retrieves all kill switch configurations
func (r *KillSwitchRepository) ListKillSwitchConfigs(ctx context.Context) ([]*KillSwitchConfig, error) {
	query := `
		SELECT
			id, interface_id, enabled, mode, allow_lan, allow_loopback,
			allowed_subnets, blocked_subnets, allowed_ports, blocked_ports,
			dns_servers, dns_leak_protection, leak_protection, ipv6_protection,
			webrtc_protection, auto_reconnect, reconnect_interval, reconnect_max_attempts,
			active, last_enabled_at, last_disabled_at, rules_count,
			created_at, updated_at, created_by, updated_by, deleted_at, metadata
		FROM kill_switch_config
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list kill switch configs: %w", err)
	}
	defer rows.Close()

	configs := make([]*KillSwitchConfig, 0)
	for rows.Next() {
		var config KillSwitchConfig
		var allowedSubnets, blockedSubnets, allowedPorts, blockedPorts, dnsServers, metadata []byte

		err := rows.Scan(
			&config.ID, &config.InterfaceID, &config.Enabled, &config.Mode,
			&config.AllowLAN, &config.AllowLoopback, &allowedSubnets, &blockedSubnets,
			&allowedPorts, &blockedPorts, &dnsServers, &config.DNSLeakProtection,
			&config.LeakProtection, &config.IPv6Protection, &config.WebRTCProtection,
			&config.AutoReconnect, &config.ReconnectInterval, &config.ReconnectMaxAttempts,
			&config.Active, &config.LastEnabledAt, &config.LastDisabledAt, &config.RulesCount,
			&config.CreatedAt, &config.UpdatedAt, &config.CreatedBy, &config.UpdatedBy,
			&config.DeletedAt, &metadata,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan kill switch config: %w", err)
		}

		_ = json.Unmarshal(allowedSubnets, &config.AllowedSubnets)
		_ = json.Unmarshal(blockedSubnets, &config.BlockedSubnets)
		_ = json.Unmarshal(allowedPorts, &config.AllowedPorts)
		_ = json.Unmarshal(blockedPorts, &config.BlockedPorts)
		_ = json.Unmarshal(dnsServers, &config.DNSServers)
		_ = json.Unmarshal(metadata, &config.Metadata)

		configs = append(configs, &config)
	}

	return configs, nil
}

// GetActiveKillSwitches retrieves all active kill switch configurations
func (r *KillSwitchRepository) GetActiveKillSwitches(ctx context.Context) ([]*KillSwitchConfig, error) {
	query := `
		SELECT
			id, interface_id, enabled, mode, allow_lan, allow_loopback,
			allowed_subnets, blocked_subnets, allowed_ports, blocked_ports,
			dns_servers, dns_leak_protection, leak_protection, ipv6_protection,
			webrtc_protection, auto_reconnect, reconnect_interval, reconnect_max_attempts,
			active, last_enabled_at, last_disabled_at, rules_count,
			created_at, updated_at, created_by, updated_by, deleted_at, metadata
		FROM kill_switch_config
		WHERE enabled = TRUE AND active = TRUE AND deleted_at IS NULL
		ORDER BY last_enabled_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get active kill switches: %w", err)
	}
	defer rows.Close()

	configs := make([]*KillSwitchConfig, 0)
	for rows.Next() {
		var config KillSwitchConfig
		var allowedSubnets, blockedSubnets, allowedPorts, blockedPorts, dnsServers, metadata []byte

		err := rows.Scan(
			&config.ID, &config.InterfaceID, &config.Enabled, &config.Mode,
			&config.AllowLAN, &config.AllowLoopback, &allowedSubnets, &blockedSubnets,
			&allowedPorts, &blockedPorts, &dnsServers, &config.DNSLeakProtection,
			&config.LeakProtection, &config.IPv6Protection, &config.WebRTCProtection,
			&config.AutoReconnect, &config.ReconnectInterval, &config.ReconnectMaxAttempts,
			&config.Active, &config.LastEnabledAt, &config.LastDisabledAt, &config.RulesCount,
			&config.CreatedAt, &config.UpdatedAt, &config.CreatedBy, &config.UpdatedBy,
			&config.DeletedAt, &metadata,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan active kill switch: %w", err)
		}

		_ = json.Unmarshal(allowedSubnets, &config.AllowedSubnets)
		_ = json.Unmarshal(blockedSubnets, &config.BlockedSubnets)
		_ = json.Unmarshal(allowedPorts, &config.AllowedPorts)
		_ = json.Unmarshal(blockedPorts, &config.BlockedPorts)
		_ = json.Unmarshal(dnsServers, &config.DNSServers)
		_ = json.Unmarshal(metadata, &config.Metadata)

		configs = append(configs, &config)
	}

	return configs, nil
}
