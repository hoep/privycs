package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/google/uuid"
)

func (r *RoutingRepository) ListRouteAssignments(ctx context.Context, enabledOnly bool, targetType string) ([]RouteAssignment, error) {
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
		WHERE ($1 = FALSE OR enabled = TRUE)
		AND ($2 = '' OR target_type = $2::assignment_target_type)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, enabledOnly, targetType)
	if err != nil {
		return nil, fmt.Errorf("failed to list route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// ListRouteAssignmentsForAgent retrieves all route assignments for a specific agent
func (r *RoutingRepository) ListRouteAssignmentsForAgent(ctx context.Context, agentID string, enabledOnly bool) ([]RouteAssignment, error) {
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
		WHERE target_type = 'agent'
		AND agent_id = $1
		AND ($2 = FALSE OR enabled = TRUE)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, agentID, enabledOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list agent route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// ListRouteAssignmentsForGroup retrieves all route assignments for a specific group
func (r *RoutingRepository) ListRouteAssignmentsForGroup(ctx context.Context, groupID uuid.UUID, enabledOnly bool) ([]RouteAssignment, error) {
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
		WHERE target_type = 'agent_group'
		AND agent_group_id = $1
		AND ($2 = FALSE OR enabled = TRUE)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, groupID, enabledOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list group route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// ListRouteAssignmentsForTemplate retrieves all assignments for a specific route template
func (r *RoutingRepository) ListRouteAssignmentsForTemplate(ctx context.Context, templateID uuid.UUID, enabledOnly bool) ([]RouteAssignment, error) {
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
		WHERE route_template_id = $1
		AND ($2 = FALSE OR enabled = TRUE)
		ORDER BY created_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, templateID, enabledOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list template route assignments: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	assignments := []RouteAssignment{}
	for rows.Next() {
		assignment := RouteAssignment{}
		var metadataJSON []byte

		err := rows.Scan(
			&assignment.ID, &assignment.RouteTemplateID, &assignment.TargetType,
			&assignment.AgentID, &assignment.AgentGroupID,
			&assignment.OverrideGateway, &assignment.OverrideMetric,
			&assignment.OverrideInterface, &assignment.OverrideRoutingTableID,
			&assignment.Enabled, &assignment.CreatedAt, &assignment.UpdatedAt,
			&assignment.CreatedBy, &assignment.UpdatedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route assignment: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &assignment.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for assignment %s: %v", assignment.ID, err)
			}
		}

		assignments = append(assignments, assignment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route assignments: %w", err)
	}

	return assignments, nil
}

// UpdateRouteAssignment updates an existing route assignment
