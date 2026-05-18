package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DIGITAL-TWIN LIFECYCLE API: unlink + autosync toggle
// ============================================================================
//
// Both are keyed by (protocol, clone_interface_id) because that pair is the
// UNIQUE identity of a twin and is exactly what the UI has from a twin chip
// (its own id when it is the clone, or twin_counterpart_id when it is the
// single source).
//
//   POST /api/v1/interfaces/twin/unlink    {protocol, clone_interface_id}
//   POST /api/v1/interfaces/twin/autosync  {protocol, clone_interface_id, autosync}
//
// Unlink is release-only: it deletes the interface_twins row. The clone
// interface and all its peers/clients/connections stay intact; because the
// clone-lock guard and the autosync dispatch both read this table live,
// removing the row instantly makes the clone writable again and stops sync.

type twinCloneRefRequest struct {
	Protocol         string `json:"protocol"`
	CloneInterfaceID int    `json:"clone_interface_id"`
	Autosync         bool   `json:"autosync"` // used by the autosync endpoint only
}

func (req twinCloneRefRequest) normalizedProtocol() string {
	if req.Protocol == "" {
		return "wireguard"
	}
	return req.Protocol
}

// HandleGetInterfaceTwinStatus reports whether a clone interface is part
// of a twin, and its autosync state, so a UI that lacks the unified
// payload's twin fields (e.g. the Gap Analyzer) can render the right
// controls. GET /api/v1/interfaces/twin/status?protocol=&clone_interface_id=
func (g *Gateway) HandleGetInterfaceTwinStatus(w http.ResponseWriter, r *http.Request) {
	protocol := r.URL.Query().Get("protocol")
	if protocol == "" {
		protocol = "wireguard"
	}
	cloneID, _ := strconv.Atoi(r.URL.Query().Get("clone_interface_id"))
	if cloneID == 0 {
		respondWithError(w, http.StatusBadRequest, "clone_interface_id required", nil)
		return
	}
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	twin, err := getTwinByClone(r.Context(), g.dbManager.GetDB(), protocol, cloneID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to look up twin: "+err.Error(), nil)
		return
	}
	resp := map[string]interface{}{"success": true, "linked": false}
	if twin != nil {
		resp["linked"] = true
		resp["twin_id"] = twin.ID
		resp["autosync"] = twin.Autosync
		resp["source_interface_id"] = twin.SourceInterfaceID
		resp["protocol"] = twin.Protocol
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// HandleUnlinkInterfaceTwin removes the twin relationship (release-only).
func (g *Gateway) HandleUnlinkInterfaceTwin(w http.ResponseWriter, r *http.Request) {
	var req twinCloneRefRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.CloneInterfaceID == 0 {
		respondWithError(w, http.StatusBadRequest, "clone_interface_id required", nil)
		return
	}
	protocol := req.normalizedProtocol()
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "protocol must be wireguard, openvpn or ipsec", nil)
		return
	}
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	db := g.dbManager.GetDB()

	twin, err := getTwinByClone(r.Context(), db, protocol, req.CloneInterfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to look up twin: "+err.Error(), nil)
		return
	}
	if twin == nil {
		respondWithError(w, http.StatusNotFound, "no twin link for this clone interface", nil)
		return
	}
	if err := deleteTwinLink(r.Context(), db, twin.ID); err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to unlink twin: "+err.Error(), nil)
		return
	}
	logger.Info("[Twin] unlinked twin=%d (%s) source=%d clone=%d — clone released, entities kept",
		twin.ID, protocol, twin.SourceInterfaceID, twin.CloneInterfaceID)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "twin unlinked; clone interface released and left intact",
	})
}

// HandleSetInterfaceTwinAutosync flips autosync on an existing twin.
func (g *Gateway) HandleSetInterfaceTwinAutosync(w http.ResponseWriter, r *http.Request) {
	var req twinCloneRefRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}
	if req.CloneInterfaceID == 0 {
		respondWithError(w, http.StatusBadRequest, "clone_interface_id required", nil)
		return
	}
	protocol := req.normalizedProtocol()
	if protocol != "wireguard" && protocol != "openvpn" && protocol != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "protocol must be wireguard, openvpn or ipsec", nil)
		return
	}
	if g.dbManager == nil || g.dbManager.GetDB() == nil {
		respondWithError(w, http.StatusInternalServerError, "Database not available", nil)
		return
	}
	db := g.dbManager.GetDB()

	twin, err := getTwinByClone(r.Context(), db, protocol, req.CloneInterfaceID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to look up twin: "+err.Error(), nil)
		return
	}
	if twin == nil {
		respondWithError(w, http.StatusNotFound, "no twin link for this clone interface", nil)
		return
	}
	if err := setTwinAutosync(r.Context(), db, twin.ID, req.Autosync); err != nil {
		respondWithError(w, http.StatusInternalServerError, "failed to set autosync: "+err.Error(), nil)
		return
	}
	logger.Info("[Twin] twin=%d (%s) autosync set to %v", twin.ID, protocol, req.Autosync)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"autosync": req.Autosync,
	})
}
