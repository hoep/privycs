package repository

import (
	"context"
	"database/sql"
)

// TaxonomyLegacyRepository abstracts SQL access for the legacy threat-taxonomy
// API (cmd/gateway/taxonomy_api_legacy.go): the top-threat-category
// aggregations from CrowdSec decisions, Suricata alerts, and their union.
//
// Scope (Phase 2.100): the 3 inline-SQL sites in taxonomy_api_legacy.go.
type TaxonomyLegacyRepository interface {
	// ListTopCategoriesCombinedRows returns the top categories across both
	// CrowdSec decisions and Suricata alerts (last 24h) (Pattern-D).
	ListTopCategoriesCombinedRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error)
	// ListTopCategoriesCrowdSecRows returns top categories from active
	// CrowdSec decisions only (Pattern-D).
	ListTopCategoriesCrowdSecRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error)
	// ListTopCategoriesSuricataRows returns top categories from Suricata
	// alerts (last 24h) only (Pattern-D).
	ListTopCategoriesSuricataRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error)
}
