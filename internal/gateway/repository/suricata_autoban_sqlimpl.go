package repository

import (
	"context"
	"database/sql"
)

// SuricataAutoBanSQL is the production *sql.DB-backed
// SuricataAutoBanRepository.
type SuricataAutoBanSQL struct {
	db *sql.DB
}

// NewSuricataAutoBanSQL returns a SuricataAutoBanSQL bound to the given
// *sql.DB.
func NewSuricataAutoBanSQL(db *sql.DB) *SuricataAutoBanSQL {
	return &SuricataAutoBanSQL{db: db}
}

// GetSuricataConfigRow -- GetSuricataConfig. SQL preserved verbatim.
func (r *SuricataAutoBanSQL) GetSuricataConfigRow(ctx context.Context, agentID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT id, agent_id, interface, home_net, external_net, mode,
		       threads, ring_size, use_mmap,
		       auto_ban_enabled, auto_ban_critical, auto_ban_high, auto_ban_medium, auto_ban_low,
		       ban_duration_critical, ban_duration_high, ban_duration_medium, ban_duration_low,
		       auto_ban_categories, respect_crowdsec_whitelist,
		       enable_et_open, enable_et_pro, enable_custom_rules,
		       eve_log_path, created_at, updated_at,
		       auto_ban_excluded_categories::text
		FROM suricata_config
		WHERE agent_id = $1`, agentID)
}

// GetAlertTaxonomyRow -- RecordAutoBan taxonomy lookup. SQL preserved verbatim.
func (r *SuricataAutoBanSQL) GetAlertTaxonomyRow(ctx context.Context, alertID string) *sql.Row {
	return r.db.QueryRowContext(ctx, `
		SELECT threat_domain, threat_category_id, threat_category_name,
		       threat_subcategory_id, threat_subcategory_name,
		       threat_severity, threat_priority, mitre_tactic_id,
		       classification_confidence, classified_at
		FROM suricata_alerts
		WHERE alert_id = $1`, alertID)
}

// InsertAutoBan -- RecordAutoBan insert. SQL preserved verbatim (26 values
// variadic).
func (r *SuricataAutoBanSQL) InsertAutoBan(ctx context.Context, args ...interface{}) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO suricata_auto_bans (
			alert_id, agent_id, ip_address, ban_duration, severity,
			signature, signature_id, category,
			alert_timestamp, src_port, dest_ip, dest_port, protocol,
			payload, ban_timestamp, crowdsec_decision_id,
			threat_domain, threat_category_id, threat_category_name,
			threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id,
			classification_confidence, classified_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18, $19, $20, $21, $22, $23, $24, $25, $26)`, args...)
	return err
}

// UpdateAlertAutoBanStatus -- UpdateAlertAutoBanStatus. SQL preserved verbatim.
func (r *SuricataAutoBanSQL) UpdateAlertAutoBanStatus(ctx context.Context, decisionID int, alertID string) (sql.Result, error) {
	return r.db.ExecContext(ctx, `
		UPDATE suricata_alerts
		SET auto_ban_triggered = true,
		    crowdsec_decision_id = $1
		WHERE alert_id = $2`, decisionID, alertID)
}

// CountWhitelistMatches -- isIPWhitelisted.
//
// crowdsec_whitelist has no ip_range column: the exact IP lives in ip_address
// (inet) and the network form in cidr_notation (varchar). The statement failed
// with ERROR: column "ip_range" does not exist, and because the caller contract
// is "count > 0 means whitelisted", an error path returning 0 fails OPEN --
// whitelisted IPs would be auto-banned. The CIDR containment test now runs
// against cidr_notation, guarded against NULL/empty values so the ::cidr cast
// cannot raise on a bad row, and the equality test casts the text parameter to
// inet instead of casting the inet column to text (which would drop the index).
func (r *SuricataAutoBanSQL) CountWhitelistMatches(ctx context.Context, ipAddress string) (int, error) {
	var count int
	err := r.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM crowdsec_whitelist
		WHERE ip_address = $1::inet
		   OR (cidr_notation IS NOT NULL AND btrim(cidr_notation) <> '' AND $1::inet <<= cidr_notation::cidr)
	`, ipAddress).Scan(&count)
	return count, err
}

// ListWhitelistByAgentRows -- system-agent local-whitelist sync. SQL preserved
// verbatim.
func (r *SuricataAutoBanSQL) ListWhitelistByAgentRows(ctx context.Context, agentID string) (*sql.Rows, error) {
	return r.db.QueryContext(ctx, `
		SELECT id, ip_address, cidr_notation, whitelist_type, reason, created_by, created_at
		FROM crowdsec_whitelist
		WHERE agent_id = $1 AND is_active = true
		ORDER BY created_at ASC
	`, agentID)
}
