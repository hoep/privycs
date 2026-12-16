package main

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// A peer.add that timed out has an unknown outcome: on a slow or broken link
// the site may have added the peer or never received the command. Before
// 0.9.5.216 nothing settled it: the row stayed, and when the command had been
// lost the console showed a peer the site did not have (seen with a 40 s
// outage during an add). The gateway now sends the add again, built from the
// peer's row, which is safe because the agent's peer.add replaces a section
// with the same key instead of adding a second one (from 0.9.5.216).
//
// The repeat is fenced: only while the row still exists, is not being
// deleted and belongs to the same site, and only to sites that have the
// idempotent add. Built from the row, not from the stored command, so no
// preshared key is kept outside the encrypted peer row.

// peerAddIdempotentSince is the first agent version whose peer.add replaces an
// existing section for the same key.
const peerAddIdempotentSince = "0.9.5.216"

// peerReapplyMaxAttempts bounds the repeats per peer within one gateway run.
const peerReapplyMaxAttempts = 3

// peerReapplyDelay lets a late acknowledgment or the next site report arrive
// before the add is repeated.
var peerReapplyDelay = 20 * time.Second

var peerReapplyAttempts sync.Map // peer id -> attempts so far

// handleTrackedCommandTimeout is the command tracker's timeout hook.
func (g *Gateway) handleTrackedCommandTimeout(cmd *Command) {
	if cmd == nil || cmd.CommandType != CommandTypePeerAdd {
		return
	}
	go g.reapplyTimedOutPeerAdd(cmd.AgentID, cmd.Metadata)
}

type peerReapplyRow struct {
	agentID    string
	payload    AddPeerWebSocketPayload
	psk        string
	pending    bool
	obfuscated bool
}

// errPeerGone means the peer row no longer exists.
var errPeerGone = errors.New("peer no longer exists")

func (g *Gateway) reapplyTimedOutPeerAdd(agentID string, metadata map[string]interface{}) {
	peerID, ok := metadataPeerID(metadata)
	if !ok {
		return
	}
	n, _ := peerReapplyAttempts.LoadOrStore(peerID, 0)
	if n.(int) >= peerReapplyMaxAttempts {
		logger.Warning("peer.add for peer %d timed out %d times; not repeated again, the peer may be missing on %s", peerID, n.(int), agentID)
		return
	}
	peerReapplyAttempts.Store(peerID, n.(int)+1)

	time.Sleep(peerReapplyDelay)

	agent := g.GetAgentByID(agentID)
	if agent == nil {
		logger.Info("peer %d: peer.add timed out and %s is not connected; not repeated", peerID, agentID)
		return
	}
	if compareVersion(agent.Version, peerAddIdempotentSince) < 0 {
		logger.Warning("peer %d: peer.add to %s timed out; the site runs %s, which cannot take a repeated add safely, so the peer may be missing there until it is updated",
			peerID, agentID, agent.Version)
		return
	}
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	row, err := loadPeerReapplyRow(ctx, g.dbManager.GetDB(), peerID)
	if err != nil {
		logger.Info("peer %d: peer.add timed out, not repeated: %v", peerID, err)
		return
	}
	if !peerReapplyAllowed(row, agentID) {
		logger.Info("peer %d: peer.add timed out, not repeated: the peer is being deleted or moved", peerID)
		return
	}
	row.payload.PresharedKey = g.decryptKeyMaterial(agentID, row.psk)
	row.payload.ObfuscationEnabled = row.obfuscated

	if err := g.sendAddPeerCommand(ctx, agentID, peerID, row.payload); err != nil {
		logger.Warning("peer %d: repeating the timed-out peer.add failed: %v", peerID, err)
		return
	}
	logger.Info("peer %d: repeated the timed-out peer.add to %s", peerID, agentID)
}

// peerReapplyAllowed is the fence: the row still wants the peer on this site.
func peerReapplyAllowed(row *peerReapplyRow, agentID string) bool {
	return row != nil && !row.pending && row.agentID == agentID
}

func loadPeerReapplyRow(ctx context.Context, db *sql.DB, peerID int) (*peerReapplyRow, error) {
	var r peerReapplyRow
	var allowed string
	err := db.QueryRowContext(ctx, `
		SELECT i.agent_id, i.interface_name, COALESCE(i.obfuscation_enabled, false),
		       p.public_key, p.allowed_ips, COALESCE(p.endpoint, ''),
		       COALESCE(p.persistent_keepalive, 0), COALESCE(p.preshared_key_encrypted, ''),
		       COALESCE(p.wg_interface_ip, ''), COALESCE(p.pending_deletion, false)
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON i.id = p.interface_id
		WHERE p.id = $1`, peerID).Scan(
		&r.agentID, &r.payload.InterfaceName, &r.obfuscated,
		&r.payload.PublicKey, &allowed, &r.payload.Endpoint,
		&r.payload.PersistentKeepalive, &r.psk,
		&r.payload.WgInterfaceIP, &r.pending)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errPeerGone
	}
	if err != nil {
		return nil, err
	}
	for _, a := range strings.Split(allowed, ",") {
		if a = strings.TrimSpace(a); a != "" {
			r.payload.AllowedIPs = append(r.payload.AllowedIPs, a)
		}
	}
	if r.payload.WgInterfaceIP == "" {
		r.payload.WgInterfaceIP = tunnelAddressFromAllowedIPs(r.payload.AllowedIPs)
	}
	return &r, nil
}

// tunnelAddressFromAllowedIPs returns the peer's tunnel address for the
// agent's wg_interface_ip field. Peer rows leave the wg_interface_ip column
// empty; the address is the host entries (/32, /128) of allowed_ips, which is
// what the create request sent. The agent rejects a peer.add without it, so
// the first repeat of a timed-out add was refused with "wg_interface_ip is
// required". Falls back to the first entry for a peer without a host entry.
func tunnelAddressFromAllowedIPs(allowed []string) string {
	var hosts []string
	for _, a := range allowed {
		if strings.HasSuffix(a, "/32") || strings.HasSuffix(a, "/128") {
			hosts = append(hosts, a)
		}
	}
	if len(hosts) == 0 && len(allowed) > 0 {
		hosts = allowed[:1]
	}
	return strings.Join(hosts, ",")
}
