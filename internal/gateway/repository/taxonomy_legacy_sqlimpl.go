package repository

import (
	"context"
	"database/sql"
)

// TaxonomyLegacySQL is the production *sql.DB-backed TaxonomyLegacyRepository.
type TaxonomyLegacySQL struct {
	db *sql.DB
}

// NewTaxonomyLegacySQL returns a TaxonomyLegacySQL bound to the given *sql.DB.
func NewTaxonomyLegacySQL(db *sql.DB) *TaxonomyLegacySQL {
	return &TaxonomyLegacySQL{db: db}
}

// ListTopCategoriesCombinedRows -- getTopCategoriesCombined. SQL preserved
// verbatim.
func (r *TaxonomyLegacySQL) ListTopCategoriesCombinedRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH combined_categories AS (
			-- CrowdSec decisions
			SELECT
				threat_category_id,
				threat_category_name,
				threat_domain,
				threat_severity,
				COUNT(*) as count
			FROM crowdsec_decisions
			WHERE agent_id = $1
			  AND is_active = true
			  AND threat_category_id IS NOT NULL
			GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity

			UNION ALL

			-- Suricata alerts
			SELECT
				threat_category_id,
				threat_category_name,
				threat_domain,
				threat_severity,
				COUNT(*) as count
			FROM suricata_alerts
			WHERE agent_id = $1
			  AND threat_category_id IS NOT NULL
			  AND timestamp >= NOW() - INTERVAL '24 hours'
			GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		)
		SELECT
			threat_category_id,
			threat_category_name,
			threat_domain,
			threat_severity,
			SUM(count)::int as total_count
		FROM combined_categories
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY total_count DESC
		LIMIT $2`, agentID, limit)
}

// ListTopCategoriesCrowdSecRows -- getTopCategoriesCrowdSec. SQL preserved
// verbatim.
func (r *TaxonomyLegacySQL) ListTopCategoriesCrowdSecRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			threat_category_id,
			threat_category_name,
			threat_domain,
			threat_severity,
			COUNT(*)::int as count
		FROM crowdsec_decisions
		WHERE agent_id = $1
		  AND is_active = true
		  AND threat_category_id IS NOT NULL
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY count DESC
		LIMIT $2`, agentID, limit)
}

// ListTopCategoriesSuricataRows -- getTopCategoriesSuricata. SQL preserved
// verbatim.
func (r *TaxonomyLegacySQL) ListTopCategoriesSuricataRows(ctx context.Context, agentID string, limit int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT
			threat_category_id,
			threat_category_name,
			threat_domain,
			threat_severity,
			COUNT(*)::int as count
		FROM suricata_alerts
		WHERE agent_id = $1
		  AND threat_category_id IS NOT NULL
		  AND timestamp >= NOW() - INTERVAL '24 hours'
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY count DESC
		LIMIT $2`, agentID, limit)
}
