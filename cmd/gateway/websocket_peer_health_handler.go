package main

import (
	"context"
	"database/sql"
	"time"

	"github.com/hoep/privycs/internal/gateway/providercatalog"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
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
		if exitType == "wireguard" && healthStatus == "healthy" && exitIdentityBlocked(ctx, db, agent.ID, peerName) {
			// The tunnel carries traffic, but not via the configured provider
			// server (provider catalog identity check): never offer it to clients.
			healthStatus, isConnected = "offline", false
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
			livePub, _ := peer["live_public_key"].(string)
			configPub, _ := peer["config_public_key"].(string)
			g.checkExitKeyDrift(ctx, agent.ID, peerName, livePub, configPub)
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

// queryCurrentHealthStatus reads the current health_status from DB before updating
func queryCurrentHealthStatus(ctx context.Context, db *sql.DB, exitType, peerName, agentID string, peerID int) string {
	repo := repository.NewPeerHealthSQL(db)
	var status string

	switch exitType {
	case "wireguard":
		var err error
		status, err = repo.GetWGPeerHealthByName(ctx, peerName, agentID)
		if err != nil && peerID > 0 {
			status, _ = repo.GetWGPeerHealthByID(ctx, peerID)
		}
	case "openvpn":
		status, _ = repo.GetOpenVPNExitHealthByName(ctx, peerName)
	case "ipsec":
		status, _ = repo.GetIPSecExitHealthByName(ctx, peerName)
	}

	if status == "" {
		status = "unknown"
	}
	return status
}

// updateWireGuardPeerHealth updates health status for a WireGuard overlay peer
func updateWireGuardPeerHealth(ctx context.Context, db *sql.DB, agentID, peerName string, peerID int, healthStatus string, isConnected bool, latencyMs float64) error {
	repo := repository.NewPeerHealthSQL(db)
	result, err := repo.UpdateWGPeerHealthByName(ctx, agentID, peerName, healthStatus, isConnected, latencyMs)
	if err != nil {
		return err
	}

	rows, _ := result.RowsAffected()
	if rows == 0 && peerID > 0 {
		// Fallback: try by peer_id directly
		return repo.UpdateWGPeerHealthByID(ctx, peerID, healthStatus, isConnected, latencyMs)
	}

	return nil
}

// updateOpenVPNExitHealth updates health status for an OpenVPN overlay exit
func updateOpenVPNExitHealth(ctx context.Context, db *sql.DB, exitName, healthStatus string, latencyMs float64) error {
	return repository.NewPeerHealthSQL(db).UpdateOpenVPNExitHealth(ctx, exitName, healthStatus)
}

// updateIPSecExitHealth updates health status for an IPSec overlay exit
func updateIPSecExitHealth(ctx context.Context, db *sql.DB, exitName, healthStatus string, latencyMs float64) error {
	return repository.NewPeerHealthSQL(db).UpdateIPSecExitHealth(ctx, exitName, healthStatus)
}

// exitIdentityBlocked reports whether the provider catalog found that the
// exit's traffic leaves via another server or not via the provider at all.
func exitIdentityBlocked(ctx context.Context, db *sql.DB, agentID, peerName string) bool {
	if db == nil {
		return false
	}
	status, err := repository.NewPeerHealthSQL(db).GetWGPeerCatalogStatus(ctx, agentID, peerName)
	return err == nil && status == providercatalog.StatusIdentityMismatch
}
