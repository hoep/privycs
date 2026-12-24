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
// ROUTE TEMPLATE OPERATIONS (LAYER 2)
// ============================================================================

// CreateRouteTemplate creates a new route template
func (r *RoutingRepository) CreateRouteTemplate(ctx context.Context, template *RouteTemplate) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	template.ID = uuid.New()
	template.CreatedAt = time.Now()
	template.UpdatedAt = time.Now()
	template.IsActive = true

	if template.Tags == nil {
		template.Tags = []string{}
	}
	if template.Metadata == nil {
		template.Metadata = make(map[string]any)
	}

	metadataJSON, err := json.Marshal(template.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO route_templates (
			id, template_name, description, destination_network_id, destination_cidr,
			gateway, metric, interface_name, routing_table_id,
			failover_enabled, failover_gateway,
			health_check_enabled, health_check_interval, health_check_timeout,
			tags, is_active, created_at, updated_at, created_by, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
		RETURNING id, created_at, updated_at;
	`

	err = withRoutingTx(ctx, db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(
			ctx, query,
			template.ID, template.TemplateName, template.Description,
			template.DestinationNetworkID, template.DestinationCIDR,
			template.Gateway, template.Metric, template.InterfaceName, template.RoutingTableID,
			template.FailoverEnabled, template.FailoverGateway,
			template.HealthCheckEnabled, template.HealthCheckInterval, template.HealthCheckTimeout,
			pq.Array(template.Tags), template.IsActive,
			template.CreatedAt, template.UpdatedAt, template.CreatedBy, metadataJSON,
		).Scan(&template.ID, &template.CreatedAt, &template.UpdatedAt); err != nil {
			return err
		}
		return setTemplateNetworks(ctx, tx, template.ID, template.NetworkIDs)
	})
	if err != nil {
		return fmt.Errorf("failed to create route template: %w", err)
	}

	logger.Info("[RoutingRepository] Created route template: %s (%s)", template.TemplateName, template.ID)
	return nil
}

// GetRouteTemplateByID retrieves a route template by ID
func (r *RoutingRepository) GetRouteTemplateByID(ctx context.Context, id uuid.UUID) (*RouteTemplate, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, template_name, description, destination_network_id, destination_cidr,
			gateway, metric, interface_name, routing_table_id,
			failover_enabled, failover_gateway,
			health_check_enabled, health_check_interval, health_check_timeout,
			tags, is_active, created_at, updated_at, created_by, updated_by, metadata
		FROM route_templates
		WHERE id = $1 AND is_active;
	`

	template := &RouteTemplate{}
	var tags pq.StringArray
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, id).Scan(
		&template.ID, &template.TemplateName, &template.Description,
		&template.DestinationNetworkID, &template.DestinationCIDR,
		&template.Gateway, &template.Metric, &template.InterfaceName, &template.RoutingTableID,
		&template.FailoverEnabled, &template.FailoverGateway,
		&template.HealthCheckEnabled, &template.HealthCheckInterval, &template.HealthCheckTimeout,
		&tags, &template.IsActive,
		&template.CreatedAt, &template.UpdatedAt, &template.CreatedBy, &template.UpdatedBy,
		&metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("route template %w", errRoutingNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get route template: %w", err)
	}

	template.Tags = []string(tags)
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &template.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return template, nil
}

// GetRouteTemplateByName retrieves a route template by name
func (r *RoutingRepository) GetRouteTemplateByName(ctx context.Context, name string) (*RouteTemplate, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, template_name, description, destination_network_id, destination_cidr,
			gateway, metric, interface_name, routing_table_id,
			failover_enabled, failover_gateway,
			health_check_enabled, health_check_interval, health_check_timeout,
			tags, is_active, created_at, updated_at, created_by, updated_by, metadata
		FROM route_templates
		WHERE template_name = $1 AND is_active;
	`

	template := &RouteTemplate{}
	var tags pq.StringArray
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, name).Scan(
		&template.ID, &template.TemplateName, &template.Description,
		&template.DestinationNetworkID, &template.DestinationCIDR,
		&template.Gateway, &template.Metric, &template.InterfaceName, &template.RoutingTableID,
		&template.FailoverEnabled, &template.FailoverGateway,
		&template.HealthCheckEnabled, &template.HealthCheckInterval, &template.HealthCheckTimeout,
		&tags, &template.IsActive,
		&template.CreatedAt, &template.UpdatedAt, &template.CreatedBy, &template.UpdatedBy,
		&metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("route template %w", errRoutingNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get route template: %w", err)
	}

	template.Tags = []string(tags)
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &template.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return template, nil
}

// ListRouteTemplates retrieves all active route templates with optional filtering
func (r *RoutingRepository) ListRouteTemplates(ctx context.Context, activeOnly bool, tags []string) ([]RouteTemplate, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, template_name, description, destination_network_id, destination_cidr,
			gateway, metric, interface_name, routing_table_id,
			failover_enabled, failover_gateway,
			health_check_enabled, health_check_interval, health_check_timeout,
			tags, is_active, created_at, updated_at, created_by, updated_by, metadata,
			(SELECT count(*) FROM route_assignments ra WHERE ra.route_template_id = route_templates.id)
		FROM route_templates
		WHERE ($1 = FALSE OR is_active = TRUE)
		AND ($2::text[] IS NULL OR tags && $2::text[])
		ORDER BY template_name ASC;
	`

	var tagsParam interface{}
	if len(tags) > 0 {
		tagsParam = pq.Array(tags)
	}

	rows, err := db.QueryContext(ctx, query, activeOnly, tagsParam)
	if err != nil {
		return nil, fmt.Errorf("failed to list route templates: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	templates := []RouteTemplate{}
	for rows.Next() {
		template := RouteTemplate{}
		var templateTags pq.StringArray
		var metadataJSON []byte

		err := rows.Scan(
			&template.ID, &template.TemplateName, &template.Description,
			&template.DestinationNetworkID, &template.DestinationCIDR,
			&template.Gateway, &template.Metric, &template.InterfaceName, &template.RoutingTableID,
			&template.FailoverEnabled, &template.FailoverGateway,
			&template.HealthCheckEnabled, &template.HealthCheckInterval, &template.HealthCheckTimeout,
			&templateTags, &template.IsActive,
			&template.CreatedAt, &template.UpdatedAt, &template.CreatedBy, &template.UpdatedBy,
			&metadataJSON, &template.AssignmentCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan route template: %w", err)
		}

		template.Tags = []string(templateTags)
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &template.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for template %s: %v", template.ID, err)
			}
		}

		templates = append(templates, template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating route templates: %w", err)
	}

	return templates, nil
}

// UpdateRouteTemplate updates an existing route template
func (r *RoutingRepository) UpdateRouteTemplate(ctx context.Context, template *RouteTemplate) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	template.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(template.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE route_templates SET
			template_name = $2,
			description = $3,
			destination_network_id = $4,
			destination_cidr = $5,
			gateway = $6,
			metric = $7,
			interface_name = $8,
			routing_table_id = $9,
			failover_enabled = $10,
			failover_gateway = $11,
			health_check_enabled = $12,
			health_check_interval = $13,
			health_check_timeout = $14,
			tags = $15,
			is_active = $16,
			updated_at = $17,
			updated_by = $18,
			metadata = $19
		WHERE id = $1
		RETURNING updated_at;
	`

	err = withRoutingTx(ctx, db, func(tx *sql.Tx) error {
		if err := tx.QueryRowContext(
			ctx, query,
			template.ID, template.TemplateName, template.Description,
			template.DestinationNetworkID, template.DestinationCIDR,
			template.Gateway, template.Metric, template.InterfaceName, template.RoutingTableID,
			template.FailoverEnabled, template.FailoverGateway,
			template.HealthCheckEnabled, template.HealthCheckInterval, template.HealthCheckTimeout,
			pq.Array(template.Tags), template.IsActive,
			template.UpdatedAt, template.UpdatedBy, metadataJSON,
		).Scan(&template.UpdatedAt); err != nil {
			return err
		}
		return setTemplateNetworks(ctx, tx, template.ID, template.NetworkIDs)
	})

	if err == sql.ErrNoRows {
		return fmt.Errorf("route template %w", errRoutingNotFound)
	}
	if err != nil {
		return fmt.Errorf("failed to update route template: %w", err)
	}

	logger.Info("[RoutingRepository] Updated route template: %s (%s)", template.TemplateName, template.ID)
	return nil
}

// DeleteRouteTemplate soft-deletes a route template
func (r *RoutingRepository) DeleteRouteTemplate(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE route_templates SET
			is_active = FALSE,
			updated_at = NOW()
		WHERE id = $1 AND is_active;
	`

	result, err := db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete route template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("route template %w", errRoutingNotFound)
	}

	logger.Info("[RoutingRepository] Soft-deleted route template: %s", id)
	return nil
}

// ============================================================================
// AGENT GROUP OPERATIONS (LAYER 3)
// ============================================================================

// CreateAgentGroup creates a new agent group
func (r *RoutingRepository) CreateAgentGroup(ctx context.Context, group *AgentGroup) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	group.ID = uuid.New()
	group.CreatedAt = time.Now()
	group.UpdatedAt = time.Now()
	group.IsActive = true

	if group.Tags == nil {
		group.Tags = []string{}
	}
	if group.Metadata == nil {
		group.Metadata = make(map[string]any)
	}

	metadataJSON, err := json.Marshal(group.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO agent_groups (
			id, group_name, description, tags, is_active,
			created_at, updated_at, created_by, metadata
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, created_at, updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		group.ID, group.GroupName, group.Description, pq.Array(group.Tags), group.IsActive,
		group.CreatedAt, group.UpdatedAt, group.CreatedBy, metadataJSON,
	).Scan(&group.ID, &group.CreatedAt, &group.UpdatedAt)

	if err != nil {
		return fmt.Errorf("failed to create agent group: %w", err)
	}

	logger.Info("[RoutingRepository] Created agent group: %s (%s)", group.GroupName, group.ID)
	return nil
}

// GetAgentGroupByID retrieves an agent group by ID
func (r *RoutingRepository) GetAgentGroupByID(ctx context.Context, id uuid.UUID) (*AgentGroup, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, group_name, description, tags, is_active,
			created_at, updated_at, created_by, updated_by, metadata
		FROM agent_groups
		WHERE id = $1 AND is_active;
	`

	group := &AgentGroup{}
	var tags pq.StringArray
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, id).Scan(
		&group.ID, &group.GroupName, &group.Description, &tags, &group.IsActive,
		&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
		&metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("agent group %w", errRoutingNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get agent group: %w", err)
	}

	group.Tags = []string(tags)
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &group.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return group, nil
}

// GetAgentGroupByName retrieves an agent group by name
func (r *RoutingRepository) GetAgentGroupByName(ctx context.Context, name string) (*AgentGroup, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, group_name, description, tags, is_active,
			created_at, updated_at, created_by, updated_by, metadata
		FROM agent_groups
		WHERE group_name = $1 AND is_active;
	`

	group := &AgentGroup{}
	var tags pq.StringArray
	var metadataJSON []byte

	err := db.QueryRowContext(ctx, query, name).Scan(
		&group.ID, &group.GroupName, &group.Description, &tags, &group.IsActive,
		&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
		&metadataJSON,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("agent group %w", errRoutingNotFound)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get agent group: %w", err)
	}

	group.Tags = []string(tags)
	if len(metadataJSON) > 0 {
		if err := json.Unmarshal(metadataJSON, &group.Metadata); err != nil {
			return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
		}
	}

	return group, nil
}

// ListAgentGroups retrieves all active agent groups
func (r *RoutingRepository) ListAgentGroups(ctx context.Context, activeOnly bool) ([]AgentGroup, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			ag.id, ag.group_name, ag.description, ag.tags, ag.is_active,
			ag.created_at, ag.updated_at, ag.created_by, ag.updated_by, ag.metadata,
			COALESCE(COUNT(DISTINCT agm.id), 0) as member_count,
			COALESCE(COUNT(DISTINCT ra.id), 0) as assignment_count
		FROM agent_groups ag
		LEFT JOIN agent_group_members agm ON ag.id = agm.agent_group_id
		LEFT JOIN route_assignments ra ON ra.agent_group_id = ag.id AND ra.target_type = 'agent_group' AND ra.enabled = TRUE
		WHERE ($1 = FALSE OR ag.is_active = TRUE)
		GROUP BY ag.id, ag.group_name, ag.description, ag.tags, ag.is_active,
			ag.created_at, ag.updated_at, ag.created_by, ag.updated_by, ag.metadata
		ORDER BY ag.group_name ASC;
	`

	rows, err := db.QueryContext(ctx, query, activeOnly)
	if err != nil {
		return nil, fmt.Errorf("failed to list agent groups: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	groups := []AgentGroup{}
	for rows.Next() {
		group := AgentGroup{}
		var groupTags pq.StringArray
		var metadataJSON []byte

		err := rows.Scan(
			&group.ID, &group.GroupName, &group.Description, &groupTags, &group.IsActive,
			&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
			&metadataJSON, &group.MemberCount, &group.AssignmentCount,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan agent group: %w", err)
		}

		group.Tags = []string(groupTags)
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &group.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for group %s: %v", group.ID, err)
			}
		}

		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating agent groups: %w", err)
	}

	return groups, nil
}

// UpdateAgentGroup updates an existing agent group
func (r *RoutingRepository) UpdateAgentGroup(ctx context.Context, group *AgentGroup) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	group.UpdatedAt = time.Now()

	metadataJSON, err := json.Marshal(group.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		UPDATE agent_groups SET
			group_name = $2,
			description = $3,
			tags = $4,
			is_active = $5,
			updated_at = $6,
			updated_by = $7,
			metadata = $8
		WHERE id = $1
		RETURNING updated_at;
	`

	err = db.QueryRowContext(
		ctx, query,
		group.ID, group.GroupName, group.Description, pq.Array(group.Tags), group.IsActive,
		group.UpdatedAt, group.UpdatedBy, metadataJSON,
	).Scan(&group.UpdatedAt)

	if err == sql.ErrNoRows {
		return fmt.Errorf("agent group %w", errRoutingNotFound)
	}
	if err != nil {
		return fmt.Errorf("failed to update agent group: %w", err)
	}

	logger.Info("[RoutingRepository] Updated agent group: %s (%s)", group.GroupName, group.ID)
	return nil
}

// DeleteAgentGroup deletes an agent group and the assignments made to it
func (r *RoutingRepository) DeleteAgentGroup(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	err := withRoutingTx(ctx, db, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `
			UPDATE agent_groups SET
				is_active = FALSE,
				updated_at = NOW()
			WHERE id = $1 AND is_active`, id)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil {
			return err
		} else if n == 0 {
			return fmt.Errorf("agent group %w", errRoutingNotFound)
		}
		_, err = tx.ExecContext(ctx, `DELETE FROM route_assignments WHERE agent_group_id = $1`, id)
		return err
	})
	if err != nil {
		return fmt.Errorf("failed to delete agent group: %w", err)
	}

	logger.Info("[RoutingRepository] Deleted agent group: %s", id)
	return nil
}

// AddAgentToGroup adds an agent to a group
func (r *RoutingRepository) AddAgentToGroup(ctx context.Context, groupID uuid.UUID, agentID string, addedBy *uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	member := &AgentGroupMember{
		ID:           uuid.New(),
		AgentGroupID: groupID,
		AgentID:      agentID,
		AddedAt:      time.Now(),
		AddedBy:      addedBy,
		Metadata:     make(map[string]any),
	}

	metadataJSON, err := json.Marshal(member.Metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO agent_group_members (id, agent_group_id, agent_id, added_at, added_by, metadata)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (agent_group_id, agent_id) DO NOTHING
		RETURNING id;
	`

	err = db.QueryRowContext(
		ctx, query,
		member.ID, member.AgentGroupID, member.AgentID, member.AddedAt, member.AddedBy, metadataJSON,
	).Scan(&member.ID)

	if err == sql.ErrNoRows {
		logger.Info("[RoutingRepository] Agent %s already in group %s", agentID, groupID)
		return nil
	}
	if err != nil {
		return fmt.Errorf("failed to add agent to group: %w", err)
	}

	logger.Info("[RoutingRepository] Added agent %s to group %s", agentID, groupID)
	return nil
}

// RemoveAgentFromGroup removes an agent from a group
func (r *RoutingRepository) RemoveAgentFromGroup(ctx context.Context, groupID uuid.UUID, agentID string) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		DELETE FROM agent_group_members
		WHERE agent_group_id = $1 AND agent_id = $2;
	`

	result, err := db.ExecContext(ctx, query, groupID, agentID)
	if err != nil {
		return fmt.Errorf("failed to remove agent from group: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("agent %w in group", errRoutingNotFound)
	}

	logger.Info("[RoutingRepository] Removed agent %s from group %s", agentID, groupID)
	return nil
}

// GetGroupMembers retrieves all agents in a group
func (r *RoutingRepository) GetGroupMembers(ctx context.Context, groupID uuid.UUID) ([]AgentGroupMember, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT id, agent_group_id, agent_id, added_at, added_by, metadata
		FROM agent_group_members
		WHERE agent_group_id = $1
		ORDER BY added_at DESC;
	`

	rows, err := db.QueryContext(ctx, query, groupID)
	if err != nil {
		return nil, fmt.Errorf("failed to get group members: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	members := []AgentGroupMember{}
	for rows.Next() {
		member := AgentGroupMember{}
		var metadataJSON []byte

		err := rows.Scan(
			&member.ID, &member.AgentGroupID, &member.AgentID,
			&member.AddedAt, &member.AddedBy, &metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group member: %w", err)
		}

		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &member.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for member %s: %v", member.ID, err)
			}
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating group members: %w", err)
	}

	return members, nil
}

// GetAgentGroups retrieves all groups that an agent belongs to
func (r *RoutingRepository) GetAgentGroups(ctx context.Context, agentID string) ([]AgentGroup, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			ag.id, ag.group_name, ag.description, ag.tags, ag.is_active,
			ag.created_at, ag.updated_at, ag.created_by, ag.updated_by, ag.metadata
		FROM agent_groups ag
		INNER JOIN agent_group_members agm ON agm.agent_group_id = ag.id
		WHERE agm.agent_id = $1
		AND ag.is_active = TRUE
		ORDER BY ag.group_name ASC;
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("failed to get agent groups: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	groups := []AgentGroup{}
	for rows.Next() {
		group := AgentGroup{}
		var groupTags pq.StringArray
		var metadataJSON []byte

		err := rows.Scan(
			&group.ID, &group.GroupName, &group.Description, &groupTags, &group.IsActive,
			&group.CreatedAt, &group.UpdatedAt, &group.CreatedBy, &group.UpdatedBy,
			&metadataJSON,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan agent group: %w", err)
		}

		group.Tags = []string(groupTags)
		if len(metadataJSON) > 0 {
			if err := json.Unmarshal(metadataJSON, &group.Metadata); err != nil {
				logger.Info("[RoutingRepository] WARNING: Failed to unmarshal metadata for group %s: %v", group.ID, err)
			}
		}

		groups = append(groups, group)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating agent groups: %w", err)
	}

	return groups, nil
}
