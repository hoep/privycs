package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// AgentLogEntry represents a single log entry from an agent
type AgentLogEntry struct {
	ID         int64                  `json:"id"`
	AgentID    string                 `json:"agent_id"`
	Timestamp  time.Time              `json:"timestamp"`
	Level      string                 `json:"level"`
	Component  string                 `json:"component"`
	Message    string                 `json:"message"`
	Context    map[string]interface{} `json:"context,omitempty"`
	StackTrace *string                `json:"stack_trace,omitempty"`
	Source     string                 `json:"source,omitempty"`
}

// AgentLogsResponse represents the API response for agent logs
type AgentLogsResponse struct {
	Logs []AgentLogEntry `json:"logs"`
	// TotalCount counts the matching entries, at most agentLogsWindow;
	// TotalCapped says there are more.
	TotalCount  int            `json:"total_count"`
	TotalCapped bool           `json:"total_capped"`
	LevelCounts map[string]int `json:"level_counts"`
	Limit       int            `json:"limit"`
	Offset      int            `json:"offset"`
	TimeRange   string         `json:"time_range"`
	AgentID     string         `json:"agent_id,omitempty"`
}

// parseTimeRange converts time range string to duration
func parseTimeRange(timeRange string) (time.Duration, error) {
	switch timeRange {
	case "1h":
		return 1 * time.Hour, nil
	case "24h":
		return 24 * time.Hour, nil
	case "7d":
		return 7 * 24 * time.Hour, nil
	case "30d":
		return 30 * 24 * time.Hour, nil
	default:
		return 0, fmt.Errorf("invalid time range: %s", timeRange)
	}
}

// agentLogsWindow caps how many matching entries the counts look at. The
// table holds about two million entries a day; exact counts over 30 days
// would scan tens of millions of rows on every refresh.
const agentLogsWindow = 10000

// agentLogsFilter is the filter of one agent-log request.
type agentLogsFilter struct {
	since   time.Time
	agentID string
	level   string
	search  string
}

// where returns the WHERE clause and its arguments, numbered from $1.
func (f agentLogsFilter) where() (string, []interface{}) {
	clause := "timestamp >= $1"
	args := []interface{}{f.since}
	if f.agentID != "" {
		args = append(args, f.agentID)
		clause += fmt.Sprintf(" AND agent_id = $%d", len(args))
	}
	if f.level != "" {
		args = append(args, f.level)
		clause += fmt.Sprintf(" AND level = $%d", len(args))
	}
	if f.search != "" {
		args = append(args, "%"+f.search+"%")
		n := len(args)
		clause += fmt.Sprintf(" AND (message ILIKE $%d OR component ILIKE $%d OR source ILIKE $%d)", n, n, n)
	}
	return clause, args
}

// buildAgentLogsPageQuery returns one page of matching entries, newest first.
func buildAgentLogsPageQuery(f agentLogsFilter, limit, offset int) (string, []interface{}) {
	where, args := f.where()
	args = append(args, limit, offset)
	// #nosec G201 -- only $N placeholder indices are interpolated; values are bound via args
	query := fmt.Sprintf(`
		SELECT id, agent_id, timestamp, level, component, message, context, stack_trace, source
		FROM agent_logs
		WHERE %s
		ORDER BY timestamp DESC
		LIMIT $%d OFFSET $%d`, where, len(args)-1, len(args))
	return query, args
}

// buildAgentLogsCountQuery counts the newest agentLogsWindow matching entries
// per level. A total of agentLogsWindow means "at least that many".
func buildAgentLogsCountQuery(f agentLogsFilter) (string, []interface{}) {
	where, args := f.where()
	args = append(args, agentLogsWindow)
	// #nosec G201 -- only $N placeholder indices are interpolated; values are bound via args
	query := fmt.Sprintf(`
		SELECT level, COUNT(*) FROM (
			SELECT level FROM agent_logs
			WHERE %s
			ORDER BY timestamp DESC
			LIMIT $%d
		) newest GROUP BY level`, where, len(args))
	return query, args
}

// parseAgentLogRow scans a single log row into AgentLogEntry
func parseAgentLogRow(rows *sql.Rows) (AgentLogEntry, error) {
	var entry AgentLogEntry
	var contextJSON []byte
	var stackTrace sql.NullString

	err := rows.Scan(&entry.ID, &entry.AgentID, &entry.Timestamp, &entry.Level,
		&entry.Component, &entry.Message, &contextJSON, &stackTrace, &entry.Source)
	if err != nil {
		return entry, err
	}

	if len(contextJSON) > 0 {
		var context map[string]interface{}
		if err := json.Unmarshal(contextJSON, &context); err == nil {
			entry.Context = context
		}
	}

	if stackTrace.Valid {
		entry.StackTrace = &stackTrace.String
	}

	return entry, nil
}

// queryAndParseAgentLogs executes the query and parses all log rows
func queryAndParseAgentLogs(ctx context.Context, db *sql.DB, query string, args []interface{}) ([]AgentLogEntry, error) {
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	logs := []AgentLogEntry{}
	for rows.Next() {
		entry, err := parseAgentLogRow(rows)
		if err != nil {
			logger.Error("Failed to scan agent log entry: %v", err)
			continue
		}
		logs = append(logs, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration failed: %w", err)
	}

	return logs, nil
}

// countAgentLogs returns the per-level counts of the newest agentLogsWindow
// matching entries.
func countAgentLogs(ctx context.Context, db *sql.DB, f agentLogsFilter) (map[string]int, int, error) {
	query, args := buildAgentLogsCountQuery(f)
	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("count failed: %w", err)
	}
	defer rows.Close()
	counts := map[string]int{}
	total := 0
	for rows.Next() {
		var level string
		var n int
		if err := rows.Scan(&level, &n); err != nil {
			return nil, 0, fmt.Errorf("count scan failed: %w", err)
		}
		counts[level] = n
		total += n
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("count iteration failed: %w", err)
	}
	return counts, total, nil
}

// agentLogsPaging reads limit (1-200, default 50) and offset (0 up to the
// counted window).
func agentLogsPaging(r *http.Request) (int, int) {
	limit, err := strconv.Atoi(r.URL.Query().Get("limit"))
	if err != nil || limit < 1 || limit > 200 {
		limit = 50
	}
	offset, err := strconv.Atoi(r.URL.Query().Get("offset"))
	if err != nil || offset < 0 {
		offset = 0
	}
	if offset > agentLogsWindow {
		offset = agentLogsWindow
	}
	return limit, offset
}

// sendLogsResponse builds and sends the HTTP response with logs
func sendLogsResponse(w http.ResponseWriter, response AgentLogsResponse) error {
	logs, timeRange, agentID := response.Logs, response.TimeRange, response.AgentID

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(response); err != nil {
		return fmt.Errorf("failed to encode response: %w", err)
	}

	logger.Debug("Retrieved %d agent logs (time_range=%s, agent_id=%s)",
		len(logs), timeRange, agentID)
	return nil
}

// HandleGetAgentLogs retrieves agent logs from the database
// Query parameters: agent_id, time_range (1h/24h/7d/30d), level (DEBUG/INFO/WARNING/ERROR)
func (g *Gateway) HandleGetAgentLogs(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	timeRange := r.URL.Query().Get("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}
	level := r.URL.Query().Get("level")

	duration, err := parseTimeRange(timeRange)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid time_range parameter", nil)
		return
	}

	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		logger.Error("Database not available for agent logs query")
		respondWithError(w, http.StatusServiceUnavailable, "Database not available", nil)
		return
	}

	filter := agentLogsFilter{
		since:   time.Now().Add(-duration),
		agentID: agentID,
		level:   level,
		search:  strings.TrimSpace(r.URL.Query().Get("search")),
	}
	limit, offset := agentLogsPaging(r)

	// The page and the counts used to be the newest 1000 entries only -- a
	// few minutes at two million entries a day -- so the time range had no
	// effect and the page searched just those 1000 in the browser.
	ctx, cancel := context.WithTimeout(r.Context(), 20*time.Second)
	defer cancel()
	db := g.dbManager.GetDB()

	query, args := buildAgentLogsPageQuery(filter, limit, offset)
	logs, err := queryAndParseAgentLogs(ctx, db, query, args)
	if err != nil {
		logger.Error("Failed to retrieve logs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve logs", nil)
		return
	}
	counts, total, err := countAgentLogs(ctx, db, filter)
	if err != nil {
		logger.Error("Failed to count logs: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to count logs", nil)
		return
	}

	response := AgentLogsResponse{
		Logs:        logs,
		TotalCount:  total,
		TotalCapped: total >= agentLogsWindow,
		LevelCounts: counts,
		Limit:       limit,
		Offset:      offset,
		TimeRange:   timeRange,
		AgentID:     agentID,
	}
	if err := sendLogsResponse(w, response); err != nil {
		logger.Error("Failed to send response: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to encode response", nil)
	}
}
