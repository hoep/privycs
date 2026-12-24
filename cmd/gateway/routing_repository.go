package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// ============================================================================
// ROUTING REPOSITORY - DATABASE OPERATIONS
// ============================================================================
//
// This file implements database operations for the centralized routing
// architecture as defined in ROUTING_ARCHITECTURE.md v2.0.0
//
// Architecture Layers:
//   Layer 1: Network Catalog (networks table)
//   Layer 2: Route Templates (route_templates table)
//   Layer 3: Agent Groups (agent_groups, agent_group_members tables)
//   Layer 4: Route Assignments (route_assignments table)
//   Layer 5: Materialized View (agent_routes_expanded view)
//
// CLAUDE.md Compliance:
//   - Zero hardcoding (all values from database or parameters)
//   - Clean architecture (repository pattern)
//   - Comprehensive error handling with context
//   - No emojis in logs or comments

// ============================================================================
// DOMAIN TYPES
// ============================================================================

// Network represents a network in the central catalog
type Network struct {
	ID                uuid.UUID      `json:"id"`
	NetworkName       string         `json:"network_name"`
	NetworkCIDR       string         `json:"network_cidr"`
	NetworkType       string         `json:"network_type"`
	Location          *string        `json:"location,omitempty"`
	Description       *string        `json:"description,omitempty"`
	Tags              []string       `json:"tags"`
	VlanID            *int           `json:"vlan_id,omitempty"`
	IsActive          bool           `json:"is_active"`
	CreatedAt         time.Time      `json:"created_at"`
	UpdatedAt         time.Time      `json:"updated_at"`
	CreatedBy         *uuid.UUID     `json:"created_by,omitempty"`
	UpdatedBy         *uuid.UUID     `json:"updated_by,omitempty"`
	Metadata          map[string]any `json:"metadata,omitempty"`
	DiscoveredByAgent *string        `json:"discovered_by_agent,omitempty"`
}

// RouteTemplate represents a reusable route definition
type RouteTemplate struct {
	ID                   uuid.UUID  `json:"id"`
	TemplateName         string     `json:"template_name"`
	Description          string     `json:"description"`
	DestinationNetworkID *uuid.UUID `json:"destination_network_id,omitempty"`
	// NetworkIDs is the multi-network junction (v0.9.0.11+). When non-empty,
	// the agent_routes_expanded view fans out one expanded route per network
	// in the list (Path A). When empty AND DestinationNetworkID is set, the
	// view falls back to the legacy single-network path (Path B with FK).
	// When both empty, DestinationCIDR is the destination (Path B custom).
	NetworkIDs          []uuid.UUID    `json:"network_ids,omitempty"`
	DestinationCIDR     *string        `json:"destination_cidr,omitempty"`
	Gateway             *string        `json:"gateway,omitempty"`
	Metric              int            `json:"metric"`
	InterfaceName       *string        `json:"interface_name,omitempty"`
	RoutingTableID      int            `json:"routing_table_id"`
	FailoverEnabled     bool           `json:"failover_enabled"`
	FailoverGateway     *string        `json:"failover_gateway,omitempty"`
	HealthCheckEnabled  bool           `json:"health_check_enabled"`
	HealthCheckInterval int            `json:"health_check_interval"`
	HealthCheckTimeout  int            `json:"health_check_timeout"`
	AssignmentCount     int            `json:"assignment_count"`
	Tags                []string       `json:"tags"`
	IsActive            bool           `json:"is_active"`
	CreatedAt           time.Time      `json:"created_at"`
	UpdatedAt           time.Time      `json:"updated_at"`
	CreatedBy           *uuid.UUID     `json:"created_by,omitempty"`
	UpdatedBy           *uuid.UUID     `json:"updated_by,omitempty"`
	Metadata            map[string]any `json:"metadata,omitempty"`
}

// AgentGroup represents a group of agents for bulk operations
type AgentGroup struct {
	ID              uuid.UUID      `json:"id"`
	GroupName       string         `json:"group_name"`
	Description     string         `json:"description"`
	Tags            []string       `json:"tags"`
	IsActive        bool           `json:"is_active"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
	CreatedBy       *uuid.UUID     `json:"created_by,omitempty"`
	UpdatedBy       *uuid.UUID     `json:"updated_by,omitempty"`
	Metadata        map[string]any `json:"metadata,omitempty"`
	MemberCount     int            `json:"member_count,omitempty"`
	AssignmentCount int            `json:"assignment_count,omitempty"`
}

// AgentGroupMember represents membership of an agent in a group
type AgentGroupMember struct {
	ID           uuid.UUID      `json:"id"`
	AgentGroupID uuid.UUID      `json:"agent_group_id"`
	AgentID      string         `json:"agent_id"`
	AddedAt      time.Time      `json:"added_at"`
	AddedBy      *uuid.UUID     `json:"added_by,omitempty"`
	Metadata     map[string]any `json:"metadata,omitempty"`
}

// RouteAssignment represents assignment of a route template to agent or group
type RouteAssignment struct {
	ID                     uuid.UUID      `json:"id"`
	RouteTemplateID        uuid.UUID      `json:"route_template_id"`
	TargetType             string         `json:"target_type"` // 'agent' or 'agent_group'
	AgentID                *string        `json:"agent_id,omitempty"`
	AgentGroupID           *uuid.UUID     `json:"agent_group_id,omitempty"`
	OverrideGateway        *string        `json:"override_gateway,omitempty"`
	OverrideMetric         *int           `json:"override_metric,omitempty"`
	OverrideInterface      *string        `json:"override_interface,omitempty"`
	OverrideRoutingTableID *int           `json:"override_routing_table_id,omitempty"`
	Enabled                bool           `json:"enabled"`
	CreatedAt              time.Time      `json:"created_at"`
	UpdatedAt              time.Time      `json:"updated_at"`
	CreatedBy              *uuid.UUID     `json:"created_by,omitempty"`
	UpdatedBy              *uuid.UUID     `json:"updated_by,omitempty"`
	Metadata               map[string]any `json:"metadata,omitempty"`
}

// AgentRouteExpanded represents a fully expanded route for an agent
type AgentRouteExpanded struct {
	AgentID             string    `json:"agent_id"`
	RouteTemplateID     uuid.UUID `json:"route_template_id"`
	TemplateName        string    `json:"template_name"`
	DestinationCIDR     string    `json:"destination_cidr"`
	DestinationName     string    `json:"destination_name"`
	Gateway             *string   `json:"gateway,omitempty"`
	Metric              int       `json:"metric"`
	InterfaceName       *string   `json:"interface_name,omitempty"`
	RoutingTableID      int       `json:"routing_table_id"`
	FailoverEnabled     bool      `json:"failover_enabled"`
	FailoverGateway     *string   `json:"failover_gateway,omitempty"`
	HealthCheckEnabled  bool      `json:"health_check_enabled"`
	HealthCheckInterval int       `json:"health_check_interval"`
	HealthCheckTimeout  int       `json:"health_check_timeout"`
	AssignmentID        uuid.UUID `json:"assignment_id"`
	TargetType          string    `json:"target_type"`
	AssignmentEnabled   bool      `json:"assignment_enabled"`
	AssignmentCreatedAt time.Time `json:"assignment_created_at"`
	IsActive            bool      `json:"is_active"`
	IsManageable        bool      `json:"is_manageable"`
	NetworkType         *string   `json:"network_type,omitempty"`
	Location            *string   `json:"location,omitempty"`
	NetworkTags         []string  `json:"network_tags,omitempty"`
	TemplateTags        []string  `json:"template_tags,omitempty"`
}

// ============================================================================
// ROUTING REPOSITORY
// ============================================================================

// RoutingRepository handles all routing-related database operations
type RoutingRepository struct {
	connectionPool *ConnectionPoolManager
}

// NewRoutingRepository creates a new routing repository
func NewRoutingRepository(connectionPool *ConnectionPoolManager) (*RoutingRepository, error) {
	if connectionPool == nil {
		return nil, fmt.Errorf("connection pool manager cannot be nil")
	}

	db := connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection from pool")
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database via connection pool: %w", err)
	}

	logger.Info("[RoutingRepository] Initialized successfully")

	return &RoutingRepository{
		connectionPool: connectionPool,
	}, nil
}

// ============================================================================
// AGENT ROUTE SYNCHRONIZATION - PRIMARY USE CASE
// ============================================================================

// GetRoutesForAgent retrieves all expanded routes for a specific agent
// This is the primary query used for WebSocket route synchronization
func (r *RoutingRepository) GetRoutesForAgent(ctx context.Context, agentID string) ([]AgentRouteExpanded, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	// Query discovered routes from routing_agent_routes table (actual system routes)
	query := `
		SELECT
			destination_cidr,
			gateway,
			interface_name,
			metric,
			routing_table_id,
			is_manageable,
			discovered_at
		FROM routing_agent_routes
		WHERE agent_id = $1
		ORDER BY metric ASC, destination_cidr ASC
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query discovered routes: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	routes := []AgentRouteExpanded{}
	for rows.Next() {
		var route AgentRouteExpanded
		var discoveredAt time.Time

		err := rows.Scan(
			&route.DestinationCIDR,
			&route.Gateway,
			&route.InterfaceName,
			&route.Metric,
			&route.RoutingTableID,
			&route.IsManageable,
			&discoveredAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan discovered route: %w", err)
		}

		// Set agent ID and metadata
		route.AgentID = agentID
		route.TemplateName = "Discovered"
		route.AssignmentEnabled = true
		route.IsActive = true // Discovered routes are always active (they exist in the system)
		route.TargetType = "agent"
		route.AssignmentCreatedAt = discoveredAt

		routes = append(routes, route)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating routes: %w", err)
	}

	logger.Info("[RoutingRepository] Retrieved %d routes for agent %s", len(routes), agentID)
	return routes, nil
}

// GetRestorableRoutesForAgent returns the routes a site had itself and may need
// back after it lost them.
func (r *RoutingRepository) GetRestorableRoutesForAgent(ctx context.Context, agentID string) ([]AgentRouteExpanded, error) {
	routes, err := r.GetRoutesForAgent(ctx, agentID)
	if err != nil {
		return nil, err
	}
	restorable := []AgentRouteExpanded{}
	for _, route := range routes {
		if route.IsManageable && derefString(route.Gateway) != "" {
			restorable = append(restorable, route)
		}
	}
	return restorable, nil
}

// GetRoutesForAgentCount returns the count of routes assigned to an agent
func (r *RoutingRepository) GetRoutesForAgentCount(ctx context.Context, agentID string) (int, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return 0, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT COUNT(*)
		FROM agent_routes_expanded
		WHERE agent_id = $1
		AND assignment_enabled = TRUE;
	`

	var count int
	err := db.QueryRowContext(ctx, query, agentID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count agent routes: %w", err)
	}

	return count, nil
}

// GetAssignedRoutesForAgent returns assigned routes from agent_routes_expanded view
// This is used for applying route assignments to agents/gateway. An empty agent
// ID returns the routes of all sites. Of two assignments for one destination
// the one with the lower metric wins, then the older one.
func (r *RoutingRepository) GetAssignedRoutesForAgent(ctx context.Context, agentID string) ([]AgentRouteExpanded, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			agent_id,
			route_template_id,
			template_name,
			destination_cidr,
			destination_name,
			gateway,
			metric,
			interface_name,
			routing_table_id,
			failover_enabled,
			failover_gateway,
			health_check_enabled,
			health_check_interval,
			health_check_timeout,
			assignment_id,
			target_type,
			assignment_enabled,
			assignment_created_at,
			network_type,
			location
		FROM agent_routes_expanded
		WHERE ($1 = '' OR agent_id = $1)
		AND assignment_enabled = TRUE
		ORDER BY metric ASC, destination_cidr ASC, assignment_created_at ASC;
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to query assigned routes: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	routes := []AgentRouteExpanded{}
	for rows.Next() {
		var route AgentRouteExpanded
		err := rows.Scan(
			&route.AgentID,
			&route.RouteTemplateID,
			&route.TemplateName,
			&route.DestinationCIDR,
			&route.DestinationName,
			&route.Gateway,
			&route.Metric,
			&route.InterfaceName,
			&route.RoutingTableID,
			&route.FailoverEnabled,
			&route.FailoverGateway,
			&route.HealthCheckEnabled,
			&route.HealthCheckInterval,
			&route.HealthCheckTimeout,
			&route.AssignmentID,
			&route.TargetType,
			&route.AssignmentEnabled,
			&route.AssignmentCreatedAt,
			&route.NetworkType,
			&route.Location,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan assigned route: %w", err)
		}

		routes = append(routes, route)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating assigned routes: %w", err)
	}

	return routes, nil
}

// ============================================================================
// NETWORK CATALOG OPERATIONS (LAYER 1)
// ============================================================================

// CreateNetwork creates a new network in the catalog
func (r *RoutingRepository) CreateNetwork(ctx context.Context, network *Network) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	network.ID = uuid.New()
	network.CreatedAt = time.Now()
	network.UpdatedAt = time.Now()

	if network.Tags == nil {
		network.Tags = []string{}
	}
	if network.Metadata == nil {
		network.Metadata = make(map[string]any)
	}

	metadataJSON, err := json.Marshal(network.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO networks (
			id, network_name, network_cidr, network_type, location, description,
			tags, is_active, created_at, updated_at, created_by, metadata, vlan_id
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		RETURNING id, created_at, updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		network.ID, network.NetworkName, network.NetworkCIDR, network.NetworkType,
		network.Location, network.Description, pq.Array(network.Tags), network.IsActive,
		network.CreatedAt, network.UpdatedAt, network.CreatedBy, metadataJSON, network.VlanID,
	).Scan(&network.ID, &network.CreatedAt, &network.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create network: %w", err)
	}

	logger.Info("[RoutingRepository] Created network: %s (%s)", network.NetworkName, network.ID)
	return nil
}

// GetNetworkByID retrieves a network by ID
func (r *RoutingRepository) GetNetworkByID(ctx context.Context, id uuid.UUID) (*Network, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, network_name, network_cidr, network_type, location, description,
			tags, is_active, created_at, updated_at, created_by, updated_by, metadata, vlan_id
		FROM networks
		WHERE id = $1 AND deleted_at IS NULL;
	`

	network := &Network{}
	var tags pq.StringArray
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, id).Scan(
		&network.ID, &network.NetworkName, &network.NetworkCIDR, &network.NetworkType,
		&network.Location, &network.Description, &tags, &network.IsActive,
		&network.CreatedAt, &network.UpdatedAt, &network.CreatedBy, &network.UpdatedBy,
		&metadataJSON, &network.VlanID,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("network %w", errRoutingNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get network: %w", err)
	}

	network.Tags = []string(tags)
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &network.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return network, nil
}

// GetNetworkByName retrieves a network by name
func (r *RoutingRepository) GetNetworkByName(ctx context.Context, name string) (*Network, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, network_name, network_cidr, network_type, location, description,
			tags, is_active, created_at, updated_at, created_by, updated_by, metadata, vlan_id
		FROM networks
		WHERE network_name = $1 AND deleted_at IS NULL;
	`

	network := &Network{}
	var tags pq.StringArray
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, name).Scan(
		&network.ID, &network.NetworkName, &network.NetworkCIDR, &network.NetworkType,
		&network.Location, &network.Description, &tags, &network.IsActive,
		&network.CreatedAt, &network.UpdatedAt, &network.CreatedBy, &network.UpdatedBy,
		&metadataJSON, &network.VlanID,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("network not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get network: %w", err)
	}

	network.Tags = []string(tags)
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &network.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return network, nil
}

// ListNetworks retrieves all active networks with optional filtering
func (r *RoutingRepository) ListNetworks(ctx context.Context, activeOnly bool, networkType string, location string, tags []string) ([]Network, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, network_name, network_cidr, network_type, location, description,
			tags, vlan_id, is_active, created_at, updated_at, created_by, updated_by, metadata, discovered_by_agent
		FROM networks
		WHERE deleted_at IS NULL
		AND ($1 = FALSE OR is_active = TRUE)
		AND ($2 = '' OR network_type = $2)
		AND ($3 = '' OR location = $3)
		AND ($4::text[] IS NULL OR tags && $4::text[])
		ORDER BY network_name ASC;
	`

	var tagsParam interface{}
	if len(tags) > 0 {
		tagsParam = pq.Array(tags)
	}

	rows, err := db.QueryContext(ctx, query, activeOnly, networkType, location, tagsParam)
	if err != nil {
		return nil, fmt.Errorf("failed to list networks: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	networks := []Network{}
	for rows.Next() {
		network := Network{}
		var networkTags pq.StringArray
		var metadataJSON []byte

		err := rows.Scan(
			&network.ID, &network.NetworkName, &network.NetworkCIDR, &network.NetworkType,
			&network.Location, &network.Description, &networkTags, &network.VlanID, &network.IsActive,
			&network.CreatedAt, &network.UpdatedAt, &network.CreatedBy, &network.UpdatedBy,
			&metadataJSON, &network.DiscoveredByAgent,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan network: %w", err)
		}

		network.Tags = []string(networkTags)
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &network.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for network %s: %v", network.ID, err)
			}
		}

		networks = append(networks, network)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating networks: %w", err)
	}

	return networks, nil
}

// UpdateNetwork updates an existing network
func (r *RoutingRepository) UpdateNetwork(ctx context.Context, network *Network) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	network.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(network.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE networks SET
			network_name = $2,
			network_cidr = $3,
			network_type = $4,
			location = $5,
			description = $6,
			tags = $7,
			is_active = $8,
			updated_at = $9,
			updated_by = $10,
			metadata = $11,
			vlan_id = $12
		WHERE id = $1 AND deleted_at IS NULL
		RETURNING updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		network.ID, network.NetworkName, network.NetworkCIDR, network.NetworkType,
		network.Location, network.Description, pq.Array(network.Tags), network.IsActive,
		network.UpdatedAt, network.UpdatedBy, metadataJSON, network.VlanID,
	).Scan(&network.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("network %w", errRoutingNotFound)
	}
	if err != nil {
		return fmt.Errorf("failed to update network: %w", err)
	}

	logger.Info("[RoutingRepository] Updated network: %s (%s)", network.NetworkName, network.ID)
	return nil
}

// NetworkUsers lists what uses a network, as text for the operator. Deleting it
// would take the access away, publish or unpublish a service, or drop a route
// without a word; a deny rule for it would simply be gone.
func (r *RoutingRepository) NetworkUsers(ctx context.Context, id uuid.UUID) ([]string, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}
	rows, err := db.QueryContext(ctx, `
		SELECT 'access rule of user ' || COALESCE(u.email, a.user_id::text) FROM user_network_access a LEFT JOIN users u ON u.id::text = a.user_id::text WHERE a.network_id = $1 AND a.is_active AND (a.expires_at IS NULL OR a.expires_at > now())
		UNION SELECT 'access rule of group ' || COALESCE(ug.group_name, a.user_group_id::text) FROM group_network_access a LEFT JOIN user_groups ug ON ug.id = a.user_group_id WHERE a.network_id = $1 AND a.is_active AND (a.expires_at IS NULL OR a.expires_at > now())
		UNION SELECT 'an entry in the access matrix' FROM access_control_matrix WHERE network_id = $1 AND is_active AND (expires_at IS NULL OR expires_at > now())
		UNION SELECT 'network group ' || g.group_name FROM network_group_members m JOIN network_groups g ON g.id = m.network_group_id AND g.is_active WHERE m.network_id = $1
		UNION SELECT 'service ' || service_name FROM services WHERE network_id = $1 AND is_active
		UNION SELECT 'route template ' || t.template_name FROM route_templates t WHERE t.is_active
			AND (t.destination_network_id = $1 OR EXISTS (SELECT 1 FROM route_template_networks n WHERE n.template_id = t.id AND n.network_id = $1))
		ORDER BY 1`, id)
	users := []string{}
	err = readRows(rows, err, func() error {
		var user string
		if err := rows.Scan(&user); err != nil {
			return err
		}
		users = append(users, user)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to read what uses the network: %w", err)
	}
	return users, nil
}

// DeleteNetwork marks a network as deleted
func (r *RoutingRepository) DeleteNetwork(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE networks SET
			is_active = FALSE,
			deleted_at = NOW(),
			updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL;
	`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete network: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("network %w", errRoutingNotFound)
	}

	logger.Info("[RoutingRepository] Soft-deleted network: %s", id)
	return nil
}

// Note: Route Template CRUD, Agent Group CRUD, and Route Assignment CRUD
// implementations will follow in the next continuation to keep file size manageable
