package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"
)

// MTU is a per-host property: twin autosync deliberately does not copy it
// (each agent has its own path MTU), and the interface PUT rejects managed
// clones. This endpoint is the one place that changes a WireGuard clone's MTU.
// It writes the value and redeploys the clone in the same request through the
// path twin autosync uses, so the agent config sync cannot revert the DB value
// in between. If the deploy fails, the previous MTU is written back.

type twinMTURequest struct {
	CloneInterfaceID int `json:"clone_interface_id"`
	MTU              int `json:"mtu"`
}

// HandleSetInterfaceTwinMTU handles POST /api/v1/interfaces/twin/mtu.
func (g *Gateway) HandleSetInterfaceTwinMTU(w http.ResponseWriter, r *http.Request) {
	var req twinMTURequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.CloneInterfaceID <= 0 {
		respondWithError(w, http.StatusBadRequest, "clone_interface_id is required", nil)
		return
	}
	if req.MTU < 1280 || req.MTU > 1500 {
		respondWithError(w, http.StatusBadRequest, "MTU must be between 1280 and 1500", nil)
		return
	}

	db := g.dbManager.GetDB()
	var cloneAgentID string
	var oldMTU int
	err := db.QueryRowContext(r.Context(), `
		SELECT wi.agent_id, COALESCE(wi.mtu, 1420)
		FROM interface_twins t
		JOIN wireguard_interfaces wi ON wi.id = t.clone_interface_id
		WHERE t.protocol = 'wireguard' AND t.clone_interface_id = $1`, req.CloneInterfaceID).Scan(&cloneAgentID, &oldMTU)
	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "No WireGuard twin clone with this interface id", nil)
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to read the twin clone", nil)
		return
	}

	if _, err := db.ExecContext(r.Context(),
		`UPDATE wireguard_interfaces SET mtu = $1, updated_at = NOW() WHERE id = $2`, req.MTU, req.CloneInterfaceID); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to store the MTU", nil)
		return
	}

	if deployErr := NewMigrationService(g).DeployWireguardToAgent(r.Context(), db, cloneAgentID, cloneAgentID, req.CloneInterfaceID); deployErr != nil {
		if _, rbErr := db.ExecContext(r.Context(),
			`UPDATE wireguard_interfaces SET mtu = $1, updated_at = NOW() WHERE id = $2`, oldMTU, req.CloneInterfaceID); rbErr != nil {
			logger.Error("[TwinMTU] clone %d: deploy failed and MTU rollback failed: %v", req.CloneInterfaceID, rbErr)
		}
		logger.Error("[TwinMTU] clone %d: deploy of MTU %d failed: %v", req.CloneInterfaceID, req.MTU, deployErr)
		respondWithError(w, http.StatusInternalServerError, fmt.Sprintf("redeploy failed, MTU left at %d: %v", oldMTU, deployErr), nil)
		return
	}

	logger.Info("[TwinMTU] clone %d on %s: MTU %d -> %d deployed", req.CloneInterfaceID, cloneAgentID, oldMTU, req.MTU)
	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"message":  fmt.Sprintf("MTU %d deployed", req.MTU),
		"old_mtu":  oldMTU,
		"new_mtu":  req.MTU,
		"agent_id": cloneAgentID,
	})
}
