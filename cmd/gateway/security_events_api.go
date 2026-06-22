package main

import (
	"context"
	"database/sql"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// UnifiedSecurityEvent is a single security event from any source -- Suricata
// IDS/IPS alerts, CrowdSec alerts, CrowdSec ban decisions, or system security
// audit events -- normalised into one shape for the dashboard Security Events
// card. The card previously stitched this together from active (expiring)
// decisions plus ephemeral WebSocket pushes, so low-severity events vanished on
// reload; this endpoint reads the persistent tables directly.
type UnifiedSecurityEvent struct {
	ID        string    `json:"id"`
	Source    string    `json:"source"`     // suricata | crowdsec_alert | crowdsec_decision | system
	EventType string    `json:"event_type"` // raw event/decision type
	Severity  string    `json:"severity"`   // critical | high | medium | low
	IP        string    `json:"ip"`
	Title     string    `json:"title"`
	Category  string    `json:"category"`
	AgentID   string    `json:"agent_id"`
	Timestamp time.Time `json:"timestamp"`
	Active    bool      `json:"active"` // decision still in force / event acted on
	Action    string    `json:"action"`
}

// unifiedSecurityEventsQuery UNIONs the four persistent security sources into a
// common shape. Each branch is bounded by the time cutoff ($1) and its own
// LIMIT ($2) so it uses a timestamp-ordered index instead of sorting the whole
// table; the outer query takes the global top-N ($3) by time. CrowdSec
// decisions include expired ones (marked active=false) so history survives.
const unifiedSecurityEventsQuery = `
WITH cutoff AS (SELECT $1::timestamptz AS t)
SELECT id, source, event_type, severity, ip, title, category, agent_id, ts, active, action
FROM (
  (SELECT 'suricata:' || id::text AS id, 'suricata' AS source,
          COALESCE(NULLIF(event_type,''),'alert') AS event_type,
          lower(COALESCE(NULLIF(threat_severity,''), NULLIF(severity,''), 'low')) AS severity,
          COALESCE(host(src_ip),'') AS ip,
          COALESCE(NULLIF(signature,''),'Suricata alert') AS title,
          COALESCE(NULLIF(category,''), threat_category_name, '') AS category,
          COALESCE(agent_id,'') AS agent_id, timestamp AS ts,
          COALESCE(auto_ban_triggered,false) AS active, COALESCE(action,'') AS action
   FROM (SELECT *, ROW_NUMBER() OVER (PARTITION BY COALESCE(agent_id,'') ORDER BY timestamp DESC) AS rn
         FROM suricata_alerts WHERE timestamp >= (SELECT t FROM cutoff)) sa
   WHERE rn <= 50
   ORDER BY timestamp DESC LIMIT $2)
  UNION ALL
  (SELECT 'csa:' || id::text, 'crowdsec_alert', 'crowdsec_alert',
          lower(COALESCE(NULLIF(threat_severity,''),'low')),
          COALESCE(host(ip_address),''),
          COALESCE(NULLIF(message,''), NULLIF(scenario,''),'CrowdSec alert'),
          COALESCE(NULLIF(scenario,''), threat_category_name, ''),
          COALESCE(agent_id,''), created_at, false, ''
   FROM crowdsec_alerts WHERE created_at >= (SELECT t FROM cutoff)
   ORDER BY created_at DESC LIMIT $2)
  UNION ALL
  (SELECT 'csd:' || id::text, 'crowdsec_decision', COALESCE(NULLIF(decision_type,''),'ban'),
          lower(COALESCE(NULLIF(threat_severity,''),'medium')),
          COALESCE(host(ip_address),''),
          COALESCE(NULLIF(scenario,''), NULLIF(decision_type,''),'CrowdSec decision'),
          COALESCE(NULLIF(scenario,''), threat_category_name, ''),
          COALESCE(agent_id,''), created_at,
          (expires_at IS NULL OR expires_at > NOW()), COALESCE(decision_type,'')
   FROM crowdsec_decisions WHERE created_at >= (SELECT t FROM cutoff)
   ORDER BY created_at DESC LIMIT $2)
  UNION ALL
  (SELECT 'sys:' || id::text, 'system', COALESCE(NULLIF(event_type,''),'system_event'),
          CASE lower(COALESCE(severity,'info'))
               WHEN 'critical' THEN 'critical' WHEN 'error' THEN 'high'
               WHEN 'warning' THEN 'medium' ELSE 'low' END,
          COALESCE(host(actor_ip_address), NULLIF(target_name,''), ''),
          COALESCE(NULLIF(event_type,''), 'system event'),
          COALESCE(event_category,''), '',
          (event_timestamp AT TIME ZONE current_setting('TimeZone')), true, ''
   FROM system_activity_events
   WHERE (event_timestamp AT TIME ZONE current_setting('TimeZone')) >= (SELECT t FROM cutoff)
     AND (event_category = 'security'
          OR event_type IN ('security_ban_created','security_ban_expired',
                            'suricata_auto_ban','suricata_threat_blocked','suricata_tuning_applied'))
   ORDER BY event_timestamp DESC LIMIT $2)
) u
ORDER BY ts DESC
LIMIT $3`

// securityEventsCutoff maps a range token to a start time. Defaults to 7 days;
// "all" is capped at 90 days to match the data-retention window and keep the
// query index-bounded.
func securityEventsCutoff(rng string) time.Time {
	now := time.Now()
	switch rng {
	case "1h":
		return now.Add(-time.Hour)
	case "24h", "1d":
		return now.Add(-24 * time.Hour)
	case "30d", "1m":
		return now.Add(-30 * 24 * time.Hour)
	case "90d", "all":
		return now.Add(-90 * 24 * time.Hour)
	case "7d", "1w", "":
		return now.Add(-7 * 24 * time.Hour)
	default:
		return now.Add(-7 * 24 * time.Hour)
	}
}

func queryUnifiedSecurityEvents(ctx context.Context, db *sql.DB, cutoff time.Time, limit int) ([]UnifiedSecurityEvent, error) {
	rows, err := db.QueryContext(ctx, unifiedSecurityEventsQuery, cutoff, limit, limit)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	events := make([]UnifiedSecurityEvent, 0, limit)
	for rows.Next() {
		var e UnifiedSecurityEvent
		if err := rows.Scan(&e.ID, &e.Source, &e.EventType, &e.Severity, &e.IP,
			&e.Title, &e.Category, &e.AgentID, &e.Timestamp, &e.Active, &e.Action); err != nil {
			return nil, err
		}
		events = append(events, e)
	}
	return events, rows.Err()
}

// handleGetUnifiedSecurityEvents serves the persistent, all-agents, all-sources
// security event feed for the dashboard Security Events card.
// GET /api/v1/admin/security-events?range=7d&limit=150
func (g *Gateway) handleGetUnifiedSecurityEvents(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	db := g.connectionPool.GetDB()
	if db == nil {
		respondWithError(w, http.StatusInternalServerError, "Database unavailable", nil)
		return
	}

	cutoff := securityEventsCutoff(r.URL.Query().Get("range"))

	limit := 150
	if l, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && l > 0 && l <= 500 {
		limit = l
	}

	events, err := queryUnifiedSecurityEvents(r.Context(), db, cutoff, limit)
	if err != nil {
		logger.Error("Failed to load unified security events: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load security events", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"events":  events,
		"count":   len(events),
	})
	logger.Info("[PERF] Unified security events: rows=%d, took=%v", len(events), time.Since(start))
}
