package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

const crowdSecDecisionColumns = `id, agent_id, decision_id, ip_address, cidr_range, decision_type, origin,
			scenario, scope, value, duration, created_at, expires_at,
			deleted_at, is_active, reason, metadata, created_by, updated_at,
			threat_domain, threat_category_id, threat_category_name, threat_severity,
			threat_priority, mitre_tactic_id, classification_confidence, classified_at`

// scanCrowdSecDecision reads one row of crowdSecDecisionColumns.
func scanCrowdSecDecision(scan func(...interface{}) error) (CrowdSecDecision, error) {
	var d CrowdSecDecision
	var ipStr string
	var durationStr *string
	var metadataBytes []byte
	if err := scan(
		&d.ID, &d.AgentID, &d.DecisionID, &ipStr, &d.CIDRRange, &d.DecisionType, &d.Origin,
		&d.Scenario, &d.Scope, &d.Value, &durationStr, &d.CreatedAt, &d.ExpiresAt,
		&d.DeletedAt, &d.IsActive, &d.Reason, &metadataBytes, &d.CreatedBy, &d.UpdatedAt,
		&d.ThreatDomain, &d.ThreatCategoryID, &d.ThreatCategoryName, &d.ThreatSeverity,
		&d.ThreatPriority, &d.MitreTacticID, &d.ClassificationConfidence, &d.ClassifiedAt,
	); err != nil {
		return d, fmt.Errorf("failed to scan decision: %w", err)
	}
	d.IPAddress = net.ParseIP(ipStr)
	if durationStr != nil {
		duration, _ := time.ParseDuration(*durationStr)
		d.Duration = &duration
	}
	if len(metadataBytes) > 0 {
		d.Metadata = json.RawMessage(metadataBytes)
	}
	return d, nil
}

// banListFilter selects bans in force. Empty fields do not restrict.
type banListFilter struct {
	AgentID string
	Kind    string // "manual", "automatic" or empty for both
	Engine  string // "crowdsec" or "suricata"
	Search  string
	IPs     []string
	Since   time.Time
	Sort    string
	Desc    bool
	Limit   int
	Offset  int
}

// banListSortColumns maps the columns of the console to SQL.
var banListSortColumns = map[string]string{
	"agent_id":   "agent_id",
	"ip_address": "ip_address",
	"scenario":   "LOWER(COALESCE(CASE WHEN origin = 'manual' THEN reason END, scenario, ''))",
	"origin":     "origin",
	"expires_at": "expires_at",
	"created_at": "created_at",
}

const (
	banListDefaultLimit = 25
	banListMaxLimit     = 200
)

// where builds the condition and its arguments.
func (f banListFilter) where() (string, []interface{}) {
	conditions := []string{"is_active", "(expires_at IS NULL OR expires_at > NOW())"}
	var args []interface{}
	add := func(condition string, arg interface{}) {
		args = append(args, arg)
		conditions = append(conditions, strings.ReplaceAll(condition, "?", "$"+strconv.Itoa(len(args))))
	}
	switch f.Kind {
	case "manual":
		conditions = append(conditions, "origin = 'manual'")
	case "automatic":
		conditions = append(conditions, "origin <> 'manual'")
	}
	switch f.Engine {
	case "crowdsec":
		conditions = append(conditions, "origin IN ('crowdsec', 'capi', 'lists', 'list')")
	case "suricata":
		conditions = append(conditions, "origin = 'suricata'")
	}
	if f.AgentID != "" {
		add("agent_id = ?", f.AgentID)
	}
	if !f.Since.IsZero() {
		add("created_at >= ?", f.Since)
	}
	if len(f.IPs) > 0 {
		add("ip_address = ANY(string_to_array(?, ',')::inet[])", strings.Join(f.IPs, ","))
	}
	if f.Search != "" {
		escaped := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(f.Search)
		add(`(HOST(ip_address) ILIKE ? OR cidr_range ILIKE ? OR scenario ILIKE ? OR reason ILIKE ?
			OR threat_category_name ILIKE ? OR agent_id ILIKE ?)`, "%"+escaped+"%")
	}
	return strings.Join(conditions, " AND "), args
}

// ListBans returns one page of the bans in force and the number of all that match.
func (r *CrowdSecRepository) ListBans(ctx context.Context, f banListFilter) ([]CrowdSecDecision, int, error) {
	where, args := f.where()
	var total int
	// #nosec G202 -- where consists of literals, every value is an argument
	if err := r.getDB().QueryRowContext(ctx, "SELECT COUNT(*) FROM crowdsec_decisions WHERE "+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("failed to count bans: %w", err)
	}

	order := "created_at DESC"
	if column, ok := banListSortColumns[f.Sort]; ok {
		order = column + " ASC NULLS LAST"
		if f.Desc {
			// A ban without an end lasts longest.
			order = column + " DESC NULLS FIRST"
		}
	}
	args = append(args, f.Limit, f.Offset)
	// #nosec G201 -- columns, conditions and order are literals of this file
	query := fmt.Sprintf(`SELECT %s FROM crowdsec_decisions WHERE %s ORDER BY %s, id DESC LIMIT $%d OFFSET $%d`,
		crowdSecDecisionColumns, where, order, len(args)-1, len(args))
	rows, err := r.getDB().QueryContext(ctx, query, args...)
	bans := []CrowdSecDecision{}
	err = readRows(rows, err, func() error {
		ban, err := scanCrowdSecDecision(rows.Scan)
		bans = append(bans, ban)
		return err
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query bans: %w", err)
	}
	return bans, total, nil
}

// banSummary counts the bans in force.
type banSummary struct {
	Total    int            `json:"total"`
	IPv4     int            `json:"ipv4"`
	IPv6     int            `json:"ipv6"`
	ByOrigin map[string]int `json:"by_origin"`
	ByDomain map[string]int `json:"by_domain"`
}

// SummarizeBans counts the bans in force by address family, origin and threat domain.
func (r *CrowdSecRepository) SummarizeBans(ctx context.Context, f banListFilter) (*banSummary, error) {
	where, args := f.where()
	// #nosec G202 -- where consists of literals, every value is an argument
	rows, err := r.getDB().QueryContext(ctx, `SELECT family(ip_address), origin, COALESCE(NULLIF(threat_domain, ''), 'POLICY & REPUTATION'), COUNT(*)
		FROM crowdsec_decisions WHERE `+where+` GROUP BY 1, 2, 3`, args...)
	summary := &banSummary{ByOrigin: map[string]int{}, ByDomain: map[string]int{}}
	err = readRows(rows, err, func() error {
		var family, count int
		var origin, domain string
		if err := rows.Scan(&family, &origin, &domain, &count); err != nil {
			return err
		}
		summary.Total += count
		if family == 6 {
			summary.IPv6 += count
		} else {
			summary.IPv4 += count
		}
		summary.ByOrigin[origin] += count
		summary.ByDomain[domain] += count
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to summarize bans: %w", err)
	}
	return summary, nil
}

// CountAttackers returns how many different addresses raised alerts since then
// and how many of them were banned in that time. Whitelisted addresses are not
// attackers and are left out.
func (r *CrowdSecRepository) CountAttackers(ctx context.Context, agentID string, since time.Time) (attackers, banned int, err error) {
	err = r.getDB().QueryRowContext(ctx, `
		WITH attackers AS (
			SELECT DISTINCT src_ip FROM suricata_alerts
			WHERE timestamp >= $1 AND NOT whitelisted_source AND ($2 = '' OR agent_id = $2)
		)
		SELECT COUNT(*), COUNT(*) FILTER (WHERE EXISTS (
			SELECT 1 FROM crowdsec_decisions d WHERE d.ip_address = attackers.src_ip
				AND (d.created_at >= $1 OR (d.is_active AND (d.expires_at IS NULL OR d.expires_at > NOW())))))
		FROM attackers`, since, agentID).Scan(&attackers, &banned)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to count attackers: %w", err)
	}
	return attackers, banned, nil
}

// CountRecentAlerts counts the alerts of both engines in the last hour.
func (r *CrowdSecRepository) CountRecentAlerts(ctx context.Context) (count int, err error) {
	err = r.getDB().QueryRowContext(ctx, `
		SELECT (SELECT COUNT(*) FROM suricata_alerts WHERE timestamp >= NOW() - INTERVAL '1 hour')
			+ (SELECT COUNT(*) FROM crowdsec_alerts WHERE created_at >= NOW() - INTERVAL '1 hour' AND `+crowdsecOwnAlert+`)`).Scan(&count)
	return count, err
}

// handleRecentAlertCount returns the number of alerts in the last hour.
func (g *Gateway) handleRecentAlertCount(w http.ResponseWriter, r *http.Request) {
	count, err := NewCrowdSecRepository(g.dbManager.GetDB).CountRecentAlerts(r.Context())
	if err != nil {
		logger.Error("Failed to count the alerts of the last hour: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to count the alerts", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "count": count})
}

// banListRanges are the time ranges of the security pages.
var banListRanges = map[string]time.Duration{
	"1h": time.Hour,
	"1d": 24 * time.Hour, "24h": 24 * time.Hour,
	"1w": 7 * 24 * time.Hour, "7d": 7 * 24 * time.Hour,
	"1m": 30 * 24 * time.Hour, "30d": 30 * 24 * time.Hour,
	"1y": 365 * 24 * time.Hour,
}

// parseBanListFilter reads the filter from the request.
func parseBanListFilter(r *http.Request) (banListFilter, error) {
	q := r.URL.Query()
	f := banListFilter{
		AgentID: q.Get("agent_id"), Kind: q.Get("kind"), Engine: q.Get("engine"),
		Search: strings.TrimSpace(q.Get("search")), Sort: q.Get("sort"), Desc: q.Get("order") == "desc",
		Limit: banListDefaultLimit,
	}
	if f.Kind != "" && f.Kind != "manual" && f.Kind != "automatic" {
		return f, fmt.Errorf("kind must be manual or automatic")
	}
	if f.Engine != "" && f.Engine != "crowdsec" && f.Engine != "suricata" {
		return f, fmt.Errorf("engine must be crowdsec or suricata")
	}
	if _, ok := banListSortColumns[f.Sort]; f.Sort != "" && !ok {
		return f, fmt.Errorf("unknown sort column")
	}
	if len(f.Search) > 100 {
		return f, fmt.Errorf("the search text is too long")
	}
	if text := q.Get("range"); text != "" {
		span, ok := banListRanges[strings.ToLower(text)]
		if !ok {
			return f, fmt.Errorf("unknown time range")
		}
		f.Since = time.Now().Add(-span)
	}
	if text := q.Get("ips"); text != "" {
		f.IPs = strings.Split(text, ",")
		if len(f.IPs) > banListMaxLimit {
			return f, fmt.Errorf("at most %d addresses can be looked up at once", banListMaxLimit)
		}
		for _, ip := range f.IPs {
			if net.ParseIP(ip) == nil {
				return f, fmt.Errorf("invalid IP address")
			}
		}
	}
	var err error
	if f.Limit, err = pageNumber(q.Get("limit"), banListDefaultLimit, 1, banListMaxLimit); err != nil {
		return f, fmt.Errorf("invalid limit")
	}
	if f.Offset, err = pageNumber(q.Get("offset"), 0, 0, 10_000_000); err != nil {
		return f, fmt.Errorf("invalid offset")
	}
	return f, nil
}

// pageNumber reads a number between lowest and highest.
func pageNumber(text string, fallback, lowest, highest int) (int, error) {
	if text == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(text)
	if err != nil || n < lowest || n > highest {
		return 0, fmt.Errorf("must be between %d and %d", lowest, highest)
	}
	return n, nil
}

// handleListBans returns one page of the bans of all sites or of one site.
func (g *Gateway) handleListBans(w http.ResponseWriter, r *http.Request) {
	filter, err := parseBanListFilter(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request: "+err.Error(), err)
		return
	}
	bans, total, err := NewCrowdSecRepository(g.dbManager.GetDB).ListBans(r.Context(), filter)
	if err != nil {
		logger.Error("Failed to list bans: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load the bans", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "bans": bans, "total": total})
}

// handleBanSummary returns the counts of the bans in force.
func (g *Gateway) handleBanSummary(w http.ResponseWriter, r *http.Request) {
	filter, err := parseBanListFilter(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request: "+err.Error(), err)
		return
	}
	summary, err := NewCrowdSecRepository(g.dbManager.GetDB).SummarizeBans(r.Context(), filter)
	if err != nil {
		logger.Error("Failed to summarize bans: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to count the bans", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "summary": summary})
}

// handleAttackerCoverage returns how many attackers were banned.
func (g *Gateway) handleAttackerCoverage(w http.ResponseWriter, r *http.Request) {
	filter, err := parseBanListFilter(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request: "+err.Error(), err)
		return
	}
	if filter.Since.IsZero() {
		filter.Since = time.Now().Add(-banListRanges["7d"])
	}
	attackers, banned, err := NewCrowdSecRepository(g.dbManager.GetDB).CountAttackers(r.Context(), filter.AgentID, filter.Since)
	if err != nil {
		logger.Error("Failed to count attackers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to count the attackers", err)
		return
	}
	respondWithJSON(w, http.StatusOK, map[string]interface{}{"success": true, "attackers": attackers, "banned": banned})
}
