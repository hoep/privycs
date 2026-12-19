package main

import (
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
// authorizations and tracked commands. It used to be written but shown
// nowhere: the audit log read only logins and two security events. The
// default view leaves out the automatic commands of the built-in "system"
// user (DNS sync and the like, over 75% of the rows); include_system=true
// shows them.
const auditEventsSource = `(
		SELECT id::text AS id, COALESCE(user_id,'') AS user_id, COALESCE(email,'') AS email,
			action, COALESCE(ip_address::text,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			success, COALESCE(error_message,'') AS error_message, metadata, created_at,
			COALESCE(event_type, action) AS event_type
		FROM auth_audit_log
		UNION ALL
		SELECT COALESCE(NULLIF(event_id,''), id::text) AS id, COALESCE(actor_id,'') AS user_id,
			COALESCE(actor_username,'') AS email, event_type AS action,
			COALESCE(actor_ip_address::text,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			COALESCE(success,false) AS success, COALESCE(error_message,'') AS error_message,
			metadata, created_at, event_type
		FROM system_activity_events
		WHERE event_type IN ('unauthorized_access_attempt','rate_limit_exceeded')
		UNION ALL
		SELECT id::text AS id, COALESCE(user_id,'') AS user_id,
			COALESCE(username,'') AS email, event_type AS action,
			COALESCE(user_ip,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			COALESCE(success,false) AS success, COALESCE(error_message,'') AS error_message,
			metadata, created_at, event_type
		FROM audit_events
		WHERE deleted_at IS NULL
			-- sign-ins and sign-outs are recorded in auth_audit_log above;
			-- audit_events repeats them as auth_login/auth_logout.
			AND event_type NOT IN ('auth_login', 'auth_logout') AND COALESCE(username,'') <> 'system'
	) AS audit`

const auditEventsSourceWithSystem = `(
		SELECT id::text AS id, COALESCE(user_id,'') AS user_id, COALESCE(email,'') AS email,
			action, COALESCE(ip_address::text,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			success, COALESCE(error_message,'') AS error_message, metadata, created_at,
			COALESCE(event_type, action) AS event_type
		FROM auth_audit_log
		UNION ALL
		SELECT COALESCE(NULLIF(event_id,''), id::text) AS id, COALESCE(actor_id,'') AS user_id,
			COALESCE(actor_username,'') AS email, event_type AS action,
			COALESCE(actor_ip_address::text,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			COALESCE(success,false) AS success, COALESCE(error_message,'') AS error_message,
			metadata, created_at, event_type
		FROM system_activity_events
		WHERE event_type IN ('unauthorized_access_attempt','rate_limit_exceeded')
		UNION ALL
		SELECT id::text AS id, COALESCE(user_id,'') AS user_id,
			COALESCE(username,'') AS email, event_type AS action,
			COALESCE(user_ip,'') AS ip_address, COALESCE(user_agent,'') AS user_agent,
			COALESCE(success,false) AS success, COALESCE(error_message,'') AS error_message,
			metadata, created_at, event_type
		FROM audit_events
		WHERE deleted_at IS NULL
			-- sign-ins and sign-outs are recorded in auth_audit_log above;
			-- audit_events repeats them as auth_login/auth_logout.
			AND event_type NOT IN ('auth_login', 'auth_logout')
	) AS audit`

// auditSource picks the audit source for a request; both are constants.
func auditSource(r *http.Request) string {
	if r.URL.Query().Get("include_system") == "true" {
		return auditEventsSourceWithSystem
	}
	return auditEventsSource
}

// HandleListAuditLog returns audit log entries from auth_audit_log with filtering
func (g *Gateway) HandleListAuditLog(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	// Parse query parameters
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	if limit <= 0 || limit > 500 {
		limit = 50
	}

	eventType := r.URL.Query().Get("event_type")
	userID := r.URL.Query().Get("user_id")
	success := r.URL.Query().Get("success")
	search := r.URL.Query().Get("search")
	startDate := r.URL.Query().Get("start")
	endDate := r.URL.Query().Get("end")
	sortBy := r.URL.Query().Get("sort_by")
	sortOrder := r.URL.Query().Get("sort_order")

	// Build query
	where := []string{"1=1"}
	args := []interface{}{}
	argIdx := 1

	if eventType != "" {
		where = append(where, fmt.Sprintf("event_type = $%d", argIdx))
		args = append(args, eventType)
		argIdx++
	}
	if userID != "" {
		where = append(where, fmt.Sprintf("user_id = $%d", argIdx))
		args = append(args, userID)
		argIdx++
	}
	if success == "true" {
		where = append(where, "success = true")
	} else if success == "false" {
		where = append(where, "success = false")
	}
	if search != "" {
		where = append(where, fmt.Sprintf("(email ILIKE $%d OR action ILIKE $%d OR error_message ILIKE $%d OR ip_address::text ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+search+"%")
		argIdx++
	}
	if startDate != "" {
		if t, err := time.Parse(time.RFC3339, startDate); err == nil {
			where = append(where, fmt.Sprintf("created_at >= $%d", argIdx))
			args = append(args, t)
			argIdx++
		}
	}
	if endDate != "" {
		if t, err := time.Parse(time.RFC3339, endDate); err == nil {
			where = append(where, fmt.Sprintf("created_at <= $%d", argIdx))
			args = append(args, t)
			argIdx++
		}
	}

	whereClause := strings.Join(where, " AND ")

	// Validate sort
	validSorts := map[string]bool{"created_at": true, "event_type": true, "email": true, "success": true, "action": true}
	if !validSorts[sortBy] {
		sortBy = "created_at"
	}
	if sortOrder != "ASC" {
		sortOrder = "DESC"
	}

	// Count total
	var total int
	// #nosec G201 -- the audit source is a constant; whereClause uses only $N placeholders; values flow through args slice
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE %s", auditSource(r), whereClause)
	_ = db.QueryRowContext(r.Context(), countQuery, args...).Scan(&total)

	// Query events
	// #nosec G201 -- the audit source is a constant; whereClause uses only $N placeholders; sortBy is allowlist-validated and sortOrder coerced to ASC/DESC
	query := fmt.Sprintf(`
		SELECT id, user_id, email, action,
			ip_address, user_agent,
			success, error_message, metadata, created_at,
			event_type
		FROM %s
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d`,
		auditSource(r), whereClause, sortBy, sortOrder, argIdx, argIdx+1)

	args = append(args, limit, offset)

	rows, err := db.QueryContext(r.Context(), query, args...)
	if err != nil {
		logger.Info("[AuditLog] Query failed: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query audit log", nil)
		return
	}
	defer rows.Close()

	events := make([]map[string]interface{}, 0)
	for rows.Next() {
		var id, userID, email, action, ipAddress, userAgent, errorMsg, eventType string
		var success bool
		var metadata []byte
		var createdAt time.Time

		if err := rows.Scan(&id, &userID, &email, &action, &ipAddress, &userAgent,
			&success, &errorMsg, &metadata, &createdAt, &eventType); err != nil {
			continue
		}

		event := map[string]interface{}{
			"id":            id,
			"user_id":       userID,
			"email":         email,
			"action":        action,
			"event_type":    eventType,
			"ip_address":    ipAddress,
			"user_agent":    userAgent,
			"success":       success,
			"error_message": errorMsg,
			"created_at":    createdAt,
		}

		if metadata != nil {
			var meta interface{}
			if json.Unmarshal(metadata, &meta) == nil {
				event["metadata"] = meta
			}
		}

		events = append(events, event)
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

// HandleGetAuditStats returns audit statistics with the same filters as the log endpoint
func (g *Gateway) HandleGetAuditStats(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	hours := 24
	if h, err := strconv.Atoi(r.URL.Query().Get("hours")); err == nil && h > 0 {
		hours = h
	}

	// Build WHERE clause from filters (same as HandleListAuditLog)
	where := []string{"created_at >= $1"}
	args := []interface{}{time.Now().Add(-time.Duration(hours) * time.Hour)}
	argIdx := 2

	if et := r.URL.Query().Get("event_type"); et != "" {
		where = append(where, fmt.Sprintf("COALESCE(event_type, action) = $%d", argIdx))
		args = append(args, et)
		argIdx++
	}
	if s := r.URL.Query().Get("success"); s == "true" {
		where = append(where, "success = true")
	} else if s == "false" {
		where = append(where, "success = false")
	}
	if search := r.URL.Query().Get("search"); search != "" {
		where = append(where, fmt.Sprintf("(email ILIKE $%d OR action ILIKE $%d OR error_message ILIKE $%d OR ip_address::text ILIKE $%d)", argIdx, argIdx, argIdx, argIdx))
		args = append(args, "%"+search+"%")
	}

	whereClause := strings.Join(where, " AND ")

	var total, successCount, failCount int
	// #nosec G201 -- the audit source is a constant; whereClause uses only $N placeholders; values flow through args slice
	_ = db.QueryRowContext(r.Context(), fmt.Sprintf("SELECT COUNT(*), COALESCE(SUM(CASE WHEN success THEN 1 ELSE 0 END),0), COALESCE(SUM(CASE WHEN NOT success THEN 1 ELSE 0 END),0) FROM %s WHERE %s", auditSource(r), whereClause), args...).Scan(&total, &successCount, &failCount)

	// By event type (always unfiltered by event_type so dropdown stays complete)
	typeArgs := []interface{}{args[0]} // only time filter
	// #nosec G202 -- auditSource returns one of two constant sources; the time filter is a $1 placeholder
	typeRows, _ := db.QueryContext(r.Context(), "SELECT COALESCE(event_type, action), COUNT(*) FROM "+auditSource(r)+" WHERE created_at >= $1 GROUP BY COALESCE(event_type, action) ORDER BY count DESC", typeArgs...)
	byType := make(map[string]int)
	if typeRows != nil {
		for typeRows.Next() {
			var t string
			var c int
			_ = typeRows.Scan(&t, &c)
			byType[t] = c
		}
		_ = typeRows.Close()
	}

	// Recent failures (with filters)
	// #nosec G201 -- the audit source is a constant; whereClause uses only $N placeholders; values flow through args slice
	failRows, _ := db.QueryContext(r.Context(), fmt.Sprintf(`SELECT COALESCE(email, ''), COALESCE(ip_address::text, ''), COALESCE(error_message, ''), created_at
		FROM %s WHERE success = false AND %s ORDER BY created_at DESC LIMIT 5`, auditSource(r), whereClause), args...)
	failures := make([]map[string]interface{}, 0)
	if failRows != nil {
		for failRows.Next() {
			var email, ip, errMsg string
			var at time.Time
			_ = failRows.Scan(&email, &ip, &errMsg, &at)
			failures = append(failures, map[string]interface{}{
				"email": email, "ip_address": ip, "error": errMsg, "created_at": at,
			})
		}
		_ = failRows.Close()
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":         true,
		"total":           total,
		"success_count":   successCount,
		"failure_count":   failCount,
		"by_event_type":   byType,
		"recent_failures": failures,
		"hours":           hours,
	})
}

// HandleExportAuditLog exports audit log as CSV
func (g *Gateway) HandleExportAuditLog(w http.ResponseWriter, r *http.Request) {
	db := g.connectionPool.GetDB()

	// The page sends the selected start; it used to be ignored and the export
	// was always the newest 10000 entries.
	where := "1=1"
	args := []interface{}{}
	if start := r.URL.Query().Get("start"); start != "" {
		if t, err := time.Parse(time.RFC3339, start); err == nil {
			where = "created_at >= $1"
			args = append(args, t)
		}
	}

	// #nosec G202 -- the audit source is a constant and where holds only a $1 placeholder; values flow through args
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, user_id, email, action,
			event_type, ip_address,
			success, error_message, created_at
		FROM `+auditSource(r)+` WHERE `+where+` ORDER BY created_at DESC LIMIT 10000`, args...)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Export failed", nil)
		return
	}
	defer rows.Close()

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set("Content-Disposition", "attachment; filename=audit_log.csv")
	cw := csv.NewWriter(w)
	_ = cw.Write([]string{"ID", "UserID", "Email", "Action", "EventType", "IPAddress", "Success", "ErrorMessage", "CreatedAt"})

	for rows.Next() {
		var id, userID, email, action, eventType, ip, errMsg string
		var success bool
		var createdAt time.Time
		if err := rows.Scan(&id, &userID, &email, &action, &eventType, &ip, &success, &errMsg, &createdAt); err != nil {
			continue
		}
		_ = cw.Write([]string{
			csvSafe(id), csvSafe(userID), csvSafe(email), csvSafe(action), csvSafe(eventType),
			csvSafe(ip), strconv.FormatBool(success), csvSafe(errMsg), createdAt.Format(time.RFC3339),
		})
	}
	cw.Flush()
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
