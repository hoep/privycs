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
	router.Handle("/api/v1/traffic-flows", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleListFlows))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/top-destinations", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleTopDestinations))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/top-sources", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleTopSources))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/by-agent/{agent_id}", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleFlowsByAgent))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/summary", authMiddleware.RequireAPIAccess(http.HandlerFunc(h.handleFlowSummary))).Methods("GET")
	router.Handle("/api/v1/traffic-flows/config/interval", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleSetTrafficFlowInterval))).Methods("PUT")
	router.Handle("/api/v1/traffic-flows/config/interval", authMiddleware.RequireAdmin(http.HandlerFunc(h.handleGetTrafficFlowInterval))).Methods("GET")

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

// deviceNamesCTE builds an ip -> name lookup from the three sources that assign a
// client a fixed address: WireGuard peers, OpenVPN clients and IPSec connections.
//
// Only HOST routes count. A peer's allowed_ips may carry whole subnets (a
// site-to-site peer routing 10.10.30.0/24), and several peers legitimately route
// the SAME subnet -- the exit peers DC1-US/DC1-DC2-ARM carry every s2s network they
// relay -- so matching a subnet entry would map one address to four peers. A /32
// (or /128) is by definition a single device; a routed /24 is not. That filter is
// what makes the lookup unambiguous: verified zero host-route collisions on live
// data. DISTINCT ON is a belt-and-braces guard for the cross-protocol case.
//
// It resolves the client side of a flow (an assigned tunnel IP). Traffic whose
// source is overlay/exit infrastructure is resolved separately by overlay_names
// below; anything matching neither must fall back to the raw IP, never a name.
//
// overlay_names resolves the OTHER large class: the 10.200.x/10.201.x veth
// namespace IPs that overlay exits egress from. Unlike client IPs these are not
// /32s but per-exit subnets (a /28 or /30, per the agent's overlay config), so
// the match is CIDR containment (src_ip << net), not equality. The subnet is the
// Gateway-allocated overlay_veth_subnet -- the authoritative per-agent value that
// already drives live routing -- NOT a recomputed formula, so it is correct for
// mixed /28/30 agents and covers 100% of live veth traffic. The set is a few
// hundred small subnets; PostgreSQL materialises it once and probes per row.
const deviceNamesCTE = `WITH device_names AS (
    SELECT DISTINCT ON (ip) ip, name FROM (
        SELECT trim(split_part(e,'/',1)) AS ip, peer_name AS name
        FROM wireguard_peers, unnest(string_to_array(allowed_ips,',')) e
        WHERE trim(e) ~ '/(32|128)$' AND peer_name IS NOT NULL AND peer_name != ''
        UNION ALL
        SELECT host(virtual_address), client_name FROM openvpn_clients
        WHERE virtual_address IS NOT NULL AND client_name IS NOT NULL AND client_name != ''
        UNION ALL
        SELECT host(virtual_address_ipv6), client_name FROM openvpn_clients
        WHERE virtual_address_ipv6 IS NOT NULL AND client_name IS NOT NULL AND client_name != ''
        UNION ALL
        SELECT virtual_ip, connection_name FROM ipsec_connections
        WHERE virtual_ip IS NOT NULL AND virtual_ip != '' AND connection_name IS NOT NULL
    ) all_names WHERE ip IS NOT NULL AND ip != ''
    ORDER BY ip, name
),
overlay_names AS (
    SELECT i.agent_id, p.overlay_veth_subnet AS net, p.peer_name AS name
    FROM wireguard_peers p
    JOIN wireguard_interfaces i ON i.id = p.interface_id
    WHERE p.overlay_veth_subnet IS NOT NULL AND p.peer_name IS NOT NULL AND p.peer_name != ''
    UNION ALL
    SELECT pr.agent_id, e.veth_subnet, e.exit_name
    FROM openvpn_overlay_exits e
    JOIN openvpn_overlay_providers pr ON pr.id = e.provider_id
    WHERE e.veth_subnet IS NOT NULL AND e.exit_name IS NOT NULL AND e.exit_name != ''
),
interface_names AS (
    -- The server-side address of a VPN interface (its own tunnel gateway IP, e.g.
    -- 10.100.113.254). Unlike a client /32 this is per-agent unique only, since two
    -- agents can host an interface with the same tunnel IP -- so the lookup carries
    -- agent_id and the join pins it. Exact host match (the address minus its prefix),
    -- DISTINCT ON to settle the rare case of two co-located interfaces sharing one
    -- server IP (e.g. an IPSec and an OpenVPN mobile interface on the same gateway).
    SELECT DISTINCT ON (agent_id, ip) agent_id, ip, name FROM (
        SELECT wi.agent_id, trim(split_part(e, '/', 1)) AS ip, wi.interface_name AS name
        FROM wireguard_interfaces wi, unnest(string_to_array(wi.address, ',')) e
        WHERE wi.address IS NOT NULL AND wi.address != '' AND wi.interface_name IS NOT NULL
        UNION ALL
        SELECT oi.agent_id, split_part(oi.server_network::text, '/', 1), oi.interface_name
        FROM openvpn_interfaces oi
        WHERE oi.server_network IS NOT NULL AND oi.interface_name IS NOT NULL
        UNION ALL
        SELECT ii.agent_id, trim(split_part(e, '/', 1)), ii.interface_name
        FROM ipsec_interfaces ii, unnest(string_to_array(ii.address, ',')) e
        WHERE ii.address IS NOT NULL AND ii.address != '' AND ii.interface_name IS NOT NULL
    ) all_ifaces WHERE ip IS NOT NULL AND ip != ''
    ORDER BY agent_id, ip, name
) `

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
		// A src/dst IP is either an exact client tunnel IP (device_names) or falls
		// inside an overlay veth subnet (overlay_names) -- never both -- so COALESCE
		// picks whichever resolved, else '' for the raw-IP fallback.
		// Resolution priority: exact client device (sd), then overlay exit (so),
		// then VPN interface server IP (si). They occupy disjoint address ranges so
		// order rarely matters, but device-before-interface means an s2s peer IP
		// shows the peer name over the carrying interface's name.
		selectCols = `f.time, f.agent_id, f.protocol,
			REGEXP_REPLACE(host(f.src_ip), '^::ffff:', '') as src_ip,
			REGEXP_REPLACE(host(f.dst_ip), '^::ffff:', '') as dst_ip,
			f.dst_port, f.interface_name, f.process_name, f.rx_bytes, f.tx_bytes, f.connection_count,
			COALESCE(sd.name, so.name, si.name, '') as src_device_name, COALESCE(dd.name, od.name, di.name, '') as dst_device_name`
	} else {
		// Aggregated tables drop src_ip (stored as ''), so the src join never
		// matches there -- but dst_ip survives, so destination names still resolve
		// on the longer ranges where source resolution cannot.
		selectCols = `f.time, f.agent_id, f.protocol,
			''::text as src_ip,
			REGEXP_REPLACE(host(f.dst_ip), '^::ffff:', '') as dst_ip,
			f.dst_port, f.interface_name, f.process_name, f.rx_bytes_sum as rx_bytes, f.tx_bytes_sum as tx_bytes, f.connection_count,
			''::text as src_device_name, COALESCE(dd.name, od.name, di.name, '') as dst_device_name`
	}

	// device_names is an equality lookup (hash join, one build); overlay_names is a
	// CIDR-containment lookup (src_ip << net) over a few hundred small subnets that
	// PostgreSQL materialises once and probes per row -- neither is the per-row
	// correlated query that would have been costly against the large timeseries.
	//
	// The src joins only exist on the raw table: the aggregated tables have no
	// src_ip COLUMN at all (dropped during rollup, not merely blanked), so
	// referencing f.src_ip there is a "column does not exist" error. dst_ip is
	// present on every table, so the dst joins are unconditional.
	// The overlay join is keyed on agent_id as well as containment. A veth subnet
	// is only unique WITHIN an agent: two agents allocate from the same base range,
	// so agent A's /28 and agent B's /30 at the same base overlap, and a bare
	// `src_ip << net` would match a flow against the wrong agent's exit and
	// duplicate the row. traffic_flows carries agent_id, so we pin it.
	joins := ` LEFT JOIN device_names dd ON dd.ip = REGEXP_REPLACE(host(f.dst_ip), '^::ffff:', '')` +
		` LEFT JOIN overlay_names od ON od.agent_id = f.agent_id AND f.dst_ip << od.net` +
		` LEFT JOIN interface_names di ON di.agent_id = f.agent_id AND di.ip = REGEXP_REPLACE(host(f.dst_ip), '^::ffff:', '')`
	if isRaw {
		joins = ` LEFT JOIN device_names sd ON sd.ip = REGEXP_REPLACE(host(f.src_ip), '^::ffff:', '')` +
			` LEFT JOIN overlay_names so ON so.agent_id = f.agent_id AND f.src_ip << so.net` +
			` LEFT JOIN interface_names si ON si.agent_id = f.agent_id AND si.ip = REGEXP_REPLACE(host(f.src_ip), '^::ffff:', '')` + joins
	}

	// #nosec G201 -- tableName is from hardcoded selectTable(), not user input
	where := ` WHERE f.time >= $1 AND f.time <= $2`
	args := []interface{}{since, until}
	argIdx := 3

	// Filters are qualified with the flow alias f: overlay_names also exposes an
	// agent_id column, so a bare `agent_id = $n` is ambiguous once that join is in.
	if agentID != "" {
		where += ` AND f.agent_id = $` + strconv.Itoa(argIdx)
		args = append(args, agentID)
		argIdx++
	}
	if protocol != "" {
		where += ` AND f.protocol = $` + strconv.Itoa(argIdx)
		args = append(args, protocol)
		argIdx++
	}
	if dstPort != "" {
		port, err := strconv.Atoi(dstPort)
		if err == nil {
			where += ` AND f.dst_port = $` + strconv.Itoa(argIdx)
			args = append(args, port)
			argIdx++
		}
	}

	// Paged and sorted on the server: the whole range used to go to the
	// browser, which on a long range meant every row of a large table.
	page, pageSize := flowPageParams(r)
	var totalCount int
	// #nosec G201 -- tableName is from hardcoded selectTable(); where holds only $n placeholders
	if err := h.getDB().QueryRowContext(r.Context(),
		`SELECT COUNT(*) FROM `+tableName+` f`+where, args...).Scan(&totalCount); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to count flows: "+err.Error())
		return
	}
	// #nosec G201 -- tableName from selectTable(); order column from the flowSortColumns allowlist
	query := deviceNamesCTE + `SELECT ` + selectCols + ` FROM ` + tableName + ` f` + joins + where +
		` ORDER BY ` + flowOrderBy(r) +
		` LIMIT $` + strconv.Itoa(argIdx) + ` OFFSET $` + strconv.Itoa(argIdx+1)
	args = append(args, pageSize, (page-1)*pageSize)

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
		var srcDev, dstDev string
		var dPort, connCount int
		var rxBytes, txBytes int64
		if err := rows.Scan(&t, &agID, &proto, &srcIP, &dstIP, &dPort, &ifName, &procName, &rxBytes, &txBytes, &connCount, &srcDev, &dstDev); err != nil {
			continue
		}
		flows = append(flows, map[string]interface{}{
			"time":             t,
			"agent_id":         agID,
			"protocol":         proto,
			"src_ip":           srcIP,
			"dst_ip":           dstIP,
			"src_device_name":  srcDev,
			"dst_device_name":  dstDev,
			"dst_port":         dPort,
			"interface_name":   ifName,
			"process_name":     procName,
			"rx_bytes":         rxBytes,
			"tx_bytes":         txBytes,
			"connection_count": connCount,
		})
	}
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query flows: "+err.Error())
		return
	}
	if flows == nil {
		flows = []map[string]interface{}{}
	}

	h.sendJSON(w, http.StatusOK, map[string]interface{}{
		"success":     true,
		"flows":       flows,
		"table":       tableName,
		"page":        page,
		"page_size":   pageSize,
		"total_count": totalCount,
	})
}

// flowSortColumns maps the sortable fields of the flows table to output
// column names of the list query (both table variants alias them alike).
var flowSortColumns = map[string]string{
	"time": "time", "agent_id": "agent_id", "protocol": "protocol",
	"src_ip": "src_ip", "dst_ip": "dst_ip", "dst_port": "dst_port",
	"interface_name": "interface_name", "process_name": "process_name",
	"rx_bytes": "rx_bytes", "tx_bytes": "tx_bytes", "connection_count": "connection_count",
	"src_device_name": "src_device_name", "dst_device_name": "dst_device_name",
}

// flowOrderBy returns the ORDER BY clause for ?sort=&order=; newest first by
// default. Only allowlisted columns reach the SQL.
func flowOrderBy(r *http.Request) string {
	col, ok := flowSortColumns[r.URL.Query().Get("sort")]
	if !ok {
		return "time DESC"
	}
	dir := "ASC"
	if strings.EqualFold(r.URL.Query().Get("order"), "desc") {
		dir = "DESC"
	}
	return col + " " + dir + ", time DESC"
}

// flowPageParams reads ?page= (from 1) and ?page_size= (default 50, at most
// 500).
func flowPageParams(r *http.Request) (page, pageSize int) {
	page, _ = strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	pageSize, _ = strconv.Atoi(r.URL.Query().Get("page_size"))
	if pageSize < 1 {
		pageSize = 50
	}
	if pageSize > 500 {
		pageSize = 500
	}
	return page, pageSize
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
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query top destinations: "+err.Error())
		return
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
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query top sources: "+err.Error())
		return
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
	if err := rows.Err(); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to query agent flows: "+err.Error())
		return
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

	// A failed query used to be ignored and the cards showed zeros, which
	// reads as "no traffic"; it is an error now.
	// #nosec G201 -- tableName, column names, agentFilter are from hardcoded/validated values
	if err := h.getDB().QueryRowContext(r.Context(),
		`SELECT COALESCE(SUM(connection_count), 0), COALESCE(SUM(`+rxCol+`), 0), COALESCE(SUM(`+txCol+`), 0)
		 FROM `+tableName+` WHERE time >= $1 AND time <= $2`+extraFilter, summaryArgs...).Scan(&totalFlows, &totalRx, &totalTx); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to summarise flows: "+err.Error())
		return
	}

	// #nosec G201 -- as above
	if err := h.getDB().QueryRowContext(r.Context(),
		`SELECT COUNT(DISTINCT dst_ip) FROM `+tableName+` WHERE time >= $1 AND time <= $2`+extraFilter,
		summaryArgs...).Scan(&uniqueDests); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to summarise flows: "+err.Error())
		return
	}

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
	logIncompleteRead("the protocol breakdown", protoRows, err)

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

	// Store it first: agents keep the value in memory only and get it again
	// from here whenever they connect.
	if err := h.gateway.saveCollectorInterval(r.Context(), trafficFlowIntervalKey, req.IntervalSeconds); err != nil {
		h.sendError(w, http.StatusInternalServerError, "Failed to store the interval: "+err.Error())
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
