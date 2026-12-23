package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// maxBatchBypassNetworks caps one batch. A split-tunnel set is a human-authored
// list of exceptions, not bulk data; the largest in production is 19. The cap
// exists so a malformed or hostile request cannot turn one call into thousands of
// inserts, not because a legitimate list would approach it.
const maxBatchBypassNetworks = 256

// AddPeerBypassNetworksBatchRequest adds several bypass or excluded networks to one
// peer in a single call.
type AddPeerBypassNetworksBatchRequest struct {
	Networks    []string `json:"networks"`     // CIDR notation, e.g. ["10.0.0.0/8", "192.168.1.0/24"]
	NetworkType string   `json:"network_type"` // "bypass" (default) or "excluded"
}

// HandleAddPeerBypassNetworksBatch stores a peer's bypass or excluded networks and
// pushes them to the agent ONCE.
//
// WHY THIS EXISTS. Creating the AmneziaWG client "Alice iPad Acme Shielded" on
// 2026-09-13 took 28 seconds for a peer row that was written in under one. The
// modal posted its 19 bypass networks one at a time with `for … await`
// (AddExtendedPeerModal.vue), and every one of those requests pushed the peer's
// COMPLETE network set to the agent and blocked on the round trip
// (triggerPeerBypassNetworkUpdate reads GetPeerBypassNetworks, not the one network
// just added). Push 1 carried 1 network, push 19 carried 19: N requests each
// costing O(N) agent work, which is exactly the shape the log showed -- gaps
// growing from under a second to three seconds as the set filled up.
//
// Neither half was wrong on its own. Pushing the whole set is what makes the agent
// state converge, and blocking on it is deliberate (see HandleAddPeerBypassNetwork:
// an operator must not be told routing changed when it did not). The cost was at
// the seam, so the fix is at the seam: take the whole list in one request, store
// it, push once.
//
// The single-network endpoint is unchanged and still the right call for a one-off
// addition from the routing panel.
//
// HONESTY OF THE RESPONSE, in the order things can go wrong:
//   - a malformed CIDR or network_type stores NOTHING and returns 400. The old
//     per-network loop swallowed these (`catch { console.error }`), so a typo
//     vanished from the form and the network was silently never applied. A
//     half-applied split-tunnel set is also the dangerous state: traffic the
//     operator believes is bypassed is not.
//   - a storage failure part-way reports which networks were stored and which were
//     not, and STILL pushes what was stored, so the agent matches the database.
//   - a push the agent does not apply returns 502 with applied=false, exactly as
//     the single-network endpoint does.
func (g *Gateway) HandleAddPeerBypassNetworksBatch(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var req AddPeerBypassNetworksBatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.NetworkType == "" {
		req.NetworkType = "bypass"
	}
	if req.NetworkType != "bypass" && req.NetworkType != "excluded" {
		respondWithError(w, http.StatusBadRequest,
			"invalid network_type: "+req.NetworkType+" (must be 'bypass' or 'excluded')", nil)
		return
	}

	networks, err := validateBatchBypassNetworks(req.Networks)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	// Store everything first, then push once. The push reads the peer's full set
	// from the database, so it must run after the last insert or it would carry an
	// incomplete set and the agent would converge on the wrong state.
	routingManager := NewOverlayClientRoutingManager(g)
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, string(clientType), clientInterfaceID(r.Context(), g.dbManager.GetDB(), clientType, peerID)) {
		return
	}
	stored := make([]string, 0, len(networks))
	failed := make(map[string]string)

	for _, network := range networks {
		if err := routingManager.AddPeerBypassNetwork(r.Context(), clientType, peerID, network, req.NetworkType); err != nil {
			logger.Error("Failed to add peer %s network %s for peer %d: %v",
				req.NetworkType, network, peerID, err)
			failed[network] = err.Error()
			continue
		}
		stored = append(stored, network)
	}

	// Nothing reached the database: there is no state to push and nothing to
	// reconcile, so report the failure instead of a pointless agent round trip.
	if len(stored) == 0 {
		respondWithJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success":      false,
			"applied":      false,
			"message":      "none of the " + req.NetworkType + " networks could be stored",
			"peer_id":      peerID,
			"network_type": req.NetworkType,
			"stored":       stored,
			"failed":       failed,
		})
		return
	}

	applyErr := g.applyPeerNetworkChange(r.Context(), clientType, peerID, req.NetworkType)
	if applyErr != nil {
		logger.Error("Peer %s networks stored for peer %d (%d of %d), but the agent did not apply them: %v",
			req.NetworkType, peerID, len(stored), len(networks), applyErr)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":      false,
			"applied":      false,
			"message":      "The " + req.NetworkType + " networks were SAVED to the database, but the agent did NOT apply them - the client's live routing is unchanged",
			"peer_id":      peerID,
			"network_type": req.NetworkType,
			"stored":       stored,
			"failed":       failed,
			"error":        applyErr.Error(),
		})
		return
	}

	// Stored and applied, but not all of them. Reporting 200 here would be the
	// handler claiming work it did not do for the networks in `failed`.
	if len(failed) > 0 {
		respondWithJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success": false,
			"applied": true,
			"message": fmt.Sprintf("%d of %d %s networks were stored and applied; the rest failed",
				len(stored), len(networks), req.NetworkType),
			"peer_id":      peerID,
			"network_type": req.NetworkType,
			"stored":       stored,
			"failed":       failed,
		})
		return
	}

	logger.Info("Stored and applied %d %s networks for peer %d in one batch",
		len(stored), req.NetworkType, peerID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"applied":      true,
		"message":      fmt.Sprintf("%d %s networks added", len(stored), req.NetworkType),
		"peer_id":      peerID,
		"network_type": req.NetworkType,
		"stored":       stored,
	})
}

// validateBatchBypassNetworks checks every CIDR BEFORE anything is stored and
// removes duplicates within the request, preserving the caller's order.
//
// Validating up front is the point: the single-network path validates inside
// AddPeerBypassNetwork, which for a batch would mean the first bad entry lands
// after earlier ones are already written. Rejecting the whole request keeps the
// stored set equal to the set the operator submitted.
//
// Deduplication is a courtesy, not a correctness fix -- the insert is
// ON CONFLICT DO NOTHING -- but a repeated entry is a round trip that buys nothing.
func validateBatchBypassNetworks(input []string) ([]string, error) {
	if len(input) == 0 {
		return nil, fmt.Errorf("networks is required (a non-empty list of CIDRs)")
	}
	if len(input) > maxBatchBypassNetworks {
		return nil, fmt.Errorf("too many networks: %d (maximum %d per request)",
			len(input), maxBatchBypassNetworks)
	}

	seen := make(map[string]struct{}, len(input))
	networks := make([]string, 0, len(input))

	for i, raw := range input {
		if raw == "" {
			return nil, fmt.Errorf("networks[%d] is empty", i)
		}
		if _, _, err := net.ParseCIDR(raw); err != nil {
			return nil, fmt.Errorf("networks[%d] %q is not valid CIDR notation: %v", i, raw, err)
		}
		if _, dup := seen[raw]; dup {
			continue
		}
		seen[raw] = struct{}{}
		networks = append(networks, raw)
	}

	return networks, nil
}

// ReplacePeerBypassNetworksRequest sets a peer's bypass or excluded networks to
// exactly the list given. An empty list clears them.
type ReplacePeerBypassNetworksRequest struct {
	Networks    []string `json:"networks"`     // the DESIRED set, not a delta
	NetworkType string   `json:"network_type"` // "bypass" (default) or "excluded"
}

// HandleReplacePeerBypassNetworks makes a peer's set of bypass or excluded
// networks equal to the list given, and pushes to the agent ONCE.
//
// WHY A REPLACE AND NOT A BATCH ADD. The edit modals hold a DESIRED SET: the
// operator edits a comma-separated field and saves. They expressed that by
// reading the current set, deleting what disappeared and adding what appeared --
// one HTTP request per difference, and every one of those requests pushed the
// peer's complete set to the agent and waited (the same seam that made creating a
// client with 19 networks take 28 seconds; see HandleAddPeerBypassNetworksBatch).
// Removing three networks and adding two cost five pushes.
//
// Sending the desired set instead collapses that to one request and one push, and
// it is what the form actually means. The diff is computed here, where the current
// set is one query away, instead of in the browser where it cost a round trip to
// fetch and a round trip per difference to apply.
//
// The per-network POST and DELETE endpoints are unchanged and remain correct for
// single edits from the routing panel.
//
// ORDER MATTERS: deletes run before adds. The two sets are disjoint by
// construction, so the order cannot lose a network, but doing it the other way
// round would briefly hold both the old and the new set -- and for "excluded"
// networks that transient state is a client-side route list the agent could pick
// up mid-change.
//
// The push is deliberately NOT skipped when the diff is empty. The database
// agreeing with the request says nothing about the agent, and a reconcile that
// only ever runs when something changed cannot repair a drifted agent.
func (g *Gateway) HandleReplacePeerBypassNetworks(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerID, err := strconv.Atoi(vars["peerId"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid peer ID", nil)
		return
	}

	var req ReplacePeerBypassNetworksRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.NetworkType == "" {
		req.NetworkType = "bypass"
	}
	if req.NetworkType != "bypass" && req.NetworkType != "excluded" {
		respondWithError(w, http.StatusBadRequest,
			"invalid network_type: "+req.NetworkType+" (must be 'bypass' or 'excluded')", nil)
		return
	}

	// An empty list is legitimate here and means "remove them all" -- the operator
	// clearing the field. That is the one difference from the batch-add endpoint,
	// where an empty list is a caller mistake.
	desired, err := validateReplaceBypassNetworks(req.Networks)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	routingManager := NewOverlayClientRoutingManager(g)
	clientType, err := routingManager.requestClientType(r, peerID)
	if err != nil {
		respondClientTypeError(w, peerID, err)
		return
	}
	if !g.enforceNotManagedTwinClone(r.Context(), w, string(clientType), clientInterfaceID(r.Context(), g.dbManager.GetDB(), clientType, peerID)) {
		return
	}

	existing, err := routingManager.GetPeerBypassNetworks(r.Context(), clientType, peerID, req.NetworkType)
	if err != nil {
		// Without the current set there is no diff, and guessing it would mean
		// either re-adding what the operator removed or deleting what they kept.
		logger.Error("Failed to read current %s networks for peer %d: %v", req.NetworkType, peerID, err)
		respondWithError(w, http.StatusInternalServerError,
			"could not read the peer's current "+req.NetworkType+" networks", err)
		return
	}

	toAdd, toRemove := diffBypassNetworks(existing, desired)

	removed, added, failed := g.applyBypassNetworkDiff(
		r.Context(), routingManager, clientType, peerID, req.NetworkType, toRemove, toAdd)

	applyErr := g.applyPeerNetworkChange(r.Context(), clientType, peerID, req.NetworkType)
	if applyErr != nil {
		logger.Error("Peer %s networks updated for peer %d (+%d/-%d), but the agent did not apply them: %v",
			req.NetworkType, peerID, len(added), len(removed), applyErr)
		respondWithJSON(w, http.StatusBadGateway, map[string]interface{}{
			"success":      false,
			"applied":      false,
			"message":      "The " + req.NetworkType + " networks were SAVED to the database, but the agent did NOT apply them - the client's live routing is unchanged",
			"peer_id":      peerID,
			"network_type": req.NetworkType,
			"added":        added,
			"removed":      removed,
			"failed":       failed,
			"error":        applyErr.Error(),
		})
		return
	}

	if len(failed) > 0 {
		respondWithJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"success":      false,
			"applied":      true,
			"message":      "the peer's " + req.NetworkType + " networks were only partially updated",
			"peer_id":      peerID,
			"network_type": req.NetworkType,
			"added":        added,
			"removed":      removed,
			"failed":       failed,
		})
		return
	}

	logger.Info("Replaced %s networks for peer %d in one request: +%d, -%d, %d unchanged",
		req.NetworkType, peerID, len(added), len(removed), len(desired)-len(added))

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"applied":      true,
		"message":      fmt.Sprintf("%d %s networks set", len(desired), req.NetworkType),
		"peer_id":      peerID,
		"network_type": req.NetworkType,
		"networks":     desired,
		"added":        added,
		"removed":      removed,
	})
}

// applyBypassNetworkDiff performs the removals and then the additions, returning
// what actually happened and what did not.
//
// A failure does NOT abort the rest: the caller pushes whatever state the database
// ended up in, so stopping half way would leave the agent matching neither the old
// nor the new set. Every failure is reported instead of swallowed.
func (g *Gateway) applyBypassNetworkDiff(
	ctx context.Context,
	routingManager *OverlayClientRoutingManager,
	clientType ClientType,
	peerID int,
	networkType string,
	toRemove, toAdd []string,
) (removed, added []string, failed map[string]string) {
	removed = make([]string, 0, len(toRemove))
	added = make([]string, 0, len(toAdd))
	failed = make(map[string]string)

	for _, network := range toRemove {
		if err := routingManager.DeletePeerBypassNetwork(ctx, clientType, peerID, network, networkType); err != nil {
			logger.Error("Failed to remove %s network %s from peer %d: %v", networkType, network, peerID, err)
			failed[network] = "remove: " + err.Error()
			continue
		}
		removed = append(removed, network)
	}

	for _, network := range toAdd {
		if err := routingManager.AddPeerBypassNetwork(ctx, clientType, peerID, network, networkType); err != nil {
			logger.Error("Failed to add %s network %s to peer %d: %v", networkType, network, peerID, err)
			failed[network] = "add: " + err.Error()
			continue
		}
		added = append(added, network)
	}

	return removed, added, failed
}

// diffBypassNetworks returns what must be added and what must be removed to turn
// the existing set into the desired one. Both results preserve input order so the
// response and the logs read in the order the operator sees.
func diffBypassNetworks(existing []PeerBypassNetworkEntry, desired []string) (toAdd, toRemove []string) {
	current := make(map[string]struct{}, len(existing))
	for _, entry := range existing {
		current[entry.Network] = struct{}{}
	}

	wanted := make(map[string]struct{}, len(desired))
	for _, network := range desired {
		wanted[network] = struct{}{}
	}

	toAdd = make([]string, 0)
	for _, network := range desired {
		if _, have := current[network]; !have {
			toAdd = append(toAdd, network)
		}
	}

	toRemove = make([]string, 0)
	for _, entry := range existing {
		if _, keep := wanted[entry.Network]; !keep {
			toRemove = append(toRemove, entry.Network)
		}
	}

	return toAdd, toRemove
}

// validateReplaceBypassNetworks is validateBatchBypassNetworks with an empty list
// allowed, because clearing a peer's networks is a legitimate edit.
func validateReplaceBypassNetworks(input []string) ([]string, error) {
	if len(input) == 0 {
		return []string{}, nil
	}
	return validateBatchBypassNetworks(input)
}
