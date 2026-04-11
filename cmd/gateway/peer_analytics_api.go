package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"
)

// PeerMetricsResponse represents the complete peer analytics response
type PeerMetricsResponse struct {
	Metrics           *PeerMetrics          `json:"metrics"`
	Traffic           []TrafficDataPoint    `json:"traffic"`
	Peers             []PeerStatistics      `json:"peers"`
	ConnectionHistory []PeerConnectionPoint `json:"connection_history"`
	DataSource        DataSourceInfo        `json:"data_source"`
}

// PeerConnectionPoint represents a peer's connection status at a specific time
type PeerConnectionPoint struct {
	Timestamp   time.Time `json:"timestamp"`
	PeerName    string    `json:"peer_name"`
	PeerID      int       `json:"peer_id"`
	IsConnected bool      `json:"is_connected"`
}

// DataSourceInfo provides information about the data source used
type DataSourceInfo struct {
	TableName    string `json:"table_name"`
	Type         string `json:"type"`       // "raw", "hourly", "daily"
	TimeRange    string `json:"time_range"` // "1h", "1d", "1w", "1m", "1y"
	DataPoints   int    `json:"data_points"`
	IsAggregated bool   `json:"is_aggregated"`
}

// PeerMetrics represents aggregated peer metrics
type PeerMetrics struct {
	TotalTrafficBytes      int64   `json:"total_traffic_bytes"`
	ActiveConnections      int     `json:"active_connections"`
	AvgHandshakeAgeSeconds float64 `json:"avg_handshake_age_seconds"`
	ConnectionStability    float64 `json:"connection_stability"`
	TotalRxBytes           int64   `json:"total_rx_bytes"`
	TotalTxBytes           int64   `json:"total_tx_bytes"`
}

// TrafficDataPoint represents a traffic data point over time
type TrafficDataPoint struct {
	Timestamp time.Time `json:"timestamp"`
	RxBytes   int64     `json:"rx_bytes"`
	TxBytes   int64     `json:"tx_bytes"`
}

// PeerStatistics represents individual peer statistics
type PeerStatistics struct {
	ID            int        `json:"id"`
	PeerName      string     `json:"peer_name"`
	InterfaceName string     `json:"interface_name"`
	AgentID       string     `json:"agent_id"`
	IsConnected   bool       `json:"is_connected"`
	TransferRx    int64      `json:"transfer_rx"`
	TransferTx    int64      `json:"transfer_tx"`
	LastHandshake *time.Time `json:"last_handshake"`
}

// HandleGetPeerAnalytics retrieves peer analytics data with adaptive table selection
// GET /api/v1/analytics/peer-metrics?time_range=1h&peer_id=123
func (g *Gateway) HandleGetPeerAnalytics(w http.ResponseWriter, r *http.Request) {
	log.Printf("[PEER-ANALYTICS] Handler called: %s %s", r.Method, r.URL.String())

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	// Parse query parameters
	timeRange := r.URL.Query().Get("time_range")
	if timeRange == "" {
		timeRange = "1h"
	}

	peerIDStr := r.URL.Query().Get("peer_id")
	var peerID *int
	if peerIDStr != "" && peerIDStr != "all" {
		id, err := strconv.Atoi(peerIDStr)
		if err == nil {
			peerID = &id
		}
	}

	// Parse agent_id and interface_name filters
	agentID := r.URL.Query().Get("agent_id")
	interfaceName := r.URL.Query().Get("interface_name")

	// Calculate time range and select appropriate table
	startTime := calculateStartTime(timeRange)
	tableName := selectAdaptiveTable(timeRange)

	db := g.dbManager.GetDB()

	// All query functions now accept agentID/interfaceName directly
	// peer_traffic_metrics has agent_id + interface_name columns — filter on those directly
	metrics := getPeerMetricsAdaptive(ctx, db, tableName, startTime, peerID, agentID, interfaceName)
	traffic := getPeerTrafficAdaptive(ctx, db, tableName, startTime, peerID, agentID, interfaceName)
	peers := getPeerStatsAdaptive(ctx, db, startTime, peerID, agentID, interfaceName)
	connectionHistory := getPeerConnectionHistoryAdaptive(ctx, db, tableName, startTime, peerID, agentID, interfaceName)

	// Determine data source type
	dataType := "raw"
	isAggregated := false
	if tableName == "peer_traffic_metrics_1min" {
		dataType = "1min"
		isAggregated = true
	} else if tableName == "peer_traffic_metrics_hourly" {
		dataType = "hourly"
		isAggregated = true
	} else if tableName == "peer_traffic_metrics_daily" {
		dataType = "daily"
		isAggregated = true
	}

	// Return combined response
	response := PeerMetricsResponse{
		Metrics:           metrics,
		Traffic:           traffic,
		Peers:             peers,
		ConnectionHistory: connectionHistory,
		DataSource: DataSourceInfo{
			TableName:    tableName,
			Type:         dataType,
			TimeRange:    timeRange,
			DataPoints:   len(traffic),
			IsAggregated: isAggregated,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// calculateStartTime converts time_range string to actual start time
func calculateStartTime(timeRange string) time.Time {
	now := time.Now()
	switch timeRange {
	case "1h":
		return now.Add(-1 * time.Hour)
	case "1d":
		return now.Add(-24 * time.Hour)
	case "1w":
		return now.Add(-7 * 24 * time.Hour)
	case "1m":
		return now.Add(-30 * 24 * time.Hour)
	case "1y":
		return now.Add(-365 * 24 * time.Hour)
	default:
		return now.Add(-1 * time.Hour)
	}
}

// selectAdaptiveTable selects the appropriate aggregation table based on time range
func selectAdaptiveTable(timeRange string) string {
	switch timeRange {
	case "1h":
		return "peer_traffic_metrics_1min" // 1-minute aggregates for 1 hour
	case "1d":
		return "peer_traffic_metrics_hourly" // Hourly aggregation for 1 day
	case "1w":
		return "peer_traffic_metrics_hourly" // Hourly aggregation for 1 week
	case "1m":
		return "peer_traffic_metrics_daily" // Daily aggregation for 1 month
	case "1y":
		return "peer_traffic_metrics_daily" // Daily aggregation for 1 year
	default:
		return "peer_traffic_metrics_1min"
	}
}

// getPeerMetricsAdaptive retrieves aggregated metrics with adaptive table selection
// buildPtmFilter builds WHERE clause fragments for peer_traffic_metrics filtering
// by agent_id and interface_name. Returns the SQL fragment and args starting from baseArgIdx.
func buildPtmFilter(agentID, interfaceName string, baseArgIdx int) (string, []interface{}) {
	var fragment string
	var args []interface{}
	idx := baseArgIdx
	if agentID != "" {
		fragment += fmt.Sprintf(" AND ptm.agent_id = $%d", idx)
		args = append(args, agentID)
		idx++
	}
	if interfaceName != "" {
		fragment += fmt.Sprintf(" AND ptm.interface_name = $%d", idx)
		args = append(args, interfaceName)
		idx++
	}
	return fragment, args
}

func getPeerMetricsAdaptive(ctx context.Context, db *sql.DB, tableName string, startTime time.Time, peerID *int, agentID, interfaceName string) *PeerMetrics {
	log.Printf("[DEBUG] getPeerMetricsAdaptive: table=%s, startTime=%v, peerID=%v", tableName, startTime, peerID)

	var metrics PeerMetrics

	// Determine time column name based on table
	timeColumn := "timestamp"
	if tableName != "peer_traffic_metrics" {
		timeColumn = "time"
	}

	// Determine if this is raw data (counters) or aggregated data (deltas)
	isRawTable := tableName == "peer_traffic_metrics"

	var query string
	var args []interface{}

	if isRawTable {
		// RAW TABLE: Use latest - earliest logic for counters
		if peerID != nil {
			// Query with peer ID filter
			query = `
			WITH latest AS (
				SELECT DISTINCT ON (p.id)
					p.id,
					ptm.rx_bytes,
					ptm.tx_bytes,
					ptm.is_connected,
					ptm.last_handshake
				FROM ` + tableName + ` ptm
				INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
				WHERE ptm.` + timeColumn + ` >= $1 AND p.id = $2
				ORDER BY p.id, ptm.` + timeColumn + ` DESC
			),
			earliest AS (
				SELECT DISTINCT ON (p.id)
					p.id,
					ptm.rx_bytes as rx_earliest,
					ptm.tx_bytes as tx_earliest
				FROM ` + tableName + ` ptm
				INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
				WHERE ptm.` + timeColumn + ` >= $1 AND p.id = $2
				ORDER BY p.id, ptm.` + timeColumn + ` ASC
			)
			SELECT
				COALESCE(SUM(latest.rx_bytes - COALESCE(earliest.rx_earliest, 0) + latest.tx_bytes - COALESCE(earliest.tx_earliest, 0)), 0) as total_traffic,
				COUNT(DISTINCT CASE WHEN latest.is_connected THEN latest.id END) as active_count,
				COALESCE(AVG(CASE WHEN latest.is_connected THEN EXTRACT(EPOCH FROM (NOW() - latest.last_handshake)) END), 0) as avg_handshake,
				COALESCE(AVG(CASE WHEN latest.is_connected THEN 100.0 ELSE 0.0 END), 0) as stability,
				COALESCE(SUM(latest.rx_bytes - COALESCE(earliest.rx_earliest, 0)), 0) as total_rx,
				COALESCE(SUM(latest.tx_bytes - COALESCE(earliest.tx_earliest, 0)), 0) as total_tx
			FROM latest
			LEFT JOIN earliest ON latest.id = earliest.id
		`
			args = []interface{}{startTime, *peerID, startTime, *peerID}
		} else {
			ptmFilter, ptmArgs := buildPtmFilter(agentID, interfaceName, 2)
			query = `
			WITH latest AS (
				SELECT DISTINCT ON (ptm.peer_public_key)
					ptm.peer_public_key, ptm.rx_bytes, ptm.tx_bytes, ptm.is_connected, ptm.last_handshake
				FROM ` + tableName + ` ptm
				WHERE ptm.` + timeColumn + ` >= $1` + ptmFilter + `
				ORDER BY ptm.peer_public_key, ptm.` + timeColumn + ` DESC
			),
			earliest AS (
				SELECT DISTINCT ON (ptm.peer_public_key)
					ptm.peer_public_key, ptm.rx_bytes as rx_earliest, ptm.tx_bytes as tx_earliest
				FROM ` + tableName + ` ptm
				WHERE ptm.` + timeColumn + ` >= $1` + ptmFilter + `
				ORDER BY ptm.peer_public_key, ptm.` + timeColumn + ` ASC
			)
			SELECT
				COALESCE(SUM(latest.rx_bytes - COALESCE(earliest.rx_earliest, 0) + latest.tx_bytes - COALESCE(earliest.tx_earliest, 0)), 0),
				COUNT(DISTINCT CASE WHEN latest.is_connected THEN latest.peer_public_key END),
				COALESCE(AVG(CASE WHEN latest.is_connected THEN EXTRACT(EPOCH FROM (NOW() - latest.last_handshake)) END), 0),
				COALESCE(AVG(CASE WHEN latest.is_connected THEN 100.0 ELSE 0.0 END), 0),
				COALESCE(SUM(latest.rx_bytes - COALESCE(earliest.rx_earliest, 0)), 0),
				COALESCE(SUM(latest.tx_bytes - COALESCE(earliest.tx_earliest, 0)), 0)
			FROM latest LEFT JOIN earliest ON latest.peer_public_key = earliest.peer_public_key
		`
			args = []interface{}{startTime}
			args = append(args, ptmArgs...)
		}
	} else {
		// AGGREGATED TABLE
		if peerID != nil {
			query = `
				WITH peer_deltas AS (
					SELECT ptm.peer_public_key,
						(MAX(ptm.rx_bytes) - MIN(ptm.rx_bytes)) as rx_delta,
						(MAX(ptm.tx_bytes) - MIN(ptm.tx_bytes)) as tx_delta,
						(array_agg(ptm.is_connected ORDER BY ptm.` + timeColumn + ` DESC))[1] as is_connected,
						MAX(ptm.last_handshake) as last_handshake
					FROM ` + tableName + ` ptm
					INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
					WHERE ptm.` + timeColumn + ` >= $1 AND p.id = $2
					GROUP BY ptm.peer_public_key
				)
				SELECT COALESCE(SUM(rx_delta + tx_delta), 0), COUNT(DISTINCT CASE WHEN is_connected THEN peer_public_key END),
					COALESCE(AVG(CASE WHEN is_connected THEN EXTRACT(EPOCH FROM (NOW() - last_handshake)) END), 0),
					COALESCE(AVG(CASE WHEN is_connected THEN 100.0 ELSE 0.0 END), 0),
					COALESCE(SUM(rx_delta), 0), COALESCE(SUM(tx_delta), 0)
				FROM peer_deltas
			`
			args = []interface{}{startTime, *peerID}
		} else {
			ptmFilter, ptmArgs := buildPtmFilter(agentID, interfaceName, 2)
			query = `
				WITH peer_deltas AS (
					SELECT ptm.peer_public_key,
						(MAX(ptm.rx_bytes) - MIN(ptm.rx_bytes)) as rx_delta,
						(MAX(ptm.tx_bytes) - MIN(ptm.tx_bytes)) as tx_delta,
						(array_agg(ptm.is_connected ORDER BY ptm.` + timeColumn + ` DESC))[1] as is_connected,
						MAX(ptm.last_handshake) as last_handshake
					FROM ` + tableName + ` ptm
					WHERE ptm.` + timeColumn + ` >= $1` + ptmFilter + `
					GROUP BY ptm.peer_public_key
				)
				SELECT COALESCE(SUM(rx_delta + tx_delta), 0), COUNT(DISTINCT CASE WHEN is_connected THEN peer_public_key END),
					COALESCE(AVG(CASE WHEN is_connected THEN EXTRACT(EPOCH FROM (NOW() - last_handshake)) END), 0),
					COALESCE(AVG(CASE WHEN is_connected THEN 100.0 ELSE 0.0 END), 0),
					COALESCE(SUM(rx_delta), 0), COALESCE(SUM(tx_delta), 0)
				FROM peer_deltas
			`
			args = []interface{}{startTime}
			args = append(args, ptmArgs...)
		}
	}

	err := db.QueryRowContext(ctx, query, args...).Scan(
		&metrics.TotalTrafficBytes,
		&metrics.ActiveConnections,
		&metrics.AvgHandshakeAgeSeconds,
		&metrics.ConnectionStability,
		&metrics.TotalRxBytes,
		&metrics.TotalTxBytes,
	)

	if err != nil {
		log.Printf("[ERROR] getPeerMetricsAdaptive query failed: %v", err)
		return nil
	}

	log.Printf("[DEBUG] getPeerMetricsAdaptive: returning metrics with total_traffic=%d, active=%d, stability=%.2f",
		metrics.TotalTrafficBytes, metrics.ActiveConnections, metrics.ConnectionStability)
	return &metrics
}

// getPeerTrafficAdaptive retrieves traffic deltas over time with adaptive table selection
// IMPORTANT: Raw table (peer_traffic_metrics) contains COUNTERS - use LAG() to calculate deltas
// Aggregated tables (*_1min, *_hourly, *_daily) contain DELTAS - just SUM() directly
func getPeerTrafficAdaptive(ctx context.Context, db *sql.DB, tableName string, startTime time.Time, peerID *int, agentID, interfaceName string) []TrafficDataPoint {
	log.Printf("[DEBUG] getPeerTrafficAdaptive: table=%s, startTime=%v, peerID=%v", tableName, startTime, peerID)

	// Determine time column name based on table
	timeColumn := "timestamp"
	if tableName != "peer_traffic_metrics" {
		timeColumn = "time"
	}

	// Determine if this is raw data (counters) or aggregated data (deltas)
	isRawTable := tableName == "peer_traffic_metrics"

	var query string
	var args []interface{}

	if isRawTable {
		// RAW TABLE: Contains cumulative counters - use LAG() to calculate deltas
		if peerID != nil {
			query = `
				WITH raw_data AS (
					SELECT
						ptm.` + timeColumn + `,
						SUM(ptm.rx_bytes) as total_rx,
						SUM(ptm.tx_bytes) as total_tx
					FROM ` + tableName + ` ptm
					INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
					WHERE ptm.` + timeColumn + ` >= $1 AND p.id = $2
					GROUP BY ptm.` + timeColumn + `
					ORDER BY ptm.` + timeColumn + ` ASC
				)
				SELECT
					` + timeColumn + `,
					COALESCE(total_rx - LAG(total_rx) OVER (ORDER BY ` + timeColumn + `), 0) as rx_bytes,
					COALESCE(total_tx - LAG(total_tx) OVER (ORDER BY ` + timeColumn + `), 0) as tx_bytes
				FROM raw_data
				ORDER BY ` + timeColumn + ` ASC
			`
			args = []interface{}{startTime, *peerID}
		} else {
			ptmFilter, ptmArgs := buildPtmFilter(agentID, interfaceName, 2)
			query = `
				WITH raw_data AS (
					SELECT ptm.` + timeColumn + `, SUM(ptm.rx_bytes) as total_rx, SUM(ptm.tx_bytes) as total_tx
					FROM ` + tableName + ` ptm
					WHERE ptm.` + timeColumn + ` >= $1` + ptmFilter + `
					GROUP BY ptm.` + timeColumn + ` ORDER BY ptm.` + timeColumn + ` ASC
				)
				SELECT ` + timeColumn + `,
					COALESCE(total_rx - LAG(total_rx) OVER (ORDER BY ` + timeColumn + `), 0) as rx_bytes,
					COALESCE(total_tx - LAG(total_tx) OVER (ORDER BY ` + timeColumn + `), 0) as tx_bytes
				FROM raw_data ORDER BY ` + timeColumn + ` ASC
			`
			args = []interface{}{startTime}
			args = append(args, ptmArgs...)
		}
	} else {
		// AGGREGATED TABLE
		if peerID != nil {
			query = `
				WITH time_totals AS (
					SELECT ptm.` + timeColumn + `, SUM(ptm.rx_bytes) as total_rx, SUM(ptm.tx_bytes) as total_tx
					FROM ` + tableName + ` ptm
					INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
					WHERE ptm.` + timeColumn + ` >= $1 AND p.id = $2
					GROUP BY ptm.` + timeColumn + ` ORDER BY ptm.` + timeColumn + ` ASC
				)
				SELECT ` + timeColumn + `,
					GREATEST(COALESCE(total_rx - LAG(total_rx) OVER (ORDER BY ` + timeColumn + `), 0), 0) as rx_bytes,
					GREATEST(COALESCE(total_tx - LAG(total_tx) OVER (ORDER BY ` + timeColumn + `), 0), 0) as tx_bytes
				FROM time_totals ORDER BY ` + timeColumn + ` ASC
			`
			args = []interface{}{startTime, *peerID}
		} else {
			ptmFilter, ptmArgs := buildPtmFilter(agentID, interfaceName, 2)
			query = `
				WITH time_totals AS (
					SELECT ptm.` + timeColumn + `, SUM(ptm.rx_bytes) as total_rx, SUM(ptm.tx_bytes) as total_tx
					FROM ` + tableName + ` ptm
					WHERE ptm.` + timeColumn + ` >= $1` + ptmFilter + `
					GROUP BY ptm.` + timeColumn + ` ORDER BY ptm.` + timeColumn + ` ASC
				)
				SELECT ` + timeColumn + `,
					GREATEST(COALESCE(total_rx - LAG(total_rx) OVER (ORDER BY ` + timeColumn + `), 0), 0) as rx_bytes,
					GREATEST(COALESCE(total_tx - LAG(total_tx) OVER (ORDER BY ` + timeColumn + `), 0), 0) as tx_bytes
				FROM time_totals ORDER BY ` + timeColumn + ` ASC
			`
			args = []interface{}{startTime}
			args = append(args, ptmArgs...)
		}
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Printf("[ERROR] getPeerTrafficAdaptive query failed: %v", err)
		return []TrafficDataPoint{}
	}
	defer rows.Close()

	var traffic []TrafficDataPoint
	for rows.Next() {
		var point TrafficDataPoint
		if err := rows.Scan(&point.Timestamp, &point.RxBytes, &point.TxBytes); err != nil {
			log.Printf("[ERROR] getPeerTrafficAdaptive scan failed: %v", err)
			continue
		}

		// Skip negative deltas caused by counter resets
		if point.RxBytes < 0 {
			point.RxBytes = 0
		}
		if point.TxBytes < 0 {
			point.TxBytes = 0
		}

		traffic = append(traffic, point)
	}

	log.Printf("[DEBUG] getPeerTrafficAdaptive: returning %d traffic points", len(traffic))
	return traffic
}

// getPeerStatsAdaptive retrieves individual peer statistics
// Uses a two-tier approach: first tries data within time range, then falls back to most recent data
func getPeerStatsAdaptive(ctx context.Context, db *sql.DB, startTime time.Time, peerID *int, agentID, interfaceName string) []PeerStatistics {
	var query string
	var args []interface{}

	if peerID != nil {
		// Query with peer ID filter - uses COALESCE to fallback to most recent data if no data in time range
		query = `
			SELECT
				p.id,
				COALESCE(p.peer_name, 'Unnamed Peer') as peer_name,
				wi.interface_name,
				wi.agent_id,
				COALESCE(
					COALESCE(recent.is_connected, latest.is_connected),
					p.is_connected,
					false
				) as is_connected,
				COALESCE(
					COALESCE(recent.rx_bytes, latest.rx_bytes),
					p.rx_bytes,
					0
				) as transfer_rx,
				COALESCE(
					COALESCE(recent.tx_bytes, latest.tx_bytes),
					p.tx_bytes,
					0
				) as transfer_tx,
				COALESCE(
					COALESCE(recent.last_handshake, latest.last_handshake),
					p.last_handshake
				) as last_handshake
			FROM wireguard_peers p
			INNER JOIN wireguard_interfaces wi ON p.interface_id = wi.id
			LEFT JOIN LATERAL (
				SELECT is_connected, rx_bytes, tx_bytes, last_handshake
				FROM peer_traffic_metrics
				WHERE peer_public_key = p.public_key AND timestamp >= $1
				ORDER BY timestamp DESC
				LIMIT 1
			) recent ON true
			LEFT JOIN LATERAL (
				SELECT is_connected, rx_bytes, tx_bytes, last_handshake
				FROM peer_traffic_metrics
				WHERE peer_public_key = p.public_key
				ORDER BY timestamp DESC
				LIMIT 1
			) latest ON recent.is_connected IS NULL
			WHERE p.id = $2
			ORDER BY p.peer_name ASC
		`
		args = []interface{}{startTime, *peerID}
	} else {
		// Query all peers across WireGuard, OpenVPN, and IPSec with agent/interface filter
		// Build dynamic WHERE clauses for each protocol
		wgWhere := ""
		ovnWhere := "oc.certificate_revoked = false"
		ipsWhere := "1=1"
		argIdx := 2 // $1 is startTime

		if agentID != "" {
			wgWhere += fmt.Sprintf(" AND wi.agent_id = $%d", argIdx)
			ovnWhere += fmt.Sprintf(" AND oi.agent_id = $%d", argIdx)
			ipsWhere += fmt.Sprintf(" AND ii.agent_id = $%d", argIdx)
			args = append(args, agentID)
			argIdx++
		}
		if interfaceName != "" {
			wgWhere += fmt.Sprintf(" AND wi.interface_name = $%d", argIdx)
			ovnWhere += fmt.Sprintf(" AND oi.interface_name = $%d", argIdx)
			ipsWhere += fmt.Sprintf(" AND ii.interface_name = $%d", argIdx)
			args = append(args, interfaceName)
			argIdx++
		}

		query = `
			SELECT id, peer_name, interface_name, agent_id, is_connected, transfer_rx, transfer_tx, last_handshake
			FROM (
				-- WireGuard peers
				SELECT p.id, COALESCE(p.peer_name, 'Unnamed Peer') as peer_name, wi.interface_name, wi.agent_id,
					COALESCE(COALESCE(recent.is_connected, latest.is_connected), p.is_connected, false) as is_connected,
					COALESCE(COALESCE(recent.rx_bytes, latest.rx_bytes), p.rx_bytes, 0) as transfer_rx,
					COALESCE(COALESCE(recent.tx_bytes, latest.tx_bytes), p.tx_bytes, 0) as transfer_tx,
					COALESCE(COALESCE(recent.last_handshake, latest.last_handshake), p.last_handshake) as last_handshake
				FROM wireguard_peers p
				INNER JOIN wireguard_interfaces wi ON p.interface_id = wi.id
				LEFT JOIN LATERAL (
					SELECT is_connected, rx_bytes, tx_bytes, last_handshake FROM peer_traffic_metrics
					WHERE peer_public_key = p.public_key AND timestamp >= $1 ORDER BY timestamp DESC LIMIT 1
				) recent ON true
				LEFT JOIN LATERAL (
					SELECT is_connected, rx_bytes, tx_bytes, last_handshake FROM peer_traffic_metrics
					WHERE peer_public_key = p.public_key ORDER BY timestamp DESC LIMIT 1
				) latest ON recent.is_connected IS NULL
				WHERE 1=1` + wgWhere + `

				UNION ALL

				-- OpenVPN clients
				SELECT -oc.id as id, COALESCE(oc.client_name, 'Unnamed Client') as peer_name,
					oi.interface_name, oi.agent_id,
					COALESCE(oc.is_connected, false), COALESCE(oc.bytes_received, 0), COALESCE(oc.bytes_sent, 0),
					oc.connected_since
				FROM openvpn_clients oc
				INNER JOIN openvpn_interfaces oi ON oc.interface_id = oi.id
				WHERE ` + ovnWhere + `

				UNION ALL

				-- IPSec connections
				SELECT -(ic.id + 100000) as id, COALESCE(ic.connection_name, 'Unnamed Connection') as peer_name,
					ii.interface_name, ii.agent_id,
					COALESCE(ic.is_connected, false), COALESCE(ic.bytes_in, 0), COALESCE(ic.bytes_out, 0),
					ic.connected_since
				FROM ipsec_connections ic
				INNER JOIN ipsec_interfaces ii ON ic.interface_id = ii.id
				WHERE ` + ipsWhere + `
			) all_peers
			ORDER BY peer_name ASC
		`
		// Prepend startTime as $1
		args = append([]interface{}{startTime}, args...)
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Printf("[ERROR] getPeerStatsAdaptive query failed: %v", err)
		return []PeerStatistics{}
	}
	defer rows.Close()

	var peers []PeerStatistics
	for rows.Next() {
		var peer PeerStatistics
		if err := rows.Scan(
			&peer.ID,
			&peer.PeerName,
			&peer.InterfaceName,
			&peer.AgentID,
			&peer.IsConnected,
			&peer.TransferRx,
			&peer.TransferTx,
			&peer.LastHandshake,
		); err != nil {
			log.Printf("[ERROR] getPeerStatsAdaptive scan failed: %v", err)
			continue
		}
		peers = append(peers, peer)
	}

	log.Printf("[DEBUG] getPeerStatsAdaptive: returning %d peers", len(peers))
	return peers
}

// getPeerConnectionHistoryAdaptive retrieves peer connection status history over time
// This is used for the heatmap visualization showing connection status timeline
func getPeerConnectionHistoryAdaptive(ctx context.Context, db *sql.DB, tableName string, startTime time.Time, peerID *int, agentID, interfaceName string) []PeerConnectionPoint {
	log.Printf("[DEBUG] getPeerConnectionHistoryAdaptive: table=%s, startTime=%v, peerID=%v, agent=%s, iface=%s", tableName, startTime, peerID, agentID, interfaceName)

	timeColumn := "timestamp"
	if tableName != "peer_traffic_metrics" {
		timeColumn = "time"
	}

	var query string
	var args []interface{}

	if peerID != nil {
		query = `
			SELECT ptm.` + timeColumn + ` as timestamp, p.id as peer_id,
				COALESCE(p.peer_name, 'Unnamed Peer') as peer_name, COALESCE(ptm.is_connected, false) as is_connected
			FROM ` + tableName + ` ptm
			INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
				AND p.interface_id = (SELECT wi2.id FROM wireguard_interfaces wi2 WHERE wi2.agent_id = ptm.agent_id AND wi2.interface_name = ptm.interface_name LIMIT 1)
			WHERE ptm.` + timeColumn + ` >= $1 AND p.id = $2
			ORDER BY ptm.` + timeColumn + ` ASC, p.id ASC
		`
		args = []interface{}{startTime, *peerID}
	} else {
		ptmFilter, ptmArgs := buildPtmFilter(agentID, interfaceName, 2)
		query = `
			SELECT ptm.` + timeColumn + ` as timestamp, p.id as peer_id,
				COALESCE(p.peer_name, 'Unnamed Peer') as peer_name, COALESCE(ptm.is_connected, false) as is_connected
			FROM ` + tableName + ` ptm
			INNER JOIN wireguard_peers p ON ptm.peer_public_key = p.public_key
				AND p.interface_id = (SELECT wi2.id FROM wireguard_interfaces wi2 WHERE wi2.agent_id = ptm.agent_id AND wi2.interface_name = ptm.interface_name LIMIT 1)
			WHERE ptm.` + timeColumn + ` >= $1` + ptmFilter + `
			ORDER BY ptm.` + timeColumn + ` ASC, p.id ASC
		`
		args = []interface{}{startTime}
		args = append(args, ptmArgs...)
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		log.Printf("[ERROR] getPeerConnectionHistoryAdaptive query failed: %v", err)
		return []PeerConnectionPoint{}
	}
	defer rows.Close()

	var history []PeerConnectionPoint
	for rows.Next() {
		var point PeerConnectionPoint
		if err := rows.Scan(&point.Timestamp, &point.PeerID, &point.PeerName, &point.IsConnected); err != nil {
			log.Printf("[ERROR] getPeerConnectionHistoryAdaptive scan failed: %v", err)
			continue
		}
		history = append(history, point)
	}

	log.Printf("[DEBUG] getPeerConnectionHistoryAdaptive: returning %d connection history points", len(history))
	return history
}
