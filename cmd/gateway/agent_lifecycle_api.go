package main

import (
	"context"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT LIFECYCLE: DECOMMISSION + DELETE (admin only)
// ============================================================================
//
// Two-step retirement, by design (see the agent admin UI):
//
//   1. Decommission -- graceful: the gateway stops managing the agent
//      (managed_by_gateway=false) and marks it status='decommissioned'. The
//      record and its configuration are preserved, so the action is reversible
//      and the operator can still inspect or delete the agent afterwards.
//
//   2. Delete -- permanent: removes the agent_configurations row. It REFUSES
//      (409) while the agent still owns VPN interfaces, so a delete can never
//      orphan live VPN config -- those interfaces must be removed first via the
//      interface UI. On success, ON DELETE CASCADE removes the agent's config
//      modules, credentials, crowdsec settings, compliance violations, and
//      suricata rows; a live websocket connection is closed and dropped from
//      the registry.

// agentInterfaceCounts reports how many VPN interfaces of each protocol an
// agent still owns. A non-zero total blocks deletion.
type agentInterfaceCounts struct {
	WireGuard int `json:"wireguard"`
	OpenVPN   int `json:"openvpn"`
	IPSec     int `json:"ipsec"`
}

func (c agentInterfaceCounts) total() int { return c.WireGuard + c.OpenVPN + c.IPSec }

// countAgentInterfaces returns the per-protocol interface count an agent owns.
func (g *Gateway) countAgentInterfaces(ctx context.Context, agentID string) (agentInterfaceCounts, error) {
	db := g.dbManager.GetDB()
	var c agentInterfaceCounts
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM wireguard_interfaces WHERE agent_id = $1`, agentID).Scan(&c.WireGuard); err != nil {
		return c, err
	}
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM openvpn_interfaces WHERE agent_id = $1`, agentID).Scan(&c.OpenVPN); err != nil {
		return c, err
	}
	if err := db.QueryRowContext(ctx,
		`SELECT count(*) FROM ipsec_interfaces WHERE agent_id = $1`, agentID).Scan(&c.IPSec); err != nil {
		return c, err
	}
	return c, nil
}

// handleDecommissionAgent gracefully retires an agent.
// POST /api/v1/admin/agents/{agent_id}/decommission
func (g *Gateway) handleDecommissionAgent(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	db := g.dbManager.GetDB()
	res, err := db.ExecContext(r.Context(),
		`UPDATE agent_configurations
		    SET status = 'decommissioned', managed_by_gateway = false, updated_at = now()
		  WHERE agent_id = $1`, agentID)
	if err != nil {
		logger.Error("Failed to decommission agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to decommission agent", nil)
		return
	}
	if n, _ := res.RowsAffected(); n == 0 {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	// Surface the interface count so the UI can tell the operator what still
	// needs removing before a delete will be allowed.
	counts, err := g.countAgentInterfaces(r.Context(), agentID)
	if err != nil {
		logger.Warning("Decommissioned agent %s but failed to count its interfaces: %v", agentID, err)
	}
	logger.Info("Agent %s decommissioned (still owns %d interfaces)", agentID, counts.total())

	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":              true,
		"agent_id":             agentID,
		"status":               "decommissioned",
		"remaining_interfaces": counts,
	})
}

// handleDeleteAgent permanently removes an agent record.
// DELETE /api/v1/admin/agents/{agent_id}
func (g *Gateway) handleDeleteAgent(w http.ResponseWriter, r *http.Request) {
	agentID := mux.Vars(r)["agent_id"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	db := g.dbManager.GetDB()

	// Existence check first, so a missing agent yields 404 (not a silent no-op).
	var exists bool
	if err := db.QueryRowContext(r.Context(),
		`SELECT EXISTS(SELECT 1 FROM agent_configurations WHERE agent_id = $1)`, agentID).Scan(&exists); err != nil {
		logger.Error("Failed to verify agent %s before delete: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify agent", nil)
		return
	}
	if !exists {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	// Guard: refuse while the agent still owns VPN interfaces, so deletion can
	// never orphan live config. The operator removes interfaces first.
	counts, err := g.countAgentInterfaces(r.Context(), agentID)
	if err != nil {
		logger.Error("Failed to count interfaces for agent %s before delete: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check agent interfaces", nil)
		return
	}
	if counts.total() > 0 {
		respondWithJSON(w, http.StatusConflict, map[string]interface{}{
			"success":              false,
			"error":                "agent still owns VPN interfaces; remove them before deleting",
			"remaining_interfaces": counts,
		})
		return
	}

	// Drop the live websocket connection if the agent is currently connected.
	g.agentsMutex.Lock()
	if conn, ok := g.agents[agentID]; ok {
		conn.Close()
		delete(g.agents, agentID)
	}
	g.agentsMutex.Unlock()

	// Delete the record. ON DELETE CASCADE removes the dependent rows
	// (agent_config_modules, agent_credentials, crowdsec_settings,
	// compliance_violations, suricata_*).
	if _, err := db.ExecContext(r.Context(),
		`DELETE FROM agent_configurations WHERE agent_id = $1`, agentID); err != nil {
		logger.Error("Failed to delete agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete agent", nil)
		return
	}

	logger.Info("Agent %s deleted (cascade removed dependent rows)", agentID)
	respondWithJSON(w, http.StatusOK, map[string]interface{}{
		"success":  true,
		"agent_id": agentID,
		"deleted":  true,
	})
}
