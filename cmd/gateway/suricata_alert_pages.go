package main

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

const suricataAlertColumns = `id, alert_id, agent_id, timestamp, flow_id, in_iface, event_type,
			src_ip, src_port, dest_ip, dest_port, proto,
			signature, signature_id, gid, rev, category, severity, action,
			http_hostname, http_url, http_method, http_user_agent, http_status,
			payload_printable, auto_ban_triggered, crowdsec_decision_id,
			COALESCE(metadata::text, '{}') as metadata, created_at,
			threat_domain, threat_category_id, threat_category_name, threat_subcategory_id, threat_subcategory_name,
			threat_severity, threat_priority, mitre_tactic_id, classification_confidence, classified_at`

// scanSuricataAlert reads one row of suricataAlertColumns.
func scanSuricataAlert(scan func(...interface{}) error) (SuricataAlert, error) {
	var alert SuricataAlert
	err := scan(
		&alert.ID, &alert.AlertID, &alert.AgentID, &alert.Timestamp, &alert.FlowID, &alert.InIface, &alert.EventType,
		&alert.SrcIP, &alert.SrcPort, &alert.DestIP, &alert.DestPort, &alert.Proto,
		&alert.Signature, &alert.SignatureID, &alert.Gid, &alert.Rev, &alert.Category, &alert.Severity, &alert.Action,
		&alert.HTTPHostname, &alert.HTTPURL, &alert.HTTPMethod, &alert.HTTPUserAgent, &alert.HTTPStatus,
		&alert.PayloadPrintable, &alert.AutoBanTriggered, &alert.CrowdSecDecisionID, &alert.Metadata, &alert.CreatedAt,
		&alert.ThreatDomain, &alert.ThreatCategoryID, &alert.ThreatCategoryName, &alert.ThreatSubcategoryID, &alert.ThreatSubcategoryName,
		&alert.ThreatSeverity, &alert.ThreatPriority, &alert.MitreTacticID, &alert.ClassificationConfidence, &alert.ClassifiedAt,
	)
	if err != nil {
		return alert, fmt.Errorf("failed to scan alert row: %w", err)
	}
	return alert, nil
}

// suricataAlertsForAPI converts stored alerts to the form of the API.
func suricataAlertsForAPI(alerts []SuricataAlert) []SuricataAlertData {
	out := make([]SuricataAlertData, 0, len(alerts))
	for _, alert := range alerts {
		out = append(out, SuricataAlertData{
			ID:                 alert.AlertID,
			AgentID:            alert.AgentID,
			Timestamp:          alert.Timestamp,
			FlowID:             alert.FlowID,
			InIface:            alert.InIface,
			EventType:          alert.EventType,
			SrcIP:              alert.SrcIP,
			SrcPort:            alert.SrcPort,
			DestIP:             alert.DestIP,
			DestPort:           alert.DestPort,
			Proto:              alert.Proto,
			Signature:          alert.Signature,
			SignatureID:        alert.SignatureID,
			Gid:                alert.Gid,
			Rev:                alert.Rev,
			Category:           alert.Category,
			Severity:           alert.Severity,
			Action:             alert.Action,
			HTTPHostname:       alert.HTTPHostname,
			HTTPURL:            alert.HTTPURL,
			HTTPMethod:         alert.HTTPMethod,
			HTTPUserAgent:      alert.HTTPUserAgent,
			HTTPStatus:         alert.HTTPStatus,
			PayloadPrintable:   alert.PayloadPrintable,
			AutoBanTriggered:   alert.AutoBanTriggered,
			CrowdSecDecisionID: alert.CrowdSecDecisionID,
			// Unified Threat Taxonomy Fields
			ThreatDomain:             alert.ThreatDomain,
			ThreatCategoryID:         alert.ThreatCategoryID,
			ThreatCategoryName:       alert.ThreatCategoryName,
			ThreatSubcategoryID:      alert.ThreatSubcategoryID,
			ThreatSubcategoryName:    alert.ThreatSubcategoryName,
			ThreatSeverity:           alert.ThreatSeverity,
			ThreatPriority:           alert.ThreatPriority,
			MitreTacticID:            alert.MitreTacticID,
			ClassificationConfidence: alert.ClassificationConfidence,
			ClassifiedAt:             alert.ClassifiedAt,
		})
	}
	return out
}

// alertPageFilter selects alerts. An empty agent means all sites, no severity
// means all severities.
type alertPageFilter struct {
	AgentID    string
	TimeRange  string
	Severities []string
	Limit      int
	Offset     int
}

// where builds the condition for the site and the time range.
func (f alertPageFilter) where() (string, []interface{}) {
	conditions, args := "TRUE", []interface{}{}
	if f.AgentID != "" {
		args = append(args, f.AgentID)
		conditions += " AND agent_id = $1"
	}
	if interval, ok := suricataTimeRangeInterval(f.TimeRange); ok {
		conditions += " AND timestamp >= NOW() - INTERVAL '" + interval + "'"
	}
	return conditions, args
}

// ListAlertPage returns one page of alerts, newest first.
func (r *SuricataRepository) ListAlertPage(ctx context.Context, f alertPageFilter) ([]SuricataAlert, error) {
	where, args := f.where()
	if len(f.Severities) > 0 {
		args = append(args, strings.Join(f.Severities, ","))
		where += fmt.Sprintf(" AND severity = ANY(string_to_array($%d, ','))", len(args))
	}
	args = append(args, f.Limit, f.Offset)
	// #nosec G201 -- columns and conditions are literals, every value is an argument
	query := fmt.Sprintf("SELECT %s FROM suricata_alerts WHERE %s ORDER BY timestamp DESC, id DESC LIMIT $%d OFFSET $%d",
		suricataAlertColumns, where, len(args)-1, len(args))
	rows, err := r.getDB().QueryContext(ctx, query, args...)
	alerts := []SuricataAlert{}
	err = readRows(rows, err, func() error {
		alert, err := scanSuricataAlert(rows.Scan)
		alerts = append(alerts, alert)
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("failed to query the alert page: %w", err)
	}
	return alerts, nil
}

// CountAlertsBySeverity counts the alerts of the time range, whatever severity
// is selected.
func (r *SuricataRepository) CountAlertsBySeverity(ctx context.Context, f alertPageFilter) (map[string]int, error) {
	where, args := f.where()
	// #nosec G202 -- where consists of literals, every value is an argument
	rows, err := r.getDB().QueryContext(ctx, "SELECT LOWER(severity), COUNT(*) FROM suricata_alerts WHERE "+where+" GROUP BY 1", args...)
	counts := map[string]int{"critical": 0, "high": 0, "medium": 0, "low": 0}
	err = readRows(rows, err, func() error {
		var severity string
		var count int
		if err := rows.Scan(&severity, &count); err != nil {
			return err
		}
		counts[severity] += count
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to count alerts: %w", err)
	}
	return counts, nil
}

const (
	alertPageDefaultLimit = 25
	alertPageMaxLimit     = 200
	// alertQueryTimeout ends a query over a year of alerts of a large
	// installation instead of keeping the page waiting.
	alertQueryTimeout = 30 * time.Second
)

// parseAlertPageFilter reads the filter from the request.
func parseAlertPageFilter(r *http.Request) (alertPageFilter, error) {
	q := r.URL.Query()
	f := alertPageFilter{AgentID: q.Get("agent_id"), TimeRange: q.Get("time_range")}
	if f.TimeRange == "" {
		f.TimeRange = "24h"
	}
	if !services.IsValidTimeRange(f.TimeRange) {
		return f, fmt.Errorf("time_range must be one of 1h, 24h, 7d, 30d, 1y, all")
	}
	if text := q.Get("severity"); text != "" {
		f.Severities = strings.Split(text, ",")
		for _, severity := range f.Severities {
			if !services.IsValidSeverity(severity) {
				return f, fmt.Errorf("severity must be critical, high, medium or low")
			}
		}
	}
	var err error
	if f.Limit, err = pageNumber(q.Get("limit"), alertPageDefaultLimit, 1, alertPageMaxLimit); err != nil {
		return f, fmt.Errorf("invalid limit")
	}
	if f.Offset, err = pageNumber(q.Get("offset"), 0, 0, 100_000_000); err != nil {
		return f, fmt.Errorf("invalid offset")
	}
	return f, nil
}

// HandleListAlertPage returns one page of the alerts of all sites or of one
// site, together with the counts of all severities in the time range.
func (g *Gateway) HandleListAlertPage(w http.ResponseWriter, r *http.Request) {
	filter, err := parseAlertPageFilter(r)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request: "+err.Error(), err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), alertQueryTimeout)
	defer cancel()
	repo := NewSuricataRepository(g.dbManager.GetDB)
	alerts, err := repo.ListAlertPage(ctx, filter)
	if err == nil {
		var counts map[string]int
		if counts, err = repo.CountAlertsBySeverity(ctx, filter); err == nil {
			respondWithJSON(w, http.StatusOK, map[string]interface{}{
				"success": true, "alerts": suricataAlertsForAPI(alerts), "counts": counts,
			})
			return
		}
	}
	logger.Error("[Suricata API] Failed to list alerts: %v", err)
	respondWithError(w, http.StatusInternalServerError, "Failed to load the alerts", err)
}
