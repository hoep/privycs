package main

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"github.com/hoep/privycs/pkg/logger"

	"github.com/gorilla/mux"
)

// ============================================================================
// ADMIN API ENDPOINTS (UI → Gateway)
// ============================================================================

// handleListAgents returns all agents with their configuration status

func (g *Gateway) handleListAgents(w http.ResponseWriter, r *http.Request) {
	db := g.dbManager.GetDB()

	// Query all agents
	rows, err := db.QueryContext(r.Context(), `
		SELECT ac.id, ac.agent_id, ac.agent_hostname, ac.agent_public_ip,
		       ac.public_ipv4, ac.public_ipv6, ac.public_fqdn, ac.endpoint_preference,
		       ac.global_version, ac.drift_policy, ac.last_seen, ac.status,
		       ac.created_at, ac.updated_at
		FROM agent_configurations ac
		ORDER BY ac.agent_hostname`)

	if err != nil {
		logger.Error("Failed to query agents: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query agents", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Error("Failed to close rows: %v", err)
		}
	}()

	var agents []map[string]interface{}
	for rows.Next() {
		var ac AgentConfiguration
		var lastSeen sql.NullTime
		var agentPublicIP, agentHostname, publicIPv4, publicIPv6, publicFQDN, endpointPref sql.NullString

		if err := rows.Scan(
			&ac.ID, &ac.AgentID, &agentHostname, &agentPublicIP,
			&publicIPv4, &publicIPv6, &publicFQDN, &endpointPref,
			&ac.GlobalVersion, &ac.DriftPolicy, &lastSeen, &ac.Status,
			&ac.CreatedAt, &ac.UpdatedAt,
		); err != nil {
			logger.Error("Failed to scan agent row: %v", err)
			continue
		}

		if agentHostname.Valid {
			ac.AgentHostname = agentHostname.String
		}
		if agentPublicIP.Valid {
			ac.AgentPublicIP = agentPublicIP.String
		}
		if publicIPv4.Valid {
			ac.PublicIPv4 = publicIPv4.String
		}
		if publicIPv6.Valid {
			ac.PublicIPv6 = publicIPv6.String
		}
		if publicFQDN.Valid {
			ac.PublicFQDN = publicFQDN.String
		}
		if endpointPref.Valid {
			ac.EndpointPreference = endpointPref.String
		}
		if lastSeen.Valid {
			ac.LastSeen = lastSeen.Time
		}

		// Get modules for this agent
		moduleRows, err := db.QueryContext(r.Context(), `
			SELECT module_name, module_version, status, last_applied_at, last_drift_check
			FROM agent_config_modules
			WHERE agent_id = $1
			ORDER BY module_name`, ac.AgentID,
		)

		if err == nil {
			var modules []map[string]interface{}
			for moduleRows.Next() {
				var modName, status string
				var modVersion int
				var lastApplied, lastDrift sql.NullTime

				if err := moduleRows.Scan(&modName, &modVersion, &status, &lastApplied, &lastDrift); err != nil {
					logger.Error("Failed to scan module row: %v", err)
					continue
				}

				modMap := map[string]interface{}{
					"module":  modName,
					"version": modVersion,
					"status":  status,
				}

				if lastApplied.Valid {
					modMap["last_applied"] = lastApplied.Time
				}

				// Check for unresolved drift
				var driftCount int
				if err := db.QueryRowContext(r.Context(), `
					SELECT COUNT(*) FROM agent_config_drift
					WHERE agent_id = $1 AND module_name = $2 AND resolved_at IS NULL`,
					ac.AgentID, modName,
				).Scan(&driftCount); err != nil {
					logger.Error("Failed to scan drift count: %v", err)
				}

				modMap["drift_detected"] = driftCount > 0
				modMap["drift_count"] = driftCount

				modules = append(modules, modMap)
			}
			if err := moduleRows.Close(); err != nil {
				logger.Error("Failed to close module rows: %v", err)
			}

			agentMap := map[string]interface{}{
				"id":                  ac.ID,
				"agent_id":            ac.AgentID,
				"hostname":            ac.AgentHostname,
				"public_ip":           ac.AgentPublicIP,
				"public_ipv4":         ac.PublicIPv4,
				"public_ipv6":         ac.PublicIPv6,
				"public_fqdn":         ac.PublicFQDN,
				"endpoint_preference": ac.EndpointPreference,
				"global_version":      ac.GlobalVersion,
				"drift_policy":        ac.DriftPolicy,
				"status":              ac.Status,
				"modules":             modules,
				"created_at":          ac.CreatedAt,
				"updated_at":          ac.UpdatedAt,
			}

			agents = append(agents, agentMap)
		}
		logIncompleteRead("the configuration modules of a site", moduleRows, err)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query agents: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query agents", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"agents":  agents,
	})
}

// handleGetAgentConfig returns full configuration for an agent
func (g *Gateway) handleGetAgentConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	db := g.dbManager.GetDB()

	// Get agent configuration
	var ac AgentConfiguration
	var lastSeen sql.NullTime
	var agentPublicIP, agentHostname, publicIPv4, publicIPv6, publicFQDN, endpointPref sql.NullString
	var dnsIPv4Primary, dnsIPv4Secondary, dnsIPv6Primary, dnsIPv6Secondary sql.NullString
	err := db.QueryRowContext(r.Context(), `
		SELECT id, agent_id, agent_hostname, agent_public_ip,
		       public_ipv4, public_ipv6, public_fqdn, endpoint_preference,
		       dns_ipv4_primary, dns_ipv4_secondary, dns_ipv6_primary, dns_ipv6_secondary,
		       global_version, drift_policy, last_seen, status, created_at, updated_at
		FROM agent_configurations
		WHERE agent_id = $1`, agentID,
	).Scan(
		&ac.ID, &ac.AgentID, &agentHostname, &agentPublicIP,
		&publicIPv4, &publicIPv6, &publicFQDN, &endpointPref,
		&dnsIPv4Primary, &dnsIPv4Secondary, &dnsIPv6Primary, &dnsIPv6Secondary,
		&ac.GlobalVersion, &ac.DriftPolicy, &lastSeen, &ac.Status,
		&ac.CreatedAt, &ac.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "Agent not found", nil)
		return
	}

	if err != nil {
		logger.Error("Failed to query agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query agent", nil)
		return
	}

	if agentHostname.Valid {
		ac.AgentHostname = agentHostname.String
	}
	if agentPublicIP.Valid {
		ac.AgentPublicIP = agentPublicIP.String
	}
	if publicIPv4.Valid {
		ac.PublicIPv4 = publicIPv4.String
	}
	if publicIPv6.Valid {
		ac.PublicIPv6 = publicIPv6.String
	}
	if publicFQDN.Valid {
		ac.PublicFQDN = publicFQDN.String
	}
	if endpointPref.Valid {
		ac.EndpointPreference = endpointPref.String
	}
	if dnsIPv4Primary.Valid {
		ac.DNSIPv4Primary = dnsIPv4Primary.String
	}
	if dnsIPv4Secondary.Valid {
		ac.DNSIPv4Secondary = dnsIPv4Secondary.String
	}
	if dnsIPv6Primary.Valid {
		ac.DNSIPv6Primary = dnsIPv6Primary.String
	}
	if dnsIPv6Secondary.Valid {
		ac.DNSIPv6Secondary = dnsIPv6Secondary.String
	}
	if lastSeen.Valid {
		ac.LastSeen = lastSeen.Time
	}

	// Get all modules
	rows, err := db.QueryContext(r.Context(), `
		SELECT id, agent_id, module_name, module_version, desired_state,
		       applied_state, pending_state, status, apply_status_message,
		       last_applied_at, last_drift_check, drift_policy, auto_apply,
		       created_at, updated_at
		FROM agent_config_modules
		WHERE agent_id = $1
		ORDER BY module_name`, agentID,
	)

	if err != nil {
		logger.Error("Failed to query modules: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query modules", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Error("Failed to close rows: %v", err)
		}
	}()

	var modules []AgentConfigModule
	for rows.Next() {
		var m AgentConfigModule
		var appliedState, pendingState, applyStatusMessage sql.NullString
		var lastApplied, lastDrift sql.NullTime

		if err := rows.Scan(
			&m.ID, &m.AgentID, &m.ModuleName, &m.ModuleVersion, &m.DesiredState,
			&appliedState, &pendingState, &m.Status, &applyStatusMessage,
			&lastApplied, &lastDrift, &m.DriftPolicy, &m.AutoApply,
			&m.CreatedAt, &m.UpdatedAt,
		); err != nil {
			logger.Error("Failed to scan module row: %v", err)
			continue
		}

		if appliedState.Valid {
			m.AppliedState = json.RawMessage(appliedState.String)
		}

		if pendingState.Valid {
			m.PendingState = json.RawMessage(pendingState.String)
		}

		if applyStatusMessage.Valid {
			m.ApplyStatusMessage = applyStatusMessage.String
		}

		if lastApplied.Valid {
			m.LastAppliedAt = &lastApplied.Time
		}

		if lastDrift.Valid {
			m.LastDriftCheck = &lastDrift.Time
		}

		modules = append(modules, m)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to query modules: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query modules", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"agent":   ac,
		"modules": modules,
	})
}

// handleGetAgentDrift returns unresolved drift items for an agent
func (g *Gateway) handleGetAgentDrift(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	// Check if query parameter includes resolved drifts
	includeResolved := r.URL.Query().Get("include_resolved") == "true"

	db := g.dbManager.GetDB()

	// Build query based on include_resolved parameter
	query := `
		SELECT id, agent_id, module_name, drift_type, resource_type,
		       resource_path, expected_value, actual_value, detected_at,
		       resolved_at, resolution, status
		FROM agent_config_drift
		WHERE agent_id = $1`

	if !includeResolved {
		query += ` AND resolved_at IS NULL`
	}

	// Bounded: the history view asked for every row ever written.
	query += ` ORDER BY detected_at DESC LIMIT 500`

	rows, err := db.QueryContext(r.Context(), query, agentID)

	if err != nil {
		logger.Error("Failed to query drift: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query drift", nil)
		return
	}
	defer func() {
		if err := rows.Close(); err != nil {
			logger.Error("Failed to close rows: %v", err)
		}
	}()

	// drift_type, resource_type, resource_path and the values are nullable:
	// scanning a NULL into a string or json.RawMessage failed and the row was silently left out of the
	// history. A row that still cannot be read is counted and reported.
	driftItems := make([]AgentConfigDrift, 0)
	unreadable := 0
	for rows.Next() {
		var d AgentConfigDrift
		var driftType, resourceType, resourcePath sql.NullString
		var expected, actual []byte // NULL cannot be scanned into json.RawMessage
		if err := rows.Scan(
			&d.ID, &d.AgentID, &d.ModuleName, &driftType, &resourceType,
			&resourcePath, &expected, &actual, &d.DetectedAt,
			&d.ResolvedAt, &d.Resolution, &d.Status,
		); err != nil {
			logger.Error("Failed to scan drift row: %v", err)
			unreadable++
			continue
		}
		d.DriftType, d.ResourceType, d.ResourcePath = driftType.String, resourceType.String, resourcePath.String
		d.ExpectedValue, d.ActualValue = expected, actual
		driftItems = append(driftItems, d)
	}
	if err := rows.Err(); err != nil {
		logger.Error("Failed to read drift rows for agent %s: %v", agentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to query drift", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	g.respondJSON(w, map[string]interface{}{
		"success":     true,
		"agent_id":    agentID,
		"drift_items": driftItems,
		"unreadable":  unreadable,
	})
}
