package main

import (
	"context"
	"database/sql"
	"errors"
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
			w.syncIPSecCRLs()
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

// expireWireGuardPeers takes expired WireGuard peers off their interface. Also
// a peer that is not connected right now: its key would open the tunnel again.
func (w *PeerExpiryWorker) expireWireGuardPeers() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	type expiredPeer struct {
		id, interfaceID                       int
		name, publicKey, interfaceName, agent string
	}
	var expired []expiredPeer
	rows, err := expiryRepo.ListExpiredWireGuardPeersRows(ctx)
	if err = readRows(rows, err, func() error {
		var p expiredPeer
		if err := rows.Scan(&p.id, &p.name, &p.publicKey, &p.interfaceID, &p.interfaceName, &p.agent); err != nil {
			return err
		}
		expired = append(expired, p)
		return nil
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query expired WireGuard peers: %v", err)
		return
	}
	for _, p := range expired {
		w.expireWireGuardPeer(expiryRepo, p.id, p.interfaceID, p.name, p.publicKey, p.interfaceName, p.agent)
	}
}

// expireWireGuardPeer removes one peer from its site. Only when the site has
// done so is the peer recorded as expired; otherwise the next sweep tries
// again. The peer itself is kept, so its access can be extended.
func (w *PeerExpiryWorker) expireWireGuardPeer(expiryRepo *repository.PeerExpirySQL, peerID, interfaceID int, peerName, publicKey, interfaceName, agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// obfuscation_enabled selects the AWG conf dir + tool on the agent
	// (issue #10); without it the agent would clean the wrong config file and
	// report success.
	obfEnabled, err := repository.NewWireGuardSQL(w.gateway.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, interfaceID)
	if err == nil {
		_, err = w.gateway.SendCommandAndWait(agentID, "remove_wireguard_peer", map[string]interface{}{
			"interface":           interfaceName,
			"public_key":          publicKey,
			"obfuscation_enabled": obfEnabled,
		}, 15*time.Second)
	}
	if err != nil {
		logger.Error("[PeerExpiryWorker] WireGuard peer %d (%s) on %s has expired but is still on the interface: %v - the next sweep will retry",
			peerID, peerName, interfaceName, err)
		return
	}
	if err := expiryRepo.MarkWireGuardPeerExpired(ctx, peerID); err != nil {
		logger.Error("[PeerExpiryWorker] WireGuard peer %d was removed from the interface but the database update failed: %v - the next sweep will retry", peerID, err)
		return
	}
	logger.Info("[PeerExpiryWorker] WireGuard peer %d (%s) removed from %s - access duration ended", peerID, peerName, interfaceName)

	w.sendExpiryNotification("wireguard", peerID, peerName, interfaceName)
	w.broadcastPeerExpired("wireguard", peerID, peerName, interfaceName)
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

		// Disconnect OpenVPN client via agent.
		//
		// The result GATES the bookkeeping. Until 2026-07-14 the error was logged and
		// then ignored, and the row was marked disconnected regardless -- while the
		// agent had no handler for openvpn_kill_client at all, so the command failed
		// EVERY time. An expired grant was recorded as revoked while the session kept
		// running, indefinitely. Marking a session revoked that is still up is worse
		// than leaving it flagged as expired-but-live: the first hides the problem,
		// the second surfaces it on the next sweep.
		//
		// Ending the session alone is not enough: the client reconnects on its
		// own within seconds. The CCD written first makes the server refuse it.
		cmdErr := w.gateway.triggerExcludedNetworkCCDUpdate(ctx, clientID)
		if cmdErr == nil {
			_, cmdErr = w.gateway.SendCommandAndWait(agentID, "openvpn_kill_client", map[string]interface{}{
				"interface_name": interfaceName,
				"client_name":    clientName,
			}, 15*time.Second)
		}
		if cmdErr != nil {
			logger.Error("[PeerExpiryWorker] REVOCATION FAILED for OpenVPN client %d (%s) on %s: %v — "+
				"the session is still live and the client is NOT marked disconnected; the next sweep will retry",
				clientID, clientName, interfaceName, cmdErr)
			continue
		}

		if err := expiryRepo.MarkOpenVPNClientDisconnected(ctx, clientID); err != nil {
			logger.Error("[PeerExpiryWorker] OpenVPN client %d was revoked on the agent but the database "+
				"update failed: %v — the next sweep will retry the (idempotent) revocation", clientID, err)
			continue
		}

		w.sendExpiryNotification("openvpn", clientID, clientName, interfaceName)
		w.broadcastPeerExpired("openvpn", clientID, clientName, interfaceName)
	}
	logIncompleteRead("expired OpenVPN clients", rows, nil)
}

// expireIPSecConnections deactivates expired IPSec connections
func (w *PeerExpiryWorker) expireIPSecConnections() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	var expired []*ipsecClientSession
	var ids []int
	var id int
	rows, err := expiryRepo.ListExpiredIPSecConnectionsRows(ctx)
	if err = readRows(rows, err, func() error {
		err := rows.Scan(&id)
		ids = append(ids, id)
		return err
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query expired IPSec connections: %v", err)
		return
	}
	for _, id := range ids {
		s, err := w.gateway.loadIPSecClientSession(ctx, id)
		if err != nil {
			logger.Error("[PeerExpiryWorker] Expired IPSec connection %d: %v", id, err)
			continue
		}
		expired = append(expired, s)
	}

	for _, s := range expired {
		logger.Info("[PeerExpiryWorker] Expiring IPSec connection %d (%s) on %s — access duration ended",
			s.connID, s.name, s.interfaceName)

		// First the revocation list: it lists clients whose access ran out, so
		// the client cannot connect again once its session has ended. A client
		// without a certificate, or a CA that cannot sign lists, is ended again
		// each time it connects (handleIPSecClientConnected).
		err := w.gateway.publishIPSecCRLs(ctx, s.agentID)
		if err == nil || errors.Is(err, errIPSecCANoCRL) {
			err = w.gateway.endIPSecClientSession(s)
		}
		if err != nil {
			logger.Error("[PeerExpiryWorker] REVOCATION FAILED for IPSec connection %d (%s) on %s: %v — "+
				"the session may still be up and the connection is NOT marked disconnected; the next sweep will retry",
				s.connID, s.name, s.interfaceName, err)
			continue
		}

		if err := expiryRepo.MarkIPSecConnectionDisconnected(ctx, s.connID); err != nil {
			logger.Error("[PeerExpiryWorker] IPSec connection %d was terminated on the agent but the database "+
				"update failed: %v — the next sweep will retry the (idempotent) termination", s.connID, err)
			continue
		}

		w.sendExpiryNotification("ipsec", s.connID, s.name, s.interfaceName)
		w.broadcastPeerExpired("ipsec", s.connID, s.name, s.interfaceName)
	}
}

// syncIPSecCRLs brings the sites' IPSec revocation lists up to date.
func (w *PeerExpiryWorker) syncIPSecCRLs() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	w.gateway.syncIPSecCRLs(ctx)
}

// sendExpiryNotification dispatches a notification for peer expiry
func (w *PeerExpiryWorker) sendExpiryNotification(protocol string, peerID int, peerName, interfaceName string) {
	if w.gateway.notificationDispatcher == nil {
		return
	}

	w.gateway.notificationDispatcher.Dispatch(NotificationEvent{
		Type:     "peer_expired",
		Severity: "warning",
		Category: CategoryVPNChanges,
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
