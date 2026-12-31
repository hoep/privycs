package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// handlePeerDisconnected processes peer_disconnected events from agent
func (g *Gateway) handlePeerDisconnected(agent *AgentConnection, msg GatewayMessage) {
	interfaceName, ok := msg.Data["interface_name"].(string)
	if !ok || interfaceName == "" {
		logger.Error("Invalid peer_disconnected message - missing interface_name")
		return
	}

	peerPublicKey, ok := msg.Data["peer_public_key"].(string)
	if !ok || peerPublicKey == "" {
		logger.Error("Invalid peer_disconnected message - missing peer_public_key")
		return
	}

	lastEndpointIP, _ := msg.Data["last_endpoint_ip"].(string)

	logger.Info("Peer disconnected event: interface=%s, endpoint=%s", interfaceName, lastEndpointIP)

	// Broadcast to frontend immediately (real-time notification)
	go func() {
		if err := g.storePeerActivityEvent(
			"disconnected",
			peerPublicKey,
			lastEndpointIP,
			"unknown",
			interfaceName,
			agent.ID,
			"peer_disconnected_event",
			nil,
		); err != nil {
			logger.Error("Failed to store peer disconnected event: %v", err)
		}
	}()

	// Process disconnect in background
	go g.processDisconnect(agent.ID, interfaceName, peerPublicKey, lastEndpointIP)
}

// processDisconnect handles peer disconnection processing
func (g *Gateway) processDisconnect(agentID, interfaceName, peerPublicKey, lastEndpointIP string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	disconnectRepo := repository.NewPeerDisconnectSQL(g.dbManager.GetDB())

	// 1. Get peer details from database
	var peerID int
	var peerName string
	err := disconnectRepo.GetPeerByInterfaceAndKeyRow(ctx, interfaceName, agentID, peerPublicKey).Scan(&peerID, &peerName)

	if err != nil {
		if err == sql.ErrNoRows {
			logger.Warning("Disconnected peer not found in database: interface=%s, public_key=%s", interfaceName, shortKey(peerPublicKey))
		} else {
			logger.Error("Failed to query peer: %v", err)
		}
		return
	}

	logger.Debug("Peer %d (%s) disconnected from interface %s", peerID, peerName, interfaceName)

	// Peer-level offline notification (flapping-suppressed, default-on).
	go g.notifyPeerStateChange(agentID, interfaceName, peerName, peerPublicKey, false)

	// Invalidate the no-op skip cache so the next peer_connected runs full setup.
	globalOverlayAppliedState.invalidate(fmt.Sprintf("wg:%d", peerID))

	// 2. Clear latency and update timestamp in database
	err = disconnectRepo.ClearPeerLatency(ctx, peerID)

	if err != nil {
		logger.Error("Failed to update peer disconnect state: %v", err)
	} else {
		logger.Debug("Cleared latency for disconnected peer %d", peerID)
	}

	// 3. Log disconnect event to activity dashboard
	g.logDisconnectEvent(ctx, agentID, peerID, lastEndpointIP)

	// Note: We intentionally do NOT remove routing rules on disconnect
	// This allows quick reconnects to use the same routing configuration
	// Routing rules will be updated on reconnect if needed
}

// logDisconnectEvent logs peer disconnection to database for activity tracking
func (g *Gateway) logDisconnectEvent(ctx context.Context, agentID string, peerID int, clientIP string) {
	err := repository.NewPeerDisconnectSQL(g.dbManager.GetDB()).InsertRoutingEvent(ctx,
		agentID, peerID, "peer_disconnected", clientIP, true)

	if err != nil {
		logger.Error("Failed to log disconnect event: %v", err)
	}
}
