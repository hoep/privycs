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

// PostgresExitPoolRepository implements ExitPoolRepository using PostgreSQL
type PostgresExitPoolRepository struct {
	db *sql.DB
}

// NewPostgresExitPoolRepository creates a new PostgreSQL repository instance
func NewPostgresExitPoolRepository(db *sql.DB) repositories.ExitPoolRepository {
	return &PostgresExitPoolRepository{
		db: db,
	}
}

// Create creates a new exit pool
func (r *PostgresExitPoolRepository) Create(
	ctx context.Context,
	pool *entities.ExitPool,
) error {
	if err := pool.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO exit_pools (
			id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14,
			$15, $16, $17, $18, $19, $20, $21, $22, $23, $24
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		pool.ID, pool.PoolName, pool.Description,
		pool.PoolType.String(), pool.RoutingStrategy.String(),
		pq.Array(pool.RegionCodes), pool.ProviderInterfaceID, pool.ProviderInterfaceType,
		pool.MaxLatencyMs, pool.HealthCheckInterval, pool.EnableAutoFailover,
		pool.FailoverThresholdMs, pool.EnableLoadBalancing, pool.MaxConcurrentExits,
		pool.Enabled, pool.MemberCount, pool.TotalTrafficBytes, pool.AverageLatencyMs,
		pool.HealthyExitCount, pool.DegradedExitCount, pool.OfflineExitCount,
		pool.LastHealthCheckTime, pool.CreatedAt, pool.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return fmt.Errorf("pool with name '%s' already exists", pool.PoolName)
			}
		}
		return fmt.Errorf("create exit pool failed: %w", err)
	}

	return nil
}

// GetByID retrieves an exit pool by ID
func (r *PostgresExitPoolRepository) GetByID(
	ctx context.Context,
	id uuid.UUID,
) (*entities.ExitPool, error) {
	query := `
		SELECT id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		FROM exit_pools
		WHERE id = $1`

	pool, err := r.scanPool(r.db.QueryRowContext(ctx, query, id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("exit pool not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get exit pool by id failed: %w", err)
	}

	return pool, nil
}

// GetByName retrieves an exit pool by name
func (r *PostgresExitPoolRepository) GetByName(
	ctx context.Context,
	name string,
) (*entities.ExitPool, error) {
	query := `
		SELECT id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		FROM exit_pools
		WHERE pool_name = $1`

	pool, err := r.scanPool(r.db.QueryRowContext(ctx, query, name))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get exit pool by name failed: %w", err)
	}

	return pool, nil
}

// Update updates an existing exit pool
func (r *PostgresExitPoolRepository) Update(
	ctx context.Context,
	pool *entities.ExitPool,
) error {
	if err := pool.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE exit_pools SET
			pool_name = $2, description = $3, pool_type = $4, routing_strategy = $5,
			region_codes = $6, provider_interface_id = $7, provider_interface_type = $8,
			max_latency_ms = $9, health_check_interval = $10, enable_auto_failover = $11,
			failover_threshold_ms = $12, enable_load_balancing = $13, max_concurrent_exits = $14,
			enabled = $15, updated_at = $16
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		pool.ID,
		pool.PoolName, pool.Description,
		pool.PoolType.String(), pool.RoutingStrategy.String(),
		pq.Array(pool.RegionCodes), pool.ProviderInterfaceID, pool.ProviderInterfaceType,
		pool.MaxLatencyMs, pool.HealthCheckInterval, pool.EnableAutoFailover,
		pool.FailoverThresholdMs, pool.EnableLoadBalancing, pool.MaxConcurrentExits,
		pool.Enabled, time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update exit pool failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit pool not found")
	}

	return nil
}

// Delete deletes an exit pool
func (r *PostgresExitPoolRepository) Delete(
	ctx context.Context,
	id uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM exit_pools WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("delete exit pool failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit pool not found")
	}

	return nil
}

// ListAll retrieves all exit pools
func (r *PostgresExitPoolRepository) ListAll(
	ctx context.Context,
) ([]*entities.ExitPool, error) {
	query := `
		SELECT id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		FROM exit_pools
		ORDER BY pool_name`

	return r.queryPools(ctx, query)
}

// ListEnabled retrieves all enabled exit pools
func (r *PostgresExitPoolRepository) ListEnabled(
	ctx context.Context,
) ([]*entities.ExitPool, error) {
	query := `
		SELECT id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		FROM exit_pools
		WHERE enabled = true
		ORDER BY pool_name`

	return r.queryPools(ctx, query)
}

// ListByType retrieves exit pools by type
func (r *PostgresExitPoolRepository) ListByType(
	ctx context.Context,
	poolType value_objects.PoolType,
) ([]*entities.ExitPool, error) {
	query := `
		SELECT id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		FROM exit_pools
		WHERE pool_type = $1
		ORDER BY pool_name`

	return r.queryPoolsWithArgs(ctx, query, poolType.String())
}

// ListByRegion retrieves exit pools containing a specific region
func (r *PostgresExitPoolRepository) ListByRegion(
	ctx context.Context,
	countryCode string,
) ([]*entities.ExitPool, error) {
	query := `
		SELECT id, pool_name, description, pool_type, routing_strategy,
			region_codes, provider_interface_id, provider_interface_type,
			max_latency_ms, health_check_interval, enable_auto_failover,
			failover_threshold_ms, enable_load_balancing, max_concurrent_exits,
			enabled, member_count, total_traffic_bytes, average_latency_ms,
			healthy_exit_count, degraded_exit_count, offline_exit_count,
			last_health_check_time, created_at, updated_at
		FROM exit_pools
		WHERE $1 = ANY(region_codes)
		ORDER BY pool_name`

	return r.queryPoolsWithArgs(ctx, query, countryCode)
}

// UpdateHealthStats updates the cached health statistics
func (r *PostgresExitPoolRepository) UpdateHealthStats(
	ctx context.Context,
	id uuid.UUID,
	healthy, degraded, offline int,
	avgLatency *int,
) error {
	query := `
		UPDATE exit_pools SET
			healthy_exit_count = $2,
			degraded_exit_count = $3,
			offline_exit_count = $4,
			average_latency_ms = $5,
			last_health_check_time = $6,
			updated_at = $7
		WHERE id = $1`

	now := time.Now()
	result, err := r.db.ExecContext(ctx, query, id, healthy, degraded, offline, avgLatency, now, now)
	if err != nil {
		return fmt.Errorf("update health stats failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit pool not found")
	}

	return nil
}

// UpdateMemberCount updates the cached member count
func (r *PostgresExitPoolRepository) UpdateMemberCount(
	ctx context.Context,
	id uuid.UUID,
	count int,
) error {
	query := `
		UPDATE exit_pools SET
			member_count = $2,
			updated_at = $3
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, count, time.Now())
	if err != nil {
		return fmt.Errorf("update member count failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit pool not found")
	}

	return nil
}

// UpdateTrafficStats updates the total traffic bytes
func (r *PostgresExitPoolRepository) UpdateTrafficStats(
	ctx context.Context,
	id uuid.UUID,
	totalBytes int64,
) error {
	query := `
		UPDATE exit_pools SET
			total_traffic_bytes = $2,
			updated_at = $3
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id, totalBytes, time.Now())
	if err != nil {
		return fmt.Errorf("update traffic stats failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("exit pool not found")
	}

	return nil
}

// AddMember adds a member to an exit pool
func (r *PostgresExitPoolRepository) AddMember(
	ctx context.Context,
	member *entities.ExitPoolMember,
) error {
	if err := member.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO exit_pool_members (
			id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10,
			$11, $12, $13, $14, $15, $16, $17, $18,
			$19, $20, $21, $22, $23, $24, $25
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		member.ID, member.PoolID, member.ExitID, member.ExitVPNType,
		member.ProviderInterfaceID, member.ProviderInterfaceType,
		member.ExitName, member.CountryCode, member.City, member.Endpoint,
		member.LatencyMs, member.HealthStatus.String(), member.LastHandshake,
		member.TransferRxBytes, member.TransferTxBytes,
		member.Weight, member.Priority, member.Enabled,
		member.SelectionCount, member.LastSelectedAt, member.TotalTrafficBytes,
		member.FailureCount, member.LastFailureAt,
		member.CreatedAt, member.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return fmt.Errorf("exit is already a member of this pool")
			}
			if pqErr.Code == "23503" {
				return fmt.Errorf("pool not found")
			}
		}
		return fmt.Errorf("add member failed: %w", err)
	}

	return nil
}

// GetMember retrieves a pool member by ID
func (r *PostgresExitPoolRepository) GetMember(
	ctx context.Context,
	id uuid.UUID,
) (*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE id = $1`

	member, err := r.scanMember(r.db.QueryRowContext(ctx, query, id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("member not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get member failed: %w", err)
	}

	return member, nil
}

// GetMemberByExit retrieves a pool member by exit ID and type
func (r *PostgresExitPoolRepository) GetMemberByExit(
	ctx context.Context,
	poolID uuid.UUID,
	exitID int,
	exitVPNType string,
) (*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE pool_id = $1 AND exit_id = $2 AND exit_vpn_type = $3`

	member, err := r.scanMember(r.db.QueryRowContext(ctx, query, poolID, exitID, exitVPNType))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get member by exit failed: %w", err)
	}

	return member, nil
}

// UpdateMember updates a pool member
func (r *PostgresExitPoolRepository) UpdateMember(
	ctx context.Context,
	member *entities.ExitPoolMember,
) error {
	if err := member.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE exit_pool_members SET
			exit_name = $2, country_code = $3, city = $4, endpoint = $5,
			latency_ms = $6, health_status = $7, last_handshake = $8,
			transfer_rx_bytes = $9, transfer_tx_bytes = $10,
			weight = $11, priority = $12, enabled = $13,
			selection_count = $14, last_selected_at = $15, total_traffic_bytes = $16,
			failure_count = $17, last_failure_at = $18,
			updated_at = $19
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		member.ID,
		member.ExitName, member.CountryCode, member.City, member.Endpoint,
		member.LatencyMs, member.HealthStatus.String(), member.LastHandshake,
		member.TransferRxBytes, member.TransferTxBytes,
		member.Weight, member.Priority, member.Enabled,
		member.SelectionCount, member.LastSelectedAt, member.TotalTrafficBytes,
		member.FailureCount, member.LastFailureAt,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update member failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}

	return nil
}

// RemoveMember removes a member from an exit pool
func (r *PostgresExitPoolRepository) RemoveMember(
	ctx context.Context,
	id uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM exit_pool_members WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("remove member failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}

	return nil
}

// RemoveMemberByExit removes a member by exit ID and type
func (r *PostgresExitPoolRepository) RemoveMemberByExit(
	ctx context.Context,
	poolID uuid.UUID,
	exitID int,
	exitVPNType string,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM exit_pool_members WHERE pool_id = $1 AND exit_id = $2 AND exit_vpn_type = $3",
		poolID, exitID, exitVPNType,
	)
	if err != nil {
		return fmt.Errorf("remove member by exit failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}

	return nil
}

// ListMembers lists all members of a pool
func (r *PostgresExitPoolRepository) ListMembers(
	ctx context.Context,
	poolID uuid.UUID,
) ([]*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE pool_id = $1
		ORDER BY priority, exit_name`

	return r.queryMembersWithArgs(ctx, query, poolID)
}

// ListEnabledMembers lists all enabled members of a pool
func (r *PostgresExitPoolRepository) ListEnabledMembers(
	ctx context.Context,
	poolID uuid.UUID,
) ([]*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE pool_id = $1 AND enabled = true
		ORDER BY priority, exit_name`

	return r.queryMembersWithArgs(ctx, query, poolID)
}

// ListHealthyMembers lists all healthy members of a pool
func (r *PostgresExitPoolRepository) ListHealthyMembers(
	ctx context.Context,
	poolID uuid.UUID,
) ([]*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE pool_id = $1 AND enabled = true AND health_status = 'healthy'
		ORDER BY priority, exit_name`

	return r.queryMembersWithArgs(ctx, query, poolID)
}

// ListMembersByCountry lists members from a specific country
func (r *PostgresExitPoolRepository) ListMembersByCountry(
	ctx context.Context,
	poolID uuid.UUID,
	countryCode string,
) ([]*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE pool_id = $1 AND country_code = $2
		ORDER BY priority, exit_name`

	return r.queryMembersWithArgs(ctx, query, poolID, countryCode)
}

// ListMembersByProvider lists members from a specific provider
func (r *PostgresExitPoolRepository) ListMembersByProvider(
	ctx context.Context,
	providerInterfaceID int,
	providerVPNType string,
) ([]*entities.ExitPoolMember, error) {
	query := `
		SELECT id, pool_id, exit_id, exit_vpn_type,
			provider_interface_id, provider_interface_type,
			exit_name, country_code, city, endpoint,
			latency_ms, health_status, last_handshake,
			transfer_rx_bytes, transfer_tx_bytes,
			weight, priority, enabled,
			selection_count, last_selected_at, total_traffic_bytes,
			failure_count, last_failure_at,
			created_at, updated_at
		FROM exit_pool_members
		WHERE provider_interface_id = $1 AND provider_interface_type = $2
		ORDER BY pool_id, priority, exit_name`

	return r.queryMembersWithArgs(ctx, query, providerInterfaceID, providerVPNType)
}

// EnableAllMembers enables all members of a pool
func (r *PostgresExitPoolRepository) EnableAllMembers(
	ctx context.Context,
	poolID uuid.UUID,
) error {
	_, err := r.db.ExecContext(
		ctx,
		"UPDATE exit_pool_members SET enabled = true, updated_at = $2 WHERE pool_id = $1",
		poolID, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("enable all members failed: %w", err)
	}
	return nil
}

// DisableAllMembers disables all members of a pool
func (r *PostgresExitPoolRepository) DisableAllMembers(
	ctx context.Context,
	poolID uuid.UUID,
) error {
	_, err := r.db.ExecContext(
		ctx,
		"UPDATE exit_pool_members SET enabled = false, updated_at = $2 WHERE pool_id = $1",
		poolID, time.Now(),
	)
	if err != nil {
		return fmt.Errorf("disable all members failed: %w", err)
	}
	return nil
}

// UpdateMemberHealth updates the health status of a member
func (r *PostgresExitPoolRepository) UpdateMemberHealth(
	ctx context.Context,
	memberID uuid.UUID,
	status value_objects.HealthStatus,
	latencyMs *int,
) error {
	query := `
		UPDATE exit_pool_members SET
			health_status = $2,
			latency_ms = $3,
			updated_at = $4
		WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, memberID, status.String(), latencyMs, time.Now())
	if err != nil {
		return fmt.Errorf("update member health failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("member not found")
	}

	return nil
}

// BulkUpdateMemberHealth performs batch health updates
func (r *PostgresExitPoolRepository) BulkUpdateMemberHealth(
	ctx context.Context,
	poolID uuid.UUID,
	updates []repositories.MemberHealthUpdate,
) error {
	if len(updates) == 0 {
		return nil
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin transaction failed: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		UPDATE exit_pool_members SET
			health_status = $2,
			latency_ms = $3,
			updated_at = $4
		WHERE id = $1 AND pool_id = $5`)
	if err != nil {
		return fmt.Errorf("prepare statement failed: %w", err)
	}
	defer stmt.Close()

	now := time.Now()
	for _, update := range updates {
		_, err := stmt.ExecContext(ctx, update.MemberID, update.HealthStatus.String(), update.LatencyMs, now, poolID)
		if err != nil {
			return fmt.Errorf("update member %s failed: %w", update.MemberID, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction failed: %w", err)
	}

	return nil
}

// AssignInterface assigns an interface to a pool
func (r *PostgresExitPoolRepository) AssignInterface(
	ctx context.Context,
	assignment *entities.InterfacePoolAssignment,
) error {
	if err := assignment.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO interface_pool_assignments (
			id, interface_id, interface_vpn_type, pool_id,
			priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description,
			total_traffic_bytes, selection_count, last_used_at,
			created_at, updated_at
		) VALUES (
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17
		)`

	_, err := r.db.ExecContext(
		ctx, query,
		assignment.ID, assignment.InterfaceID, assignment.InterfaceVPNType, assignment.PoolID,
		assignment.Priority, assignment.Weight, assignment.TrafficPercent, assignment.Enabled,
		pq.Array(assignment.MatchSourceNets), pq.Array(assignment.MatchDestNets),
		pq.Array(assignment.MatchProtocols), assignment.MatchDescription,
		assignment.TotalTrafficBytes, assignment.SelectionCount, assignment.LastUsedAt,
		assignment.CreatedAt, assignment.UpdatedAt,
	)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" {
				return fmt.Errorf("interface is already assigned to this pool")
			}
			if pqErr.Code == "23503" {
				return fmt.Errorf("pool not found")
			}
		}
		return fmt.Errorf("assign interface failed: %w", err)
	}

	return nil
}

// GetAssignment retrieves an assignment by ID
func (r *PostgresExitPoolRepository) GetAssignment(
	ctx context.Context,
	id uuid.UUID,
) (*entities.InterfacePoolAssignment, error) {
	query := `
		SELECT id, interface_id, interface_vpn_type, pool_id,
			priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description,
			total_traffic_bytes, selection_count, last_used_at,
			created_at, updated_at
		FROM interface_pool_assignments
		WHERE id = $1`

	assignment, err := r.scanAssignment(r.db.QueryRowContext(ctx, query, id))
	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("assignment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get assignment failed: %w", err)
	}

	return assignment, nil
}

// GetAssignmentByInterfaceAndPool retrieves an assignment by interface and pool
func (r *PostgresExitPoolRepository) GetAssignmentByInterfaceAndPool(
	ctx context.Context,
	interfaceID int,
	interfaceVPNType string,
	poolID uuid.UUID,
) (*entities.InterfacePoolAssignment, error) {
	query := `
		SELECT id, interface_id, interface_vpn_type, pool_id,
			priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description,
			total_traffic_bytes, selection_count, last_used_at,
			created_at, updated_at
		FROM interface_pool_assignments
		WHERE interface_id = $1 AND interface_vpn_type = $2 AND pool_id = $3`

	assignment, err := r.scanAssignment(r.db.QueryRowContext(ctx, query, interfaceID, interfaceVPNType, poolID))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get assignment by interface and pool failed: %w", err)
	}

	return assignment, nil
}

// UpdateAssignment updates an assignment
func (r *PostgresExitPoolRepository) UpdateAssignment(
	ctx context.Context,
	assignment *entities.InterfacePoolAssignment,
) error {
	if err := assignment.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE interface_pool_assignments SET
			priority = $2, weight = $3, traffic_percent = $4, enabled = $5,
			match_source_nets = $6, match_dest_nets = $7, match_protocols = $8, match_description = $9,
			total_traffic_bytes = $10, selection_count = $11, last_used_at = $12,
			updated_at = $13
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		assignment.ID,
		assignment.Priority, assignment.Weight, assignment.TrafficPercent, assignment.Enabled,
		pq.Array(assignment.MatchSourceNets), pq.Array(assignment.MatchDestNets),
		pq.Array(assignment.MatchProtocols), assignment.MatchDescription,
		assignment.TotalTrafficBytes, assignment.SelectionCount, assignment.LastUsedAt,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update assignment failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("assignment not found")
	}

	return nil
}

// RemoveAssignment removes an assignment
func (r *PostgresExitPoolRepository) RemoveAssignment(
	ctx context.Context,
	id uuid.UUID,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM interface_pool_assignments WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("remove assignment failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("assignment not found")
	}

	return nil
}

// ListAssignmentsByInterface lists all assignments for an interface
func (r *PostgresExitPoolRepository) ListAssignmentsByInterface(
	ctx context.Context,
	interfaceID int,
	interfaceVPNType string,
) ([]*entities.InterfacePoolAssignment, error) {
	query := `
		SELECT id, interface_id, interface_vpn_type, pool_id,
			priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description,
			total_traffic_bytes, selection_count, last_used_at,
			created_at, updated_at
		FROM interface_pool_assignments
		WHERE interface_id = $1 AND interface_vpn_type = $2
		ORDER BY priority`

	return r.queryAssignmentsWithArgs(ctx, query, interfaceID, interfaceVPNType)
}

// ListAssignmentsByPool lists all assignments for a pool
func (r *PostgresExitPoolRepository) ListAssignmentsByPool(
	ctx context.Context,
	poolID uuid.UUID,
) ([]*entities.InterfacePoolAssignment, error) {
	query := `
		SELECT id, interface_id, interface_vpn_type, pool_id,
			priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description,
			total_traffic_bytes, selection_count, last_used_at,
			created_at, updated_at
		FROM interface_pool_assignments
		WHERE pool_id = $1
		ORDER BY priority`

	return r.queryAssignmentsWithArgs(ctx, query, poolID)
}

// ListEnabledAssignmentsByInterface lists all enabled assignments for an interface
func (r *PostgresExitPoolRepository) ListEnabledAssignmentsByInterface(
	ctx context.Context,
	interfaceID int,
	interfaceVPNType string,
) ([]*entities.InterfacePoolAssignment, error) {
	query := `
		SELECT id, interface_id, interface_vpn_type, pool_id,
			priority, weight, traffic_percent, enabled,
			match_source_nets, match_dest_nets, match_protocols, match_description,
			total_traffic_bytes, selection_count, last_used_at,
			created_at, updated_at
		FROM interface_pool_assignments
		WHERE interface_id = $1 AND interface_vpn_type = $2 AND enabled = true
		ORDER BY priority`

	return r.queryAssignmentsWithArgs(ctx, query, interfaceID, interfaceVPNType)
}

// GetPoolsForInterface retrieves all pools assigned to an interface
func (r *PostgresExitPoolRepository) GetPoolsForInterface(
	ctx context.Context,
	interfaceID int,
	interfaceVPNType string,
) ([]*entities.ExitPool, error) {
	query := `
		SELECT ep.id, ep.pool_name, ep.description, ep.pool_type, ep.routing_strategy,
			ep.region_codes, ep.provider_interface_id, ep.provider_interface_type,
			ep.max_latency_ms, ep.health_check_interval, ep.enable_auto_failover,
			ep.failover_threshold_ms, ep.enable_load_balancing, ep.max_concurrent_exits,
			ep.enabled, ep.member_count, ep.total_traffic_bytes, ep.average_latency_ms,
			ep.healthy_exit_count, ep.degraded_exit_count, ep.offline_exit_count,
			ep.last_health_check_time, ep.created_at, ep.updated_at
		FROM exit_pools ep
		INNER JOIN interface_pool_assignments ipa ON ep.id = ipa.pool_id
		WHERE ipa.interface_id = $1 AND ipa.interface_vpn_type = $2 AND ipa.enabled = true
		ORDER BY ipa.priority`

	return r.queryPoolsWithArgs(ctx, query, interfaceID, interfaceVPNType)
}

// GetPrimaryPoolForInterface retrieves the primary pool for an interface
func (r *PostgresExitPoolRepository) GetPrimaryPoolForInterface(
	ctx context.Context,
	interfaceID int,
	interfaceVPNType string,
) (*entities.ExitPool, error) {
	query := `
		SELECT ep.id, ep.pool_name, ep.description, ep.pool_type, ep.routing_strategy,
			ep.region_codes, ep.provider_interface_id, ep.provider_interface_type,
			ep.max_latency_ms, ep.health_check_interval, ep.enable_auto_failover,
			ep.failover_threshold_ms, ep.enable_load_balancing, ep.max_concurrent_exits,
			ep.enabled, ep.member_count, ep.total_traffic_bytes, ep.average_latency_ms,
			ep.healthy_exit_count, ep.degraded_exit_count, ep.offline_exit_count,
			ep.last_health_check_time, ep.created_at, ep.updated_at
		FROM exit_pools ep
		INNER JOIN interface_pool_assignments ipa ON ep.id = ipa.pool_id
		WHERE ipa.interface_id = $1 AND ipa.interface_vpn_type = $2
		  AND ipa.enabled = true AND ipa.priority = 1
		LIMIT 1`

	pool, err := r.scanPool(r.db.QueryRowContext(ctx, query, interfaceID, interfaceVPNType))
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get primary pool failed: %w", err)
	}

	return pool, nil
}

// AutoPopulateRegionalPool populates a regional pool with matching exits
func (r *PostgresExitPoolRepository) AutoPopulateRegionalPool(
	ctx context.Context,
	poolID uuid.UUID,
) error {
	// This would be implemented to automatically add exits based on region_codes
	// For now, just return nil - the actual population logic would query
	// wireguard_peers and openvpn_clients that match the region codes
	return nil
}

// AutoPopulateGlobalPool populates a global pool with all available exits
func (r *PostgresExitPoolRepository) AutoPopulateGlobalPool(
	ctx context.Context,
	poolID uuid.UUID,
) error {
	// This would be implemented to automatically add all available exits
	// For now, just return nil
	return nil
}

// SyncPoolMembers synchronizes pool members with source data
func (r *PostgresExitPoolRepository) SyncPoolMembers(
	ctx context.Context,
	poolID uuid.UUID,
) error {
	// This would update cached metadata (country, city, latency, etc.)
	// from the source wireguard_peers and openvpn_clients tables
	// For now, just return nil
	return nil
}

// Helper methods

func (r *PostgresExitPoolRepository) scanPool(row *sql.Row) (*entities.ExitPool, error) {
	pool := &entities.ExitPool{}
	var poolType, routingStrategy string

	err := row.Scan(
		&pool.ID, &pool.PoolName, &pool.Description, &poolType, &routingStrategy,
		pq.Array(&pool.RegionCodes), &pool.ProviderInterfaceID, &pool.ProviderInterfaceType,
		&pool.MaxLatencyMs, &pool.HealthCheckInterval, &pool.EnableAutoFailover,
		&pool.FailoverThresholdMs, &pool.EnableLoadBalancing, &pool.MaxConcurrentExits,
		&pool.Enabled, &pool.MemberCount, &pool.TotalTrafficBytes, &pool.AverageLatencyMs,
		&pool.HealthyExitCount, &pool.DegradedExitCount, &pool.OfflineExitCount,
		&pool.LastHealthCheckTime, &pool.CreatedAt, &pool.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	pool.PoolType = value_objects.PoolType(poolType)
	pool.RoutingStrategy = value_objects.PoolRoutingStrategy(routingStrategy)

	return pool, nil
}

func (r *PostgresExitPoolRepository) queryPools(ctx context.Context, query string) ([]*entities.ExitPool, error) {
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query pools failed: %w", err)
	}
	defer rows.Close()

	return r.scanPools(rows)
}

func (r *PostgresExitPoolRepository) queryPoolsWithArgs(ctx context.Context, query string, args ...interface{}) ([]*entities.ExitPool, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query pools failed: %w", err)
	}
	defer rows.Close()

	return r.scanPools(rows)
}

func (r *PostgresExitPoolRepository) scanPools(rows *sql.Rows) ([]*entities.ExitPool, error) {
	pools := []*entities.ExitPool{}
	for rows.Next() {
		pool := &entities.ExitPool{}
		var poolType, routingStrategy string

		err := rows.Scan(
			&pool.ID, &pool.PoolName, &pool.Description, &poolType, &routingStrategy,
			pq.Array(&pool.RegionCodes), &pool.ProviderInterfaceID, &pool.ProviderInterfaceType,
			&pool.MaxLatencyMs, &pool.HealthCheckInterval, &pool.EnableAutoFailover,
			&pool.FailoverThresholdMs, &pool.EnableLoadBalancing, &pool.MaxConcurrentExits,
			&pool.Enabled, &pool.MemberCount, &pool.TotalTrafficBytes, &pool.AverageLatencyMs,
			&pool.HealthyExitCount, &pool.DegradedExitCount, &pool.OfflineExitCount,
			&pool.LastHealthCheckTime, &pool.CreatedAt, &pool.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan pool failed: %w", err)
		}

		pool.PoolType = value_objects.PoolType(poolType)
		pool.RoutingStrategy = value_objects.PoolRoutingStrategy(routingStrategy)
		pools = append(pools, pool)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return pools, nil
}

func (r *PostgresExitPoolRepository) scanMember(row *sql.Row) (*entities.ExitPoolMember, error) {
	member := &entities.ExitPoolMember{}
	var healthStatus string

	err := row.Scan(
		&member.ID, &member.PoolID, &member.ExitID, &member.ExitVPNType,
		&member.ProviderInterfaceID, &member.ProviderInterfaceType,
		&member.ExitName, &member.CountryCode, &member.City, &member.Endpoint,
		&member.LatencyMs, &healthStatus, &member.LastHandshake,
		&member.TransferRxBytes, &member.TransferTxBytes,
		&member.Weight, &member.Priority, &member.Enabled,
		&member.SelectionCount, &member.LastSelectedAt, &member.TotalTrafficBytes,
		&member.FailureCount, &member.LastFailureAt,
		&member.CreatedAt, &member.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	member.HealthStatus = value_objects.HealthStatus(healthStatus)

	return member, nil
}

func (r *PostgresExitPoolRepository) queryMembersWithArgs(ctx context.Context, query string, args ...interface{}) ([]*entities.ExitPoolMember, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query members failed: %w", err)
	}
	defer rows.Close()

	members := []*entities.ExitPoolMember{}
	for rows.Next() {
		member := &entities.ExitPoolMember{}
		var healthStatus string

		err := rows.Scan(
			&member.ID, &member.PoolID, &member.ExitID, &member.ExitVPNType,
			&member.ProviderInterfaceID, &member.ProviderInterfaceType,
			&member.ExitName, &member.CountryCode, &member.City, &member.Endpoint,
			&member.LatencyMs, &healthStatus, &member.LastHandshake,
			&member.TransferRxBytes, &member.TransferTxBytes,
			&member.Weight, &member.Priority, &member.Enabled,
			&member.SelectionCount, &member.LastSelectedAt, &member.TotalTrafficBytes,
			&member.FailureCount, &member.LastFailureAt,
			&member.CreatedAt, &member.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan member failed: %w", err)
		}

		member.HealthStatus = value_objects.HealthStatus(healthStatus)
		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return members, nil
}

func (r *PostgresExitPoolRepository) scanAssignment(row *sql.Row) (*entities.InterfacePoolAssignment, error) {
	assignment := &entities.InterfacePoolAssignment{}

	err := row.Scan(
		&assignment.ID, &assignment.InterfaceID, &assignment.InterfaceVPNType, &assignment.PoolID,
		&assignment.Priority, &assignment.Weight, &assignment.TrafficPercent, &assignment.Enabled,
		pq.Array(&assignment.MatchSourceNets), pq.Array(&assignment.MatchDestNets),
		pq.Array(&assignment.MatchProtocols), &assignment.MatchDescription,
		&assignment.TotalTrafficBytes, &assignment.SelectionCount, &assignment.LastUsedAt,
		&assignment.CreatedAt, &assignment.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return assignment, nil
}

func (r *PostgresExitPoolRepository) queryAssignmentsWithArgs(ctx context.Context, query string, args ...interface{}) ([]*entities.InterfacePoolAssignment, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query assignments failed: %w", err)
	}
	defer rows.Close()

	assignments := []*entities.InterfacePoolAssignment{}
	for rows.Next() {
		assignment := &entities.InterfacePoolAssignment{}

		err := rows.Scan(
			&assignment.ID, &assignment.InterfaceID, &assignment.InterfaceVPNType, &assignment.PoolID,
			&assignment.Priority, &assignment.Weight, &assignment.TrafficPercent, &assignment.Enabled,
			pq.Array(&assignment.MatchSourceNets), pq.Array(&assignment.MatchDestNets),
			pq.Array(&assignment.MatchProtocols), &assignment.MatchDescription,
			&assignment.TotalTrafficBytes, &assignment.SelectionCount, &assignment.LastUsedAt,
			&assignment.CreatedAt, &assignment.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan assignment failed: %w", err)
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return assignments, nil
}
