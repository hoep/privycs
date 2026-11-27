package main

import (
	"context"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// wgTimeseriesRow is one prepared wireguard_metrics_timeseries row. Hoisted from a
// function-local struct so the collect-then-batch-insert path can be shared across
// writeAgentMetricsVPNData, writeVPNComprehensiveData and writeFlatVPNMetric. The
// ts field carries the per-row time (all rows in a single call share the message
// timestamp, but the batch INSERT and dedup both need it explicitly).
type wgTimeseriesRow struct {
	ts               time.Time
	interfaceName    string
	peerPublicKey    *string // nil for interface-level
	rxBytes, txBytes int64
	rxRate, txRate   int64
	latencyMs        float64
	handshakeAgo     int
	connectedPeers   int
	totalPeers       int
	packetLoss       float64
}

const wireguardTimeseriesColumns = 13

// vpnMetricsCycleGap is the processing-time gap between two VPN metrics cycles of
// the SAME agent above which the gap is logged. The agents send one metrics cycle
// every ~16-21 s, so a gap beyond this means cycles were never processed (dropped
// or stalled in the gateway's inbound queue), not that the agent went quiet for a
// beat.
const vpnMetricsCycleGap = 90 * time.Second

// vpnCycleStat is the per-agent bookkeeping behind noteVPNMetricsCycle. Kept as a
// package-level map (one entry per agent, bounded by the fleet size) so no shared
// struct outside this file has to change.
type vpnCycleStat struct {
	lastRowWrite time.Time // wall clock of the last cycle that produced rows
	zeroCycles   int       // consecutive cycles that produced NO rows
}

var (
	vpnCycleStatsMu sync.Mutex
	vpnCycleStats   = make(map[string]*vpnCycleStat)
)

// noteVPNMetricsCycle makes the two previously SILENT outcomes of a VPN metrics
// cycle loud:
//
//  1. A cycle that carried interfaces but produced ZERO timeseries rows. Before
//     this, `if len(tsRows) > 0` simply skipped the write and the cycle was
//     indistinguishable from a successful one - 104 interfaces could arrive, be
//     parsed, and write nothing without a single log line.
//  2. A processing-time GAP between two row-producing cycles of the same agent.
//     Metrics messages that the gateway's per-agent inbound queue drops or delays
//     (websocket_connection_handler.go: "Message queue full for agent %s") never
//     reach this writer at all, so the writer used to have no way of noticing that
//     its own output had a hole in it. It notices now, on the first cycle that
//     arrives after the hole.
//
// It is called once per cycle (roughly every 16-21 s per agent), takes a single
// uncontended mutex and does no I/O, so it does not slow the hot metrics path.
func noteVPNMetricsCycle(agentID string, interfaceCount, rowCount int) {
	now := time.Now()

	vpnCycleStatsMu.Lock()
	stat, ok := vpnCycleStats[agentID]
	if !ok {
		stat = &vpnCycleStat{}
		vpnCycleStats[agentID] = stat
	}
	previous := stat.lastRowWrite
	if rowCount > 0 {
		stat.lastRowWrite = now
		stat.zeroCycles = 0
	} else {
		stat.zeroCycles++
	}
	zeroCycles := stat.zeroCycles
	vpnCycleStatsMu.Unlock()

	if rowCount == 0 {
		if interfaceCount > 0 {
			logger.Error("[Metrics] VPN metrics cycle for agent %s produced ZERO timeseries rows although the payload carried %d interfaces (%d consecutive zero-row cycles). Nothing was written to wireguard_metrics_timeseries.",
				agentID, interfaceCount, zeroCycles)
		}
		return
	}

	if previous.IsZero() {
		return
	}
	if gap := now.Sub(previous); gap > vpnMetricsCycleGap {
		logger.Warning("[Metrics] VPN metrics gap for agent %s: %s since the previous cycle that wrote rows (this cycle wrote %d rows for %d interfaces). The agent's metrics messages were not processed during that window - check the gateway log for 'Message queue full for agent %s'.",
			agentID, gap.Truncate(time.Second), rowCount, interfaceCount, agentID)
	}
}

// WriteWireGuardTimeseriesBatch writes wireguard_metrics_timeseries rows as chunked
// multi-row INSERTs under synchronous_commit=off (loss-tolerant). On a chunk error
// it falls back to per-row inserts (each carrying the same ON CONFLICT clause) so
// one bad row cannot drop the whole flush.
//
// The ON CONFLICT target matches the PARTIAL unique index
// (time, agent_id, interface_name, peer_public_key) WHERE peer_public_key IS NOT NULL.
// Interface-level rows carry a NULL peer and are NOT covered by that index, so the
// dedup step treats every NULL-peer row as distinct and never collapses two of them.
func (dmw *DatabaseMetricsWriter) WriteWireGuardTimeseriesBatch(ctx context.Context, agentID string, rows []wgTimeseriesRow) error {
	if len(rows) == 0 {
		return nil
	}

	// Deduplicate by (time, agent_id, interface_name, peer_public_key), agent_id
	// constant per call. NULL-peer rows are kept as-is (partial index does not cover
	// them). First occurrence wins, mirroring ON CONFLICT DO NOTHING.
	seen := make(map[string]struct{}, len(rows))
	deduped := make([]wgTimeseriesRow, 0, len(rows))
	for _, r := range rows {
		if r.peerPublicKey == nil {
			deduped = append(deduped, r)
			continue
		}
		key := strconv.FormatInt(r.ts.UnixNano(), 10) + "|" + r.interfaceName + "|" + *r.peerPublicKey
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		deduped = append(deduped, r)
	}

	// The INSERT statement, its chunking, its dedup and its ON CONFLICT arbiter are
	// unchanged - they are correct. What is added here is ACCOUNTING: the number of
	// rows the database actually accepted. A batch that inserts nothing while rows
	// were offered (everything swallowed by ON CONFLICT DO NOTHING) used to look
	// exactly like a successful write; it is now an ERROR line.
	const chunkSize = 1500
	var lastErr error
	var insertedRows int64
	insertedKnown := true

	accumulate := func(n int64) {
		if n < 0 {
			insertedKnown = false // driver does not report RowsAffected
			return
		}
		insertedRows += n
	}

	for i := 0; i < len(deduped); i += chunkSize {
		end := i + chunkSize
		if end > len(deduped) {
			end = len(deduped)
		}
		chunk := deduped[i:end]
		query, args := buildWireGuardTimeseriesInsert(agentID, chunk)
		n, err := dmw.execMetricsChunkNoSyncRows(ctx, query, args)
		if err == nil {
			accumulate(n)
			continue
		}
		for _, r := range chunk {
			q, a := buildWireGuardTimeseriesInsert(agentID, []wgTimeseriesRow{r})
			fn, ferr := dmw.execMetricsChunkNoSyncRows(ctx, q, a)
			if ferr != nil {
				logger.Warning("[Metrics] wireguard timeseries row insert failed (agent %s): %v", agentID, ferr)
				lastErr = ferr
				continue
			}
			accumulate(fn)
		}
	}

	if lastErr == nil && insertedKnown && insertedRows == 0 {
		logger.Error("[Metrics] wireguard timeseries batch for agent %s inserted 0 of %d offered rows with NO error - every row was discarded by ON CONFLICT DO NOTHING (duplicate time/agent/interface/peer key?).",
			agentID, len(deduped))
	}

	return lastErr
}

func buildWireGuardTimeseriesInsert(agentID string, chunk []wgTimeseriesRow) (string, []interface{}) {
	args := make([]interface{}, 0, len(chunk)*wireguardTimeseriesColumns)
	for _, r := range chunk {
		args = append(args,
			r.ts, agentID, r.interfaceName, r.peerPublicKey,
			r.rxBytes, r.txBytes, r.rxRate, r.txRate,
			r.latencyMs, r.handshakeAgo, r.connectedPeers, r.totalPeers, r.packetLoss)
	}
	query := `
		INSERT INTO wireguard_metrics_timeseries (
			time, agent_id, interface_name, peer_public_key,
			rx_bytes, tx_bytes, rx_rate_bytes_per_sec, tx_rate_bytes_per_sec,
			latency_ms, last_handshake_seconds_ago, connected_peers, total_peers, packet_loss_percent
		) VALUES ` + metricsRowPlaceholders(len(chunk), wireguardTimeseriesColumns) + `
		ON CONFLICT (time, agent_id, interface_name, peer_public_key) WHERE peer_public_key IS NOT NULL DO NOTHING`
	return query, args
}

// WriteVPNMetrics writes VPN metrics to wireguard_metrics_timeseries table
func (dmw *DatabaseMetricsWriter) WriteVPNMetrics(agentID string, metrics []GatewayMessage) error {
	if len(metrics) == 0 {
		return nil
	}

	logger.Debug("WriteVPNMetrics called for agent %s with %d metrics", agentID, len(metrics))

	for _, metric := range metrics {
		metricType := metric.Data["metric_type"]
		logger.Debug("WriteVPNMetrics: Processing metric_type=%v", metricType)

		if metricType != "vpn" && metricType != "vpn_comprehensive" && metricType != "agent_metrics" && metricType != "" {
			logger.Debug("WriteVPNMetrics: Skipping metric_type=%v", metricType)
			continue
		}

		// Handle different VPN metric structures
		switch metricType {
		case "agent_metrics":
			// New nested structure with vpn sub-object
			logger.Debug("WriteVPNMetrics: Processing agent_metrics, has vpn=%v", metric.Data["vpn"] != nil)
			if err := dmw.writeAgentMetricsVPNData(agentID, metric); err != nil {
				logger.Error("WriteVPNMetrics: writeAgentMetricsVPNData failed: %v", err)
			}
		case "vpn_comprehensive":
			// Comprehensive VPN metrics with interfaces array directly in Data
			logger.Debug("WriteVPNMetrics: Processing vpn_comprehensive")
			if err := dmw.writeVPNComprehensiveData(agentID, metric); err != nil {
				logger.Error("WriteVPNMetrics: writeVPNComprehensiveData failed: %v", err)
			}
		default:
			// Legacy flat structure for backward compatibility
			logger.Debug("WriteVPNMetrics: Processing legacy flat structure")
			_ = dmw.writeFlatVPNMetric(agentID, metric)
		}
	}

	return nil
}

// writeAgentMetricsVPNData processes the new nested agent_metrics structure
func (dmw *DatabaseMetricsWriter) writeAgentMetricsVPNData(agentID string, metric GatewayMessage) error {
	// Check for cycle completeness flag (bulletproof health check system)
	cycleComplete := false
	if complete, ok := metric.Data["cycle_complete"].(bool); ok {
		cycleComplete = complete
	}
	cycleID := ""
	if id, ok := metric.Data["cycle_id"].(string); ok {
		cycleID = id
	}

	if cycleComplete {
		logger.Debug("writeAgentMetricsVPNData: Processing COMPLETE cycle %s from agent %s", cycleID, agentID)
	} else {
		logger.Debug("writeAgentMetricsVPNData: Processing metrics from agent %s (cycle_complete=%v)", agentID, cycleComplete)
	}

	// Extract VPN data from nested structure
	vpnData, ok := metric.Data["vpn"].(map[string]interface{})
	if !ok {
		logger.Debug("writeAgentMetricsVPNData: vpn data not found or wrong type for agent %s", agentID)
		return nil
	}

	logger.Debug("writeAgentMetricsVPNData: Found vpn data with keys: %v", getMapKeys(vpnData))

	// Extract and store fragmentation stats from VPN data if present
	if fragRaw, ok := vpnData["frag_stats"].(map[string]interface{}); ok && dmw.onFragStatsUpdate != nil {
		stats := parseFragStats(fragRaw)
		dmw.onFragStatsUpdate(agentID, stats)
	}

	// Extract interfaces array. A PRESENT but non-array "interfaces" value is a
	// payload-shape problem that would otherwise drop a whole cycle silently, so it
	// is a Warning; a genuinely absent key stays at Debug (agents may report vpn
	// data without interfaces).
	interfacesAny, interfacesPresent := vpnData["interfaces"]
	interfacesRaw, ok := interfacesAny.([]interface{})
	if !ok {
		if interfacesPresent && interfacesAny != nil {
			logger.Warning("[Metrics] agent %s: vpn.interfaces has unexpected type %T (expected array) - the whole metrics cycle was dropped.", agentID, interfacesAny)
		} else {
			logger.Debug("writeAgentMetricsVPNData: interfaces not found in vpn data for agent %s", agentID)
		}
		return nil
	}

	logger.Debug("writeAgentMetricsVPNData: Found %d interfaces for agent %s", len(interfacesRaw), agentID)

	// BATCH INSERT: Collect all rows first, then write in one chunked bulk INSERT
	// via WriteWireGuardTimeseriesBatch. This reduces 103+ individual round-trips
	// to a handful of database calls.
	var tsRows []wgTimeseriesRow

	// Peer status updates are collected separately (cannot be batched easily due to dynamic columns)
	type peerUpdate struct {
		interfaceName string
		peerData      map[string]interface{}
		handshakeAgo  int
		isConnected   bool
	}
	var peerUpdates []peerUpdate

	// Skip accounting: an interface entry that is not a JSON object, or that carries
	// no "name", is dropped on the floor by the loop below. Counting the drops is
	// what turns "zero rows written" from a mystery into a diagnosis.
	skippedNotObject := 0
	skippedNoName := 0

	// Phase 1: Collect all data (fast, no I/O)
	for _, interfaceRaw := range interfacesRaw {
		interfaceData, ok := interfaceRaw.(map[string]interface{})
		if !ok {
			skippedNotObject++
			continue
		}

		interfaceName := services.GetDBStringValue(interfaceData, "name", "")
		if interfaceName == "" {
			skippedNoName++
			continue
		}

		connectedPeers := services.GetDBIntValue(interfaceData, "connected_peers", 0)
		totalPeers := services.GetDBIntValue(interfaceData, "total_peers", 0)
		currentRxBytes := services.GetDBInt64Value(interfaceData, "bytes_received", 0)
		currentTxBytes := services.GetDBInt64Value(interfaceData, "bytes_sent", 0)
		metricKey := fmt.Sprintf("%s:%s:", agentID, interfaceName)
		rxRate, txRate, _ := dmw.calculateRates(metricKey, metric.Timestamp, currentRxBytes, currentTxBytes)

		// Interface-level row
		tsRows = append(tsRows, wgTimeseriesRow{
			ts:             metric.Timestamp,
			interfaceName:  interfaceName,
			peerPublicKey:  nil,
			rxBytes:        currentRxBytes,
			txBytes:        currentTxBytes,
			rxRate:         rxRate,
			txRate:         txRate,
			latencyMs:      services.GetDBFloat64Value(interfaceData, "latency_ms", 0.0),
			handshakeAgo:   0,
			connectedPeers: connectedPeers,
			totalPeers:     totalPeers,
			packetLoss:     services.GetDBFloat64Value(interfaceData, "packet_loss_percent", 0.0),
		})

		// Peer-level rows
		peersRaw, hasPeers := interfaceData["peers"].([]interface{})
		if hasPeers {
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}
				peerPublicKey := services.GetDBStringValue(peerData, "peer_public_key", "")
				if peerPublicKey == "" {
					continue
				}

				var handshakeSecondsAgo int = 0
				if lastHandshakeStr := services.GetDBStringValue(peerData, "handshake_ago", ""); lastHandshakeStr != "" && lastHandshakeStr != "never" {
					handshakeSecondsAgo = services.ParseHandshakeSecondsAgo(lastHandshakeStr)
				}

				peerRxBytes := services.GetDBInt64Value(peerData, "bytes_received", 0)
				peerTxBytes := services.GetDBInt64Value(peerData, "bytes_sent", 0)
				peerKey := fmt.Sprintf("%s:%s:%s", agentID, interfaceName, peerPublicKey)
				peerRxRate, peerTxRate, _ := dmw.calculateRates(peerKey, metric.Timestamp, peerRxBytes, peerTxBytes)

				pk := peerPublicKey
				tsRows = append(tsRows, wgTimeseriesRow{
					ts:             metric.Timestamp,
					interfaceName:  interfaceName,
					peerPublicKey:  &pk,
					rxBytes:        peerRxBytes,
					txBytes:        peerTxBytes,
					rxRate:         peerRxRate,
					txRate:         peerTxRate,
					latencyMs:      services.GetDBFloat64Value(peerData, "latency_ms", 0.0),
					handshakeAgo:   handshakeSecondsAgo,
					connectedPeers: 0,
					totalPeers:     0,
					packetLoss:     services.GetDBFloat64Value(peerData, "packet_loss_percent", 0.0),
				})

				// Collect peer status update. Overlay-provider peers are decided by
				// the INTERFACE, never by the public key alone: a site router may use
				// one key both for its site-to-site tunnel and for the provider exits
				// it serves, and a key-only check silently froze that routing peer.
				// Namespaced provider exits are reported as "<exit>@ns-<exit>", which
				// matches no wireguard_interfaces row, and the UPDATE below excludes
				// overlay_providers interfaces, so a provider row can never be written
				// from here.
				if !dmw.isOverlayInterface(interfaceName) {
					// Prefer the agent's reported connection state: the agent derives
					// it RX-counter-first with hysteresis (agent peer_connection_tracker.go),
					// which does not flap the way a bare handshake-age threshold does.
					// Fall back to the handshake heuristic only for older agents that do
					// not report is_active.
					isConnected := handshakeSecondsAgo > 0 && handshakeSecondsAgo < 180
					if v, ok := peerData["is_active"].(bool); ok {
						isConnected = v
					}
					peerUpdates = append(peerUpdates, peerUpdate{
						interfaceName: interfaceName,
						peerData:      peerData,
						handshakeAgo:  handshakeSecondsAgo,
						isConnected:   isConnected,
					})
				}

				if dmw.peerStatusManager == nil {
					dmw.updateOverlayPeerStatus(interfaceName, peerData, metric.Timestamp)
				}

			}
		}
	}

	// A cycle that carried interfaces but produced no rows at all is reported LOUDLY
	// (and never again silently skipped), together with the reason the entries were
	// dropped. Same for a partially-dropped payload.
	if skippedNotObject+skippedNoName > 0 && len(tsRows) > 0 {
		logger.Warning("[Metrics] agent %s: %d of %d interface entries skipped (%d not an object, %d without a name); %d timeseries rows collected.",
			agentID, skippedNotObject+skippedNoName, len(interfacesRaw), skippedNotObject, skippedNoName, len(tsRows))
	}
	noteVPNMetricsCycle(agentID, len(interfacesRaw), len(tsRows))

	// Phase 2: Bulk INSERT timeseries via the chunked multi-row batch writer, which
	// runs under synchronous_commit=off (loss-tolerant metrics path).
	if len(tsRows) > 0 {
		if err := dmw.WriteWireGuardTimeseriesBatch(context.Background(), agentID, tsRows); err != nil {
			logger.Warning("WriteWireGuardTimeseriesBatch failed for agent %s: %v", agentID, err)
		}
	}

	// Phase 3: Batch peer status UPDATEs in their OWN separate DURABLE transaction
	// (NOT under synchronous_commit=off) - peer status is authoritative state.
	if len(peerUpdates) > 0 {
		db := dmw.connectionPool.GetDB()

		tx, txErr := db.Begin()
		if txErr != nil {
			logger.Error("Failed to begin transaction for agent %s: %v", agentID, txErr)
			return txErr
		}
		defer func() {
			if p := recover(); p != nil {
				_ = tx.Rollback()
			}
		}()

		// The interface subselect MUST be scoped to the reporting agent: every
		// agent has a 'wg0', so matching interface_name alone would flip a
		// same-named peer on a DIFFERENT agent (twins/clones share public keys).
		// $7 = agentID pins it to this agent's interfaces. overlay_providers
		// interfaces are excluded: their health is owned by the provider health
		// checker, not by this handshake projection.
		updateStmt, err := tx.Prepare(`
			UPDATE wireguard_peers SET
				is_connected = $1,
				endpoint = CASE WHEN $2::text != '' THEN $2 ELSE endpoint END,
				last_handshake = COALESCE($3, last_handshake),
				latency_ms = CASE WHEN $4::float > 0 THEN $4 ELSE latency_ms END,
				updated_at = NOW()
			WHERE public_key = $5
			AND interface_id IN (SELECT id FROM wireguard_interfaces WHERE interface_name = $6 AND agent_id = $7
				AND interface_role IS DISTINCT FROM 'overlay_providers')`)
		if err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("failed to prepare UPDATE statement: %w", err)
		}

		for _, pu := range peerUpdates {
			peerPublicKey := services.GetDBStringValue(pu.peerData, "peer_public_key", "")
			peerEndpoint := services.GetDBStringValue(pu.peerData, "peer_endpoint", "")
			lastHandshakeTimestamp := calculateLastHandshakeTimestamp(metric.Timestamp, pu.handshakeAgo)
			latencyMs := services.GetDBFloat64Value(pu.peerData, "latency_ms", 0.0)

			if peerEndpoint == "(none)" || peerEndpoint == "none" {
				peerEndpoint = ""
			}

			_, updateErr := updateStmt.ExecContext(context.Background(), pu.isConnected, peerEndpoint, lastHandshakeTimestamp, latencyMs, peerPublicKey, pu.interfaceName, agentID)
			if updateErr != nil {
				if len(peerPublicKey) > 8 {
					logger.Warning("Failed to update peer %s: %v", peerPublicKey[:8], updateErr)
				}
			}
		}
		_ = updateStmt.Close()

		if err := tx.Commit(); err != nil {
			logger.Error("Transaction commit failed for agent %s: %v", agentID, err)
			return err
		}
	}

	// Project the freshly-reported per-interface handshakes onto site-to-site link
	// status. The agent reports routing-interface peers continuously here (same WS
	// path as every other interface), but nothing previously mapped that to the
	// s2s_links.status, so manual external links (FRITZ!Box configured AFTER deploy)
	// stayed "deploying" forever even with a live tunnel.
	dmw.reconcileSiteToSiteStatus(agentID)

	return nil
}

// reconcileSiteToSiteStatus flips site-to-site link status from the latest
// per-peer handshake the agent just reported. It is driven entirely by the
// continuous WebSocket metrics stream (no separate poller). Matching is by the
// deterministic interface name (wg_ + sanitized, truncated link name) so it does
// not depend on the link's interface_id FK, which can be unset for mixed links.
//   - fresh handshake (<180s)        -> connected
//   - stale handshake while connected -> disconnected
//   - otherwise (e.g. still deploying, never handshook) left unchanged
func (dmw *DatabaseMetricsWriter) reconcileSiteToSiteStatus(agentID string) {
	db := dmw.connectionPool.GetDB()
	ctx := context.Background()

	// 1. Backfill site_*_interface_id for this agent's links whose FK is still unset,
	//    matched ONCE by the deploy-time interface name (wg_ + sanitized link name).
	//    This runs within seconds of deploy — long before a user could rename a link.
	//    Afterwards all matching uses the stable interface_id, which survives a link
	//    RENAME (handleUpdateLink deliberately never renames the WireGuard interface,
	//    so deriving the name from the current link name would otherwise break).
	const backfill = `
UPDATE site_to_site_links l SET %[1]s = wi.id
FROM wireguard_interfaces wi
WHERE l.%[1]s IS NULL
  AND l.status <> 'deleted'
  AND l.%[2]s = $1
  AND wi.agent_id = $1
  AND wi.interface_name = 'wg_' || LEFT(regexp_replace(l.link_name, '[^a-zA-Z0-9_]', '_', 'g'), 12)`
	// #nosec G201 -- format args are fixed column-name literals, agentID is parameterized
	_, _ = db.ExecContext(ctx, fmt.Sprintf(backfill, "site_a_interface_id", "site_a_agent_id"), agentID)
	// #nosec G201 -- format args are fixed column-name literals, agentID is parameterized
	_, _ = db.ExecContext(ctx, fmt.Sprintf(backfill, "site_b_interface_id", "site_b_agent_id"), agentID)

	// 2. Project the latest reported handshake onto link status, joined via the STABLE
	//    interface_id -> interface_name (rename-safe). The agent reports its routing
	//    interfaces in the same continuous WS metrics stream as everything else.
	const statusSQL = `
WITH latest AS (
    SELECT DISTINCT ON (interface_name)
        interface_name,
        (last_handshake_seconds_ago > 0 AND last_handshake_seconds_ago < 180) AS connected
    FROM wireguard_metrics_timeseries
    WHERE agent_id = $1
      AND peer_public_key IS NOT NULL
      AND time > NOW() - INTERVAL '3 minutes'
    ORDER BY interface_name, time DESC
)
UPDATE site_to_site_links l SET
    status = CASE WHEN lt.connected THEN 'connected'
                  WHEN l.status = 'connected' THEN 'disconnected'
                  ELSE l.status END,
    error_message = CASE WHEN lt.connected THEN '' ELSE l.error_message END,
    updated_at = NOW()
FROM wireguard_interfaces wi
JOIN latest lt ON lt.interface_name = wi.interface_name
WHERE wi.agent_id = $1
  AND (wi.id = l.site_a_interface_id OR wi.id = l.site_b_interface_id)
  AND l.status <> 'deleted'
  AND (
       (lt.connected AND l.status <> 'connected')
    OR (NOT lt.connected AND l.status = 'connected')
  )`
	if _, err := db.ExecContext(ctx, statusSQL, agentID); err != nil {
		logger.Warning("reconcileSiteToSiteStatus failed for agent %s: %v", agentID, err)
	}
}

// writeVPNComprehensiveData processes vpn_comprehensive metrics from the agent
// This format has interfaces directly in Data (not nested under vpn)
func (dmw *DatabaseMetricsWriter) writeVPNComprehensiveData(agentID string, metric GatewayMessage) error {
	// Check for cycle completeness flag (bulletproof health check system)
	cycleComplete := false
	if complete, ok := metric.Data["cycle_complete"].(bool); ok {
		cycleComplete = complete
	}
	cycleID := ""
	if id, ok := metric.Data["cycle_id"].(string); ok {
		cycleID = id
	}

	if cycleComplete {
		logger.Debug("writeVPNComprehensiveData: Processing COMPLETE cycle %s from agent %s", cycleID, agentID)
	}

	// Extract and store fragmentation stats if present
	if fragRaw, ok := metric.Data["frag_stats"].(map[string]interface{}); ok && dmw.onFragStatsUpdate != nil {
		stats := parseFragStats(fragRaw)
		dmw.onFragStatsUpdate(agentID, stats)
	}

	// Extract interfaces array directly from Data
	interfacesRaw, ok := metric.Data["interfaces"].([]interface{})
	if !ok {
		return nil
	}

	// Collect all rows, then write via the chunked multi-row batch writer.
	var tsRows []wgTimeseriesRow
	skippedNotObject := 0
	skippedNoName := 0

	// Process each interface
	for _, interfaceRaw := range interfacesRaw {
		interfaceData, ok := interfaceRaw.(map[string]interface{})
		if !ok {
			skippedNotObject++
			continue
		}

		interfaceName := services.GetDBStringValue(interfaceData, "name", "")
		if interfaceName == "" {
			skippedNoName++
			continue
		}

		// Count connected peers from the peers array
		peersRaw, hasPeers := interfaceData["peers"].([]interface{})
		connectedPeers := 0
		totalPeers := 0
		var totalRxBytes, totalTxBytes int64

		if hasPeers {
			totalPeers = len(peersRaw)
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}
				if isActive, ok := peerData["is_active"].(bool); ok && isActive {
					connectedPeers++
				}
				// Accumulate traffic
				totalRxBytes += services.GetDBInt64Value(peerData, "transfer_rx", 0)
				totalTxBytes += services.GetDBInt64Value(peerData, "transfer_tx", 0)
			}
		}

		// Calculate rates from previous values
		metricKey := fmt.Sprintf("%s:%s:", agentID, interfaceName)
		rxRate, txRate, _ := dmw.calculateRates(metricKey, metric.Timestamp, totalRxBytes, totalTxBytes)

		// Get latency from namespace cache if available (for overlay interfaces)
		latencyMs := services.GetDBFloat64Value(interfaceData, "latency_ms", 0.0)
		packetLoss := services.GetDBFloat64Value(interfaceData, "packet_loss", 0.0)

		// Interface-level summary metric row
		tsRows = append(tsRows, wgTimeseriesRow{
			ts:             metric.Timestamp,
			interfaceName:  interfaceName,
			peerPublicKey:  nil, // peer_public_key - interface level metric
			rxBytes:        totalRxBytes,
			txBytes:        totalTxBytes,
			rxRate:         rxRate,
			txRate:         txRate,
			latencyMs:      latencyMs,
			handshakeAgo:   0, // last_handshake - not applicable for interface summary
			connectedPeers: connectedPeers,
			totalPeers:     totalPeers,
			packetLoss:     packetLoss,
		})

		// Process individual peers
		if hasPeers {
			for _, peerRaw := range peersRaw {
				peerData, ok := peerRaw.(map[string]interface{})
				if !ok {
					continue
				}

				peerPublicKey := services.GetDBStringValue(peerData, "public_key", "")
				if peerPublicKey == "" {
					continue
				}

				// Get transfer values
				peerRxBytes := services.GetDBInt64Value(peerData, "transfer_rx", 0)
				peerTxBytes := services.GetDBInt64Value(peerData, "transfer_tx", 0)

				// Calculate peer rates
				peerKey := fmt.Sprintf("%s:%s:%s", agentID, interfaceName, peerPublicKey)
				peerRxRate, peerTxRate, _ := dmw.calculateRates(peerKey, metric.Timestamp, peerRxBytes, peerTxBytes)

				// Parse handshake string to seconds ago
				handshakeSecondsAgo := 0
				if handshakeStr := services.GetDBStringValue(peerData, "last_handshake", ""); handshakeStr != "" && handshakeStr != "never" {
					handshakeSecondsAgo = services.ParseHandshakeSecondsAgo(handshakeStr)
				}

				// Get peer latency if available
				peerLatency := services.GetDBFloat64Value(peerData, "latency_ms", 0.0)

				pk := peerPublicKey
				tsRows = append(tsRows, wgTimeseriesRow{
					ts:             metric.Timestamp,
					interfaceName:  interfaceName,
					peerPublicKey:  &pk,
					rxBytes:        peerRxBytes,
					txBytes:        peerTxBytes,
					rxRate:         peerRxRate,
					txRate:         peerTxRate,
					latencyMs:      peerLatency,
					handshakeAgo:   handshakeSecondsAgo,
					connectedPeers: 0,   // not applicable at peer level
					totalPeers:     0,   // not applicable at peer level
					packetLoss:     0.0, // not available per-peer
				})
			}
		}
	}

	if skippedNotObject+skippedNoName > 0 && len(tsRows) > 0 {
		logger.Warning("[Metrics] agent %s (vpn_comprehensive): %d of %d interface entries skipped (%d not an object, %d without a name); %d timeseries rows collected.",
			agentID, skippedNotObject+skippedNoName, len(interfacesRaw), skippedNotObject, skippedNoName, len(tsRows))
	}
	noteVPNMetricsCycle(agentID, len(interfacesRaw), len(tsRows))

	if err := dmw.WriteWireGuardTimeseriesBatch(context.Background(), agentID, tsRows); err != nil {
		logger.Error("Failed to write vpn_comprehensive metrics for agent %s: %v", agentID, err)
	}

	return nil
}

// writeFlatVPNMetric handles legacy flat VPN metric structure
func (dmw *DatabaseMetricsWriter) writeFlatVPNMetric(agentID string, metric GatewayMessage) error {
	var pk *string
	if s := services.GetDBStringValue(metric.Data, "peer_public_key", ""); s != "" {
		pk = &s
	}

	row := wgTimeseriesRow{
		ts:             metric.Timestamp,
		interfaceName:  services.GetDBStringValue(metric.Data, "interface_name", "wg0"),
		peerPublicKey:  pk,
		rxBytes:        services.GetDBInt64Value(metric.Data, "total_rx", 0),
		txBytes:        services.GetDBInt64Value(metric.Data, "total_tx", 0),
		rxRate:         services.GetDBInt64Value(metric.Data, "rx_rate", 0),
		txRate:         services.GetDBInt64Value(metric.Data, "tx_rate", 0),
		latencyMs:      services.GetDBFloat64Value(metric.Data, "latency_ms", 0.0),
		handshakeAgo:   services.GetDBIntValue(metric.Data, "last_handshake_seconds_ago", 0),
		connectedPeers: services.GetDBIntValue(metric.Data, "connected_peers", 0),
		totalPeers:     services.GetDBIntValue(metric.Data, "total_peers", 0),
		packetLoss:     services.GetDBFloat64Value(metric.Data, "packet_loss_percent", 0.0),
	}

	if err := dmw.WriteWireGuardTimeseriesBatch(context.Background(), agentID, []wgTimeseriesRow{row}); err != nil {
		return fmt.Errorf("failed to write flat VPN metric: %w", err)
	}
	return nil
}

// calculateLastHandshakeTimestamp calculates the actual timestamp of last handshake
// based on current time and seconds ago
func calculateLastHandshakeTimestamp(currentTime time.Time, secondsAgo int) *time.Time {
	if secondsAgo == 0 {
		return nil // No handshake or never connected
	}
	timestamp := currentTime.Add(-time.Duration(secondsAgo) * time.Second)
	return &timestamp
}

// parseFragStats parses fragmentation statistics from a JSON map (agent metrics)
func parseFragStats(fragRaw map[string]interface{}) *AgentFragStats {
	stats := &AgentFragStats{
		PerInterface: make(map[string]*InterfaceFragStat),
	}
	if v, ok := fragRaw["ip_frag_fails"].(float64); ok {
		stats.IPFragFails = int64(v)
	}
	if v, ok := fragRaw["ip_frag_creates"].(float64); ok {
		stats.IPFragCreates = int64(v)
	}
	if v, ok := fragRaw["ip_reasm_fails"].(float64); ok {
		stats.IPReasmFails = int64(v)
	}
	if perIface, ok := fragRaw["per_interface"].(map[string]interface{}); ok {
		for ifName, ifRaw := range perIface {
			if ifData, ok := ifRaw.(map[string]interface{}); ok {
				ifStat := &InterfaceFragStat{InterfaceName: ifName}
				if v, ok := ifData["tx_errors"].(float64); ok {
					ifStat.TxErrors = int64(v)
				}
				if v, ok := ifData["tx_dropped"].(float64); ok {
					ifStat.TxDropped = int64(v)
				}
				if v, ok := ifData["rx_errors"].(float64); ok {
					ifStat.RxErrors = int64(v)
				}
				if v, ok := ifData["mtu"].(float64); ok {
					ifStat.MTU = int(v)
				}
				stats.PerInterface[ifName] = ifStat
			}
		}
	}
	return stats
}
