package usecases

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/lib/pq"
)

// PeerTemplateOperationsUseCase handles CRUD operations for peer templates
type PeerTemplateOperationsUseCase struct {
	db *sql.DB
}

// NewPeerTemplateOperationsUseCase creates a new peer template operations use case
func NewPeerTemplateOperationsUseCase(db *sql.DB) *PeerTemplateOperationsUseCase {
	return &PeerTemplateOperationsUseCase{
		db: db,
	}
}

// CreateTemplateRequest represents a request to create a peer template
type CreateTemplateRequest struct {
	TemplateName        string   `json:"template_name"`
	InterfaceID         int      `json:"interface_id"`
	TunnelType          string   `json:"tunnel_type"`
	ServerNetworks      []string `json:"server_networks"`
	PeerNetworks        []string `json:"peer_networks"`
	PersistentKeepalive int      `json:"persistent_keepalive"`
	PeerType            string   `json:"peer_type"`
	Description         string   `json:"description"`
	CreatedBy           string   `json:"created_by"`

	// Overlay Client specific fields
	BypassNetworks     []string `json:"bypass_networks,omitempty"`
	ExcludedNetworks   []string `json:"excluded_networks,omitempty"`
	RoutingPolicy      string   `json:"routing_policy,omitempty"`
	RoundRobinRegion   string   `json:"round_robin_region,omitempty"`
	RoundRobinInterval int      `json:"round_robin_interval,omitempty"`
}

// UpdateTemplateRequest represents a request to update a peer template
type UpdateTemplateRequest struct {
	TemplateName        *string  `json:"template_name,omitempty"`
	TunnelType          *string  `json:"tunnel_type,omitempty"`
	ServerNetworks      []string `json:"server_networks,omitempty"`
	PeerNetworks        []string `json:"peer_networks,omitempty"`
	PersistentKeepalive *int     `json:"persistent_keepalive,omitempty"`
	PeerType            *string  `json:"peer_type,omitempty"`
	Description         *string  `json:"description,omitempty"`

	// Overlay Client specific fields
	BypassNetworks     []string `json:"bypass_networks,omitempty"`
	ExcludedNetworks   []string `json:"excluded_networks,omitempty"`
	RoutingPolicy      *string  `json:"routing_policy,omitempty"`
	RoundRobinRegion   *string  `json:"round_robin_region,omitempty"`
	RoundRobinInterval *int     `json:"round_robin_interval,omitempty"`
}

// CreateTemplate creates a new peer template
func (uc *PeerTemplateOperationsUseCase) CreateTemplate(ctx context.Context, req *CreateTemplateRequest) (*entities.PeerTemplate, error) {
	// Create domain entity with validation
	tunnelType := entities.TunnelType(req.TunnelType)
	template, err := entities.NewPeerTemplate(
		req.TemplateName,
		req.InterfaceID,
		tunnelType,
		req.PersistentKeepalive,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid template: %w", err)
	}

	// Set optional fields
	if req.PeerType != "" {
		template.PeerType = req.PeerType
	} else {
		template.PeerType = "other" // Default to "other" if not specified
	}
	template.SetDescription(req.Description)
	template.CreatedBy = req.CreatedBy

	// Set networks with validation
	if len(req.ServerNetworks) > 0 {
		if err := template.SetServerNetworks(req.ServerNetworks); err != nil {
			return nil, err
		}
	}

	if len(req.PeerNetworks) > 0 {
		if err := template.SetPeerNetworks(req.PeerNetworks); err != nil {
			return nil, err
		}
	}

	// Set overlay client specific fields
	if len(req.BypassNetworks) > 0 {
		if err := template.SetBypassNetworks(req.BypassNetworks); err != nil {
			return nil, err
		}
	}

	if len(req.ExcludedNetworks) > 0 {
		if err := template.SetExcludedNetworks(req.ExcludedNetworks); err != nil {
			return nil, err
		}
	}

	if req.RoutingPolicy != "" {
		if err := template.SetRoutingPolicy(req.RoutingPolicy); err != nil {
			return nil, err
		}
	}

	if req.RoundRobinRegion != "" || req.RoundRobinInterval > 0 {
		if err := template.SetRoundRobinConfig(req.RoundRobinRegion, req.RoundRobinInterval); err != nil {
			return nil, err
		}
	}

	// Validate complete template
	if err := template.Validate(); err != nil {
		return nil, err
	}

	// Insert into database
	query := `
		INSERT INTO peer_templates (
			template_name,
			interface_id,
			tunnel_type,
			server_networks,
			peer_networks,
			persistent_keepalive,
			peer_type,
			description,
			created_by,
			bypass_networks,
			excluded_networks,
			routing_policy,
			round_robin_region,
			round_robin_interval,
			created_at,
			updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
		RETURNING id, created_at, updated_at
	`

	var routingPolicy, roundRobinRegion *string
	var roundRobinInterval *int
	if template.RoutingPolicy != "" {
		routingPolicy = &template.RoutingPolicy
	}
	if template.RoundRobinRegion != "" {
		roundRobinRegion = &template.RoundRobinRegion
	}
	if template.RoundRobinInterval > 0 {
		roundRobinInterval = &template.RoundRobinInterval
	}

	err = uc.db.QueryRowContext(
		ctx,
		query,
		template.TemplateName,
		template.InterfaceID,
		template.TunnelType,
		pq.Array(template.ServerNetworks),
		pq.Array(template.PeerNetworks),
		template.PersistentKeepalive,
		template.PeerType,
		template.Description,
		template.CreatedBy,
		pq.Array(template.BypassNetworks),
		pq.Array(template.ExcludedNetworks),
		routingPolicy,
		roundRobinRegion,
		roundRobinInterval,
		template.CreatedAt,
		template.UpdatedAt,
	).Scan(&template.ID, &template.CreatedAt, &template.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	return template, nil
}

// GetTemplate retrieves a peer template by ID
func (uc *PeerTemplateOperationsUseCase) GetTemplate(ctx context.Context, id int) (*entities.PeerTemplate, error) {
	query := `
		SELECT
			pt.id,
			pt.template_name,
			pt.interface_id,
			COALESCE(wi.interface_name, '') AS interface_name,
			wi.interface_role,
			pt.tunnel_type,
			pt.server_networks,
			pt.peer_networks,
			pt.persistent_keepalive,
			pt.peer_type,
			pt.description,
			pt.created_by,
			pt.bypass_networks,
			pt.excluded_networks,
			pt.routing_policy,
			pt.round_robin_region,
			pt.round_robin_interval,
			pt.created_at,
			pt.updated_at
		FROM peer_templates pt
		LEFT JOIN wireguard_interfaces wi ON pt.interface_id = wi.id
		WHERE pt.id = $1
	`

	var template entities.PeerTemplate
	var serverNetworks pq.StringArray
	var peerNetworks pq.StringArray
	var bypassNetworks pq.StringArray
	var excludedNetworks pq.StringArray
	var interfaceRole, routingPolicy, roundRobinRegion sql.NullString
	var roundRobinInterval sql.NullInt64

	err := uc.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.TemplateName,
		&template.InterfaceID,
		&template.InterfaceName,
		&interfaceRole,
		&template.TunnelType,
		&serverNetworks,
		&peerNetworks,
		&template.PersistentKeepalive,
		&template.PeerType,
		&template.Description,
		&template.CreatedBy,
		&bypassNetworks,
		&excludedNetworks,
		&routingPolicy,
		&roundRobinRegion,
		&roundRobinInterval,
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	template.ServerNetworks = serverNetworks
	template.PeerNetworks = peerNetworks
	template.BypassNetworks = bypassNetworks
	template.ExcludedNetworks = excludedNetworks
	if interfaceRole.Valid {
		template.InterfaceRole = interfaceRole.String
	}
	if routingPolicy.Valid {
		template.RoutingPolicy = routingPolicy.String
	}
	if roundRobinRegion.Valid {
		template.RoundRobinRegion = roundRobinRegion.String
	}
	if roundRobinInterval.Valid {
		template.RoundRobinInterval = int(roundRobinInterval.Int64)
	}

	return &template, nil
}

// ListTemplates retrieves all peer templates
func (uc *PeerTemplateOperationsUseCase) ListTemplates(ctx context.Context) ([]*entities.PeerTemplate, error) {
	query := `
		SELECT
			pt.id,
			pt.template_name,
			pt.interface_id,
			COALESCE(wi.interface_name, '') AS interface_name,
			wi.interface_role,
			pt.tunnel_type,
			pt.server_networks,
			pt.peer_networks,
			pt.persistent_keepalive,
			pt.peer_type,
			pt.description,
			pt.created_by,
			pt.bypass_networks,
			pt.excluded_networks,
			pt.routing_policy,
			pt.round_robin_region,
			pt.round_robin_interval,
			pt.created_at,
			pt.updated_at
		FROM peer_templates pt
		LEFT JOIN wireguard_interfaces wi ON pt.interface_id = wi.id
		ORDER BY pt.created_at DESC
	`

	rows, err := uc.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := make([]*entities.PeerTemplate, 0)

	for rows.Next() {
		var template entities.PeerTemplate
		var serverNetworks pq.StringArray
		var peerNetworks pq.StringArray
		var bypassNetworks pq.StringArray
		var excludedNetworks pq.StringArray
		var interfaceRole, routingPolicy, roundRobinRegion sql.NullString
		var roundRobinInterval sql.NullInt64

		err := rows.Scan(
			&template.ID,
			&template.TemplateName,
			&template.InterfaceID,
			&template.InterfaceName,
			&interfaceRole,
			&template.TunnelType,
			&serverNetworks,
			&peerNetworks,
			&template.PersistentKeepalive,
			&template.PeerType,
			&template.Description,
			&template.CreatedBy,
			&bypassNetworks,
			&excludedNetworks,
			&routingPolicy,
			&roundRobinRegion,
			&roundRobinInterval,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.ServerNetworks = serverNetworks
		template.PeerNetworks = peerNetworks
		template.BypassNetworks = bypassNetworks
		template.ExcludedNetworks = excludedNetworks
		if interfaceRole.Valid {
			template.InterfaceRole = interfaceRole.String
		}
		if routingPolicy.Valid {
			template.RoutingPolicy = routingPolicy.String
		}
		if roundRobinRegion.Valid {
			template.RoundRobinRegion = roundRobinRegion.String
		}
		if roundRobinInterval.Valid {
			template.RoundRobinInterval = int(roundRobinInterval.Int64)
		}

		templates = append(templates, &template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return templates, nil
}

// ListTemplatesByInterface retrieves templates for a specific interface
func (uc *PeerTemplateOperationsUseCase) ListTemplatesByInterface(ctx context.Context, interfaceID int) ([]*entities.PeerTemplate, error) {
	query := `
		SELECT
			pt.id,
			pt.template_name,
			pt.interface_id,
			COALESCE(wi.interface_name, '') AS interface_name,
			wi.interface_role,
			pt.tunnel_type,
			pt.server_networks,
			pt.peer_networks,
			pt.persistent_keepalive,
			pt.peer_type,
			pt.description,
			pt.created_by,
			pt.bypass_networks,
			pt.excluded_networks,
			pt.routing_policy,
			pt.round_robin_region,
			pt.round_robin_interval,
			pt.created_at,
			pt.updated_at
		FROM peer_templates pt
		LEFT JOIN wireguard_interfaces wi ON pt.interface_id = wi.id
		WHERE pt.interface_id = $1
		ORDER BY pt.created_at DESC
	`

	rows, err := uc.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := make([]*entities.PeerTemplate, 0)

	for rows.Next() {
		var template entities.PeerTemplate
		var serverNetworks pq.StringArray
		var peerNetworks pq.StringArray
		var bypassNetworks pq.StringArray
		var excludedNetworks pq.StringArray
		var interfaceRole, routingPolicy, roundRobinRegion sql.NullString
		var roundRobinInterval sql.NullInt64

		err := rows.Scan(
			&template.ID,
			&template.TemplateName,
			&template.InterfaceID,
			&template.InterfaceName,
			&interfaceRole,
			&template.TunnelType,
			&serverNetworks,
			&peerNetworks,
			&template.PersistentKeepalive,
			&template.PeerType,
			&template.Description,
			&template.CreatedBy,
			&bypassNetworks,
			&excludedNetworks,
			&routingPolicy,
			&roundRobinRegion,
			&roundRobinInterval,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.ServerNetworks = serverNetworks
		template.PeerNetworks = peerNetworks
		template.BypassNetworks = bypassNetworks
		template.ExcludedNetworks = excludedNetworks
		if interfaceRole.Valid {
			template.InterfaceRole = interfaceRole.String
		}
		if routingPolicy.Valid {
			template.RoutingPolicy = routingPolicy.String
		}
		if roundRobinRegion.Valid {
			template.RoundRobinRegion = roundRobinRegion.String
		}
		if roundRobinInterval.Valid {
			template.RoundRobinInterval = int(roundRobinInterval.Int64)
		}

		templates = append(templates, &template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return templates, nil
}

// UpdateTemplate updates an existing peer template
func (uc *PeerTemplateOperationsUseCase) UpdateTemplate(ctx context.Context, id int, req *UpdateTemplateRequest) (*entities.PeerTemplate, error) {
	// First, get the existing template
	existing, err := uc.GetTemplate(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.TemplateName != nil {
		existing.TemplateName = *req.TemplateName
	}

	if req.TunnelType != nil {
		tunnelType := entities.TunnelType(*req.TunnelType)
		if err := entities.ValidateTunnelType(tunnelType); err != nil {
			return nil, err
		}
		existing.TunnelType = tunnelType
	}

	if req.ServerNetworks != nil {
		if err := existing.SetServerNetworks(req.ServerNetworks); err != nil {
			return nil, err
		}
	}

	if req.PeerNetworks != nil {
		if err := existing.SetPeerNetworks(req.PeerNetworks); err != nil {
			return nil, err
		}
	}

	if req.PersistentKeepalive != nil {
		if err := existing.SetKeepalive(*req.PersistentKeepalive); err != nil {
			return nil, err
		}
	}

	if req.PeerType != nil {
		existing.PeerType = *req.PeerType
	}

	if req.Description != nil {
		existing.SetDescription(*req.Description)
	}

	// Update overlay client specific fields
	if req.BypassNetworks != nil {
		if err := existing.SetBypassNetworks(req.BypassNetworks); err != nil {
			return nil, err
		}
	}

	if req.ExcludedNetworks != nil {
		if err := existing.SetExcludedNetworks(req.ExcludedNetworks); err != nil {
			return nil, err
		}
	}

	if req.RoutingPolicy != nil {
		if err := existing.SetRoutingPolicy(*req.RoutingPolicy); err != nil {
			return nil, err
		}
	}

	if req.RoundRobinRegion != nil || req.RoundRobinInterval != nil {
		region := existing.RoundRobinRegion
		interval := existing.RoundRobinInterval
		if req.RoundRobinRegion != nil {
			region = *req.RoundRobinRegion
		}
		if req.RoundRobinInterval != nil {
			interval = *req.RoundRobinInterval
		}
		if err := existing.SetRoundRobinConfig(region, interval); err != nil {
			return nil, err
		}
	}

	existing.UpdatedAt = time.Now().UTC()

	// Validate updated template
	if err := existing.Validate(); err != nil {
		return nil, err
	}

	// Prepare nullable fields for database
	var routingPolicy, roundRobinRegion *string
	var roundRobinInterval *int
	if existing.RoutingPolicy != "" {
		routingPolicy = &existing.RoutingPolicy
	}
	if existing.RoundRobinRegion != "" {
		roundRobinRegion = &existing.RoundRobinRegion
	}
	if existing.RoundRobinInterval > 0 {
		roundRobinInterval = &existing.RoundRobinInterval
	}

	// Update in database
	query := `
		UPDATE peer_templates
		SET
			template_name = $1,
			tunnel_type = $2,
			server_networks = $3,
			peer_networks = $4,
			persistent_keepalive = $5,
			peer_type = $6,
			description = $7,
			bypass_networks = $8,
			excluded_networks = $9,
			routing_policy = $10,
			round_robin_region = $11,
			round_robin_interval = $12,
			updated_at = $13
		WHERE id = $14
		RETURNING updated_at
	`

	err = uc.db.QueryRowContext(
		ctx,
		query,
		existing.TemplateName,
		existing.TunnelType,
		pq.Array(existing.ServerNetworks),
		pq.Array(existing.PeerNetworks),
		existing.PersistentKeepalive,
		existing.PeerType,
		existing.Description,
		pq.Array(existing.BypassNetworks),
		pq.Array(existing.ExcludedNetworks),
		routingPolicy,
		roundRobinRegion,
		roundRobinInterval,
		existing.UpdatedAt,
		id,
	).Scan(&existing.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	return existing, nil
}

// DeleteTemplate deletes a peer template
func (uc *PeerTemplateOperationsUseCase) DeleteTemplate(ctx context.Context, id int) error {
	query := `DELETE FROM peer_templates WHERE id = $1`

	result, err := uc.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete template: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("template not found: %d", id)
	}

	return nil
}
