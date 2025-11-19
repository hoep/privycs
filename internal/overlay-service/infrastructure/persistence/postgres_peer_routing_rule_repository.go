package persistence

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/overlay-service/domain/entities"
	"github.com/hoep/privycs/internal/overlay-service/domain/repositories"
)

// PostgresPeerRoutingRuleRepository implements PeerRoutingRuleRepository using PostgreSQL
type PostgresPeerRoutingRuleRepository struct {
	db *sql.DB
}

// NewPostgresPeerRoutingRuleRepository creates a new PostgreSQL repository instance
func NewPostgresPeerRoutingRuleRepository(db *sql.DB) repositories.PeerRoutingRuleRepository {
	return &PostgresPeerRoutingRuleRepository{
		db: db,
	}
}

// Create creates a new peer routing rule
func (r *PostgresPeerRoutingRuleRepository) Create(
	ctx context.Context,
	rule *entities.PeerRoutingRule,
) error {
	if err := rule.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		INSERT INTO peer_routing_rules (
			server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id`

	err := r.db.QueryRowContext(
		ctx, query,
		rule.ServerInterfaceID, rule.PeerCountryCode, rule.PeerID,
		rule.RoutingInterfaceID, rule.Priority, rule.Enabled,
		rule.CreatedBy, rule.CreatedAt, rule.UpdatedAt,
	).Scan(&rule.ID)

	if err != nil {
		return fmt.Errorf("create routing rule failed: %w", err)
	}

	return nil
}

// GetByID retrieves a routing rule by ID
func (r *PostgresPeerRoutingRuleRepository) GetByID(
	ctx context.Context,
	id int,
) (*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE id = $1`

	rule := &entities.PeerRoutingRule{}
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&rule.ID, &rule.ServerInterfaceID,
		&rule.PeerCountryCode, &rule.PeerID,
		&rule.RoutingInterfaceID, &rule.Priority, &rule.Enabled,
		&rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("routing rule not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get routing rule failed: %w", err)
	}

	return rule, nil
}

// GetByInterface retrieves all routing rules for an interface
func (r *PostgresPeerRoutingRuleRepository) GetByInterface(
	ctx context.Context,
	interfaceID int,
) ([]*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		ORDER BY priority ASC, created_at DESC`

	return r.queryRules(ctx, query, interfaceID)
}

// GetByInterfaceAndCountry retrieves rule for specific country
func (r *PostgresPeerRoutingRuleRepository) GetByInterfaceAndCountry(
	ctx context.Context,
	interfaceID int,
	countryCode string,
) (*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		  AND peer_country_code = $2
		LIMIT 1`

	rule := &entities.PeerRoutingRule{}
	err := r.db.QueryRowContext(ctx, query, interfaceID, countryCode).Scan(
		&rule.ID, &rule.ServerInterfaceID,
		&rule.PeerCountryCode, &rule.PeerID,
		&rule.RoutingInterfaceID, &rule.Priority, &rule.Enabled,
		&rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("routing rule not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get routing rule failed: %w", err)
	}

	return rule, nil
}

// GetByInterfaceAndPeer retrieves rule for specific peer
func (r *PostgresPeerRoutingRuleRepository) GetByInterfaceAndPeer(
	ctx context.Context,
	interfaceID int,
	peerID int,
) (*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		  AND peer_id = $2
		LIMIT 1`

	rule := &entities.PeerRoutingRule{}
	err := r.db.QueryRowContext(ctx, query, interfaceID, peerID).Scan(
		&rule.ID, &rule.ServerInterfaceID,
		&rule.PeerCountryCode, &rule.PeerID,
		&rule.RoutingInterfaceID, &rule.Priority, &rule.Enabled,
		&rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, fmt.Errorf("routing rule not found")
	}
	if err != nil {
		return nil, fmt.Errorf("get routing rule failed: %w", err)
	}

	return rule, nil
}

// GetActiveByCountry retrieves active routing rule for country
func (r *PostgresPeerRoutingRuleRepository) GetActiveByCountry(
	ctx context.Context,
	interfaceID int,
	countryCode string,
) (*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		  AND peer_country_code = $2
		  AND enabled = true
		ORDER BY priority ASC
		LIMIT 1`

	rule := &entities.PeerRoutingRule{}
	err := r.db.QueryRowContext(ctx, query, interfaceID, countryCode).Scan(
		&rule.ID, &rule.ServerInterfaceID,
		&rule.PeerCountryCode, &rule.PeerID,
		&rule.RoutingInterfaceID, &rule.Priority, &rule.Enabled,
		&rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active routing rule failed: %w", err)
	}

	return rule, nil
}

// GetActiveByPeer retrieves active routing rule for specific peer
func (r *PostgresPeerRoutingRuleRepository) GetActiveByPeer(
	ctx context.Context,
	interfaceID int,
	peerID int,
) (*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		  AND peer_id = $2
		  AND enabled = true
		ORDER BY priority ASC
		LIMIT 1`

	rule := &entities.PeerRoutingRule{}
	err := r.db.QueryRowContext(ctx, query, interfaceID, peerID).Scan(
		&rule.ID, &rule.ServerInterfaceID,
		&rule.PeerCountryCode, &rule.PeerID,
		&rule.RoutingInterfaceID, &rule.Priority, &rule.Enabled,
		&rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get active routing rule failed: %w", err)
	}

	return rule, nil
}

// Update updates an existing routing rule
func (r *PostgresPeerRoutingRuleRepository) Update(
	ctx context.Context,
	rule *entities.PeerRoutingRule,
) error {
	if err := rule.Validate(); err != nil {
		return fmt.Errorf("validation failed: %w", err)
	}

	query := `
		UPDATE peer_routing_rules SET
			peer_country_code = $2,
			peer_id = $3,
			routing_interface_id = $4,
			priority = $5,
			enabled = $6,
			updated_at = $7
		WHERE id = $1`

	result, err := r.db.ExecContext(
		ctx, query,
		rule.ID, rule.PeerCountryCode, rule.PeerID,
		rule.RoutingInterfaceID, rule.Priority, rule.Enabled,
		time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update routing rule failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("routing rule not found")
	}

	return nil
}

// UpdatePriority updates rule priority
func (r *PostgresPeerRoutingRuleRepository) UpdatePriority(
	ctx context.Context,
	id int,
	priority int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE peer_routing_rules SET priority = $2, updated_at = $3 WHERE id = $1`,
		id, priority, time.Now(),
	)

	if err != nil {
		return fmt.Errorf("update priority failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("routing rule not found")
	}

	return nil
}

// Enable enables a routing rule
func (r *PostgresPeerRoutingRuleRepository) Enable(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE peer_routing_rules SET enabled = true, updated_at = $2 WHERE id = $1`,
		id, time.Now(),
	)

	if err != nil {
		return fmt.Errorf("enable routing rule failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("routing rule not found")
	}

	return nil
}

// Disable disables a routing rule
func (r *PostgresPeerRoutingRuleRepository) Disable(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`UPDATE peer_routing_rules SET enabled = false, updated_at = $2 WHERE id = $1`,
		id, time.Now(),
	)

	if err != nil {
		return fmt.Errorf("disable routing rule failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("routing rule not found")
	}

	return nil
}

// Delete deletes a routing rule
func (r *PostgresPeerRoutingRuleRepository) Delete(
	ctx context.Context,
	id int,
) error {
	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM peer_routing_rules WHERE id = $1`,
		id,
	)

	if err != nil {
		return fmt.Errorf("delete routing rule failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get rows affected failed: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("routing rule not found")
	}

	return nil
}

// DeleteByInterfaceAndType deletes rules by interface and type
func (r *PostgresPeerRoutingRuleRepository) DeleteByInterfaceAndType(
	ctx context.Context,
	interfaceID int,
	ruleType string,
) (int, error) {
	var query string

	if ruleType == "country" {
		query = `DELETE FROM peer_routing_rules WHERE server_interface_id = $1 AND peer_country_code IS NOT NULL`
	} else if ruleType == "peer" {
		query = `DELETE FROM peer_routing_rules WHERE server_interface_id = $1 AND peer_id IS NOT NULL`
	} else {
		return 0, fmt.Errorf("invalid rule_type: %s", ruleType)
	}

	result, err := r.db.ExecContext(ctx, query, interfaceID)
	if err != nil {
		return 0, fmt.Errorf("delete routing rules failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("get rows affected failed: %w", err)
	}

	return int(rowsAffected), nil
}

// DeleteByInterface deletes all rules for an interface
func (r *PostgresPeerRoutingRuleRepository) DeleteByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	result, err := r.db.ExecContext(
		ctx,
		`DELETE FROM peer_routing_rules WHERE server_interface_id = $1`,
		interfaceID,
	)

	if err != nil {
		return 0, fmt.Errorf("delete routing rules failed: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("get rows affected failed: %w", err)
	}

	return int(rowsAffected), nil
}

// CountByInterface counts routing rules for an interface
func (r *PostgresPeerRoutingRuleRepository) CountByInterface(
	ctx context.Context,
	interfaceID int,
) (int, error) {
	var count int
	err := r.db.QueryRowContext(
		ctx,
		`SELECT COUNT(*) FROM peer_routing_rules WHERE server_interface_id = $1`,
		interfaceID,
	).Scan(&count)

	if err != nil {
		return 0, fmt.Errorf("count routing rules failed: %w", err)
	}

	return count, nil
}

// ListGeoRules retrieves all geo-based rules for an interface
func (r *PostgresPeerRoutingRuleRepository) ListGeoRules(
	ctx context.Context,
	interfaceID int,
) ([]*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		  AND peer_country_code IS NOT NULL
		ORDER BY priority ASC, created_at DESC`

	return r.queryRules(ctx, query, interfaceID)
}

// ListPeerRules retrieves all peer-specific rules for an interface
func (r *PostgresPeerRoutingRuleRepository) ListPeerRules(
	ctx context.Context,
	interfaceID int,
) ([]*entities.PeerRoutingRule, error) {
	query := `
		SELECT id, server_interface_id, peer_country_code, peer_id,
			routing_interface_id, priority, enabled,
			created_by, created_at, updated_at
		FROM peer_routing_rules
		WHERE server_interface_id = $1
		  AND peer_id IS NOT NULL
		ORDER BY priority ASC, created_at DESC`

	return r.queryRules(ctx, query, interfaceID)
}

// queryRules is a helper method to query multiple routing rules
func (r *PostgresPeerRoutingRuleRepository) queryRules(
	ctx context.Context,
	query string,
	args ...interface{},
) ([]*entities.PeerRoutingRule, error) {
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query routing rules failed: %w", err)
	}
	defer rows.Close()

	rules := []*entities.PeerRoutingRule{}
	for rows.Next() {
		rule := &entities.PeerRoutingRule{}
		err := rows.Scan(
			&rule.ID, &rule.ServerInterfaceID,
			&rule.PeerCountryCode, &rule.PeerID,
			&rule.RoutingInterfaceID, &rule.Priority, &rule.Enabled,
			&rule.CreatedBy, &rule.CreatedAt, &rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan routing rule failed: %w", err)
		}

		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration failed: %w", err)
	}

	return rules, nil
}
