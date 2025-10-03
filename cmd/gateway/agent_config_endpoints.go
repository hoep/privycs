package main

import (
	"encoding/json"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// UpdateEndpointsRequest represents the public endpoint update request
type UpdateEndpointsRequest struct {
	PublicIPv4         string `json:"public_ipv4"`
	PublicIPv6         string `json:"public_ipv6"`
	PublicFQDN         string `json:"public_fqdn"`
	EndpointPreference string `json:"endpoint_preference"`
}

// handleUpdatePublicEndpoints updates agent public endpoints (Admin UI)
func (g *Gateway) handleUpdatePublicEndpoints(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req UpdateEndpointsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	g.updateEndpoints(w, agentID, &req)
}

// handleAgentReportPublicEndpoints allows agents to self-report their public IPs (Agent-facing)
func (g *Gateway) handleAgentReportPublicEndpoints(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agent_id"]

	var req UpdateEndpointsRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	log.Printf("[INFO] Agent %s reporting public endpoints - IPv4: %s, IPv6: %s, FQDN: %s",
		agentID, req.PublicIPv4, req.PublicIPv6, req.PublicFQDN)

	g.updateEndpoints(w, agentID, &req)
}

// updateEndpoints is the shared implementation for updating endpoints
func (g *Gateway) updateEndpoints(w http.ResponseWriter, agentID string, req *UpdateEndpointsRequest) {
	db := g.dbManager.GetDB()

	// Ensure agent configuration exists
	_, _ = db.Exec(`
		INSERT INTO agent_configurations (agent_id, status)
		VALUES ($1, 'active')
		ON CONFLICT (agent_id) DO NOTHING`, agentID,
	)

	// Update agent public endpoints
	_, err := db.Exec(`
		UPDATE agent_configurations
		SET public_ipv4 = $1,
		    public_ipv6 = $2,
		    public_fqdn = $3,
		    endpoint_preference = $4,
		    updated_at = NOW()
		WHERE agent_id = $5`,
		req.PublicIPv4, req.PublicIPv6, req.PublicFQDN, req.EndpointPreference, agentID,
	)

	if err != nil {
		log.Printf("ERROR: Failed to update public endpoints: %v", err)
		http.Error(w, "Failed to update public endpoints", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Public endpoints updated successfully",
	}); err != nil {
		log.Printf("ERROR: Failed to encode response: %v", err)
	}
}
