package main

import (
	"context"
	"database/sql"
	"github.com/hoep/privycs/pkg/logger"
	"time"
)

// handlePeerHealthReport processes health check results from agents.
// Each agent runs its own health checks on local namespaces and reports results.
// This replaces the gateway-side DirectHealthChecker which could only check local namespaces.
func (g *Gateway) handlePeerHealthReport(agent *AgentConnection, msg GatewayMessage) {
	peersRaw, ok := msg.Data["peers"].([]interface{})
	if !ok || len(peersRaw) == 0 {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	updateCount := 0
	var wgCount, ovpnCount, ipsecCount int

	for _, peerRaw := range peersRaw {
		peer, ok := peerRaw.(map[string]interface{})
		if !ok {
			continue
		}

		peerName, _ := peer["peer_name"].(string)
		exitType, _ := peer["exit_type"].(string)
		healthStatus, _ := peer["health_status"].(string)
		isConnected, _ := peer["is_connected"].(bool)
		latencyMs, _ := peer["latency_ms"].(float64)
		peerID, _ := peer["peer_id"].(float64)

		if peerName == "" || exitType == "" {
			continue
		}

		// Query current status BEFORE update to detect changes
		oldStatus := queryCurrentHealthStatus(ctx, db, exitType, peerName, agent.ID, int(peerID))

		var updateErr error
		switch exitType {
		case "wireguard":
			updateErr = updateWireGuardPeerHealth(ctx, db, agent.ID, peerName, int(peerID), healthStatus, isConnected, latencyMs)
			if updateErr == nil {
				wgCount++
			}
		case "openvpn":
			updateErr = updateOpenVPNExitHealth(ctx, db, peerName, healthStatus, latencyMs)
			if updateErr == nil {
				ovpnCount++
			}
		case "ipsec":
			updateErr = updateIPSecExitHealth(ctx, db, peerName, healthStatus, latencyMs)
			if updateErr == nil {
				ipsecCount++
			}
		}

		if updateErr != nil {
			logger.Info("[PeerHealthReport] Failed to update %s peer %s: %v", exitType, peerName, updateErr)
			continue
		}

		updateCount++

		// Broadcast per-peer health change to frontend with correct name and latency
		// Only broadcast when status actually changed to avoid flooding
		if oldStatus != healthStatus {
			g.broadcastExitHealthChange(ExitHealthChangeEvent{
				PeerName:  peerName,
				OldStatus: oldStatus,
				NewStatus: healthStatus,
				LatencyMs: latencyMs,
				Timestamp: time.Now(),
			})

			// Trigger immediate rerouting when exit becomes unhealthy
			if (healthStatus == "offline" || healthStatus == "unhealthy") && g.exitHealthRerouter != nil {
				logger.Info("[PeerHealthReport] Exit %s became %s - triggering immediate reroute", peerName, healthStatus)
				g.exitHealthRerouter.TriggerImmediateReroute(peerName)
			}
		}
	}

	if updateCount > 0 {
		logger.Info("[PeerHealthReport] Agent %s: updated %d peers (WG:%d OVPN:%d IPSec:%d)",
			agent.ID, updateCount, wgCount, ovpnCount, ipsecCount)
	}
}

// dbExecer interface for both *sql.DB and *sql.Tx
type dbExecer interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
}

// queryCurrentHealthStatus reads the current health_status from DB before updating
func queryCurrentHealthStatus(ctx context.Context, db *sql.DB, exitType, peerName, agentID string, peerID int) string {
	var status string

	switch exitType {
	case "wireguard":
		err := db.QueryRowContext(ctx, `
			SELECT COALESCE(health_status, 'unknown')
			FROM wireguard_peers
			WHERE peer_name = $1
			  AND interface_id IN (
			      SELECT id FROM wireguard_interfaces
			      WHERE agent_id = $2 AND interface_role = 'overlay_providers'
			  )
		`, peerName, agentID).Scan(&status)
		if err != nil && peerID > 0 {
			_ = db.QueryRowContext(ctx, `
				SELECT COALESCE(health_status, 'unknown') FROM wireguard_peers WHERE id = $1
			`, peerID).Scan(&status)
		}
	case "openvpn":
		_ = db.QueryRowContext(ctx, `
			SELECT COALESCE(health_status, 'unknown') FROM openvpn_overlay_exits WHERE exit_name = $1
		`, peerName).Scan(&status)
	case "ipsec":
		_ = db.QueryRowContext(ctx, `
			SELECT COALESCE(health_status, 'unknown') FROM ipsec_overlay_exits WHERE exit_name = $1
		`, peerName).Scan(&status)
	}

	if status == "" {
		status = "unknown"
	}
	return status
}

// updateWireGuardPeerHealth updates health status for a WireGuard overlay peer
func updateWireGuardPeerHealth(ctx context.Context, db dbExecer, agentID, peerName string, peerID int, healthStatus string, isConnected bool, latencyMs float64) error {
	result, err := db.ExecContext(ctx, `
		UPDATE wireguard_peers
		SET health_status = $1,
		    is_connected = $2,
		    latency_ms = $3::double precision,
		    last_health_check = NOW(),
		    last_handshake = CASE WHEN $2 = true THEN NOW() ELSE last_handshake END,
		    updated_at = NOW()
		WHERE peer_name = $4
		  AND interface_id IN (
		      SELECT id FROM wireguard_interfaces
		      WHERE agent_id = $5 AND interface_role = 'overlay_providers'
		  )
	`, healthStatus, isConnected, latencyMs, peerName, agentID)

	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 && peerID > 0 {
		// Fallback: try by peer_id directly
		_, err = db.ExecContext(ctx, `
			UPDATE wireguard_peers
			SET health_status = $1,
			    is_connected = $2,
			    latency_ms = $3::double precision,
			    last_health_check = NOW(),
			    last_handshake = CASE WHEN $2 = true THEN NOW() ELSE last_handshake END,
			    updated_at = NOW()
			WHERE id = $4
		`, healthStatus, isConnected, latencyMs, peerID)
		return err
	}

	return nil
}

// updateOpenVPNExitHealth updates health status for an OpenVPN overlay exit
func updateOpenVPNExitHealth(ctx context.Context, db dbExecer, exitName, healthStatus string, latencyMs float64) error {
	_, err := db.ExecContext(ctx, `
		UPDATE openvpn_overlay_exits
		SET health_status = $1,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE exit_name = $2
	`, healthStatus, exitName)
	return err
}

// updateIPSecExitHealth updates health status for an IPSec overlay exit
func updateIPSecExitHealth(ctx context.Context, db dbExecer, exitName, healthStatus string, latencyMs float64) error {
	_, err := db.ExecContext(ctx, `
		UPDATE ipsec_overlay_exits
		SET health_status = $1,
		    last_health_check = NOW(),
		    updated_at = NOW()
		WHERE exit_name = $2
	`, healthStatus, exitName)
	return err
}
