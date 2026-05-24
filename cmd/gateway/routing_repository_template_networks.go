package main

// Multi-network junction repo functions for route_templates (v0.9.0.11).
//
// The junction table route_template_networks (template_id, network_id) lets
// a single template expand to N kernel routes per agent assignment via the
// agent_routes_expanded view. These helpers wrap the writes that keep the
// junction in sync with the API payload.

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/hoep/privycs/pkg/logger"
)

// GetTemplateNetworkIDs returns the network IDs currently associated with
// the template via the junction table. Empty slice if none.
func (r *RoutingRepository) GetTemplateNetworkIDs(ctx context.Context, templateID uuid.UUID) ([]uuid.UUID, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}
	rows, err := db.QueryContext(ctx,
		`SELECT network_id FROM route_template_networks WHERE template_id = $1 ORDER BY network_id`,
		templateID,
	)
	if err != nil {
		return nil, fmt.Errorf("query template networks: %w", err)
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()
	out := make([]uuid.UUID, 0)
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan: %w", err)
		}
		out = append(out, id)
	}
	return out, rows.Err()
}

// SetTemplateNetworkIDs replaces the junction-row set for the template with
// the supplied list. Atomic via transaction: DELETE all then INSERT desired.
// Passing nil or an empty list clears the junction (template falls back to
// the legacy Path B in the view).
func (r *RoutingRepository) SetTemplateNetworkIDs(ctx context.Context, templateID uuid.UUID, networkIDs []uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // no-op if already committed

	if _, err := tx.ExecContext(ctx,
		`DELETE FROM route_template_networks WHERE template_id = $1`, templateID,
	); err != nil {
		return fmt.Errorf("clear junction: %w", err)
	}
	for _, nid := range networkIDs {
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO route_template_networks (template_id, network_id) VALUES ($1, $2)
			 ON CONFLICT (template_id, network_id) DO NOTHING`,
			templateID, nid,
		); err != nil {
			return fmt.Errorf("insert junction (network=%s): %w", nid, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	logger.Info("[RoutingRepository] Template %s networks set to %d entries", templateID, len(networkIDs))
	return nil
}
