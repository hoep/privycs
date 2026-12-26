package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// PeerExpiryWorker takes devices off their site once their access has ended:
// its time ran out (expires_at, NULL = permanent) or their user was
// deactivated. It brings them back when the access is valid again. A site that
// is offline follows with the first sweep after it is back.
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
			w.sweep()
		case <-w.gateway.accessSweep:
			w.sweep()
		case <-w.stopChan:
			logger.Info("[PeerExpiryWorker] Stopped")
			close(w.doneChan)
			return
		}
	}
}

func (w *PeerExpiryWorker) sweep() {
	w.expireWireGuardPeers()
	w.restoreWireGuardPeers()
	w.expireOpenVPNClients()
	w.restoreOpenVPNClients()
	w.expireIPSecConnections()
	w.syncIPSecCRLs()
}

// requestAccessSweep asks for a sweep now instead of at the next tick, after a
// user was activated or deactivated. It never waits: a request already pending
// covers this one, and without a worker there is nothing to ask.
func (g *Gateway) requestAccessSweep() {
	select {
	case g.accessSweep <- struct{}{}:
	default:
	}
}

// Stop gracefully stops the worker
func (w *PeerExpiryWorker) Stop() {
	close(w.stopChan)
	<-w.doneChan
}

// endedAccess is one device whose access has ended.
type endedAccess struct {
	id, interfaceID                       int
	name, publicKey, interfaceName, agent string
	// ownerDisabled: the user was deactivated. That was an administrator's or
	// the directory's decision, so no notification is sent for each device.
	ownerDisabled bool
}

// logNote says in the log why the access has ended.
func (e endedAccess) logNote() string {
	if e.ownerDisabled {
		return "user-deactivated"
	}
	return "expired"
}

// expireWireGuardPeers takes WireGuard peers whose access has ended off their
// interface. Also a peer that is not connected right now: its key would open
// the tunnel again.
func (w *PeerExpiryWorker) expireWireGuardPeers() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	var ended []endedAccess
	rows, err := expiryRepo.ListExpiredWireGuardPeersRows(ctx)
	if err = readRows(rows, err, func() error {
		var p endedAccess
		if err := rows.Scan(&p.id, &p.name, &p.publicKey, &p.interfaceID, &p.interfaceName, &p.agent, &p.ownerDisabled); err != nil {
			return err
		}
		ended = append(ended, p)
		return nil
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query WireGuard peers whose access has ended: %v", err)
		return
	}
	for _, p := range ended {
		if w.gateway.GetAgentByID(p.agent) != nil {
			w.expireWireGuardPeer(expiryRepo, p)
		}
	}
}

// expireWireGuardPeer removes one peer from its site. Only when the site has
// done so is that recorded; otherwise the next sweep tries again. The peer
// itself is kept, so its access can be extended.
func (w *PeerExpiryWorker) expireWireGuardPeer(expiryRepo *repository.PeerExpirySQL, p endedAccess) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// obfuscation_enabled selects the AWG conf dir + tool on the agent
	// (issue #10); without it the agent would clean the wrong config file and
	// report success.
	obfEnabled, err := repository.NewWireGuardSQL(w.gateway.dbManager.GetDB()).IsInterfaceObfuscationEnabled(ctx, p.interfaceID)
	if err == nil {
		_, err = w.gateway.SendCommandAndWait(p.agent, "remove_wireguard_peer", map[string]interface{}{
			"interface":           p.interfaceName,
			"public_key":          p.publicKey,
			"obfuscation_enabled": obfEnabled,
		}, 15*time.Second)
	}
	if err != nil {
		logger.Error("[PeerExpiryWorker] WireGuard peer %d (%s) is still on %s (access ended: %s): %v - the next sweep will retry",
			p.id, p.name, p.interfaceName, p.logNote(), err)
		return
	}
	if err := expiryRepo.MarkWireGuardPeerExpired(ctx, p.id); err != nil {
		logger.Error("[PeerExpiryWorker] WireGuard peer %d was removed from the interface but the database update failed: %v - the next sweep will retry", p.id, err)
		return
	}
	logger.Info("[PeerExpiryWorker] WireGuard peer %d (%s) removed from %s - access ended: %s", p.id, p.name, p.interfaceName, p.logNote())
	w.announceEnded("wireguard", p)
}

// restoreWireGuardPeers puts peers the worker removed back on their interface
// once their access is valid again.
func (w *PeerExpiryWorker) restoreWireGuardPeers() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	db := w.gateway.dbManager.GetDB()
	expiryRepo := repository.NewPeerExpirySQL(db)

	var ids []int
	rows, err := expiryRepo.ListRestorableWireGuardPeersRows(ctx)
	if err = readRows(rows, err, func() error {
		var id int
		err := rows.Scan(&id)
		ids = append(ids, id)
		return err
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query WireGuard peers to restore: %v", err)
		return
	}
	for _, id := range ids {
		t, err := loadWGPeerTunnel(ctx, db, id)
		if err != nil {
			logger.Error("[PeerExpiryWorker] WireGuard peer %d: %v", id, err)
			continue
		}
		// An extended peer may be back already (HandleUpdatePeer).
		if !t.inConfig {
			if w.gateway.GetAgentByID(t.agentID) == nil {
				continue
			}
			if err := w.gateway.applyWGPeerToSite(t, t.allowedIPs, t.keepalive, nil); err != nil {
				logger.Error("[PeerExpiryWorker] WireGuard peer %d (%s) could not be put back on %s: %v - the next sweep will retry", id, t.peerName, t.interfaceName, err)
				continue
			}
			logger.Info("[PeerExpiryWorker] WireGuard peer %d (%s) is back on %s - its access is valid again", id, t.peerName, t.interfaceName)
		}
		if err := expiryRepo.MarkWireGuardPeerRestored(ctx, id); err != nil {
			logger.Error("[PeerExpiryWorker] WireGuard peer %d is back on its interface but the database update failed: %v - the next sweep will retry", id, err)
		}
	}
}

// expireOpenVPNClients makes the sites refuse OpenVPN clients whose access has
// ended, and ends their sessions.
func (w *PeerExpiryWorker) expireOpenVPNClients() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	var ended []endedAccess
	rows, err := expiryRepo.ListExpiredOpenVPNClientsRows(ctx)
	if err = readRows(rows, err, func() error {
		var c endedAccess
		if err := rows.Scan(&c.id, &c.name, &c.interfaceID, &c.interfaceName, &c.agent, &c.ownerDisabled); err != nil {
			return err
		}
		ended = append(ended, c)
		return nil
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query OpenVPN clients whose access has ended: %v", err)
		return
	}

	for _, c := range ended {
		if w.gateway.GetAgentByID(c.agent) == nil {
			continue
		}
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
		cmdErr := w.gateway.triggerExcludedNetworkCCDUpdate(ctx, c.id)
		if cmdErr == nil {
			_, cmdErr = w.gateway.SendCommandAndWait(c.agent, "openvpn_kill_client", map[string]interface{}{
				"interface_name": c.interfaceName,
				"client_name":    c.name,
			}, 15*time.Second)
		}
		if cmdErr != nil {
			logger.Error("[PeerExpiryWorker] REVOCATION FAILED for OpenVPN client %d (%s) on %s: %v — "+
				"the session may still be live and the client is NOT marked disconnected; the next sweep will retry",
				c.id, c.name, c.interfaceName, cmdErr)
			continue
		}

		if err := expiryRepo.MarkOpenVPNClientDisconnected(ctx, c.id); err != nil {
			logger.Error("[PeerExpiryWorker] OpenVPN client %d was revoked on the agent but the database "+
				"update failed: %v — the next sweep will retry the (idempotent) revocation", c.id, err)
			continue
		}
		logger.Info("[PeerExpiryWorker] OpenVPN client %d (%s) is refused on %s - access ended: %s", c.id, c.name, c.interfaceName, c.logNote())
		w.announceEnded("openvpn", c)
	}
}

// restoreOpenVPNClients makes the sites accept refused clients again once
// their access is valid.
func (w *PeerExpiryWorker) restoreOpenVPNClients() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	var refused []endedAccess
	rows, err := expiryRepo.ListRestorableOpenVPNClientsRows(ctx)
	if err = readRows(rows, err, func() error {
		var c endedAccess
		err := rows.Scan(&c.id, &c.agent)
		refused = append(refused, c)
		return err
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query OpenVPN clients to restore: %v", err)
		return
	}
	for _, c := range refused {
		if w.gateway.GetAgentByID(c.agent) == nil {
			continue
		}
		err := w.gateway.triggerExcludedNetworkCCDUpdate(ctx, c.id)
		if err == nil {
			err = expiryRepo.MarkOpenVPNClientRestored(ctx, c.id)
		}
		if err != nil {
			logger.Error("[PeerExpiryWorker] OpenVPN client %d could not be let in again: %v - the next sweep will retry", c.id, err)
			continue
		}
		logger.Info("[PeerExpiryWorker] OpenVPN client %d is accepted again - its access is valid", c.id)
	}
}

// expireIPSecConnections ends the sessions of IPSec clients whose access has
// ended. Once it is valid again, syncIPSecCRLs lets them back in.
func (w *PeerExpiryWorker) expireIPSecConnections() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	expiryRepo := repository.NewPeerExpirySQL(w.gateway.dbManager.GetDB())

	var ended []endedAccess
	rows, err := expiryRepo.ListExpiredIPSecConnectionsRows(ctx)
	if err = readRows(rows, err, func() error {
		var e endedAccess
		err := rows.Scan(&e.id, &e.ownerDisabled)
		ended = append(ended, e)
		return err
	}); err != nil {
		logger.Error("[PeerExpiryWorker] Failed to query expired IPSec connections: %v", err)
		return
	}
	for _, e := range ended {
		s, err := w.gateway.loadIPSecClientSession(ctx, e.id)
		if err != nil {
			logger.Error("[PeerExpiryWorker] Expired IPSec connection %d: %v", e.id, err)
			continue
		}
		if w.gateway.GetAgentByID(s.agentID) == nil {
			continue
		}
		e.name, e.interfaceName = s.name, s.interfaceName
		logger.Info("[PeerExpiryWorker] Ending IPSec connection %d (%s) on %s - access ended: %s", e.id, e.name, e.interfaceName, e.logNote())

		// First the revocation list: it lists clients whose access has ended, so
		// the client cannot connect again once its session has ended. A client
		// without a certificate, or a CA that cannot sign lists, is ended again
		// each time it connects (handleIPSecClientConnected).
		err = w.gateway.publishIPSecCRLs(ctx, s.agentID)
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

		w.announceEnded("ipsec", e)
	}
}

// syncIPSecCRLs brings the sites' IPSec revocation lists up to date.
func (w *PeerExpiryWorker) syncIPSecCRLs() {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	w.gateway.syncIPSecCRLs(ctx)
}

// announceEnded tells the console that a device was taken off, and the
// administrators when its time ran out.
func (w *PeerExpiryWorker) announceEnded(protocol string, e endedAccess) {
	if !e.ownerDisabled {
		w.sendExpiryNotification(protocol, e.id, e.name, e.interfaceName)
	}
	w.broadcastPeerExpired(protocol, e.id, e.name, e.interfaceName)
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
