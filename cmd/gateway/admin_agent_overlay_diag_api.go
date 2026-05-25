package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetAgentOverlayInventory issues a read-only
// list_overlay_client_routing command to the agent and pretty-prints the
// reply. Used as an SSH-less ground-truth check for the overlay-routing
// engine: from a dev box that cannot reach the agent host directly, we
// still see the actual `ip rule` / `ip route` state the agent has applied.
//
// GET /api/v1/admin/agents/{agent_id}/overlay-inventory
//
// Pure observability — sends no modifying command. Safe to call at any
// time; the agent-side handler runs in well under a second.
func (g *Gateway) HandleGetAgentOverlayInventory(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id required", nil)
		return
	}

	raw, err := g.SendCommandAndWait(agentID, "list_overlay_client_routing",
		map[string]interface{}{}, 20*time.Second)
	if err != nil {
		logger.Warning("[overlay-inventory] agent=%s WS query failed: %v", agentID, err)
		respondWithError(w, http.StatusBadGateway,
			"agent did not respond to list_overlay_client_routing: "+err.Error(), nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success":   true,
		"agent_id":  agentID,
		"inventory": raw,
	}); err != nil {
		logger.Error("[overlay-inventory] encode failed: %v", err)
	}
}
