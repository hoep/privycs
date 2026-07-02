package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// TrafficFlowAPIHandler handles traffic flow API endpoints
type TrafficFlowAPIHandler struct {
	gateway *Gateway
}

// NewTrafficFlowAPIHandler creates a new traffic flow API handler
func NewTrafficFlowAPIHandler(gateway *Gateway) *TrafficFlowAPIHandler {
	return &TrafficFlowAPIHandler{gateway: gateway}
}

// RegisterTrafficFlowRoutes registers all traffic flow routes
func (h *TrafficFlowAPIHandler) RegisterTrafficFlowRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.Handle("/api/v1/traffic-flows", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleListFlows))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/top-destinations", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleTopDestinations))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/top-sources", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleTopSources))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/by-agent/{agent_id}", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleFlowsByAgent))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/summary", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleFlowSummary))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/config/interval", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSetTrafficFlowInterval))).Methods("PUT")

	logger.Info("Traffic flow API endpoints registered")
}

func (h *TrafficFlowAPIHandler) sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		logger.Info("[TrafficFlowAPI] Failed to encode JSON: %v", err)
	}
}

func (h *TrafficFlowAPIHandler) sendError(w http.ResponseWriter, status int, message string) {
	h.sendJSON(w, status, map[string]interface{}{
		"success": false,
		"error":   message,
	})
}

func (h *TrafficFlowAPIHandler) getDB() *sql.DB {
	return h.gateway.connectionPool.GetDB()
}

// selectTable picks the right aggregation table based on time range
func (h *TrafficFlowAPIHandler) selectTable(since time.Time) string {
	duration := time.Since(since)
	switch {
	case duration <= 2*time.Hour:
		return "traffic_flows_timeseries"
	case duration <= 7*24*time.Hour:
		return "traffic_flows_5min"
	default:
		return "traffic_flows_hourly"
	}
}

func (h *TrafficFlowAPIHandler) parseTimeRange(r *http.Request) (time.Time, time.Time) {
	now := time.Now()
	sinceStr := r.URL.Query().Get("since")
	untilStr := r.URL.Query().Get("until")
	timeRange := r.URL.Query().Get("time_range")

	var since, until time.Time
	until = now

	switch {
	case timeRange != "":
		switch timeRange {
		case "15m":
			since = now.Add(-15 * time.Minute)
		case "1h":
			since = now.Add(-1 * time.Hour)
		case "6h":
			since = now.Add(-6 * time.Hour)
		case "24h":
			since = now.Add(-24 * time.Hour)
		case "7d":
			since = now.Add(-7 * 24 * time.Hour)
		case "30d":
			since = now.Add(-30 * 24 * time.Hour)
		case "365d":
			since = now.Add(-365 * 24 * time.Hour)
		default:
			since = now.Add(-1 * time.Hour)
		}
	case sinceStr != "":
		parsed, err := time.Parse(time.RFC3339, sinceStr)
		if err == nil {
			since = parsed
		} else {
			since = now.Add(-1 * time.Hour)
		}
	default:
		since = now.Add(-1 * time.Hour)
	}

	if untilStr != "" {
		parsed, err := time.Parse(time.RFC3339, untilStr)
		if err == nil {
			until = parsed
		}
	}

	return since, until
}

func (h *TrafficFlowAPIHandler) handleListFlows(w http.ResponseWriter, r *http.Request) {
	since, until := h.parseTimeRange(r)
	tableName := h.selectTable(since)

	agentID := r.URL.Query().Get("agent_id")
	protocol := r.URL.Query().Get("protocol")
	dstPort := r.URL.Query().Get("dst_port")

	// Use raw timeseries for short ranges (has src_ip + real byte counters)
	// Use aggregated tables for longer ranges (better performance, less rows)
	isRaw := tableName == "traffic_flows_timeseries"
	var selectCols string
	if isRaw {
		selectCols = `time, agent_id, protocol,
			REGEXP_REPLACE(host(src_ip), '^::ffff:', '') as src_ip,
			REGEXP_REPLACE(host(dst_ip), '^::ffff:', '') as dst_ip,
			dst_port, interface_name, process_name, rx_bytes, tx_bytes, connection_count`
	} else {
		selectCols = `time, agent_id, protocol,
			''::text as src_ip,
			REGEXP_REPLACE(host(dst_ip), '^::ffff:', '') as dst_ip,
			dst_port, interface_name, process_name, rx_bytes_sum, tx_bytes_sum, connection_count`
	}

	// #nosec G201 -- tableName is from hardcoded selectTable(), not user input
	query := `SELECT ` + selectCols + ` FROM ` + tableName + ` WHERE time >= $1 AND time <= $2`
	args := []interface{}{since, until}
	argIdx := 3

	if agentID != "" {
		query += ` AND agent_id = $` + strconv.Itoa(argIdx)
		args = append(args, agentID)
		argIdx++
	}
	if protocol != "" {
		query += ` AND protocol = $` + strconv.Itoa(argIdx)
		args = append(args, protocol)
		argIdx++
	}
	if dstPort != "" {
		port, err := strconv.Atoi(dstPort)
		if err == nil {
			query += ` AND dst_port = $` + strconv.Itoa(argIdx)
			args = append(args, port)
		}
	}

	// No server-side limit -- client handles pagination (tables are bounded by retention)
	query += ` ORDER BY time DESC`

	// #nosec G201 -- tableName is from hardcoded selectTable(), not user input
	rows, err := h.getDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query flows: "+err.Error())
		return
	}
	defer rows.Close()

	var flows []map[string]interface{}
	for rows.Next() {
		var t, agID, proto, srcIP, dstIP, ifName, procName string
		var dPort, connCount int
		var rxBytes, txBytes int64
		if err := rows.Scan(&t, &agID, &proto, &srcIP, &dstIP, &dPort, &ifName, &procName, &rxBytes, &txBytes, &connCount); err != nil {
			continue
		}
		flows = append(flows, map[string]interface{}{
			"time":             t,
			"agent_id":         agID,
			"protocol":         proto,
			"src_ip":           srcIP,
			"dst_ip":           dstIP,
			"dst_port":         dPort,
			"interface_name":   ifName,
			"process_name":     procName,
			"rx_bytes":         rxBytes,
			"tx_bytes":         txBytes,
			"connection_count": connCount,
		})
	}
	if flows == nil {
		flows = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"flows":   flows,
		"table":   tableName,
	})
}

func (h *TrafficFlowAPIHandler) handleTopDestinations(w http.ResponseWriter, r *http.Request) {
	since, until := h.parseTimeRange(r)
	tableName := h.selectTable(since)

	rxCol, txCol := "rx_bytes_sum", "tx_bytes_sum"
	if tableName == "traffic_flows_timeseries" {
		rxCol, txCol = "rx_bytes", "tx_bytes"
	}

	agentID := r.URL.Query().Get("agent_id")
	protocol := r.URL.Query().Get("protocol")

	// #nosec G201 -- tableName and column names are from hardcoded values, not user input
	query := `SELECT REGEXP_REPLACE(host(dst_ip), '^::ffff:', ''), dst_port, SUM(connection_count) as total_connections,
	          SUM(` + rxCol + `) as total_rx, SUM(` + txCol + `) as total_tx
	          FROM ` + tableName + ` WHERE time >= $1 AND time <= $2`
	args := []interface{}{since, until}
	argIdx := 3
	if agentID != "" {
		query += fmt.Sprintf(` AND agent_id = $%d`, argIdx)
		args = append(args, agentID)
		argIdx++
	}
	if protocol != "" {
		query += fmt.Sprintf(` AND protocol = $%d`, argIdx)
		args = append(args, protocol)
	}
	query += ` GROUP BY dst_ip, dst_port ORDER BY total_connections DESC LIMIT 10`

	rows, err := h.getDB().QueryContext(r.Context(), query, args...)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query top destinations: "+err.Error())
		return
	}
	defer rows.Close()

	var destinations []map[string]interface{}
	for rows.Next() {
		var dstIP string
		var dstPort int
		var totalConn int64
		var totalRx, totalTx int64
		if err := rows.Scan(&dstIP, &dstPort, &totalConn, &totalRx, &totalTx); err != nil {
			continue
		}
		destinations = append(destinations, map[string]interface{}{
			"dst_ip":           dstIP,
			"dst_port":         dstPort,
			"connection_count": totalConn,
			"rx_bytes":         totalRx,
			"tx_bytes":         totalTx,
		})
	}
	if destinations == nil {
		destinations = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":      true,
		"destinations": destinations,
	})
}

func (h *TrafficFlowAPIHandler) handleTopSources(w http.ResponseWriter, r *http.Request) {
	since, until := h.parseTimeRange(r)

	// Source IP only available in raw timeseries
	tableName := "traffic_flows_timeseries"
	if time.Since(since) > 6*time.Hour {
		// Raw data may be cleaned up, but still try
		tableName = "traffic_flows_timeseries"
	}

	// #nosec G201 -- tableName is from hardcoded value, not user input
	query := `SELECT REGEXP_REPLACE(host(src_ip), '^::ffff:', ''), COUNT(*) as total_flows,
	          SUM(rx_bytes) as total_rx, SUM(tx_bytes) as total_tx
	          FROM ` + tableName + ` WHERE time >= $1 AND time <= $2
	          GROUP BY src_ip ORDER BY total_flows DESC LIMIT 10`

	rows, err := h.getDB().QueryContext(r.Context(), query, since, until)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query top sources: "+err.Error())
		return
	}
	defer rows.Close()

	var sources []map[string]interface{}
	for rows.Next() {
		var srcIP string
		var totalFlows, totalRx, totalTx int64
		if err := rows.Scan(&srcIP, &totalFlows, &totalRx, &totalTx); err != nil {
			continue
		}
		sources = append(sources, map[string]interface{}{
			"src_ip":   srcIP,
			"flows":    totalFlows,
			"rx_bytes": totalRx,
			"tx_bytes": totalTx,
		})
	}
	if sources == nil {
		sources = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"sources": sources,
	})
}

func (h *TrafficFlowAPIHandler) handleFlowsByAgent(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	since, until := h.parseTimeRange(r)
	tableName := h.selectTable(since)

	rxCol, txCol := "rx_bytes_sum", "tx_bytes_sum"
	if tableName == "traffic_flows_timeseries" {
		rxCol, txCol = "rx_bytes", "tx_bytes"
	}

	// #nosec G201 -- tableName and column names are from hardcoded values, not user input
	query := `SELECT time, protocol, REGEXP_REPLACE(host(dst_ip), '^::ffff:', ''), dst_port, interface_name, process_name,
	          ` + rxCol + `, ` + txCol + `, connection_count
	          FROM ` + tableName + ` WHERE agent_id = $1 AND time >= $2 AND time <= $3
	          ORDER BY time DESC LIMIT 100`

	rows, err := h.getDB().QueryContext(r.Context(), query, agentID, since, until)
	if err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query agent flows: "+err.Error())
		return
	}
	defer rows.Close()

	var flows []map[string]interface{}
	for rows.Next() {
		var t, proto, dstIP, ifName, procName string
		var dPort, connCount int
		var rxBytes, txBytes int64
		if err := rows.Scan(&t, &proto, &dstIP, &dPort, &ifName, &procName, &rxBytes, &txBytes, &connCount); err != nil {
			continue
		}
		flows = append(flows, map[string]interface{}{
			"time":             t,
			"protocol":         proto,
			"dst_ip":           dstIP,
			"dst_port":         dPort,
			"interface_name":   ifName,
			"process_name":     procName,
			"rx_bytes":         rxBytes,
			"tx_bytes":         txBytes,
			"connection_count": connCount,
		})
	}
	if flows == nil {
		flows = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"agent_id": agentID,
		"flows":    flows,
		"table":    tableName,
	})
}

func (h *TrafficFlowAPIHandler) handleFlowSummary(w http.ResponseWriter, r *http.Request) {
	since, until := h.parseTimeRange(r)
	tableName := h.selectTable(since)

	rxCol, txCol := "rx_bytes_sum", "tx_bytes_sum"
	if tableName == "traffic_flows_timeseries" {
		rxCol, txCol = "rx_bytes", "tx_bytes"
	}

	agentID := r.URL.Query().Get("agent_id")
	protocol := r.URL.Query().Get("protocol")
	extraFilter := ""
	var summaryArgs []interface{}
	summaryArgs = append(summaryArgs, since, until)
	argIdx := 3
	if agentID != "" {
		extraFilter += fmt.Sprintf(" AND agent_id = $%d", argIdx)
		summaryArgs = append(summaryArgs, agentID)
		argIdx++
	}
	if protocol != "" {
		extraFilter += fmt.Sprintf(" AND protocol = $%d", argIdx)
		summaryArgs = append(summaryArgs, protocol)
	}

	var totalFlows, totalRx, totalTx, uniqueDests int64

	// #nosec G201 -- tableName, column names, agentFilter are from hardcoded/validated values
	_ = h.getDB().QueryRowContext(r.Context(),
		`SELECT COALESCE(SUM(connection_count), 0), COALESCE(SUM(`+rxCol+`), 0), COALESCE(SUM(`+txCol+`), 0)
		 FROM `+tableName+` WHERE time >= $1 AND time <= $2`+extraFilter, summaryArgs...).Scan(&totalFlows, &totalRx, &totalTx)

	_ = h.getDB().QueryRowContext(r.Context(),
		`SELECT COUNT(DISTINCT dst_ip) FROM `+tableName+` WHERE time >= $1 AND time <= $2`+extraFilter,
		summaryArgs...).Scan(&uniqueDests)

	// Protocol breakdown
	protoRows, err := h.getDB().QueryContext(r.Context(),
		`SELECT protocol, SUM(connection_count) as total
		 FROM `+tableName+` WHERE time >= $1 AND time <= $2`+extraFilter+`
		 GROUP BY protocol ORDER BY total DESC`, summaryArgs...)

	protocols := make(map[string]int64)
	if err == nil {
		defer protoRows.Close()
		for protoRows.Next() {
			var proto string
			var total int64
			if err := protoRows.Scan(&proto, &total); err == nil {
				protocols[proto] = total
			}
		}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success": true,
		"summary": map[string]interface{}{
			"total_flows":         totalFlows,
			"unique_destinations": uniqueDests,
			"total_rx_bytes":      totalRx,
			"total_tx_bytes":      totalTx,
			"protocols":           protocols,
			"table":               tableName,
		},
	})
}

func (h *TrafficFlowAPIHandler) handleSetTrafficFlowInterval(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IntervalSeconds int `json:"interval_seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.sendError(w, http.StatusBadRequest, "Invalid JSON: "+err.Error())
		return
	}
	if req.IntervalSeconds < 10 || req.IntervalSeconds > 3600 {
		h.sendError(w, http.StatusBadRequest, "interval_seconds must be between 10 and 3600")
		return
	}

	h.gateway.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(h.gateway.agents))
	for _, agent := range h.gateway.agents {
		if agent.isVirtualSystemAgent() {
			continue // no WebSocket -> cannot receive the config broadcast
		}
		agents = append(agents, agent)
	}
	h.gateway.agentsMutex.RUnlock()

	msg := GatewayMessage{
		Type:      "traffic_flow_config",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"interval_seconds": req.IntervalSeconds,
		},
	}

	sent := 0
	for _, agent := range agents {
		msg.AgentID = agent.ID
		if err := agent.SendMessage(msg); err == nil {
			sent++
		}
	}

	logger.Info("[TrafficFlowAPI] Traffic flow interval set to %ds, sent to %d agents", req.IntervalSeconds, sent)
	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"interval":    req.IntervalSeconds,
		"agents_sent": sent,
	})
}

// WriteTrafficFlows writes traffic flow data to the timeseries database
func (g *Gateway) writeTrafficFlows(agentID string, flows []interface{}) {
	if g.connectionPool == nil {
		return
	}

	db := g.connectionPool.GetDB()
	ctx := context.Background()

	for _, flowRaw := range flows {
		flow, ok := flowRaw.(map[string]interface{})
		if !ok {
			continue
		}

		protocol, _ := flow["protocol"].(string)
		srcIP, _ := flow["src_ip"].(string)
		dstIP, _ := flow["dst_ip"].(string)
		dstPort := int(getTrafficFlowFloat64(flow, "dst_port", 0))
		ifName, _ := flow["interface_name"].(string)
		state, _ := flow["state"].(string)
		procName, _ := flow["process_name"].(string)
		rxBytes := int64(getTrafficFlowFloat64(flow, "rx_bytes", 0))
		txBytes := int64(getTrafficFlowFloat64(flow, "tx_bytes", 0))
		connCount := int(getTrafficFlowFloat64(flow, "connection_count", 1))

		if srcIP == "" || dstIP == "" {
			continue
		}

		_, err := db.ExecContext(ctx,
			`INSERT INTO traffic_flows_timeseries
			 (time, agent_id, protocol, src_ip, dst_ip, dst_port, interface_name, state, process_name, rx_bytes, tx_bytes, connection_count)
			 VALUES (NOW(), $1, $2, $3::inet, $4::inet, $5, $6, $7, $8, $9, $10, $11)
			 ON CONFLICT (time, agent_id, protocol, src_ip, dst_ip, dst_port) DO UPDATE SET
			   rx_bytes = traffic_flows_timeseries.rx_bytes + EXCLUDED.rx_bytes,
			   tx_bytes = traffic_flows_timeseries.tx_bytes + EXCLUDED.tx_bytes,
			   connection_count = traffic_flows_timeseries.connection_count + EXCLUDED.connection_count`,
			agentID, protocol, srcIP, dstIP, dstPort, ifName, state, procName, rxBytes, txBytes, connCount)
		if err != nil {
			logger.Info("[TrafficFlows] Failed to write flow for agent %s: %v", agentID, err)
		}
	}
}

func getTrafficFlowFloat64(m map[string]interface{}, key string, def float64) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return def
}
