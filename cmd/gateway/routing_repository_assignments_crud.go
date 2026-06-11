package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

func (r *RoutingRepository) CreateRouteAssignment(ctx context.Context, assignment *RouteAssignment) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	assignment.ID = uuid.New()
	assignment.CreatedAt = time.Now()
	assignment.UpdatedAt = time.Now()
	assignment.Enabled = true

	if assignment.Metadata == nil {
		assignment.Metadata = make(map[string]any)
	}

	metadataJSON, err := json.Marshal(assignment.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO route_assignments (
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		assignment.ID, assignment.RouteTemplateID, assignment.TargetType,
		assignment.AgentID, assignment.AgentGroupID,
		assignment.OverrideGateway, assignment.OverrideMetric,
		assignment.OverrideInterface, assignment.OverrideRoutingTableID,
		assignment.Enabled, assignment.CreatedAt, assignment.UpdatedAt,
		assignment.CreatedBy, metadataJSON,
	).Scan(&assignment.ID, &assignment.CreatedAt, &assignment.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create route assignment: %w", err)
	}

	logger.Info("[RoutingRepository] Created route assignment: %s (template: %s, target: %s)",
		assignment.ID, assignment.RouteTemplateID, assignment.TargetType)
	return nil
}

// GetRouteAssignmentByID retrieves a route assignment by ID
func (r *RoutingRepository) GetRouteAssignmentByID(ctx context.Context, id uuid.UUID) (*RouteAssignment, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, route_template_id, target_type, agent_id, agent_group_id,
			override_gateway, override_metric, override_interface, override_routing_table_id,
			enabled, created_at, updated_at, created_by, updated_by, metadata
		FROM route_assignments
		WHERE id = $1;
	`

	assignment := &RouteAssignment{}
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, id).Scan(
		&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
		&assignment.AgentID, &assignment.AgentGroupID,
		&assignment.OverrideGateway, &assignment.OverrideMetric,
		&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
		&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
		&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("route assignment not found")
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get route assignment: %w", err)
	}

	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return assignment, nil
}

// ListRouteAssignments retrieves all route assignments with optional filtering
func (r *RoutingRepository) UpdateRouteAssignment(ctx context.Context, assignment *RouteAssignment) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	assignment.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(assignment.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE route_assignments SET
			route_template_id = $2,
			target_type = $3,
			agent_id = $4,
			agent_group_id = $5,
			override_gateway = $6,
			override_metric = $7,
			override_interface = $8,
			override_routing_table_id = $9,
			enabled = $10,
			updated_at = $11,
			updated_by = $12,
			metadata = $13
		WHERE id = $1
		RETURNING updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		assignment.ID, assignment.RouteTemplateID, assignment.TargetType,
		assignment.AgentID, assignment.AgentGroupID,
		assignment.OverrideGateway, assignment.OverrideMetric,
		assignment.OverrideInterface, assignment.OverrideRoutingTableID,
		assignment.Enabled, assignment.UpdatedAt, assignment.UpdatedBy, metadataJSON,
	).Scan(&assignment.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("route assignment not found")
	}
	if err != nil {
		return fmt.Errorf("failed to update route assignment: %w", err)
	}

	logger.Info("[RoutingRepository] Updated route assignment: %s", assignment.ID)
	return nil
}

// EnableRouteAssignment enables a route assignment
