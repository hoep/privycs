package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// MANUAL ENTITY SYNC — PROTOCOL DISPATCH
// ============================================================================
//
// The Gap-Analyzer's "Sync -> Clone / Sync -> Parent" apply, for every
// protocol. WireGuard keeps the peer re-home path (executePeerSync)
// unchanged; OpenVPN and IPSec call the twin autosync reconciler's own
// per-entity primitives — syncOpenVPNClientFields and syncIPSecConnectionFields.
// Each of those already reconciles the entity row AND its child tables
// (peer_bypass_networks, peer_routing_rules), so nothing below repeats them: a
// second apply implementation would be a second thing to drift from the
// reconciler. The single addition is IPSec's interface-scoped EAP user set,
// which no connection-level primitive covers (see syncIPSecConnectionPair).

// EntitySyncRequest is the wire contract of POST /api/v1/peers/sync. The id
// field names are kept from the WireGuard-only era (the frontend and any
// older client still send them): for OpenVPN they carry openvpn_clients ids,
// for IPSec ipsec_connections ids.
type EntitySyncRequest struct {
	Protocol     string `json:"protocol,omitempty"`
	BasePeerID   int    `json:"base_peer_id"`
	TargetPeerID int    `json:"target_peer_id"`
}

// normalizeEntitySyncProtocol maps the request's protocol onto the three
// dispatch targets. An empty value means WireGuard: before the dispatch
// existed the endpoint accepted WireGuard peer ids only, so an old client
// that omits the field must keep hitting the identical path.
func normalizeEntitySyncProtocol(p string) string {
	switch strings.ToLower(strings.TrimSpace(p)) {
	case "", "wireguard", "wg", "awg", "amneziawg":
		return "wireguard"
	case "openvpn", "ovpn":
		return "openvpn"
	case "ipsec", "ikev2":
		return "ipsec"
	default:
		return strings.ToLower(strings.TrimSpace(p))
	}
}

// HandleEntitySync — POST /api/v1/peers/sync (admin). Applies the BASE
// entity's definition onto the already-paired TARGET entity of the same
// protocol. The Gap-Analyzer is the preview/diff; this is the apply.
func (g *Gateway) HandleEntitySync(w http.ResponseWriter, r *http.Request) {
	var req EntitySyncRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.BasePeerID == 0 || req.TargetPeerID == 0 || req.BasePeerID == req.TargetPeerID {
		respondWithError(w, http.StatusBadRequest, "base_peer_id and target_peer_id required and must differ", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
	defer cancel()

	protocol := normalizeEntitySyncProtocol(req.Protocol)
	logger.Info("[EntitySync] Sync %s target %d to base %d", protocol, req.TargetPeerID, req.BasePeerID)
	resp := g.executeEntitySync(ctx, protocol, req.BasePeerID, req.TargetPeerID)
	respondWithJSON(w, entitySyncHTTPStatus(resp.Status), resp)
}

// entitySyncHTTPStatus maps a PeerSyncResponse status onto its HTTP code —
// same mapping HandlePeerSync uses, so the frontend's status handling is
// protocol-independent.
func entitySyncHTTPStatus(status string) int {
	switch status {
	case "error":
		return http.StatusInternalServerError
	case "ip_conflict", "unsupported_protocol":
		return http.StatusConflict
	case "deploy_failed":
		return http.StatusBadGateway
	default:
		return http.StatusOK
	}
}

func (g *Gateway) executeEntitySync(ctx context.Context, protocol string, baseID, targetID int) *PeerSyncResponse {
	switch protocol {
	case "wireguard":
		return g.executePeerSync(ctx, PeerSyncRequest{BasePeerID: baseID, TargetPeerID: targetID})
	case "openvpn":
		return g.syncOpenVPNClientPair(ctx, baseID, targetID)
	case "ipsec":
		return g.syncIPSecConnectionPair(ctx, baseID, targetID)
	default:
		return &PeerSyncResponse{Status: "unsupported_protocol",
			Error: fmt.Sprintf("manual sync does not support protocol %q", protocol)}
	}
}

// entitySyncDB resolves the DB handle once per request; the sync primitives
// below take it explicitly (as the reconciler's do).
func (g *Gateway) entitySyncDB() (*sql.DB, *PeerSyncResponse) {
	if g.dbManager == nil {
		return nil, &PeerSyncResponse{Status: "error", Error: "database not available"}
	}
	db := g.dbManager.GetDB()
	if db == nil {
		return nil, &PeerSyncResponse{Status: "error", Error: "database not available"}
	}
	return db, nil
}

// syncOpenVPNClientPair applies the base client's configuration onto the target
// client by running exactly the reconciler's own per-client primitive,
// syncOpenVPNClientFields. That primitive is not "fields only": it covers ALL
// three pieces of per-client state — the openvpn_clients columns (including the
// re-homed static_ip / ccd_config), the bypass/excluded sets in
// peer_bypass_networks (OpenVPNSQL.SyncBypassNetworksToClone) and the
// peer_routing_rules row (OpenVPNSQL.SyncRoutingRuleToClone) — and ORs their
// changed flags into the single value returned here.
//
// So there is nothing to add on top. This function used to call
// SyncBypassNetworksToClone a second time behind a comment claiming the field
// sync "does not touch" it; the second call was a guaranteed no-op (the
// repository EXCEPT-diffs the two sets, which the first call had just made
// identical, so it always reported changed=false) but it was also a second call
// site that could drift away from the reconciler. Removed — the reconciler stays
// the one implementation.
func (g *Gateway) syncOpenVPNClientPair(ctx context.Context, baseClientID, targetClientID int) *PeerSyncResponse {
	db, errResp := g.entitySyncDB()
	if errResp != nil {
		return errResp
	}

	changed, err := g.syncOpenVPNClientFields(ctx, db, baseClientID, targetClientID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Applied: changed,
			Error: fmt.Sprintf("sync openvpn client %d->%d: %v", baseClientID, targetClientID, err)}
	}

	if !changed {
		return &PeerSyncResponse{Status: "already_twin", Applied: false}
	}

	// The CCD update is OpenVPN's incremental command — the per-client
	// push_routes/iroute/bypass state reaches the agent only through it.
	_ = g.triggerExcludedNetworkCCDUpdate(ctx, targetClientID)
	logger.Info("[EntitySync] OpenVPN client %d synced to base %d (columns/bypass/routing-rule)",
		targetClientID, baseClientID)
	return &PeerSyncResponse{Status: "synced", Applied: true}
}

// syncIPSecConnectionPair applies the base connection's configuration onto the
// target connection by running the reconciler's own per-connection primitive,
// syncIPSecConnectionFields, which covers the ipsec_connections columns, the
// bypass/excluded sets (IPSecSQL.SyncBypassNetworksToClone) and the
// peer_routing_rules row (IPSecSQL.SyncConnectionRoutingRuleToClone). None of
// those is repeated here — the reconciler stays the one implementation.
//
// The EAP-user sync below is NOT a repeat of any of them: ipsec_eap_users is
// INTERFACE-scoped and is reconciled by syncIPSecInterfaceFields, which only the
// twin autosync's interface pass runs — this connection-level manual dispatch
// never reaches it. Without the call here a clone with eap_enabled but stale
// ipsec_eap_users authenticates nobody.
//
// It goes through g.syncIPSecEAPUsers — the reconciler's OWN seam — and not
// through repository.SyncEAPUsersToClone, which is the nil-resealer variant.
// That distinction is the whole point: ipsec_eap_users.password_encrypted is an
// ENVELOPE, and the nil-resealer variant copies the source's blob VERBATIM onto
// the clone. The only reader of that column (getIPSecEAPUsers, building the
// ipsec_start_interface payload) opens it with the MASTER key and nothing else,
// so a blob that is agent-key sealed — which is exactly what the cross-agent
// create path leaves on a clone — is handed to swanctl as base64 and every
// EAP-MSCHAPv2 login fails with "credentials invalid", with nothing in the logs.
// It does not fail loudly; it corrupts quietly. syncIPSecEAPUsers recovers the
// plaintext with the tolerant accessor and re-seals it for the reader, refuses
// the write outright when the plaintext cannot be recovered, and repairs a clone
// row already holding an un-openable secret. One resealer, two callers.
func (g *Gateway) syncIPSecConnectionPair(ctx context.Context, baseConnID, targetConnID int) *PeerSyncResponse {
	db, errResp := g.entitySyncDB()
	if errResp != nil {
		return errResp
	}

	baseIfaceID, err := ipsecConnectionInterfaceID(ctx, db, baseConnID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("load ipsec connection %d: %v", baseConnID, err)}
	}
	targetIfaceID, err := ipsecConnectionInterfaceID(ctx, db, targetConnID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Error: fmt.Sprintf("load ipsec connection %d: %v", targetConnID, err)}
	}

	connChanged, err := g.syncIPSecConnectionFields(ctx, db, baseConnID, targetConnID)
	if err != nil {
		return &PeerSyncResponse{Status: "error", Applied: connChanged,
			Error: fmt.Sprintf("sync ipsec connection %d->%d: %v", baseConnID, targetConnID, err)}
	}

	// Same interface on both sides means there is no clone-side EAP user set
	// to reconcile — syncing an interface onto itself would be a no-op write.
	eapChanged := false
	if baseIfaceID != targetIfaceID {
		// allowDelete=false: a manual sync ALIGNS the clone, it does not revoke.
		// Removing a clone-only credential is a destructive act that belongs to the
		// backstop, behind its confirm passes -- see SyncEAPUsersToCloneWithReseal.
		eapChanged, err = g.syncIPSecEAPUsers(ctx, db, baseIfaceID, targetIfaceID, false)
		if err != nil {
			return &PeerSyncResponse{Status: "error", Applied: connChanged,
				Error: fmt.Sprintf("sync ipsec eap users %d->%d: %v", baseIfaceID, targetIfaceID, err)}
		}
	}

	if !connChanged && !eapChanged {
		return &PeerSyncResponse{Status: "already_twin", Applied: false}
	}

	// strongSwan has no incremental command: a connection, bypass or EAP
	// change only reaches it when the target interface's whole swanctl config
	// is regenerated.
	if err := g.deployIPSecInterfaceToAgent(ctx, targetIfaceID); err != nil {
		logger.Warning("[EntitySync] IPSec connection %d synced but interface %d re-deploy failed: %v (DB correct; next reconcile converges)",
			targetConnID, targetIfaceID, err)
		return &PeerSyncResponse{Status: "deploy_failed", Applied: true,
			Error: fmt.Sprintf("DB synced but agent re-deploy failed: %v", err)}
	}

	// The swanctl config on disk is not the whole apply: a connection's
	// bypass/excluded set and its routing policy only become ip rules and
	// fwmarks on the agent through syncIPSecBypassNetworksToAgent, which the
	// reconciler runs for exactly the connections that changed
	// (applyTwinInterfaceChange, twin_autosync.go). Without it a manual sync
	// that moved a bypass network writes the DB, regenerates swanctl and still
	// leaves the agent routing the old way until the next backstop tick.
	// Best-effort, like the reconciler's: it logs its own failures and must not
	// turn a landed DB sync into an error.
	if connChanged {
		g.syncIPSecBypassNetworksToAgent(ctx, targetConnID)
	}

	logger.Info("[EntitySync] IPSec connection %d synced to base %d (connection=%v eap=%v), interface %d re-deployed",
		targetConnID, baseConnID, connChanged, eapChanged, targetIfaceID)
	return &PeerSyncResponse{Status: "synced", Applied: true}
}

func ipsecConnectionInterfaceID(ctx context.Context, db *sql.DB, connID int) (int, error) {
	var ifaceID int
	if err := db.QueryRowContext(ctx,
		`SELECT interface_id FROM ipsec_connections WHERE id = $1`, connID).Scan(&ifaceID); err != nil {
		return 0, err
	}
	return ifaceID, nil
}
