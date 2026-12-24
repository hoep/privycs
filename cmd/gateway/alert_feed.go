package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// The feed of the Alerts page: the alerts of Suricata and CrowdSec, all sites,
// newest first.
//
// The browser used to load every alert of every site one after the other and
// put the "threat blocked" events on top. Those events, and the CrowdSec alerts
// that report a Suricata ban, are copies of Suricata alerts: one attack was
// counted up to three times.

// crowdsecOwnAlert leaves out the CrowdSec alerts that repeat a Suricata alert.
const crowdsecOwnAlert = "scenario NOT LIKE 'Suricata IDS Alert%'"

// feedAlert is one row of the feed.
type feedAlert struct {
	ID          string    `json:"id"`
	Source      string    `json:"source"`
	AgentID     string    `json:"agent_id"`
	CreatedAt   time.Time `json:"created_at"`
	IPAddress   string    `json:"ip_address"`
	Title       string    `json:"title"`
	Detail      string    `json:"detail"`
	SignatureID int64     `json:"signature_id,omitempty"`
	Severity    string    `json:"severity"`
	Banned      bool      `json:"banned"`
	EventsCount int       `json:"events_count"`
	Simulated   bool      `json:"simulated"`
	Domain      string    `json:"threat_domain"`
	Category    string    `json:"threat_category_name"`
}

// alertSeverity makes one of the four severities out of a column.
func alertSeverity(column string) string {
	return "CASE WHEN LOWER(" + column + ") IN ('critical','high','medium') THEN LOWER(" + column + ") ELSE 'low' END"
}

// bannedBefore says whether the address was already banned when the alert was
// raised and still is. Such an attack no longer gets through and counts as low.
func bannedBefore(address, at string) string {
	return "COALESCE((SELECT MIN(d.created_at) FROM crowdsec_decisions d WHERE d.ip_address = " + address +
		" AND d.is_active AND (d.expires_at IS NULL OR d.expires_at > NOW())) < " + at + ", FALSE)"
}

// feedWhere limits a source to the site and the period of the filter.
func feedWhere(f alertPageFilter, at string) string {
	where := "($1 = '' OR agent_id = $1)"
	if interval, ok := suricataTimeRangeInterval(f.TimeRange); ok {
		where += " AND " + at + " >= NOW() - INTERVAL '" + interval + "'"
	}
	return where
}

// ListAlertFeed returns one page of the feed. Each source delivers its newest
// rows on its own: sorting both together would read the whole period.
func (r *SuricataRepository) ListAlertFeed(ctx context.Context, f alertPageFilter) ([]feedAlert, error) {
	severities := f.Severities
	if len(severities) == 0 {
		severities = []string{"critical", "high", "medium", "low"}
	}
	source := func(columns, table, where string) string {
		return `(SELECT * FROM (SELECT ` + columns + ` FROM ` + table + ` a WHERE ` + where + `) s
			WHERE CASE WHEN banned THEN 'low' ELSE severity END = ANY(string_to_array($2, ',')) ORDER BY at DESC LIMIT $3::bigint + $4::bigint)`
	}
	// #nosec G202 -- all parts are literals, every value is an argument
	query := `SELECT source, id, agent_id, at, address, title, detail, signature_id, CASE WHEN banned THEN 'low' ELSE severity END,
			banned, events, simulated, threat_domain, threat_category FROM (` +
		source(`'suricata' AS source, a.alert_id::text AS id, a.agent_id, a.timestamp AS at, COALESCE(HOST(a.src_ip), '') AS address,
			COALESCE(a.signature, '') AS title, COALESCE(a.category, '') AS detail, COALESCE(a.signature_id, 0)::bigint AS signature_id, `+
			alertSeverity("a.severity")+` AS severity, `+bannedBefore("a.src_ip", "a.timestamp")+` AS banned, 1 AS events, FALSE AS simulated,
			COALESCE(a.threat_domain, '') AS threat_domain, COALESCE(a.threat_category_name, '') AS threat_category`,
			"suricata_alerts", feedWhere(f, "a.timestamp")) +
		` UNION ALL ` +
		source(`'crowdsec' AS source, 'crowdsec-' || a.id AS id, a.agent_id, a.created_at AS at, COALESCE(HOST(a.ip_address), '') AS address,
			a.scenario AS title, CASE WHEN a.message = a.scenario THEN '' ELSE a.message END AS detail, 0::bigint AS signature_id, `+
			alertSeverity("COALESCE(a.threat_severity, 'medium')")+` AS severity, `+bannedBefore("a.ip_address", "a.created_at")+` AS banned,
			a.events_count AS events, a.simulated,
			COALESCE(a.threat_domain, '') AS threat_domain, COALESCE(a.threat_category_name, '') AS threat_category`,
			"crowdsec_alerts", feedWhere(f, "a.created_at")+" AND "+crowdsecOwnAlert) +
		`) feed ORDER BY at DESC LIMIT $3 OFFSET $4`
	rows, err := r.getDB().QueryContext(ctx, query, f.AgentID, strings.Join(severities, ","), f.Limit, f.Offset)
	alerts := []feedAlert{}
	err = readRows(rows, err, func() error {
		var a feedAlert
		err := rows.Scan(&a.Source, &a.ID, &a.AgentID, &a.CreatedAt, &a.IPAddress, &a.Title, &a.Detail, &a.SignatureID, &a.Severity,
			&a.Banned, &a.EventsCount, &a.Simulated, &a.Domain, &a.Category)
		alerts = append(alerts, a)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query the alert feed: %w", err)
	}
	return alerts, nil
}

// CountAlertFeed counts the feed per severity, whatever severity is selected.
func (r *SuricataRepository) CountAlertFeed(ctx context.Context, f alertPageFilter) (map[string]int, error) {
	// #nosec G202 -- all parts are literals, every value is an argument
	query := `WITH bans AS (
			SELECT ip_address, MIN(created_at) AS since FROM crowdsec_decisions
			WHERE is_active AND (expires_at IS NULL OR expires_at > NOW()) GROUP BY ip_address)
		SELECT severity, COUNT(*) FROM (
			SELECT CASE WHEN b.since < a.timestamp THEN 'low' ELSE ` + alertSeverity("a.severity") + ` END AS severity
			FROM suricata_alerts a LEFT JOIN bans b ON b.ip_address = a.src_ip WHERE ` + feedWhere(f, "a.timestamp") + `
			UNION ALL
			SELECT CASE WHEN b.since < a.created_at THEN 'low' ELSE ` + alertSeverity("COALESCE(a.threat_severity, 'medium')") + ` END
			FROM crowdsec_alerts a LEFT JOIN bans b ON b.ip_address = a.ip_address
			WHERE ` + feedWhere(f, "a.created_at") + ` AND ` + crowdsecOwnAlert + `
		) feed GROUP BY severity`
	rows, err := r.getDB().QueryContext(ctx, query, f.AgentID)
	counts := map[string]int{"critical": 0, "high": 0, "medium": 0, "low": 0}
	err = readRows(rows, err, func() error {
		var severity string
		var count int
		err := rows.Scan(&severity, &count)
		counts[severity] = count
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to count the alert feed: %w", err)
	}
	return counts, nil
}

// handleAlertFeed returns one page of the feed, or its numbers with
// view=counts: over a year they take seconds and must not hold up the page.
func (g *Gateway) handleAlertFeed(w http.ResponseWriter, r *http.Request) {
	filter, err := parseAlertPageFilter(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request: "+err.Error(), err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), alertQueryTimeout)
	defer cancel()
	repo := NewSuricataRepository(g.dbManager.GetDB)
	answer := map[string]interface{}{"success": true}
	if r.URL.Query().Get("view") == "counts" {
		answer["counts"], err = repo.CountAlertFeed(ctx, filter)
	} else {
		answer["alerts"], err = repo.ListAlertFeed(ctx, filter)
	}
	if err != nil {
		logger.Error("Failed to load the alert feed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the alerts", err)
		return
	}
	respondWithJSON(w, http.StatusOK, answer)
}
