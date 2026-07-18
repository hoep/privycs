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
// windowHours bounds the lookback for every source uniformly ($2). Two changes vs
// the original: (1) the window is a parameter instead of a hardcoded 24h -- the
// old default silently hid all but the last day; (2) the CrowdSec part excludes
// origin='suricata', because those decisions are Suricata alerts CrowdSec ingested
// and are already counted on the Suricata side -- keeping them here double-counts
// the same events. Hours (not days) so the UI's 1H..1Y filter maps faithfully.
func (r *TaxonomyLegacySQL) ListTopCategoriesCombinedRows(ctx context.Context, agentID string, limit, windowHours int) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		WITH combined_categories AS (
			-- CrowdSec native decisions (Suricata-origin excluded: owned by the Suricata side)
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
			  AND origin <> 'suricata'
			  AND created_at >= NOW() - make_interval(hours => $2)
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
			  AND timestamp >= NOW() - make_interval(hours => $2)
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
		LIMIT $3`, agentID, windowHours, limit)
}

// ListTopCategoriesCrowdSecRows -- getTopCategoriesCrowdSec. windowHours ($2)
// bounds the lookback (was unbounded, i.e. all-time).
func (r *TaxonomyLegacySQL) ListTopCategoriesCrowdSecRows(ctx context.Context, agentID string, limit, windowHours int) (*sql.Rows, error) {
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
		  AND created_at >= NOW() - make_interval(hours => $2)
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY count DESC
		LIMIT $3`, agentID, windowHours, limit)
}

// ListTopCategoriesSuricataRows -- getTopCategoriesSuricata. SQL preserved
// verbatim.
func (r *TaxonomyLegacySQL) ListTopCategoriesSuricataRows(ctx context.Context, agentID string, limit, windowHours int) (*sql.Rows, error) {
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
		  AND timestamp >= NOW() - make_interval(hours => $2)
		GROUP BY threat_category_id, threat_category_name, threat_domain, threat_severity
		ORDER BY count DESC
		LIMIT $3`, agentID, windowHours, limit)
}
