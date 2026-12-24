package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetRoleModeCombinations returns all valid Role×Mode combinations with metadata
// GET /api/v1/interfaces/role-mode-combinations
func (g *Gateway) HandleGetRoleModeCombinations(w http.ResponseWriter, r *http.Request) {
	combinations := getAllRoleModeCombinations()

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"combinations": combinations,
		"count":        len(combinations),
	})
}

// DetectModeRequest represents request to detect interface mode
type DetectModeRequest struct {
	ListenPort   int  `json:"listen_port"`
	HasEndpoints bool `json:"has_endpoints"`
}

// DetectModeResponse represents response with detected mode
type DetectModeResponse struct {
	Success      bool   `json:"success"`
	DetectedMode string `json:"detected_mode"`
	DisplayName  string `json:"display_name"`
	Description  string `json:"description"`
}

// HandleDetectInterfaceMode detects interface mode based on configuration
// POST /api/v1/interfaces/detect-mode
func (g *Gateway) HandleDetectInterfaceMode(w http.ResponseWriter, r *http.Request) {
	var req DetectModeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	detectedMode := detectInterfaceMode(req.ListenPort, req.HasEndpoints)

	response := DetectModeResponse{
		Success:      true,
		DetectedMode: detectedMode,
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleDetectInterfaceModeByID detects interface mode for existing interface
// POST /api/v1/interfaces/{id}/detect-mode
func (g *Gateway) HandleDetectInterfaceModeByID(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	interfaceID := vars["id"]

	// Get interface from database
	var listenPort sql.NullInt64
	var interfaceName, agentID string

	wgRepo := repository.NewWireGuardSQL(g.dbManager.GetDB())
	err := wgRepo.GetInterfaceRoleModeDetailsRow(r.Context(), interfaceID).
		Scan(&agentID, &interfaceName, &listenPort)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Interface not found", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to query interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interface", nil)
		return
	}

	// Check if interface has peers with endpoints
	var peerCount int
	err = wgRepo.CountPeersWithEndpointRow(r.Context(), interfaceID).Scan(&peerCount)

	if err != nil {
		logger.Error("Failed to count peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to analyze interface peers", nil)
		return
	}

	hasEndpoints := peerCount > 0

	// Detect mode
	port := 0
	if listenPort.Valid {
		port = int(listenPort.Int64)
	}

	detectedMode := detectInterfaceMode(port, hasEndpoints)

	response := DetectModeResponse{
		Success:      true,
		DetectedMode: detectedMode,
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, response)
}

// HandleBackfillRoleMode backfills Role+Mode for existing interfaces (migration endpoint)
// POST /api/v1/interfaces/backfill-role-mode
func (g *Gateway) HandleBackfillRoleMode(w http.ResponseWriter, r *http.Request) {
	// Query all interfaces without Role+Mode
	wgRepo := repository.NewWireGuardSQL(g.dbManager.GetDB())
	rows, err := wgRepo.ListInterfacesMissingRoleModeRows(r.Context())

	if err != nil {
		logger.Error("Failed to query interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces for backfill", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Warning("Failed to close rows: %v", err)
		}
	}()

	updatedCount := 0
	errorCount := 0

	for rows.Next() {
		var interfaceID int
		var interfaceType string
		var listenPort sql.NullInt64

		if err := rows.Scan(&interfaceID, &interfaceType, &listenPort); err != nil {
			logger.Error("Failed to scan interface row: %v", err)
			errorCount++
			continue
		}

		// Determine Role based on legacy InterfaceType
		// IMPORTANT: Skip interfaces that already have overlay roles set
		existingRole, _ := wgRepo.GetInterfaceRoleRaw(r.Context(), interfaceID)

		// Don't overwrite overlay_clients or overlay_providers roles
		if existingRole.Valid && (existingRole.String == "overlay_clients" || existingRole.String == "overlay_providers" || existingRole.String == "overlay") {
			logger.Info("SKIP: Interface %d already has overlay role=%s, not overwriting", interfaceID, existingRole.String)
			continue
		}

		var role string
		switch interfaceType {
		case "server":
			role = "server"
		case "client":
			role = "server" // Legacy clients were typically connecting to servers
		case "routing":
			role = "routing"
		default:
			role = "server" // Default to server role
		}

		// Detect Mode based on ListenPort
		port := 0
		if listenPort.Valid {
			port = int(listenPort.Int64)
		}

		// Count peers with endpoints
		var peerCount int
		err := wgRepo.CountPeersWithEndpointRow(r.Context(), interfaceID).Scan(&peerCount)

		if err != nil {
			logger.Error("Failed to count peers for interface %d: %v", interfaceID, err)
			errorCount++
			continue
		}

		hasEndpoints := peerCount > 0
		mode := detectInterfaceMode(port, hasEndpoints)

		// Update interface with detected Role+Mode
		err = wgRepo.SetInterfaceRoleMode(r.Context(), role, mode, interfaceID)

		if err != nil {
			logger.Error("Failed to update interface %d: %v", interfaceID, err)
			errorCount++
			continue
		}

		updatedCount++
		logger.Info("Backfilled interface %d with role=%s, mode=%s", interfaceID, role, mode)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces for backfill", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":       true,
		"updated_count": updatedCount,
		"error_count":   errorCount,
		"message":       "Role+Mode backfill completed",
	})
}
