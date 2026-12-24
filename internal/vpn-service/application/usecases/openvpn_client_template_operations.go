package usecases

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/lib/pq"
)

// OpenVPNClientTemplateOperationsUseCase handles CRUD operations for OpenVPN client templates
type OpenVPNClientTemplateOperationsUseCase struct {
	db *sql.DB
}

// NewOpenVPNClientTemplateOperationsUseCase creates a new OpenVPN client template operations use case
func NewOpenVPNClientTemplateOperationsUseCase(db *sql.DB) *OpenVPNClientTemplateOperationsUseCase {
	return &OpenVPNClientTemplateOperationsUseCase{
		db: db,
	}
}

// CreateOpenVPNClientTemplateRequest represents a request to create an OpenVPN client template
type CreateOpenVPNClientTemplateRequest struct {
	TemplateName     string   `json:"template_name"`
	InterfaceID      int      `json:"interface_id"`
	TunnelType       string   `json:"tunnel_type"`
	RedirectGateway  bool     `json:"redirect_gateway"`
	PushRoutes       []string `json:"push_routes"`
	IRoute           []string `json:"iroute"`
	BypassNetworks   []string `json:"bypass_networks"`
	ExcludedNetworks []string `json:"excluded_networks"`
	PushDNS          []string `json:"push_dns"`
	PushOptions      []string `json:"push_options"`
	ClientType       string   `json:"client_type"`
	KeepalivePing    int      `json:"keepalive_ping"`
	KeepaliveTimeout int      `json:"keepalive_timeout"`
	PushReset        bool     `json:"push_reset"`
	Description      string   `json:"description"`
	CreatedBy        string   `json:"created_by"`
	// VPN Provider Template Defaults (for overlay_providers interfaces)
	DefaultUsername string `json:"default_username,omitempty"`
	DefaultPassword string `json:"default_password,omitempty"`
}

// UpdateOpenVPNClientTemplateRequest represents a request to update an OpenVPN client template
type UpdateOpenVPNClientTemplateRequest struct {
	TemplateName     *string  `json:"template_name,omitempty"`
	TunnelType       *string  `json:"tunnel_type,omitempty"`
	RedirectGateway  *bool    `json:"redirect_gateway,omitempty"`
	PushRoutes       []string `json:"push_routes,omitempty"`
	IRoute           []string `json:"iroute,omitempty"`
	BypassNetworks   []string `json:"bypass_networks,omitempty"`
	ExcludedNetworks []string `json:"excluded_networks,omitempty"`
	PushDNS          []string `json:"push_dns,omitempty"`
	PushOptions      []string `json:"push_options,omitempty"`
	ClientType       *string  `json:"client_type,omitempty"`
	KeepalivePing    *int     `json:"keepalive_ping,omitempty"`
	KeepaliveTimeout *int     `json:"keepalive_timeout,omitempty"`
	PushReset        *bool    `json:"push_reset,omitempty"`
	Description      *string  `json:"description,omitempty"`
	// VPN Provider Template Defaults (for overlay_providers interfaces)
	DefaultUsername *string `json:"default_username,omitempty"`
	DefaultPassword *string `json:"default_password,omitempty"`
}

// CreateTemplate creates a new OpenVPN client template
func (uc *OpenVPNClientTemplateOperationsUseCase) CreateTemplate(ctx context.Context, req *CreateOpenVPNClientTemplateRequest) (*entities.OpenVPNClientTemplate, error) {
	// Set defaults
	tunnelType := entities.TunnelType(req.TunnelType)
	clientType := entities.OpenVPNClientType(req.ClientType)
	if clientType == "" {
		clientType = entities.ClientTypeStandard
	}

	// Create domain entity with validation
	template, err := entities.NewOpenVPNClientTemplate(
		req.TemplateName,
		req.InterfaceID,
		tunnelType,
		clientType,
	)
	if err != nil {
		return nil, fmt.Errorf("invalid template: %w", err)
	}

	// Set optional fields
	template.RedirectGateway = req.RedirectGateway
	template.PushReset = req.PushReset
	template.CreatedBy = req.CreatedBy
	template.SetDescription(req.Description)

	// Set VPN Provider defaults
	template.DefaultUsername = req.DefaultUsername
	template.DefaultPassword = req.DefaultPassword

	// Set keepalive if provided
	if req.KeepalivePing > 0 || req.KeepaliveTimeout > 0 {
		ping := req.KeepalivePing
		timeout := req.KeepaliveTimeout
		if ping == 0 {
			ping = 10
		}
		if timeout == 0 {
			timeout = 120
		}
		if err := template.SetKeepalive(ping, timeout); err != nil {
			return nil, err
		}
	}

	// Set routes with validation
	if len(req.PushRoutes) > 0 {
		if err := template.SetPushRoutes(req.PushRoutes); err != nil {
			return nil, err
		}
	}

	if len(req.IRoute) > 0 {
		if err := template.SetIRoute(req.IRoute); err != nil {
			return nil, err
		}
	}

	if len(req.BypassNetworks) > 0 {
		template.BypassNetworks = req.BypassNetworks
	}

	if err := entities.ValidateNetworks(req.ExcludedNetworks); err != nil {
		return nil, err
	}
	template.ExcludedNetworks = append([]string{}, req.ExcludedNetworks...)

	// Set DNS and options
	if len(req.PushDNS) > 0 {
		template.SetPushDNS(req.PushDNS)
	}

	if len(req.PushOptions) > 0 {
		template.SetPushOptions(req.PushOptions)
	}

	// Validate complete template
	if err := template.Validate(); err != nil {
		return nil, err
	}

	// Insert into database
	query := `
		INSERT INTO openvpn_client_templates (
			template_name,
			interface_id,
			tunnel_type,
			redirect_gateway,
			push_routes,
			iroute,
			bypass_networks,
			push_dns,
			push_options,
			client_type,
			keepalive_ping,
			keepalive_timeout,
			push_reset,
			description,
			created_by,
			default_username,
			default_password,
			created_at,
			updated_at,
			excluded_networks
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20)
		RETURNING id, created_at, updated_at
	`

	err = uc.db.QueryRowContext(
		ctx,
		query,
		template.TemplateName,
		template.InterfaceID,
		template.TunnelType,
		template.RedirectGateway,
		pq.Array(template.PushRoutes),
		pq.Array(template.IRoute),
		pq.Array(template.BypassNetworks),
		pq.Array(template.PushDNS),
		pq.Array(template.PushOptions),
		template.ClientType,
		template.KeepalivePing,
		template.KeepaliveTimeout,
		template.PushReset,
		template.Description,
		template.CreatedBy,
		template.DefaultUsername,
		template.DefaultPassword,
		template.CreatedAt,
		template.UpdatedAt,
		pq.Array(template.ExcludedNetworks),
	).Scan(&template.ID, &template.CreatedAt, &template.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create template: %w", err)
	}

	return template, nil
}

// GetTemplate retrieves an OpenVPN client template by ID
func (uc *OpenVPNClientTemplateOperationsUseCase) GetTemplate(ctx context.Context, id int) (*entities.OpenVPNClientTemplate, error) {
	query := `
		SELECT
			oct.id,
			oct.template_name,
			oct.interface_id,
			oi.interface_name,
			oi.interface_role,
			oct.tunnel_type,
			oct.redirect_gateway,
			oct.push_routes,
			oct.iroute,
			oct.bypass_networks,
			oct.excluded_networks,
			oct.push_dns,
			oct.push_options,
			oct.client_type,
			oct.keepalive_ping,
			oct.keepalive_timeout,
			oct.push_reset,
			oct.description,
			oct.created_by,
			oct.default_username,
			oct.default_password,
			oct.created_at,
			oct.updated_at
		FROM openvpn_client_templates oct
		LEFT JOIN openvpn_interfaces oi ON oct.interface_id = oi.id
		WHERE oct.id = $1
	`

	var template entities.OpenVPNClientTemplate
	var pushRoutes, iroute, bypassNetworks, excludedNetworks, pushDNS, pushOptions pq.StringArray
	var interfaceName, interfaceRole, defaultUsername, defaultPassword sql.NullString

	err := uc.db.QueryRowContext(ctx, query, id).Scan(
		&template.ID,
		&template.TemplateName,
		&template.InterfaceID,
		&interfaceName,
		&interfaceRole,
		&template.TunnelType,
		&template.RedirectGateway,
		&pushRoutes,
		&iroute,
		&bypassNetworks,
		&excludedNetworks,
		&pushDNS,
		&pushOptions,
		&template.ClientType,
		&template.KeepalivePing,
		&template.KeepaliveTimeout,
		&template.PushReset,
		&template.Description,
		&template.CreatedBy,
		&defaultUsername,
		&defaultPassword,
		&template.CreatedAt,
		&template.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found: %d", id)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	template.PushRoutes = pushRoutes
	template.IRoute = iroute
	template.BypassNetworks = bypassNetworks
	template.ExcludedNetworks = excludedNetworks
	template.PushDNS = pushDNS
	template.PushOptions = pushOptions
	if interfaceName.Valid {
		template.InterfaceName = interfaceName.String
	}
	if interfaceRole.Valid {
		template.InterfaceRole = interfaceRole.String
	}
	if defaultUsername.Valid {
		template.DefaultUsername = defaultUsername.String
	}
	if defaultPassword.Valid {
		template.DefaultPassword = defaultPassword.String
	}

	return &template, nil
}

// ListTemplates retrieves all OpenVPN client templates
func (uc *OpenVPNClientTemplateOperationsUseCase) ListTemplates(ctx context.Context) ([]*entities.OpenVPNClientTemplate, error) {
	query := `
		SELECT
			oct.id,
			oct.template_name,
			oct.interface_id,
			oi.interface_name,
			oi.interface_role,
			oct.tunnel_type,
			oct.redirect_gateway,
			oct.push_routes,
			oct.iroute,
			oct.bypass_networks,
			oct.excluded_networks,
			oct.push_dns,
			oct.push_options,
			oct.client_type,
			oct.keepalive_ping,
			oct.keepalive_timeout,
			oct.push_reset,
			oct.description,
			oct.created_by,
			oct.default_username,
			oct.default_password,
			oct.created_at,
			oct.updated_at
		FROM openvpn_client_templates oct
		LEFT JOIN openvpn_interfaces oi ON oct.interface_id = oi.id
		ORDER BY oct.created_at DESC
	`

	rows, err := uc.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := make([]*entities.OpenVPNClientTemplate, 0)

	for rows.Next() {
		var template entities.OpenVPNClientTemplate
		var pushRoutes, iroute, bypassNetworks, excludedNetworks, pushDNS, pushOptions pq.StringArray
		var interfaceName, interfaceRole, defaultUsername, defaultPassword sql.NullString

		err := rows.Scan(
			&template.ID,
			&template.TemplateName,
			&template.InterfaceID,
			&interfaceName,
			&interfaceRole,
			&template.TunnelType,
			&template.RedirectGateway,
			&pushRoutes,
			&iroute,
			&bypassNetworks,
			&excludedNetworks,
			&pushDNS,
			&pushOptions,
			&template.ClientType,
			&template.KeepalivePing,
			&template.KeepaliveTimeout,
			&template.PushReset,
			&template.Description,
			&template.CreatedBy,
			&defaultUsername,
			&defaultPassword,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.PushRoutes = pushRoutes
		template.IRoute = iroute
		template.BypassNetworks = bypassNetworks
		template.ExcludedNetworks = excludedNetworks
		template.PushDNS = pushDNS
		template.PushOptions = pushOptions
		if interfaceName.Valid {
			template.InterfaceName = interfaceName.String
		}
		if interfaceRole.Valid {
			template.InterfaceRole = interfaceRole.String
		}
		if defaultUsername.Valid {
			template.DefaultUsername = defaultUsername.String
		}
		if defaultPassword.Valid {
			template.DefaultPassword = defaultPassword.String
		}

		templates = append(templates, &template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return templates, nil
}

// ListTemplatesByInterface retrieves templates for a specific OpenVPN interface
func (uc *OpenVPNClientTemplateOperationsUseCase) ListTemplatesByInterface(ctx context.Context, interfaceID int) ([]*entities.OpenVPNClientTemplate, error) {
	query := `
		SELECT
			oct.id,
			oct.template_name,
			oct.interface_id,
			oi.interface_name,
			oi.interface_role,
			oct.tunnel_type,
			oct.redirect_gateway,
			oct.push_routes,
			oct.iroute,
			oct.bypass_networks,
			oct.excluded_networks,
			oct.push_dns,
			oct.push_options,
			oct.client_type,
			oct.keepalive_ping,
			oct.keepalive_timeout,
			oct.push_reset,
			oct.description,
			oct.created_by,
			oct.default_username,
			oct.default_password,
			oct.created_at,
			oct.updated_at
		FROM openvpn_client_templates oct
		LEFT JOIN openvpn_interfaces oi ON oct.interface_id = oi.id
		WHERE oct.interface_id = $1
		ORDER BY oct.created_at DESC
	`

	rows, err := uc.db.QueryContext(ctx, query, interfaceID)
	if err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}
	defer rows.Close()

	templates := make([]*entities.OpenVPNClientTemplate, 0)

	for rows.Next() {
		var template entities.OpenVPNClientTemplate
		var pushRoutes, iroute, bypassNetworks, excludedNetworks, pushDNS, pushOptions pq.StringArray
		var interfaceName, interfaceRole, defaultUsername, defaultPassword sql.NullString

		err := rows.Scan(
			&template.ID,
			&template.TemplateName,
			&template.InterfaceID,
			&interfaceName,
			&interfaceRole,
			&template.TunnelType,
			&template.RedirectGateway,
			&pushRoutes,
			&iroute,
			&bypassNetworks,
			&excludedNetworks,
			&pushDNS,
			&pushOptions,
			&template.ClientType,
			&template.KeepalivePing,
			&template.KeepaliveTimeout,
			&template.PushReset,
			&template.Description,
			&template.CreatedBy,
			&defaultUsername,
			&defaultPassword,
			&template.CreatedAt,
			&template.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}

		template.PushRoutes = pushRoutes
		template.IRoute = iroute
		template.BypassNetworks = bypassNetworks
		template.ExcludedNetworks = excludedNetworks
		template.PushDNS = pushDNS
		template.PushOptions = pushOptions
		if interfaceName.Valid {
			template.InterfaceName = interfaceName.String
		}
		if interfaceRole.Valid {
			template.InterfaceRole = interfaceRole.String
		}
		if defaultUsername.Valid {
			template.DefaultUsername = defaultUsername.String
		}
		if defaultPassword.Valid {
			template.DefaultPassword = defaultPassword.String
		}

		templates = append(templates, &template)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to list templates: %w", err)
	}

	return templates, nil
}

// UpdateTemplate updates an existing OpenVPN client template
func (uc *OpenVPNClientTemplateOperationsUseCase) UpdateTemplate(ctx context.Context, id int, req *UpdateOpenVPNClientTemplateRequest) (*entities.OpenVPNClientTemplate, error) {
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

	if req.RedirectGateway != nil {
		existing.RedirectGateway = *req.RedirectGateway
	}

	if req.PushRoutes != nil {
		if err := existing.SetPushRoutes(req.PushRoutes); err != nil {
			return nil, err
		}
	}

	if req.IRoute != nil {
		if err := existing.SetIRoute(req.IRoute); err != nil {
			return nil, err
		}
	}

	if req.BypassNetworks != nil {
		existing.BypassNetworks = req.BypassNetworks
	}

	if req.ExcludedNetworks != nil {
		if err := entities.ValidateNetworks(req.ExcludedNetworks); err != nil {
			return nil, err
		}
		existing.ExcludedNetworks = req.ExcludedNetworks
	}

	if req.PushDNS != nil {
		existing.SetPushDNS(req.PushDNS)
	}

	if req.PushOptions != nil {
		existing.SetPushOptions(req.PushOptions)
	}

	if req.ClientType != nil {
		clientType := entities.OpenVPNClientType(*req.ClientType)
		if err := entities.ValidateOpenVPNClientType(clientType); err != nil {
			return nil, err
		}
		existing.ClientType = clientType
	}

	if req.KeepalivePing != nil || req.KeepaliveTimeout != nil {
		ping := existing.KeepalivePing
		timeout := existing.KeepaliveTimeout
		if req.KeepalivePing != nil {
			ping = *req.KeepalivePing
		}
		if req.KeepaliveTimeout != nil {
			timeout = *req.KeepaliveTimeout
		}
		if err := existing.SetKeepalive(ping, timeout); err != nil {
			return nil, err
		}
	}

	if req.PushReset != nil {
		existing.PushReset = *req.PushReset
	}

	if req.Description != nil {
		existing.SetDescription(*req.Description)
	}

	// Update VPN Provider defaults
	if req.DefaultUsername != nil {
		existing.DefaultUsername = *req.DefaultUsername
	}
	// The password is write-only: an empty value keeps the stored one (the
	// form never receives it). Clearing the username clears both.
	if req.DefaultPassword != nil && *req.DefaultPassword != "" {
		existing.DefaultPassword = *req.DefaultPassword
	}
	if req.DefaultUsername != nil && *req.DefaultUsername == "" {
		existing.DefaultPassword = ""
	}

	existing.UpdatedAt = time.Now().UTC()

	// Validate updated template
	if err := existing.Validate(); err != nil {
		return nil, err
	}

	// Update in database
	query := `
		UPDATE openvpn_client_templates
		SET
			template_name = $1,
			tunnel_type = $2,
			redirect_gateway = $3,
			push_routes = $4,
			iroute = $5,
			bypass_networks = $6,
			push_dns = $7,
			push_options = $8,
			client_type = $9,
			keepalive_ping = $10,
			keepalive_timeout = $11,
			push_reset = $12,
			description = $13,
			default_username = $14,
			default_password = $15,
			updated_at = $16,
			excluded_networks = $18
		WHERE id = $17
		RETURNING updated_at
	`

	err = uc.db.QueryRowContext(
		ctx,
		query,
		existing.TemplateName,
		existing.TunnelType,
		existing.RedirectGateway,
		pq.Array(existing.PushRoutes),
		pq.Array(existing.IRoute),
		pq.Array(existing.BypassNetworks),
		pq.Array(existing.PushDNS),
		pq.Array(existing.PushOptions),
		existing.ClientType,
		existing.KeepalivePing,
		existing.KeepaliveTimeout,
		existing.PushReset,
		existing.Description,
		existing.DefaultUsername,
		existing.DefaultPassword,
		existing.UpdatedAt,
		id,
		pq.Array(existing.ExcludedNetworks),
	).Scan(&existing.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to update template: %w", err)
	}

	return existing, nil
}

// DeleteTemplate deletes an OpenVPN client template
func (uc *OpenVPNClientTemplateOperationsUseCase) DeleteTemplate(ctx context.Context, id int) error {
	query := `DELETE FROM openvpn_client_templates WHERE id = $1`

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

// GenerateCCDConfigFromTemplate generates CCD configuration content from a template
func (uc *OpenVPNClientTemplateOperationsUseCase) GenerateCCDConfigFromTemplate(ctx context.Context, templateID int) (string, error) {
	template, err := uc.GetTemplate(ctx, templateID)
	if err != nil {
		return "", err
	}

	return template.GenerateCCDConfig(), nil
}
