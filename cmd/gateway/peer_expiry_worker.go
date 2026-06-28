package main

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// PeerExpiryWorker periodically checks for expired peers and deactivates them.
// Peers with expires_at = NULL are permanent and never expire.
type PeerExpiryWorker struct {
	gateway  *Gateway
	stopChan chan struct{}
	doneChan chan struct{}
	interval time.Duration
}

// NewPeerExpiryWorker creates a new peer expiry worker
func NewPeerExpiryWorker(gateway *Gateway) *PeerExpiryWorker {
	return &PeerExpiryWorker{
		gateway:  gateway,
		stopChan: make(chan struct{}),
		doneChan: make(chan struct{}),
		interval: 60 * time.Second,
	}
}

// Start begins the expiry check loop
func (w *PeerExpiryWorker) Start() {
	logger.Info("[PeerExpiryWorker] Started (check interval: %v)", w.interval)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.expireWireGuardPeers()
			w.expireOpenVPNClients()
			w.expireIPSecConnections()
		case <-w.stopChan:
			logger.Info("[PeerExpiryWorker] Stopped")
			close(w.doneChan)
			return
		}
	}
}

// Stop gracefully stops the worker
func (w *PeerExpiryWorker) Stop() {
	close(w.stopChan)
	<-w.doneChan
}

// expireWireGuardPeers deactivates expired WireGuard peers
func (w *PeerExpiryWorker) expireWireGuardPeers() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	db := w.gateway.dbManager.GetDB()
	expiryRepo := repository.NewPeerExpirySQL(db)

	rows, err := expiryRepo.ListExpiredWireGuardPeersRows(ctx)
	if err != nil {
		if err != sql.ErrNoRows {
			logger.Error("[PeerExpiryWorker] Failed to query expired WireGuard peers: %v", err)
		}
		return
	}
	defer rows.Close()

	for rows.Next() {
		var peerID, interfaceID int
		var peerName, publicKey, interfaceName, agentID string
		if err := rows.Scan(&peerID, &peerName, &publicKey, &interfaceID, &interfaceName, &agentID); err != nil {
			logger.Error("[PeerExpiryWorker] Scan error: %v", err)
			continue
		}

		logger.Info("[PeerExpiryWorker] Expiring WireGuard peer %d (%s) on %s — access duration ended",
			peerID, peerName, interfaceName)

		// Remove peer from running WireGuard interface via agent.
		// obfuscation_enabled selects the AWG conf dir + tool on the agent
		// (issue #10); an obfuscated interface otherwise keeps the expired
		// peer in its running config.
		obfEnabled, _ := repository.NewWireGuardSQL(db).IsInterfaceObfuscationEnabled(ctx, interfaceID)
		_, cmdErr := w.gateway.SendCommandAndWait(agentID, "remove_wireguard_peer", map[string]interface{}{
			"interface":           interfaceName,
			"public_key":          publicKey,
			"obfuscation_enabled": obfEnabled,
		}, 15*time.Second)
		if cmdErr != nil {
			logger.Warning("[PeerExpiryWorker] Failed to remove peer %d from agent (may already be disconnected): %v", peerID, cmdErr)
		}

		// Mark as disconnected in DB (do NOT delete the peer)
		_ = expiryRepo.MarkWireGuardPeerDisconnected(ctx, peerID)

		// Send notification
		w.sendExpiryNotification("wireguard", peerID, peerName, interfaceName)

		// Broadcast to frontend
		w.broadcastPeerExpired("wireguard", peerID, peerName, interfaceName)
	}
}

// expireOpenVPNClients deactivates expired OpenVPN clients
func (w *PeerExpiryWorker) expireOpenVPNClients() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	rows, err := expiryRepo.ListExpiredOpenVPNClientsRows(ctx)
	if err != nil {
		if err != sql.ErrNoRows {
			logger.Error("[PeerExpiryWorker] Failed to query expired OpenVPN clients: %v", err)
		}
		return
	}
	defer rows.Close()

	for rows.Next() {
		var clientID, interfaceID int
		var clientName, interfaceName, agentID string
		if err := rows.Scan(&clientID, &clientName, &interfaceID, &interfaceName, &agentID); err != nil {
			logger.Error("[PeerExpiryWorker] Scan error: %v", err)
			continue
		}

		logger.Info("[PeerExpiryWorker] Expiring OpenVPN client %d (%s) on %s — access duration ended",
			clientID, clientName, interfaceName)

		// Disconnect OpenVPN client via agent
		_, cmdErr := w.gateway.SendCommandAndWait(agentID, "openvpn_kill_client", map[string]interface{}{
			"interface_name": interfaceName,
			"client_name":    clientName,
		}, 15*time.Second)
		if cmdErr != nil {
			logger.Warning("[PeerExpiryWorker] Failed to disconnect OpenVPN client %d: %v", clientID, cmdErr)
		}

		_ = expiryRepo.MarkOpenVPNClientDisconnected(ctx, clientID)

		w.sendExpiryNotification("openvpn", clientID, clientName, interfaceName)
		w.broadcastPeerExpired("openvpn", clientID, clientName, interfaceName)
	}
}

// expireIPSecConnections deactivates expired IPSec connections
func (w *PeerExpiryWorker) expireIPSecConnections() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	rows, err := expiryRepo.ListExpiredIPSecConnectionsRows(ctx)
	if err != nil {
		if err != sql.ErrNoRows {
			logger.Error("[PeerExpiryWorker] Failed to query expired IPSec connections: %v", err)
		}
		return
	}
	defer rows.Close()

	for rows.Next() {
		var connID, interfaceID int
		var connName, interfaceName, agentID string
		if err := rows.Scan(&connID, &connName, &interfaceID, &interfaceName, &agentID); err != nil {
			logger.Error("[PeerExpiryWorker] Scan error: %v", err)
			continue
		}

		logger.Info("[PeerExpiryWorker] Expiring IPSec connection %d (%s) on %s — access duration ended",
			connID, connName, interfaceName)

		// Terminate IPSec SA via agent
		_, cmdErr := w.gateway.SendCommandAndWait(agentID, "ipsec_terminate_sa", map[string]interface{}{
			"connection_name": connName,
		}, 15*time.Second)
		if cmdErr != nil {
			logger.Warning("[PeerExpiryWorker] Failed to terminate IPSec connection %d: %v", connID, cmdErr)
		}

		_ = expiryRepo.MarkIPSecConnectionDisconnected(ctx, connID)

		w.sendExpiryNotification("ipsec", connID, connName, interfaceName)
		w.broadcastPeerExpired("ipsec", connID, connName, interfaceName)
	}
}

// sendExpiryNotification dispatches a notification for peer expiry
func (w *PeerExpiryWorker) sendExpiryNotification(protocol string, peerID int, peerName, interfaceName string) {
	if w.gateway.notificationDispatcher == nil {
		return
	}

	w.gateway.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "peer_expired",
		Severity: "warning",
		Category: "vpn",
		Title:    fmt.Sprintf("%s Access Expired", cases.Title(language.Und, cases.NoLower).String(protocol)),
		Message:  fmt.Sprintf("%s on %s has been disconnected (access duration ended)", peerName, interfaceName),
		Source:   "peer_expiry_worker",
		SourceID: fmt.Sprintf("%s:%d", protocol, peerID),
		Metadata: map[string]interface{}{
			"protocol":       protocol,
			"peer_id":        peerID,
			"peer_name":      peerName,
			"interface_name": interfaceName,
		},
		NotifyAll: true,
	})
}

// broadcastPeerExpired sends a WebSocket event to frontend clients
func (w *PeerExpiryWorker) broadcastPeerExpired(protocol string, peerID int, peerName, interfaceName string) {
	w.gateway.BroadcastToFrontendClients(map[string]interface{}{
		"type": "peer_activity_update",
		"data": map[string]interface{}{
			"event_type":     "peer_expired",
			"protocol":       protocol,
			"peer_id":        peerID,
			"peer_name":      peerName,
			"interface_name": interfaceName,
			"message":        fmt.Sprintf("%s access expired on %s", peerName, interfaceName),
			"timestamp":      time.Now().Unix(),
		},
	})
}
