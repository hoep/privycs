package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
	"github.com/lib/pq"
)

// PostgresOpenVPNOverlayExitTemplateRepository implements OpenVPNOverlayExitTemplateRepository using PostgreSQL
type PostgresOpenVPNOverlayExitTemplateRepository struct {
	db *sql.DB
}

// NewPostgresOpenVPNOverlayExitTemplateRepository creates a new PostgreSQL repository instance
func NewPostgresOpenVPNOverlayExitTemplateRepository(db *sql.DB) repositories.OpenVPNOverlayExitTemplateRepository {
	return &PostgresOpenVPNOverlayExitTemplateRepository{
		db: db,
	}
}

// Create creates a new OpenVPN overlay exit template
func (r *PostgresOpenVPNOverlayExitTemplateRepository) Create(
	ctx context.Context,
	template *entities.OpenVPNOverlayExitTemplate,
) error {
	if err := template.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO openvpn_overlay_exit_templates (
			provider_id, template_name, description,
			default_port, default_protocol,
			cipher, auth,
			preferred_countries, excluded_countries, preferred_region,
			default_weight, routing_mode,
			failover_enabled, failover_threshold, health_check_interval,
			namespace_prefix, veth_subnet_base,
			autostart, max_autostarted, autostart_regions,
			max_connections,
			created_at, updated_at, created_by
		) VALUES (
			$1, $2, $3,
			$4, $5,
			$6, $7,
			$8, $9, $10,
			$11, $12,
			$13, $14, $15,
			$16, $17,
			$18, $19, $20,
			$21,
			$22, $23, $24
		) RETURNING id`

	err := r.db.QueryRowContext(
		ctx, query,
		template.ProviderID, template.TemplateName, template.Description,
		template.DefaultPort, template.DefaultProtocol,
		template.Cipher, template.Auth,
		pq.Array(template.PreferredCountries), pq.Array(template.ExcludedCountries), template.PreferredRegion,
		template.DefaultWeight, template.RoutingMode,
		template.FailoverEnabled, template.FailoverThreshold, template.HealthCheckInterval,
		template.NamespacePrefix, template.VethSubnetBase,
		template.Autostart, template.MaxAutostarted, pq.Array(template.AutostartRegions),
		template.MaxConnections,
		template.CreatedAt, template.UpdatedAt, template.CreatedBy,
	).Scan(&template.ID)

	if err != nil {
		if pqErr, ok := err.(*pq.Error); ok {
			if pqErr.Code == "23505" { // unique_violation
				return fmt.Errorf("template with this name already exists for provider")
			}
			if pqErr.Code == "23503" { // foreign_key_violation
				return fmt.Errorf("provider not found")
			}
		}
		return fmt.Errorf("create template failed: %w", err)
	}

	return nil
}

// GetByID retrieves an OpenVPN overlay exit template by ID
func (r *PostgresOpenVPNOverlayExitTemplateRepository) GetByID(
	ctx context.Context,
	id int,
) (*entities.OpenVPNOverlayExitTemplate, error) {
	query := `
		SELECT id, provider_id, template_name, description,
			default_port, default_protocol,
			cipher, auth,
			preferred_countries, excluded_countries, preferred_region,
			default_weight, routing_mode,
			failover_enabled, failover_threshold, health_check_interval,
			namespace_prefix, veth_subnet_base,
			autostart, max_autostarted, autostart_regions,
			max_connections,
			created_at, updated_at, created_by
		FROM openvpn_overlay_exit_templates
		WHERE id = $1`

	return r.scanTemplate(r.db.QueryRowContext(ctx, query, id))
}

// GetByProviderID retrieves all templates for a specific provider
func (r *PostgresOpenVPNOverlayExitTemplateRepository) GetByProviderID(
	ctx context.Context,
	providerID int,
) ([]*entities.OpenVPNOverlayExitTemplate, error) {
	query := `
		SELECT id, provider_id, template_name, description,
			default_port, default_protocol,
			cipher, auth,
			preferred_countries, excluded_countries, preferred_region,
			default_weight, routing_mode,
			failover_enabled, failover_threshold, health_check_interval,
			namespace_prefix, veth_subnet_base,
			autostart, max_autostarted, autostart_regions,
			max_connections,
			created_at, updated_at, created_by
		FROM openvpn_overlay_exit_templates
		WHERE provider_id = $1
		ORDER BY template_name ASC`

	return r.queryTemplates(ctx, query, providerID)
}

// GetByName retrieves a template by name within a provider
func (r *PostgresOpenVPNOverlayExitTemplateRepository) GetByName(
	ctx context.Context,
	providerID int,
	name string,
) (*entities.OpenVPNOverlayExitTemplate, error) {
	query := `
		SELECT id, provider_id, template_name, description,
			default_port, default_protocol,
			cipher, auth,
			preferred_countries, excluded_countries, preferred_region,
			default_weight, routing_mode,
			failover_enabled, failover_threshold, health_check_interval,
			namespace_prefix, veth_subnet_base,
			autostart, max_autostarted, autostart_regions,
			max_connections,
			created_at, updated_at, created_by
		FROM openvpn_overlay_exit_templates
		WHERE provider_id = $1 AND template_name = $2`

	return r.scanTemplate(r.db.QueryRowContext(ctx, query, providerID, name))
}

// ListAll retrieves all exit templates
func (r *PostgresOpenVPNOverlayExitTemplateRepository) ListAll(
	ctx context.Context,
) ([]*entities.OpenVPNOverlayExitTemplate, error) {
	query := `
		SELECT id, provider_id, template_name, description,
			default_port, default_protocol,
			cipher, auth,
			preferred_countries, excluded_countries, preferred_region,
			default_weight, routing_mode,
			failover_enabled, failover_threshold, health_check_interval,
			namespace_prefix, veth_subnet_base,
			autostart, max_autostarted, autostart_regions,
			max_connections,
			created_at, updated_at, created_by
		FROM openvpn_overlay_exit_templates
		ORDER BY template_name ASC`

	return r.queryTemplates(ctx, query)
}

// Update updates an existing template
func (r *PostgresOpenVPNOverlayExitTemplateRepository) Update(
	ctx context.Context,
	template *entities.OpenVPNOverlayExitTemplate,
) error {
	if err := template.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE openvpn_overlay_exit_templates SET
			template_name = $2,
			description = $3,
			default_port = $4,
			default_protocol = $5,
			cipher = $6,
			auth = $7,
			preferred_countries = $8,
			excluded_countries = $9,
			preferred_region = $10,
			default_weight = $11,
			routing_mode = $12,
			failover_enabled = $13,
			failover_threshold = $14,
			health_check_interval = $15,
			namespace_prefix = $16,
			veth_subnet_base = $17,
			autostart = $18,
			max_autostarted = $19,
			autostart_regions = $20,
			max_connections = $21,
			updated_at = $22
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		template.ID,
		template.TemplateName, template.Description,
		template.DefaultPort, template.DefaultProtocol,
		template.Cipher, template.Auth,
		pq.Array(template.PreferredCountries), pq.Array(template.ExcludedCountries), template.PreferredRegion,
		template.DefaultWeight, template.RoutingMode,
		template.FailoverEnabled, template.FailoverThreshold, template.HealthCheckInterval,
		template.NamespacePrefix, template.VethSubnetBase,
		template.Autostart, template.MaxAutostarted, pq.Array(template.AutostartRegions),
		template.MaxConnections,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update template failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("template not found")
	}

	return nil
}

// Delete removes a template by ID
func (r *PostgresOpenVPNOverlayExitTemplateRepository) Delete(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		"DELETE FROM openvpn_overlay_exit_templates WHERE id = $1",
		id,
	)
	if err != nil {
		return fmt.Errorf("delete template failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("template not found")
	}

	return nil
}

// DeleteByProviderID removes all templates for a provider
func (r *PostgresOpenVPNOverlayExitTemplateRepository) DeleteByProviderID(
	ctx context.Context,
	providerID int,
) error {
	_, err := r.db.ExecContext(
		ctx,
		"DELETE FROM openvpn_overlay_exit_templates WHERE provider_id = $1",
		providerID,
	)
	if err != nil {
		return fmt.Errorf("delete templates by provider failed: %w", err)
	}

	return nil
}

// CountByProvider returns the number of templates for a provider
func (r *PostgresOpenVPNOverlayExitTemplateRepository) CountByProvider(
	ctx context.Context,
	providerID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		"SELECT COUNT(*) FROM openvpn_overlay_exit_templates WHERE provider_id = $1",
		providerID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count templates failed: %w", err)
	}

	return count, nil
}

// Exists checks if a template exists by ID
func (r *PostgresOpenVPNOverlayExitTemplateRepository) Exists(
	ctx context.Context,
	id int,
) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM openvpn_overlay_exit_templates WHERE id = $1)",
		id,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("exists check failed: %w", err)
	}

	return exists, nil
}

// ExistsByName checks if a template with the given name exists for a provider
func (r *PostgresOpenVPNOverlayExitTemplateRepository) ExistsByName(
	ctx context.Context,
	providerID int,
	name string,
) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(
		ctx,
		"SELECT EXISTS(SELECT 1 FROM openvpn_overlay_exit_templates WHERE provider_id = $1 AND template_name = $2)",
		providerID, name,
	).Scan(&exists)

	if err != nil {
		return false, fmt.Errorf("exists by name check failed: %w", err)
	}

	return exists, nil
}

// scanTemplate scans a single template from a row
func (r *PostgresOpenVPNOverlayExitTemplateRepository) scanTemplate(row *sql.Row) (*entities.OpenVPNOverlayExitTemplate, error) {
	template := &entities.OpenVPNOverlayExitTemplate{}
	var preferredCountries, excludedCountries, autostartRegions pq.StringArray

	err := row.Scan(
		&template.ID, &template.ProviderID, &template.TemplateName, &template.Description,
		&template.DefaultPort, &template.DefaultProtocol,
		&template.Cipher, &template.Auth,
		&preferredCountries, &excludedCountries, &template.PreferredRegion,
		&template.DefaultWeight, &template.RoutingMode,
		&template.FailoverEnabled, &template.FailoverThreshold, &template.HealthCheckInterval,
		&template.NamespacePrefix, &template.VethSubnetBase,
		&template.Autostart, &template.MaxAutostarted, &autostartRegions,
		&template.MaxConnections,
		&template.CreatedAt, &template.UpdatedAt, &template.CreatedBy,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("template not found")
	}
	if err != nil {
		return nil, fmt.Errorf("scan template failed: %w", err)
	}

	template.PreferredCountries = preferredCountries
	template.ExcludedCountries = excludedCountries
	template.AutostartRegions = autostartRegions

	return template, nil
}

// queryTemplates queries multiple templates
func (r *PostgresOpenVPNOverlayExitTemplateRepository) queryTemplates(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.OpenVPNOverlayExitTemplate, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query templates failed: %w", err)
	}
	defer rows.Close()

	var templates []*entities.OpenVPNOverlayExitTemplate
	for rows.Next() {
		template := &entities.OpenVPNOverlayExitTemplate{}
		var preferredCountries, excludedCountries, autostartRegions pq.StringArray

		err := rows.Scan(
			&template.ID, &template.ProviderID, &template.TemplateName, &template.Description,
			&template.DefaultPort, &template.DefaultProtocol,
			&template.Cipher, &template.Auth,
			&preferredCountries, &excludedCountries, &template.PreferredRegion,
			&template.DefaultWeight, &template.RoutingMode,
			&template.FailoverEnabled, &template.FailoverThreshold, &template.HealthCheckInterval,
			&template.NamespacePrefix, &template.VethSubnetBase,
			&template.Autostart, &template.MaxAutostarted, &autostartRegions,
			&template.MaxConnections,
			&template.CreatedAt, &template.UpdatedAt, &template.CreatedBy,
		)
		if err != nil {
			return nil, fmt.Errorf("scan template failed: %w", err)
		}

		template.PreferredCountries = preferredCountries
		template.ExcludedCountries = excludedCountries
		template.AutostartRegions = autostartRegions
		templates = append(templates, template)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return templates, nil
}
