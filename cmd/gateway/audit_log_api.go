package main

import (
	"bytes"
	"database/sql"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// auditEventsSource is the unified FROM source for all audit queries. It is the
// auth_audit_log table (authentication + user-account events) UNIONed with the
// high-signal security incidents recorded in system_activity_events:
// unauthorized access attempts and rate-limit violations. High-volume autoban
// churn (security_ban_*) is deliberately excluded so the audit log stays focused
// on identity/auth plus genuine intrusion attempts; those bans remain in the
// Security Center. Every column is normalised to the auth_audit_log shape and
// names so the existing filter/sort/search/pagination clauses apply unchanged.
// The constant contains no user input, so interpolating it via %s is safe.
// audit_events holds configuration changes, key rotations, denied
// authorizations and tracked commands. The default view leaves out the
// automatic commands of the built-in "system" user (DNS sync and the like, over
// 75% of the rows); include_system=true shows them. Its authentication events
// are left out: they repeat the rows of auth_audit_log.
const auditEventsSource = `(
		SELECT id::text AS id, COALESCE(user_id,'') AS user_id, COALESCE(email,'') AS email,
			action, COALESCE(host(ip_address),'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			success, COALESCE(error_message,'') AS error_message, metadata, created_at,
			COALESCE(event_type, action) AS event_type,
			'' AS agent_id, '' AS resource_type, '' AS resource_id, '' AS resource_name,
			NULL::jsonb AS state_before, NULL::jsonb AS state_after
		FROM auth_audit_log
		UNION ALL
		SELECT COALESCE(NULLIF(event_id,''), id::text) AS id, COALESCE(actor_id,'') AS user_id,
			COALESCE(actor_username,'') AS email, event_type AS action,
			COALESCE(host(actor_ip_address),'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			COALESCE(success,false) AS success, COALESCE(error_message,'') AS error_message,
			metadata, created_at, event_type,
			'' AS agent_id, COALESCE(target_type,'') AS resource_type, COALESCE(target_id,'') AS resource_id,
			COALESCE(target_name,'') AS resource_name, NULL::jsonb AS state_before, NULL::jsonb AS state_after
		FROM system_activity_events
		WHERE event_type IN ('unauthorized_access_attempt','rate_limit_exceeded')
		UNION ALL
		SELECT id::text AS id, COALESCE(user_id,'') AS user_id,
			COALESCE(username,'') AS email, event_type AS action,
			COALESCE(user_ip,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			COALESCE(success,false) AS success, COALESCE(error_message,'') AS error_message,
			metadata, created_at, event_type,
			COALESCE(agent_id,'') AS agent_id, COALESCE(resource_type,'') AS resource_type,
			COALESCE(resource_id,'') AS resource_id, COALESCE(resource_name,'') AS resource_name,
			state_before, state_after
		FROM audit_events
		WHERE deleted_at IS NULL AND event_category <> 'authentication'
	) AS audit`

// auditNotSystem leaves out the automatic commands.
const auditNotSystem = "email <> 'system'"

var likePattern = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

// auditFilter turns the filters of a request into a WHERE clause. The list, its
// numbers and the export use the same one.
func auditFilter(r *http.Request) (string, []interface{}) {
	q := r.URL.Query()
	where := []string{"true"}
	var args []interface{}
	add := func(clause string, value interface{}) {
		args = append(args, value)
		where = append(where, strings.ReplaceAll(clause, "$?", fmt.Sprintf("$%d", len(args))))
	}
	if q.Get("include_system") != "true" {
		where = append(where, auditNotSystem)
	}
	if v := q.Get("event_type"); v != "" {
		add("event_type = $?", v)
	}
	if v := q.Get("user_id"); v != "" {
		add("user_id = $?", v)
	}
	switch q.Get("success") {
	case "true":
		where = append(where, "success")
	case "false":
		where = append(where, "NOT success")
	}
	if v := q.Get("search"); v != "" {
		add(`(email ILIKE $? OR action ILIKE $? OR error_message ILIKE $? OR ip_address ILIKE $?
			OR agent_id ILIKE $? OR resource_id ILIKE $? OR resource_name ILIKE $?)`, "%"+likePattern.Replace(v)+"%")
	}
	if t, err := time.Parse(time.RFC3339, q.Get("start")); err == nil {
		add("created_at >= $?", t)
	}
	if t, err := time.Parse(time.RFC3339, q.Get("end")); err == nil {
		add("created_at <= $?", t)
	}
	return strings.Join(where, " AND "), args
}

// auditColumns are the columns scanAuditEntry reads.
const auditColumns = `id, user_id, email, action, ip_address, user_agent, success, error_message, metadata,
	created_at, event_type, agent_id, resource_type, resource_id, resource_name, state_before, state_after`

// auditEntry is one line of the audit log.
type auditEntry struct {
	ID           string          `json:"id"`
	UserID       string          `json:"user_id"`
	Email        string          `json:"email"`
	Action       string          `json:"action"`
	IPAddress    string          `json:"ip_address"`
	UserAgent    string          `json:"user_agent"`
	Success      bool            `json:"success"`
	ErrorMessage string          `json:"error_message"`
	Metadata     json.RawMessage `json:"metadata,omitempty"`
	CreatedAt    time.Time       `json:"created_at"`
	EventType    string          `json:"event_type"`
	AgentID      string          `json:"agent_id"`
	ResourceType string          `json:"resource_type"`
	ResourceID   string          `json:"resource_id"`
	ResourceName string          `json:"resource_name"`
	StateBefore  json.RawMessage `json:"state_before,omitempty"`
	StateAfter   json.RawMessage `json:"state_after,omitempty"`
}

func scanAuditEntry(rows *sql.Rows) (auditEntry, error) {
	var e auditEntry
	var metadata, before, after []byte
	err := rows.Scan(&e.ID, &e.UserID, &e.Email, &e.Action, &e.IPAddress, &e.UserAgent, &e.Success, &e.ErrorMessage,
		&metadata, &e.CreatedAt, &e.EventType, &e.AgentID, &e.ResourceType, &e.ResourceID, &e.ResourceName, &before, &after)
	e.Metadata, e.StateBefore, e.StateAfter = metadata, before, after
	return e, err
}

// HandleListAuditLog returns one page of the audit log.
func (g *Gateway) HandleListAuditLog(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 500 {
		limit = 50
	}
	offset = max(offset, 0)

	where, args := auditFilter(r)
	sortBy := r.URL.Query().Get("sort_by")
	validSorts := map[string]bool{"created_at": true, "event_type": true, "email": true, "success": true, "action": true}
	if !validSorts[sortBy] {
		sortBy = "created_at"
	}
	sortOrder := "DESC"
	if r.URL.Query().Get("sort_order") == "ASC" {
		sortOrder = "ASC"
	}

	var total int
	// #nosec G202 -- the source is a constant and where holds only $N placeholders; values flow through args
	if err := db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM "+auditEventsSource+" WHERE "+where, args...).Scan(&total); err != nil {
		logger.Error("[AuditLog] Count failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query audit log", nil)
		return
	}

	// #nosec G201 -- the source is a constant; where uses only $N placeholders; sortBy is allowlist-validated and sortOrder is ASC or DESC
	query := fmt.Sprintf("SELECT %s FROM %s WHERE %s ORDER BY %s %s, id LIMIT $%d OFFSET $%d",
		auditColumns, auditEventsSource, where, sortBy, sortOrder, len(args)+1, len(args)+2)
	rows, err := db.QueryContext(r.Context(), query, append(args, limit, offset)...)
	events := make([]auditEntry, 0, limit)
	if err := readRows(rows, err, func() error {
		e, err := scanAuditEntry(rows)
		events = append(events, e)
		return err
	}); err != nil {
		logger.Error("[AuditLog] Query failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query audit log", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"events":  events,
		"total":   total,
		"limit":   limit,
		"offset":  offset,
	})
}

// HandleGetAuditStats returns the numbers of the audit log with the same filters
// as the list, and the event types of the period for the filter menu.
func (g *Gateway) HandleGetAuditStats(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()
	hours := 24
	if h, err := strconv.Atoi(r.URL.Query().Get("hours")); err == nil && h > 0 {
		hours = h
	}
	if q := r.URL.Query(); q.Get("start") == "" {
		q.Set("start", time.Now().Add(-time.Duration(hours)*time.Hour).Format(time.RFC3339))
		r = r.Clone(r.Context())
		r.URL.RawQuery = q.Encode()
	}
	where, args := auditFilter(r)
	fail := func(err error) {
		logger.Error("[AuditLog] Statistics failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query audit statistics", nil)
	}

	var total, successCount int
	// #nosec G202 -- the source is a constant and where holds only $N placeholders; values flow through args
	if err := db.QueryRowContext(r.Context(), "SELECT COUNT(*), COUNT(*) FILTER (WHERE success) FROM "+
		auditEventsSource+" WHERE "+where, args...).Scan(&total, &successCount); err != nil {
		fail(err)
		return
	}

	failures := make([]map[string]interface{}, 0)
	// #nosec G202 -- the source is a constant and where holds only $N placeholders; values flow through args
	failRows, err := db.QueryContext(r.Context(), "SELECT "+auditColumns+" FROM "+auditEventsSource+
		" WHERE NOT success AND "+where+" ORDER BY created_at DESC LIMIT 5", args...)
	if err := readRows(failRows, err, func() error {
		e, err := scanAuditEntry(failRows)
		failures = append(failures, map[string]interface{}{
			"email": e.Email, "ip_address": e.IPAddress, "error": e.ErrorMessage, "created_at": e.CreatedAt,
		})
		return err
	}); err != nil {
		fail(err)
		return
	}

	// Only the period and the system switch: the menu must keep all types.
	menu := r.Clone(r.Context())
	q := menu.URL.Query()
	for _, name := range []string{"event_type", "user_id", "success", "search"} {
		q.Del(name)
	}
	menu.URL.RawQuery = q.Encode()
	where, args = auditFilter(menu)
	byType := make(map[string]int)
	// #nosec G202 -- the source is a constant and where holds only $N placeholders; values flow through args
	rows, err := db.QueryContext(r.Context(), "SELECT event_type, COUNT(*) FROM "+auditEventsSource+
		" WHERE "+where+" GROUP BY event_type", args...)
	if err := readRows(rows, err, func() error {
		var name string
		var count int
		err := rows.Scan(&name, &count)
		byType[name] = count
		return err
	}); err != nil {
		fail(err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"total":           total,
		"success_count":   successCount,
		"failure_count":   total - successCount,
		"by_event_type":   byType,
		"recent_failures": failures,
		"hours":           hours,
	})
}

// auditExportLimit bounds an export. The header X-Audit-Total tells how many
// entries match, so that the console can say when the file is not complete.
const auditExportLimit = 50000

// HandleExportAuditLog exports the entries the page shows, with all filters.
func (g *Gateway) HandleExportAuditLog(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()
	where, args := auditFilter(r)
	fail := func(err error) {
		logger.Error("[AuditLog] Export failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Export failed", nil)
	}

	var total int
	// #nosec G202 -- the source is a constant and where holds only $N placeholders; values flow through args
	if err := db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM "+auditEventsSource+" WHERE "+where, args...).Scan(&total); err != nil {
		fail(err)
		return
	}
	// Written to memory first: a failure halfway must not look like a whole file.
	var out bytes.Buffer
	cw := csv.NewWriter(&out)
	_ = cw.Write([]string{"ID", "UserID", "Email", "Action", "EventType", "IPAddress", "Success", "ErrorMessage", "CreatedAt",
		"Site", "ResourceType", "ResourceID", "ResourceName", "Before", "After", "Metadata"})
	// #nosec G201 -- the source is a constant; where uses only $N placeholders; values flow through args
	rows, err := db.QueryContext(r.Context(), fmt.Sprintf("SELECT %s FROM %s WHERE %s ORDER BY created_at DESC, id LIMIT %d",
		auditColumns, auditEventsSource, where, auditExportLimit), args...)
	if err := readRows(rows, err, func() error {
		e, err := scanAuditEntry(rows)
		if err != nil {
			return err
		}
		return cw.Write([]string{
			csvSafe(e.ID), csvSafe(e.UserID), csvSafe(e.Email), csvSafe(e.Action), csvSafe(e.EventType),
			csvSafe(e.IPAddress), strconv.FormatBool(e.Success), csvSafe(e.ErrorMessage), e.CreatedAt.Format(time.RFC3339),
			csvSafe(e.AgentID), csvSafe(e.ResourceType), csvSafe(e.ResourceID), csvSafe(e.ResourceName),
			csvSafe(string(e.StateBefore)), csvSafe(string(e.StateAfter)), csvSafe(string(e.Metadata)),
		})
	}); err != nil {
		fail(err)
		return
	}
	cw.Flush()

	recordAccessChange(db, r, "audit_log_exported", "audit_log", "", "", map[string]interface{}{
		"entries": min(float64(total), auditExportLimit), "filters": r.URL.RawQuery,
	})
	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=audit_log.csv")
	w.Header().Set("X-Audit-Total", strconv.Itoa(total))
	w.Header().Set("X-Audit-Limit", strconv.Itoa(auditExportLimit))
	_, _ = w.Write(out.Bytes())
}

// csvSafe neutralises spreadsheet formulas. Fields such as the e-mail of a
// failed login are attacker-controlled; a value starting with = + - @ (or a
// tab / carriage return) would run as a formula when the export is opened
// in a spreadsheet. A leading apostrophe makes it plain text.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}
