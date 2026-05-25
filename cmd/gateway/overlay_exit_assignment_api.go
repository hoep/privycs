package main

import (
	"database/sql"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// Overlay Provider Interface Exit Assignment API
// ============================================================================
// This API manages the m:n relationship between Provider Interfaces and Exits.
// Allows assigning the same exit to multiple provider interfaces with different
// priorities/weights for flexible routing configurations.

// ExitAssignmentResponse represents an exit assignment for API response
type ExitAssignmentResponse struct {
	ID               int       `json:"id"`
	InterfaceID      int       `json:"interface_id"`
	InterfaceVPNType string    `json:"interface_vpn_type"`
	InterfaceName    string    `json:"interface_name,omitempty"`
	AgentID          string    `json:"agent_id,omitempty"`
	ExitID           string    `json:"exit_id"`
	ExitVPNType      string    `json:"exit_vpn_type"`
	ExitName         string    `json:"exit_name,omitempty"`
	CountryCode      string    `json:"country_code,omitempty"`
	Endpoint         string    `json:"endpoint,omitempty"`
	HealthStatus     string    `json:"health_status,omitempty"`
	LatencyMs        *int      `json:"latency_ms,omitempty"`
	Priority         int       `json:"priority"`
	Weight           int       `json:"weight"`
	Enabled          bool      `json:"enabled"`
	Notes            string    `json:"notes,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ExitAssignmentCreateRequest represents a request to assign an exit
type ExitAssignmentCreateRequest struct {
	InterfaceID      int    `json:"interface_id"`
	InterfaceVPNType string `json:"interface_vpn_type"`
	ExitID           string `json:"exit_id"`
	ExitVPNType      string `json:"exit_vpn_type"`
	Priority         int    `json:"priority,omitempty"`
	Weight           int    `json:"weight,omitempty"`
	Enabled          *bool  `json:"enabled,omitempty"`
	Notes            string `json:"notes,omitempty"`
}

// ExitAssignmentUpdateRequest represents a request to update an assignment
type ExitAssignmentUpdateRequest struct {
	Priority int    `json:"priority,omitempty"`
	Weight   int    `json:"weight,omitempty"`
	Enabled  *bool  `json:"enabled,omitempty"`
	Notes    string `json:"notes,omitempty"`
}

// HandleGetExitAssignments returns all exit assignments for a provider interface
// GET /api/v1/overlay/interface-exits?interface_id=X&interface_vpn_type=wireguard|openvpn|ipsec
//
// IPSec was previously rejected at the validation gate, breaking the
// Manage-Pool UI for any IPSec overlay_clients interface (the UI tried
// to load assignments and got a 400). The exit-side has been
// dual-protocol since launch; the interface-side now matches.
func (g *Gateway) HandleGetExitAssignments(w http.ResponseWriter, r *http.Request) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	interfaceVPNType := r.URL.Query().Get("interface_vpn_type")
	onlyEnabled := r.URL.Query().Get("enabled_only") == "true"
	onlyHealthy := r.URL.Query().Get("healthy_only") == "true"

	if interfaceIDStr == "" || interfaceVPNType == "" {
		respondWithError(w, http.StatusBadRequest, "interface_id and interface_vpn_type are required", nil)
		return
	}

	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface_id", nil)
		return
	}

	if interfaceVPNType != "wireguard" && interfaceVPNType != "openvpn" && interfaceVPNType != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "interface_vpn_type must be 'wireguard', 'openvpn' or 'ipsec'", nil)
		return
	}

	// Query exit assignments
	// NOTE: WireGuard exits are stored as wireguard_peers on interfaces with interface_role='overlay_providers'
	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), `
		SELECT
			a.id, a.interface_id, a.interface_vpn_type, a.exit_id, a.exit_vpn_type,
			a.priority, a.weight, a.enabled, a.notes, a.created_at, a.updated_at,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.interface_name
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.interface_name
				WHEN a.interface_vpn_type = 'ipsec' THEN ii.interface_name
			END AS interface_name,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.agent_id
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.agent_id
				WHEN a.interface_vpn_type = 'ipsec' THEN ii.agent_id
			END AS agent_id,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.peer_name
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.exit_name
			END AS exit_name,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN COALESCE(wp.provider_country_code, wp.country_code)
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.country_code
			END AS country_code,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.endpoint
				WHEN a.exit_vpn_type = 'openvpn' THEN CONCAT(oe.server_hostname, ':', oe.port)
			END AS endpoint,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.health_status
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.health_status
			END AS health_status,
			CASE
				WHEN a.exit_vpn_type = 'wireguard' THEN wp.latency_ms
				WHEN a.exit_vpn_type = 'openvpn' THEN oe.latency_ms
			END AS latency_ms
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
		LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
		LEFT JOIN ipsec_interfaces ii ON a.interface_vpn_type = 'ipsec' AND a.interface_id = ii.id
		LEFT JOIN wireguard_peers wp ON a.exit_vpn_type = 'wireguard' AND a.exit_id = wp.id::VARCHAR(36)
		LEFT JOIN openvpn_overlay_exits oe ON a.exit_vpn_type = 'openvpn' AND a.exit_id = oe.id::VARCHAR(36)
		WHERE a.interface_id = $1 AND a.interface_vpn_type = $2
		  AND ($3 = false OR a.enabled = true)
		  AND ($4 = false OR (
		      (a.exit_vpn_type = 'wireguard' AND wp.health_status = 'healthy') OR
		      (a.exit_vpn_type = 'openvpn' AND oe.health_status = 'healthy')
		  ))
		ORDER BY a.priority ASC, a.weight DESC
	`, interfaceID, interfaceVPNType, onlyEnabled, onlyHealthy)

	if err != nil {
		logger.Error("Failed to get exit assignments: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve exit assignments", nil)
		return
	}
	defer rows.Close()

	assignments := make([]ExitAssignmentResponse, 0)
	for rows.Next() {
		var a ExitAssignmentResponse
		var notes, interfaceName, agentID, exitName, countryCode, endpoint, healthStatus sql.NullString
		var latencyMs sql.NullInt64

		err := rows.Scan(
			&a.ID, &a.InterfaceID, &a.InterfaceVPNType, &a.ExitID, &a.ExitVPNType,
			&a.Priority, &a.Weight, &a.Enabled, &notes, &a.CreatedAt, &a.UpdatedAt,
			&interfaceName, &agentID, &exitName, &countryCode, &endpoint, &healthStatus, &latencyMs,
		)
		if err != nil {
			logger.Error("Failed to scan assignment row: %v", err)
			continue
		}

		if notes.Valid {
			a.Notes = notes.String
		}
		if interfaceName.Valid {
			a.InterfaceName = interfaceName.String
		}
		if agentID.Valid {
			a.AgentID = agentID.String
		}
		if exitName.Valid {
			a.ExitName = exitName.String
		}
		if countryCode.Valid {
			a.CountryCode = countryCode.String
		}
		if endpoint.Valid {
			a.Endpoint = endpoint.String
		}
		if healthStatus.Valid {
			a.HealthStatus = healthStatus.String
		}
		if latencyMs.Valid {
			lat := int(latencyMs.Int64)
			a.LatencyMs = &lat
		}

		assignments = append(assignments, a)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"assignments": assignments,
		"total":       len(assignments),
	})
}

// HandleCreateExitAssignment assigns an exit to a provider interface
// POST /api/v1/overlay/interface-exits
func (g *Gateway) HandleCreateExitAssignment(w http.ResponseWriter, r *http.Request) {
	var req ExitAssignmentCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Validate required fields
	if req.InterfaceID <= 0 || req.InterfaceVPNType == "" || req.ExitID == "" || req.ExitVPNType == "" {
		respondWithError(w, http.StatusBadRequest, "interface_id, interface_vpn_type, exit_id, and exit_vpn_type are required", nil)
		return
	}

	if req.InterfaceVPNType != "wireguard" && req.InterfaceVPNType != "openvpn" && req.InterfaceVPNType != "ipsec" {
		respondWithError(w, http.StatusBadRequest, "interface_vpn_type must be 'wireguard', 'openvpn' or 'ipsec'", nil)
		return
	}

	if req.ExitVPNType != "wireguard" && req.ExitVPNType != "openvpn" {
		respondWithError(w, http.StatusBadRequest, "exit_vpn_type must be 'wireguard' or 'openvpn'", nil)
		return
	}

	// Set defaults
	if req.Priority == 0 {
		req.Priority = 100
	}
	if req.Weight == 0 {
		req.Weight = 100
	}
	enabled := true
	if req.Enabled != nil {
		enabled = *req.Enabled
	}

	// Verify interface exists (both overlay_providers and overlay_clients can have exits assigned)
	var interfaceExists bool
	if req.InterfaceVPNType == "wireguard" {
		err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM wireguard_interfaces WHERE id = $1 AND interface_role IN ('overlay_providers', 'overlay_clients'))
		`, req.InterfaceID).Scan(&interfaceExists)
		if err != nil || !interfaceExists {
			respondWithError(w, http.StatusNotFound, "WireGuard overlay interface not found", nil)
			return
		}
	} else {
		err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM openvpn_interfaces WHERE id = $1 AND interface_role IN ('overlay_providers', 'overlay_clients'))
		`, req.InterfaceID).Scan(&interfaceExists)
		if err != nil || !interfaceExists {
			respondWithError(w, http.StatusNotFound, "OpenVPN overlay interface not found", nil)
			return
		}
	}

	// Verify exit exists
	// NOTE: WireGuard exits are wireguard_peers on interfaces with interface_role='overlay_providers'
	var exitExists bool
	if req.ExitVPNType == "wireguard" {
		err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT EXISTS(
				SELECT 1 FROM wireguard_peers p
				JOIN wireguard_interfaces i ON p.interface_id = i.id
				WHERE p.id::VARCHAR(36) = $1
				  AND i.interface_role = 'overlay_providers'
			)
		`, req.ExitID).Scan(&exitExists)
		if err != nil || !exitExists {
			respondWithError(w, http.StatusNotFound, "WireGuard exit (wireguard_peer on overlay_providers interface) not found", nil)
			return
		}
	} else {
		err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
			SELECT EXISTS(SELECT 1 FROM openvpn_overlay_exits WHERE id::VARCHAR(36) = $1)
		`, req.ExitID).Scan(&exitExists)
		if err != nil || !exitExists {
			respondWithError(w, http.StatusNotFound, "OpenVPN exit (openvpn_overlay_exits) not found", nil)
			return
		}
	}

	// Get user email for created_by
	var createdBy *string
	if email := r.Context().Value("user_email"); email != nil {
		e := email.(string)
		createdBy = &e
	}

	// Insert assignment
	var assignmentID int
	err := g.dbManager.GetDB().QueryRowContext(r.Context(), `
		INSERT INTO overlay_provider_interface_exits
		(interface_id, interface_vpn_type, exit_id, exit_vpn_type, priority, weight, enabled, notes, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id
	`, req.InterfaceID, req.InterfaceVPNType, req.ExitID, req.ExitVPNType,
		req.Priority, req.Weight, enabled, req.Notes, createdBy).Scan(&assignmentID)

	if err != nil {
		logger.Error("Failed to create exit assignment: %v", err)
		if isExitAssignmentUniqueViolation(err) {
			respondWithError(w, http.StatusConflict, "This exit is already assigned to this interface", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to create exit assignment", nil)
		return
	}

	logger.Info("Created exit assignment ID=%d: interface %d (%s) -> exit %s (%s)",
		assignmentID, req.InterfaceID, req.InterfaceVPNType, req.ExitID, req.ExitVPNType)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"id":      assignmentID,
		"message": "Exit assigned to provider interface successfully",
	})
}

// HandleUpdateExitAssignment updates an exit assignment
// PUT /api/v1/overlay/interface-exits/{id}
func (g *Gateway) HandleUpdateExitAssignment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid assignment ID", nil)
		return
	}

	var req ExitAssignmentUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	// Check assignment exists
	var exists bool
	err = g.dbManager.GetDB().QueryRowContext(r.Context(), `
		SELECT EXISTS(SELECT 1 FROM overlay_provider_interface_exits WHERE id = $1)
	`, id).Scan(&exists)
	if err != nil || !exists {
		respondWithError(w, http.StatusNotFound, "Assignment not found", nil)
		return
	}

	// Build dynamic update query
	updates := make(map[string]interface{})
	if req.Priority > 0 {
		updates["priority"] = req.Priority
	}
	if req.Weight > 0 {
		updates["weight"] = req.Weight
	}
	if req.Enabled != nil {
		updates["enabled"] = *req.Enabled
	}
	if req.Notes != "" {
		updates["notes"] = req.Notes
	}

	if len(updates) == 0 {
		respondWithError(w, http.StatusBadRequest, "No updates provided", nil)
		return
	}

	// Execute update
	_, err = g.dbManager.GetDB().ExecContext(r.Context(), `
		UPDATE overlay_provider_interface_exits
		SET priority = COALESCE($1, priority),
		    weight = COALESCE($2, weight),
		    enabled = COALESCE($3, enabled),
		    notes = COALESCE($4, notes)
		WHERE id = $5
	`, exitAssignmentNullIfZero(req.Priority), exitAssignmentNullIfZero(req.Weight), req.Enabled, exitAssignmentNullIfEmpty(req.Notes), id)

	if err != nil {
		logger.Error("Failed to update exit assignment: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update exit assignment", nil)
		return
	}

	logger.Info("Updated exit assignment ID=%d", id)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit assignment updated successfully",
	})
}

// HandleDeleteExitAssignment removes an exit assignment
// DELETE /api/v1/overlay/interface-exits/{id}
func (g *Gateway) HandleDeleteExitAssignment(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid assignment ID", nil)
		return
	}

	result, err := g.dbManager.GetDB().ExecContext(r.Context(), `
		DELETE FROM overlay_provider_interface_exits WHERE id = $1
	`, id)
	if err != nil {
		logger.Error("Failed to delete exit assignment: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete exit assignment", nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "Assignment not found", nil)
		return
	}

	logger.Info("Deleted exit assignment ID=%d", id)

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Exit assignment deleted successfully",
	})
}

// HandleGetInterfacesForExit returns all provider interfaces using an exit
// GET /api/v1/overlay/exit-interfaces?exit_id=X&exit_vpn_type=wireguard|openvpn
func (g *Gateway) HandleGetInterfacesForExit(w http.ResponseWriter, r *http.Request) {
	exitID := r.URL.Query().Get("exit_id")
	exitVPNType := r.URL.Query().Get("exit_vpn_type")

	if exitID == "" || exitVPNType == "" {
		respondWithError(w, http.StatusBadRequest, "exit_id and exit_vpn_type are required", nil)
		return
	}

	if exitVPNType != "wireguard" && exitVPNType != "openvpn" {
		respondWithError(w, http.StatusBadRequest, "exit_vpn_type must be 'wireguard' or 'openvpn'", nil)
		return
	}

	rows, err := g.dbManager.GetDB().QueryContext(r.Context(), `
		SELECT
			a.id, a.interface_id, a.interface_vpn_type, a.priority, a.weight, a.enabled,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.interface_name
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.interface_name
			END AS interface_name,
			CASE
				WHEN a.interface_vpn_type = 'wireguard' THEN wi.agent_id
				WHEN a.interface_vpn_type = 'openvpn' THEN oi.agent_id
			END AS agent_id
		FROM overlay_provider_interface_exits a
		LEFT JOIN wireguard_interfaces wi ON a.interface_vpn_type = 'wireguard' AND a.interface_id = wi.id
		LEFT JOIN openvpn_interfaces oi ON a.interface_vpn_type = 'openvpn' AND a.interface_id = oi.id
		WHERE a.exit_id = $1 AND a.exit_vpn_type = $2
		ORDER BY a.interface_vpn_type, interface_name
	`, exitID, exitVPNType)

	if err != nil {
		logger.Error("Failed to get interfaces for exit: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to retrieve interfaces", nil)
		return
	}
	defer rows.Close()

	type InterfaceForExit struct {
		AssignmentID     int    `json:"assignment_id"`
		InterfaceID      int    `json:"interface_id"`
		InterfaceVPNType string `json:"interface_vpn_type"`
		InterfaceName    string `json:"interface_name"`
		AgentID          string `json:"agent_id"`
		Priority         int    `json:"priority"`
		Weight           int    `json:"weight"`
		Enabled          bool   `json:"enabled"`
	}

	interfaces := make([]InterfaceForExit, 0)
	for rows.Next() {
		var i InterfaceForExit
		var interfaceName, agentID sql.NullString

		err := rows.Scan(&i.AssignmentID, &i.InterfaceID, &i.InterfaceVPNType,
			&i.Priority, &i.Weight, &i.Enabled, &interfaceName, &agentID)
		if err != nil {
			logger.Error("Failed to scan interface row: %v", err)
			continue
		}

		if interfaceName.Valid {
			i.InterfaceName = interfaceName.String
		}
		if agentID.Valid {
			i.AgentID = agentID.String
		}

		interfaces = append(interfaces, i)
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"interfaces": interfaces,
		"total":      len(interfaces),
	})
}

// HandleGetAvailableExits returns all exits available for assignment
// GET /api/v1/overlay/available-exits?vpn_type=wireguard|openvpn|all
func (g *Gateway) HandleGetAvailableExits(w http.ResponseWriter, r *http.Request) {
	vpnType := r.URL.Query().Get("vpn_type")
	if vpnType == "" {
		vpnType = "all"
	}
	agentID := r.URL.Query().Get("agent_id")

	type AvailableExit struct {
		ExitID       string `json:"exit_id"`
		ExitVPNType  string `json:"exit_vpn_type"`
		ExitName     string `json:"exit_name"`
		CountryCode  string `json:"country_code,omitempty"`
		City         string `json:"city,omitempty"`
		Endpoint     string `json:"endpoint,omitempty"`
		HealthStatus string `json:"health_status,omitempty"`
		LatencyMs    *int   `json:"latency_ms,omitempty"`
		InterfaceID  *int   `json:"interface_id,omitempty"`
	}

	exits := make([]AvailableExit, 0)

	// Query WireGuard exits
	// NOTE: WireGuard exits are wireguard_peers on interfaces with interface_role='overlay_providers'
	if vpnType == "all" || vpnType == "wireguard" {
		wgQuery := `
			SELECT p.id::VARCHAR(36), p.peer_name,
			       COALESCE(p.provider_country_code, p.country_code) AS country_code,
			       p.provider_city AS city, p.endpoint,
			       p.health_status, p.latency_ms::INTEGER, p.interface_id
			FROM wireguard_peers p
			JOIN wireguard_interfaces i ON p.interface_id = i.id
			WHERE i.interface_role = 'overlay_providers'
		`
		var wgArgs []interface{}
		if agentID != "" {
			wgQuery += " AND i.agent_id = $1"
			wgArgs = append(wgArgs, agentID)
		}
		wgQuery += " ORDER BY p.peer_name"
		rows, err := g.dbManager.GetDB().QueryContext(r.Context(), wgQuery, wgArgs...)
		if err != nil {
			logger.Error("Failed to query WireGuard exits: %v", err)
		} else {
			defer rows.Close()
			for rows.Next() {
				var e AvailableExit
				var countryCode, city, endpoint, healthStatus sql.NullString
				var latencyMs sql.NullInt64
				var interfaceID sql.NullInt64

				err := rows.Scan(&e.ExitID, &e.ExitName, &countryCode, &city, &endpoint,
					&healthStatus, &latencyMs, &interfaceID)
				if err != nil {
					continue
				}

				e.ExitVPNType = "wireguard"
				if countryCode.Valid {
					e.CountryCode = countryCode.String
				}
				if city.Valid {
					e.City = city.String
				}
				if endpoint.Valid {
					e.Endpoint = endpoint.String
				}
				if healthStatus.Valid {
					e.HealthStatus = healthStatus.String
				}
				if latencyMs.Valid {
					lat := int(latencyMs.Int64)
					e.LatencyMs = &lat
				}
				if interfaceID.Valid {
					id := int(interfaceID.Int64)
					e.InterfaceID = &id
				}

				exits = append(exits, e)
			}
		}
	}

	// Query OpenVPN exits
	if vpnType == "all" || vpnType == "openvpn" {
		ovpnQuery := `
			SELECT e.id::VARCHAR(36), e.exit_name, e.country_code, e.city,
			       CONCAT(e.server_hostname, ':', e.port) AS endpoint,
			       e.health_status, e.latency_ms, e.interface_id
			FROM openvpn_overlay_exits e
		`
		var ovpnArgs []interface{}
		if agentID != "" {
			ovpnQuery += " JOIN openvpn_overlay_providers p ON e.provider_id = p.id WHERE p.agent_id = $1"
			ovpnArgs = append(ovpnArgs, agentID)
		}
		ovpnQuery += " ORDER BY e.exit_name"
		rows, err := g.dbManager.GetDB().QueryContext(r.Context(), ovpnQuery, ovpnArgs...)
		if err == nil {
			defer rows.Close()
			for rows.Next() {
				var e AvailableExit
				var countryCode, city, endpoint, healthStatus sql.NullString
				var latencyMs sql.NullInt64
				var interfaceID sql.NullInt64

				err := rows.Scan(&e.ExitID, &e.ExitName, &countryCode, &city, &endpoint,
					&healthStatus, &latencyMs, &interfaceID)
				if err != nil {
					continue
				}

				e.ExitVPNType = "openvpn"
				if countryCode.Valid {
					e.CountryCode = countryCode.String
				}
				if city.Valid {
					e.City = city.String
				}
				if endpoint.Valid {
					e.Endpoint = endpoint.String
				}
				if healthStatus.Valid {
					e.HealthStatus = healthStatus.String
				}
				if latencyMs.Valid {
					lat := int(latencyMs.Int64)
					e.LatencyMs = &lat
				}
				if interfaceID.Valid {
					id := int(interfaceID.Int64)
					e.InterfaceID = &id
				}

				exits = append(exits, e)
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"exits": exits,
		"total": len(exits),
	})
}

// Helper functions for exit assignments
func exitAssignmentNullIfZero(v int) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func exitAssignmentNullIfEmpty(v string) interface{} {
	if v == "" {
		return nil
	}
	return v
}

// isExitAssignmentUniqueViolation checks if error is a PostgreSQL unique constraint violation
func isExitAssignmentUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	return err.Error() == "pq: duplicate key value violates unique constraint \"unique_interface_exit_assignment\"" ||
		(len(err.Error()) > 24 && err.Error()[:24] == "pq: duplicate key value")
}
