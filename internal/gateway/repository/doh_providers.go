package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// DohProvidersRepository handles CRUD for the doh_providers table
type DohProvidersRepository struct {
	db *sql.DB
}

// NewDohProvidersRepository creates a new DoH providers repository
func NewDohProvidersRepository(db *sql.DB) *DohProvidersRepository {
	return &DohProvidersRepository{db: db}
}

// DohProvider represents a DoH provider entry
type DohProvider struct {
	ID           int       `json:"id"`
	ProviderName string    `json:"provider_name"`
	IPOrCIDR     string    `json:"ip_or_cidr"`
	Protocol     string    `json:"protocol"`
	Port         int       `json:"port"`
	Description  string    `json:"description"`
	Category     string    `json:"category"`
	Enabled      bool      `json:"enabled"`
	IsBuiltin    bool      `json:"is_builtin"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// ListDohProviders returns all DoH providers
func (r *DohProvidersRepository) ListDohProviders(ctx context.Context) ([]DohProvider, error) {
	query := `
		SELECT id, provider_name, ip_or_cidr, protocol, port,
		       COALESCE(description, ''), category, enabled, is_builtin,
		       created_at, updated_at
		FROM doh_providers
		ORDER BY category, provider_name, ip_or_cidr
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list doh providers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var providers []DohProvider
	for rows.Next() {
		var p DohProvider
		if err := rows.Scan(
			&p.ID, &p.ProviderName, &p.IPOrCIDR, &p.Protocol, &p.Port,
			&p.Description, &p.Category, &p.Enabled, &p.IsBuiltin,
			&p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan doh provider: %w", err)
		}
		providers = append(providers, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating doh providers: %w", err)
	}

	return providers, nil
}

// ListEnabledDohProviders returns only enabled DoH provider IP/CIDRs (for sync payload)
func (r *DohProvidersRepository) ListEnabledDohProviders(ctx context.Context) ([]string, error) {
	query := `
		SELECT ip_or_cidr
		FROM doh_providers
		WHERE enabled = true
		ORDER BY category, provider_name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to list enabled doh providers: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	var ips []string
	for rows.Next() {
		var ip string
		if err := rows.Scan(&ip); err != nil {
			return nil, fmt.Errorf("failed to scan doh provider ip: %w", err)
		}
		ips = append(ips, ip)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating enabled doh providers: %w", err)
	}

	return ips, nil
}

// CreateDohProvider adds a custom DoH provider entry
func (r *DohProvidersRepository) CreateDohProvider(ctx context.Context, p *DohProvider) (*DohProvider, error) {
	query := `
		INSERT INTO doh_providers (provider_name, ip_or_cidr, protocol, port, description, category, enabled, is_builtin)
		VALUES ($1, $2, $3, $4, $5, $6, $7, false)
		RETURNING id, provider_name, ip_or_cidr, protocol, port,
		          COALESCE(description, ''), category, enabled, is_builtin, created_at, updated_at
	`

	protocol := p.Protocol
	if protocol == "" {
		protocol = "both"
	}
	port := p.Port
	if port == 0 {
		port = 443
	}
	category := p.Category
	if category == "" {
		category = "custom"
	}

	var result DohProvider
	err := r.db.QueryRowContext(ctx, query,
		p.ProviderName, p.IPOrCIDR, protocol, port, p.Description, category, p.Enabled,
	).Scan(
		&result.ID, &result.ProviderName, &result.IPOrCIDR, &result.Protocol, &result.Port,
		&result.Description, &result.Category, &result.Enabled, &result.IsBuiltin,
		&result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create doh provider: %w", err)
	}

	return &result, nil
}

// UpdateDohProvider updates an existing DoH provider (enable/disable, fields).
// Uses NULLIF/COALESCE to only overwrite fields that are non-empty in the request,
// preserving existing values when the caller only sends partial updates (e.g. just {enabled: false}).
func (r *DohProvidersRepository) UpdateDohProvider(ctx context.Context, id int, p *DohProvider) (*DohProvider, error) {
	query := `
		UPDATE doh_providers
		SET provider_name = COALESCE(NULLIF($2, ''), provider_name),
		    ip_or_cidr    = COALESCE(NULLIF($3, ''), ip_or_cidr),
		    protocol      = COALESCE(NULLIF($4, ''), protocol),
		    port          = CASE WHEN $5 = 0 THEN port ELSE $5 END,
		    description   = COALESCE(NULLIF($6, ''), description),
		    category      = COALESCE(NULLIF($7, ''), category),
		    enabled       = $8,
		    updated_at    = NOW()
		WHERE id = $1
		RETURNING id, provider_name, ip_or_cidr, protocol, port,
		          COALESCE(description, ''), category, enabled, is_builtin, created_at, updated_at
	`

	var result DohProvider
	err := r.db.QueryRowContext(ctx, query,
		id, p.ProviderName, p.IPOrCIDR, p.Protocol, p.Port, p.Description, p.Category, p.Enabled,
	).Scan(
		&result.ID, &result.ProviderName, &result.IPOrCIDR, &result.Protocol, &result.Port,
		&result.Description, &result.Category, &result.Enabled, &result.IsBuiltin,
		&result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("doh provider %d not found", id)
		}
		return nil, fmt.Errorf("failed to update doh provider: %w", err)
	}

	return &result, nil
}

// DeleteDohProvider removes a custom (non-builtin) DoH provider
func (r *DohProvidersRepository) DeleteDohProvider(ctx context.Context, id int) error {
	query := `DELETE FROM doh_providers WHERE id = $1 AND is_builtin = false`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete doh provider: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("doh provider %d not found or is a builtin provider (cannot delete builtins)", id)
	}

	return nil
}

// ResetDohProviders removes all custom entries and re-enables all builtins
func (r *DohProvidersRepository) ResetDohProviders(ctx context.Context) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if err := tx.Rollback(); err != nil && err != sql.ErrTxDone {
			logger.Warning("Failed to rollback transaction: %v", err)
		}
	}()

	// Delete custom entries
	if _, err := tx.ExecContext(ctx, `DELETE FROM doh_providers WHERE is_builtin = false`); err != nil {
		return fmt.Errorf("failed to delete custom providers: %w", err)
	}

	// Re-enable all builtins
	if _, err := tx.ExecContext(ctx, `UPDATE doh_providers SET enabled = true, updated_at = NOW() WHERE is_builtin = true`); err != nil {
		return fmt.Errorf("failed to re-enable builtin providers: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit reset: %w", err)
	}

	return nil
}
