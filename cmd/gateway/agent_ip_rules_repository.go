package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT IP RULES REPOSITORY (v0.9.0.12)
// ============================================================================
//
// CRUD for per-agent Linux `ip rule` (Policy Routing) entries. The data model
// is intentionally agent-scoped (no template/assignment indirection like
// route_templates) because fwmark IDs, priority slots, and routing tables are
// machine-local.
//
// Table:   agent_ip_rules            (migrations/003_agent_ip_rules.up.sql)
// API:     cmd/gateway/agent_ip_rules_api.go
// Sync:    cmd/gateway/websocket_ip_rules_sync.go
// Apply:   cmd/agent/ip_rules_sync_handler.go
//
// ============================================================================

// AgentIPRuleAction enumerates the actions a Linux ip rule can take.
type AgentIPRuleAction string

const (
	AgentIPRuleActionLookup      AgentIPRuleAction = "lookup"
	AgentIPRuleActionBlackhole   AgentIPRuleAction = "blackhole"
	AgentIPRuleActionUnreachable AgentIPRuleAction = "unreachable"
	AgentIPRuleActionProhibit    AgentIPRuleAction = "prohibit"
)

// IsValidIPRuleAction reports whether s is one of the four allowed actions.
// Called from the API handler to fail fast on bad input.
func IsValidIPRuleAction(s string) bool {
	switch AgentIPRuleAction(s) {
	case AgentIPRuleActionLookup,
		AgentIPRuleActionBlackhole,
		AgentIPRuleActionUnreachable,
		AgentIPRuleActionProhibit:
		return true
	}
	return false
}

// AgentIPRule is one row in agent_ip_rules. Fields map 1:1 onto the table.
// JSON tags match the API contract consumed by the frontend
// (frontend/src/views/servers/config/RoutingConfig.vue).
type AgentIPRule struct {
	ID          uuid.UUID  `json:"id"`
	AgentID     string     `json:"agent_id"`
	RuleName    string     `json:"rule_name"`
	Description *string    `json:"description,omitempty"`
	FromCIDR    *string    `json:"from_cidr,omitempty"`
	ToCIDR      *string    `json:"to_cidr,omitempty"`
	Fwmark      *int64     `json:"fwmark,omitempty"`
	Fwmask      *int64     `json:"fwmask,omitempty"`
	Priority    int        `json:"priority"`
	Action      string     `json:"action"`
	TableID     *int       `json:"table_id,omitempty"`
	Enabled     bool       `json:"enabled"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
	UpdatedBy   *uuid.UUID `json:"updated_by,omitempty"`
}

// AgentIPRulesRepository persists AgentIPRule rows. Reuses the gateway's
// shared ConnectionPoolManager rather than holding its own *sql.DB.
type AgentIPRulesRepository struct {
	connectionPool *ConnectionPoolManager
}

// NewAgentIPRulesRepository constructs a repository against an existing pool.
// Returns an error if the pool itself is unusable so callers can fail fast at
// gateway startup rather than at first write.
func NewAgentIPRulesRepository(pool *ConnectionPoolManager) (*AgentIPRulesRepository, error) {
	if pool == nil {
		return nil, fmt.Errorf("connection pool is nil")
	}
	if pool.GetDB() == nil {
		return nil, fmt.Errorf("connection pool has no database")
	}
	return &AgentIPRulesRepository{connectionPool: pool}, nil
}

// ----------------------------------------------------------------------------
// Reads
// ----------------------------------------------------------------------------

// ListForAgent returns every rule for an agent ordered by priority (highest
// precedence first). enabledOnly=true filters out disabled rows -- used by the
// WebSocket sync path. The UI uses enabledOnly=false to render the full list.
func (r *AgentIPRulesRepository) ListForAgent(ctx context.Context, agentID string, enabledOnly bool) ([]AgentIPRule, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	// #nosec G202 -- ternaryString returns one of two fixed strings ("AND enabled = true " or ""), not user input;
	// the `||` operators inside the SELECT are PostgreSQL string-concat, not Go
	query := `
		SELECT
			id, agent_id, rule_name, description,
			host(from_cidr) || '/' || masklen(from_cidr) AS from_cidr_text,
			host(to_cidr)   || '/' || masklen(to_cidr)   AS to_cidr_text,
			fwmark, fwmask, priority, action, table_id, enabled,
			created_at, updated_at, created_by, updated_by
		FROM agent_ip_rules
		WHERE agent_id = $1
		` + ternaryString(enabledOnly, "AND enabled = true ", "") + `
		ORDER BY priority ASC, created_at ASC;
	`

	rows, err := db.QueryContext(ctx, query, agentID)
	if err != nil {
		return nil, fmt.Errorf("query agent_ip_rules: %w", err)
	}
	defer func() { _ = rows.Close() }()

	rules := []AgentIPRule{}
	for rows.Next() {
		rule, err := scanIPRule(rows)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate agent_ip_rules: %w", err)
	}
	return rules, nil
}

// Get returns one rule by ID or sql.ErrNoRows if absent.
func (r *AgentIPRulesRepository) Get(ctx context.Context, id uuid.UUID) (*AgentIPRule, error) {
	db := r.connectionPool.GetDB()
	if db == nil {
		return nil, fmt.Errorf("failed to get database connection")
	}

	query := `
		SELECT
			id, agent_id, rule_name, description,
			host(from_cidr) || '/' || masklen(from_cidr) AS from_cidr_text,
			host(to_cidr)   || '/' || masklen(to_cidr)   AS to_cidr_text,
			fwmark, fwmask, priority, action, table_id, enabled,
			created_at, updated_at, created_by, updated_by
		FROM agent_ip_rules
		WHERE id = $1;
	`

	row := db.QueryRowContext(ctx, query, id)
	rule, err := scanIPRule(row)
	if err == sql.ErrNoRows {
		return nil, sql.ErrNoRows
	}
	if err != nil {
		return nil, fmt.Errorf("get agent_ip_rule: %w", err)
	}
	return &rule, nil
}

// ----------------------------------------------------------------------------
// Writes
// ----------------------------------------------------------------------------

// Create inserts a new rule. ID is generated server-side; the row's CreatedAt /
// UpdatedAt are populated from the RETURNING clause so the caller sees the
// canonical DB values.
func (r *AgentIPRulesRepository) Create(ctx context.Context, rule *AgentIPRule) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	rule.ID = uuid.New()
	now := time.Now().UTC()
	rule.CreatedAt = now
	rule.UpdatedAt = now

	query := `
		INSERT INTO agent_ip_rules (
			id, agent_id, rule_name, description,
			from_cidr, to_cidr, fwmark, fwmask,
			priority, action, table_id, enabled,
			created_at, updated_at, created_by, updated_by
		) VALUES (
			$1, $2, $3, $4,
			$5, $6, $7, $8,
			$9, $10, $11, $12,
			$13, $14, $15, $16
		)
		RETURNING created_at, updated_at;
	`

	err := db.QueryRowContext(ctx, query,
		rule.ID, rule.AgentID, rule.RuleName, rule.Description,
		nullStringPtr(rule.FromCIDR), nullStringPtr(rule.ToCIDR),
		rule.Fwmark, rule.Fwmask,
		rule.Priority, rule.Action, rule.TableID, rule.Enabled,
		rule.CreatedAt, rule.UpdatedAt, rule.CreatedBy, rule.UpdatedBy,
	).Scan(&rule.CreatedAt, &rule.UpdatedAt)
	if err != nil {
		return fmt.Errorf("create agent_ip_rule: %w", err)
	}

	logger.Info("[AgentIPRulesRepository] Created rule %s for agent %s (priority=%d action=%s)",
		rule.RuleName, rule.AgentID, rule.Priority, rule.Action)
	return nil
}

// Update writes back the editable fields. Agent ID is immutable -- moving a
// rule between agents requires delete+create (intentional: avoids accidental
// cross-agent leaks via mass-update bugs).
func (r *AgentIPRulesRepository) Update(ctx context.Context, rule *AgentIPRule) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	rule.UpdatedAt = time.Now().UTC()

	query := `
		UPDATE agent_ip_rules SET
			rule_name   = $2,
			description = $3,
			from_cidr   = $4,
			to_cidr     = $5,
			fwmark      = $6,
			fwmask      = $7,
			priority    = $8,
			action      = $9,
			table_id    = $10,
			enabled     = $11,
			updated_at  = $12,
			updated_by  = $13
		WHERE id = $1
		RETURNING updated_at;
	`

	err := db.QueryRowContext(ctx, query,
		rule.ID,
		rule.RuleName, rule.Description,
		nullStringPtr(rule.FromCIDR), nullStringPtr(rule.ToCIDR),
		rule.Fwmark, rule.Fwmask,
		rule.Priority, rule.Action, rule.TableID, rule.Enabled,
		rule.UpdatedAt, rule.UpdatedBy,
	).Scan(&rule.UpdatedAt)
	if err == sql.ErrNoRows {
		return sql.ErrNoRows
	}
	if err != nil {
		return fmt.Errorf("update agent_ip_rule: %w", err)
	}

	logger.Info("[AgentIPRulesRepository] Updated rule %s (id=%s) for agent %s",
		rule.RuleName, rule.ID, rule.AgentID)
	return nil
}

// SetEnabled flips the enabled flag without rewriting the whole row. Returns
// sql.ErrNoRows if the rule doesn't exist. Used by enable/disable endpoints
// that want fast no-op patches.
func (r *AgentIPRulesRepository) SetEnabled(ctx context.Context, id uuid.UUID, enabled bool, updatedBy *uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	query := `
		UPDATE agent_ip_rules
		SET enabled = $2, updated_at = NOW(), updated_by = $3
		WHERE id = $1;
	`
	res, err := db.ExecContext(ctx, query, id, enabled, updatedBy)
	if err != nil {
		return fmt.Errorf("set enabled on agent_ip_rule: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// Delete removes a rule. The agent will reconcile the kernel state on next
// sync (rules absent from the desired-set get `ip rule del`ed).
func (r *AgentIPRulesRepository) Delete(ctx context.Context, id uuid.UUID) error {
	db := r.connectionPool.GetDB()
	if db == nil {
		return fmt.Errorf("failed to get database connection")
	}

	res, err := db.ExecContext(ctx, `DELETE FROM agent_ip_rules WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete agent_ip_rule: %w", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}

	logger.Info("[AgentIPRulesRepository] Deleted rule %s", id)
	return nil
}

// ----------------------------------------------------------------------------
// Scan helpers
// ----------------------------------------------------------------------------

// rowScanner is the intersection of *sql.Row and *sql.Rows that we need for
// scanIPRule. Lets the same code service both single-row Get and multi-row List.
type rowScanner interface {
	Scan(dest ...interface{}) error
}

// scanIPRule extracts one AgentIPRule from a scanner. The from_cidr / to_cidr
// columns are converted to text by the SELECT using host()||/||masklen() so
// they come back as ordinary strings rather than postgres's `cidr` OID which
// database/sql doesn't natively decode.
func scanIPRule(s rowScanner) (AgentIPRule, error) {
	var (
		rule    AgentIPRule
		fromStr sql.NullString
		toStr   sql.NullString
		fwmark  sql.NullInt64
		fwmask  sql.NullInt64
		tableID sql.NullInt64
		descr   sql.NullString
	)

	err := s.Scan(
		&rule.ID, &rule.AgentID, &rule.RuleName, &descr,
		&fromStr, &toStr,
		&fwmark, &fwmask,
		&rule.Priority, &rule.Action, &tableID, &rule.Enabled,
		&rule.CreatedAt, &rule.UpdatedAt, &rule.CreatedBy, &rule.UpdatedBy,
	)
	if err != nil {
		return rule, err
	}

	if descr.Valid {
		v := descr.String
		rule.Description = &v
	}
	if fromStr.Valid {
		v := fromStr.String
		rule.FromCIDR = &v
	}
	if toStr.Valid {
		v := toStr.String
		rule.ToCIDR = &v
	}
	if fwmark.Valid {
		v := fwmark.Int64
		rule.Fwmark = &v
	}
	if fwmask.Valid {
		v := fwmask.Int64
		rule.Fwmask = &v
	}
	if tableID.Valid {
		v := int(tableID.Int64)
		rule.TableID = &v
	}
	return rule, nil
}

// nullStringPtr converts *string to a value pgx/lib-pq accept as NULL when nil
// or pointer-to-empty. We treat "" as NULL because the UI sends "" when the
// user clears a field, and we want that to round-trip cleanly to the DB.
func nullStringPtr(s *string) interface{} {
	if s == nil || *s == "" {
		return nil
	}
	return *s
}

// ternaryString picks one of two strings -- tiny helper to keep the query
// templates readable without inline fmt.Sprintf juggling.
func ternaryString(cond bool, ifTrue, ifFalse string) string {
	if cond {
		return ifTrue
	}
	return ifFalse
}
