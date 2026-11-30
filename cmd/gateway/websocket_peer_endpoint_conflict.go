package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// EventPeerEndpointConflict fires when the agent sees a peer's endpoint
// alternate between two addresses: the peer config is almost certainly in use
// on two devices at once, and both lose packets.
const EventPeerEndpointConflict NotificationEventType = "peer_endpoint_conflict"

// endpointConflictDisplayHours is how long the peer list keeps showing the
// warning after the last report.
const endpointConflictDisplayHours = 24

// handlePeerEndpointConflict stores the conflict on the peer and notifies.
// The agent throttles the report (once per 30 min per peer); the dispatcher
// cooldown is a second guard.
func (g *Gateway) handlePeerEndpointConflict(agent *AgentConnection, msg GatewayMessage) {
	interfaceName, _ := msg.Data["interface_name"].(string)
	peerPublicKey, _ := msg.Data["peer_public_key"].(string)
	if interfaceName == "" || peerPublicKey == "" {
		logger.Error("Invalid peer_endpoint_conflict message - missing interface_name or peer_public_key")
		return
	}
	var endpoints []string
	if raw, ok := msg.Data["endpoints"].([]interface{}); ok {
		for _, e := range raw {
			if s, ok := e.(string); ok && s != "" {
				endpoints = append(endpoints, s)
			}
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	peerID, peerName, err := repository.NewWireGuardSQL(g.dbManager.GetDB()).
		MarkPeerEndpointConflict(ctx, agent.ID, interfaceName, peerPublicKey)
	if errors.Is(err, sql.ErrNoRows) {
		logger.Warning("peer_endpoint_conflict for unknown peer %s on %s (agent %s)", shortKey(peerPublicKey), interfaceName, agent.ID)
		return
	}
	if err != nil {
		logger.Error("Failed to store endpoint conflict for peer %s: %v", shortKey(peerPublicKey), err)
		return
	}

	logger.Warning("Peer %d (%s) on %s: endpoint alternates between %v, config probably used by two devices",
		peerID, peerName, interfaceName, endpoints)

	if g.notificationDispatcher != nil {
		g.notificationDispatcher.Dispatch(CreatePeerEndpointConflictEvent(agent.ID, interfaceName, peerName, peerPublicKey, peerID, endpoints))
	}
}

// CreatePeerEndpointConflictEvent builds the notification for a peer config
// used on two devices. Health category: it is a fault that causes packet loss,
// not a connect/disconnect status change.
func CreatePeerEndpointConflictEvent(agentID, interfaceName, peerName, peerPublicKey string, peerID int64, endpoints []string) NotificationEvent {
	label := peerName
	if label == "" {
		label = shortKey(peerPublicKey)
	}
	return NotificationEvent{
		Type:     EventPeerEndpointConflict,
		Severity: SeverityWarning,
		Category: CategoryHealthAlerts,
		Title:    fmt.Sprintf("Peer config used on two devices: %s", label),
		Message: fmt.Sprintf("The endpoint of peer '%s' on %s keeps alternating between %s. "+
			"Two devices are probably using the same configuration, and both lose packets. "+
			"Give each device its own peer.", label, interfaceName, strings.Join(endpoints, " and ")),
		Source:   interfaceName,
		SourceID: peerPublicKey,
		Metadata: map[string]interface{}{
			"agent_id":        agentID,
			"interface_name":  interfaceName,
			"peer_id":         peerID,
			"peer_name":       peerName,
			"peer_public_key": peerPublicKey,
			"endpoints":       endpoints,
		},
		NotifyAll: true,
	}
}
