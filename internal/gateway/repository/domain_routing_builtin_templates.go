package repository

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/lib/pq"
)

//go:embed domain_routing_builtin_templates.json
var builtinDomainTemplates []byte

type builtinDomainTemplate struct {
	Name        string   `json:"name"`
	DisplayName string   `json:"display_name"`
	Description string   `json:"description"`
	Icon        string   `json:"icon"`
	Category    string   `json:"category"`
	Domains     []string `json:"domains"`
	IPRanges    []string `json:"ip_ranges"`
}

// EnsureBuiltinTemplates creates the service templates that come with the
// product when there is no built-in template at all, which is the case after a
// new installation. Existing templates stay as they are: built-in ones cannot
// be deleted, but their domains can be changed. Returns how many it created.
func (r *DomainRoutingRepository) EnsureBuiltinTemplates(ctx context.Context) (int, error) {
	var templates []builtinDomainTemplate
	if err := json.Unmarshal(builtinDomainTemplates, &templates); err != nil {
		return 0, fmt.Errorf("built-in service templates unreadable: %w", err)
	}

	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()

	var exists bool
	if err := tx.QueryRowContext(ctx,
		"SELECT EXISTS (SELECT 1 FROM domain_service_templates WHERE is_builtin)").Scan(&exists); err != nil || exists {
		return 0, err
	}

	created := 0
	for _, t := range templates {
		// A template of the user with the same name wins.
		result, err := tx.ExecContext(ctx, `
			WITH t AS (
				INSERT INTO domain_service_templates (name, display_name, description, icon, category, is_builtin)
				VALUES ($1, $2, $3, $4, $5, true)
				ON CONFLICT (name) DO NOTHING
				RETURNING id
			)
			INSERT INTO domain_service_template_domains (template_id, domain_pattern, entry_type)
			SELECT t.id, d.pattern, d.kind
			FROM t, (
				SELECT unnest($6::text[]) AS pattern, 'domain' AS kind
				UNION ALL
				SELECT unnest($7::text[]), 'ip_range'
			) d`,
			t.Name, t.DisplayName, t.Description, t.Icon, t.Category, pq.Array(t.Domains), pq.Array(t.IPRanges))
		if err != nil {
			return 0, fmt.Errorf("service template %s: %w", t.Name, err)
		}
		if n, _ := result.RowsAffected(); n > 0 {
			created++
		}
	}
	return created, tx.Commit()
}
