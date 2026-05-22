package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// SimplifiedOverlayProviderAPI handles the simplified overlay provider management
// Uses wireguard_peers with interface_role = 'overlay_providers' instead of separate overlay_providers table
type SimplifiedOverlayProviderAPI struct {
	getDB            func() *sql.DB
	gateway          *Gateway
	namespaceManager *OverlayNamespaceManager
	policyRouter     *PolicyRoutingManager
	historyHandler   *OverlayHistoryAPIHandler
}

// NewSimplifiedOverlayProviderAPI creates a new simplified provider API
func NewSimplifiedOverlayProviderAPI(gateway *Gateway) *SimplifiedOverlayProviderAPI {
	getDB := func() *sql.DB { return gateway.dbManager.GetDB() }
	return &SimplifiedOverlayProviderAPI{
		getDB:            getDB,
		gateway:          gateway,
		namespaceManager: NewOverlayNamespaceManager(getDB, gateway),
		policyRouter:     NewPolicyRoutingManager(getDB),
		historyHandler:   NewOverlayHistoryAPIHandler(gateway.dbManager.GetDB()),
	}
}

// ProviderPeer represents a provider peer for API response
type ProviderPeer struct {
	ID              int        `json:"id"`
	PeerName        string     `json:"peer_name"`
	PublicKey       string     `json:"public_key"`
	Endpoint        string     `json:"endpoint"`
	AllowedIPs      string     `json:"allowed_ips"`
	Namespace       string     `json:"namespace,omitempty"`
	CountryCode     string     `json:"country_code,omitempty"`
	City            string     `json:"city,omitempty"`
	LatencyMs       *float64   `json:"latency_ms,omitempty"`
	HealthStatus    string     `json:"health_status"`
	LastHealthCheck *time.Time `json:"last_health_check,omitempty"`
	IsConnected     bool       `json:"is_connected"`
	LastHandshake   *time.Time `json:"last_handshake,omitempty"`
	InterfaceName   string     `json:"interface_name"`
	InterfaceID     int        `json:"interface_id"`
}

// HandleListProviderPeers lists all peers from overlay_providers interfaces
func (api *SimplifiedOverlayProviderAPI) HandleListProviderPeers(w http.ResponseWriter, r *http.Request) {
	db := api.getDB()

	// Query parameters
	interfaceID := r.URL.Query().Get("interface_id")
	countryCode := r.URL.Query().Get("country_code")
	healthyOnly := r.URL.Query().Get("healthy_only") == "true"

	// Use the overlay_provider_peers view
	query := `
		SELECT
			id, peer_name, public_key, endpoint, allowed_ips,
			network_namespace, provider_country_code, provider_city,
			latency_ms, health_status, last_health_check,
			is_connected, last_handshake,
			interface_name, interface_id
		FROM overlay_provider_peers
		WHERE 1=1
	`
	args := []interface{}{}
	argPos := 1

	if interfaceID != "" {
		query += " AND interface_id = $" + strconv.Itoa(argPos)
		args = append(args, interfaceID)
		argPos++
	}

	if countryCode != "" {
		// #nosec G202 -- only $N placeholder indices are interpolated; values are bound via args (parameterized query)
		query += " AND provider_country_code = $" + strconv.Itoa(argPos)
		args = append(args, countryCode)
		argPos++
	}

	if healthyOnly {
		query += " AND health_status = 'healthy'"
	}

	query += " ORDER BY provider_country_code, peer_name"

	rows, err := db.QueryContext(r.Context(), query, args...)
	if err != nil {
		logger.Error("Failed to list provider peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list provider peers", nil)
		return
	}
	defer rows.Close()

	var peers []ProviderPeer
	for rows.Next() {
		var p ProviderPeer
		var namespace, endpoint, allowedIPs, countryCode, city sql.NullString
		var latencyMs sql.NullFloat64
		var lastHealthCheck, lastHandshake sql.NullTime
		var isConnected sql.NullBool

		err := rows.Scan(
			&p.ID, &p.PeerName, &p.PublicKey, &endpoint, &allowedIPs,
			&namespace, &countryCode, &city,
			&latencyMs, &p.HealthStatus, &lastHealthCheck,
			&isConnected, &lastHandshake,
			&p.InterfaceName, &p.InterfaceID,
		)
		if err != nil {
			logger.Error("Scan provider peer failed: %v", err)
			continue
		}

		if endpoint.Valid {
			p.Endpoint = endpoint.String
		}
		if allowedIPs.Valid {
			p.AllowedIPs = allowedIPs.String
		}
		if namespace.Valid {
			p.Namespace = namespace.String
		}
		if countryCode.Valid {
			p.CountryCode = countryCode.String
		}
		if city.Valid {
			p.City = city.String
		}
		if latencyMs.Valid {
			p.LatencyMs = &latencyMs.Float64
		}
		if lastHealthCheck.Valid {
			p.LastHealthCheck = &lastHealthCheck.Time
		}
		if isConnected.Valid {
			p.IsConnected = isConnected.Bool
		}
		if lastHandshake.Valid {
			p.LastHandshake = &lastHandshake.Time
		}

		peers = append(peers, p)
	}

	response := map[string]interface{}{
		"providers": peers,
		"total":     len(peers),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleGetProviderPeer gets a single provider peer
func (api *SimplifiedOverlayProviderAPI) HandleGetProviderPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid peer_id", nil)
		return
	}

	db := api.getDB()

	var p ProviderPeer
	var namespace, endpoint, allowedIPs, countryCode, city sql.NullString
	var latencyMs sql.NullFloat64
	var lastHealthCheck, lastHandshake sql.NullTime
	var isConnected sql.NullBool

	err = db.QueryRowContext(r.Context(), `
		SELECT
			id, peer_name, public_key, endpoint, allowed_ips,
			network_namespace, provider_country_code, provider_city,
			latency_ms, health_status, last_health_check,
			is_connected, last_handshake,
			interface_name, interface_id
		FROM overlay_provider_peers
		WHERE id = $1
	`, peerID).Scan(
		&p.ID, &p.PeerName, &p.PublicKey, &endpoint, &allowedIPs,
		&namespace, &countryCode, &city,
		&latencyMs, &p.HealthStatus, &lastHealthCheck,
		&isConnected, &lastHandshake,
		&p.InterfaceName, &p.InterfaceID,
	)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "provider peer not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get provider peer: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get provider peer", nil)
		return
	}

	if endpoint.Valid {
		p.Endpoint = endpoint.String
	}
	if allowedIPs.Valid {
		p.AllowedIPs = allowedIPs.String
	}
	if namespace.Valid {
		p.Namespace = namespace.String
	}
	if countryCode.Valid {
		p.CountryCode = countryCode.String
	}
	if city.Valid {
		p.City = city.String
	}
	if latencyMs.Valid {
		p.LatencyMs = &latencyMs.Float64
	}
	if lastHealthCheck.Valid {
		p.LastHealthCheck = &lastHealthCheck.Time
	}
	if isConnected.Valid {
		p.IsConnected = isConnected.Bool
	}
	if lastHandshake.Valid {
		p.LastHandshake = &lastHandshake.Time
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(p)
}

// ActivateProviderRequest represents the request to activate a provider peer
type ActivateProviderPeerRequest struct {
	PeerID int `json:"peer_id"`
}

// HandleActivateProviderPeer activates a provider peer (creates namespace and starts WireGuard)
func (api *SimplifiedOverlayProviderAPI) HandleActivateProviderPeer(w http.ResponseWriter, r *http.Request) {
	var req ActivateProviderPeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Get interface_id for the peer
	db := api.getDB()
	var interfaceID int
	err := db.QueryRowContext(r.Context(), `
		SELECT interface_id FROM overlay_provider_peers WHERE id = $1
	`, req.PeerID).Scan(&interfaceID)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "provider peer not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get peer interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peer", nil)
		return
	}

	// Activate the peer namespace
	ctx := r.Context()
	if err := api.namespaceManager.ActivatePeerNamespace(ctx, req.PeerID, interfaceID); err != nil {
		logger.Error("Failed to activate provider peer %d: %v", req.PeerID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Provider peer activated successfully",
		"peer_id": req.PeerID,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleDeactivateProviderPeer deactivates a provider peer (stops WireGuard and removes namespace)
func (api *SimplifiedOverlayProviderAPI) HandleDeactivateProviderPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid peer_id", nil)
		return
	}

	// Get interface_id for the peer
	db := api.getDB()
	var interfaceID int
	err = db.QueryRowContext(r.Context(), `
		SELECT interface_id FROM wireguard_peers WHERE id = $1
	`, peerID).Scan(&interfaceID)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "provider peer not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get peer interface: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peer", nil)
		return
	}

	// Deactivate the peer namespace via agent
	ctx := r.Context()
	if err := api.namespaceManager.DeactivatePeerNamespace(ctx, peerID, interfaceID); err != nil {
		logger.Error("Failed to deactivate provider peer %d: %v", peerID, err)
		respondWithError(w, http.StatusInternalServerError, err.Error(), err)
		return
	}

	// Update health status
	_, _ = db.ExecContext(r.Context(), `
		UPDATE wireguard_peers SET health_status = 'offline', last_health_check = NOW() WHERE id = $1
	`, peerID)

	response := map[string]interface{}{
		"success": true,
		"message": "Provider peer deactivated successfully",
		"peer_id": peerID,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// UpdateProviderPeerRequest represents the request to update provider peer metadata
type UpdateProviderPeerRequest struct {
	CountryCode string  `json:"country_code,omitempty"`
	City        string  `json:"city,omitempty"`
	LatencyMs   float64 `json:"latency_ms,omitempty"`
}

// HandleUpdateProviderPeer updates provider peer metadata
func (api *SimplifiedOverlayProviderAPI) HandleUpdateProviderPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid peer_id", nil)
		return
	}

	var req UpdateProviderPeerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	db := api.getDB()

	// Update the peer metadata
	_, err = db.ExecContext(r.Context(), `
		UPDATE wireguard_peers SET
			provider_country_code = COALESCE(NULLIF($1, ''), provider_country_code),
			provider_city = COALESCE(NULLIF($2, ''), provider_city),
			latency_ms = CASE WHEN $3 > 0 THEN $3 ELSE latency_ms END,
			updated_at = NOW()
		WHERE id = $4
	`, req.CountryCode, req.City, req.LatencyMs, peerID)

	if err != nil {
		logger.Error("Failed to update provider peer: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update provider peer", nil)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Provider peer updated successfully",
		"peer_id": peerID,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// SelectBestProviderRequest represents the request to select the best provider
type SelectBestProviderRequest struct {
	ProviderInterfaceID int    `json:"provider_interface_id"`
	Policy              string `json:"policy"` // lowest_latency, round_robin, geo_nearest, manual
	CountryCode         string `json:"country_code,omitempty"`
}

// HandleSelectBestProvider selects the best provider peer based on policy
func (api *SimplifiedOverlayProviderAPI) HandleSelectBestProvider(w http.ResponseWriter, r *http.Request) {
	var req SelectBestProviderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	db := api.getDB()

	// Use the database function to get the best provider
	var peerID sql.NullInt64
	err := db.QueryRowContext(r.Context(), `SELECT get_best_provider_peer($1, $2, $3)`,
		req.ProviderInterfaceID, req.Policy, req.CountryCode).Scan(&peerID)

	if err != nil {
		logger.Error("Failed to select best provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to select best provider", nil)
		return
	}

	if !peerID.Valid {
		respondWithError(w, http.StatusNotFound, "No healthy provider found", nil)
		return
	}

	// Get the selected peer details
	var p ProviderPeer
	var namespace, endpoint, allowedIPs, countryCode, city sql.NullString
	var latencyMs sql.NullFloat64
	var lastHealthCheck, lastHandshake sql.NullTime
	var isConnected sql.NullBool

	err = db.QueryRowContext(r.Context(), `
		SELECT
			id, peer_name, public_key, endpoint, allowed_ips,
			network_namespace, provider_country_code, provider_city,
			latency_ms, health_status, last_health_check,
			is_connected, last_handshake,
			interface_name, interface_id
		FROM overlay_provider_peers
		WHERE id = $1
	`, peerID.Int64).Scan(
		&p.ID, &p.PeerName, &p.PublicKey, &endpoint, &allowedIPs,
		&namespace, &countryCode, &city,
		&latencyMs, &p.HealthStatus, &lastHealthCheck,
		&isConnected, &lastHandshake,
		&p.InterfaceName, &p.InterfaceID,
	)

	if err != nil {
		logger.Error("Failed to get selected provider: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get selected provider", nil)
		return
	}

	if endpoint.Valid {
		p.Endpoint = endpoint.String
	}
	if allowedIPs.Valid {
		p.AllowedIPs = allowedIPs.String
	}
	if namespace.Valid {
		p.Namespace = namespace.String
	}
	if countryCode.Valid {
		p.CountryCode = countryCode.String
	}
	if city.Valid {
		p.City = city.String
	}
	if latencyMs.Valid {
		p.LatencyMs = &latencyMs.Float64
	}
	if lastHealthCheck.Valid {
		p.LastHealthCheck = &lastHealthCheck.Time
	}
	if isConnected.Valid {
		p.IsConnected = isConnected.Bool
	}
	if lastHandshake.Valid {
		p.LastHandshake = &lastHandshake.Time
	}

	response := map[string]interface{}{
		"selected_provider": p,
		"policy_used":       req.Policy,
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// SetRoutingRuleRequest represents the request to set a routing rule
type SetRoutingRuleRequest struct {
	ServerInterfaceID     int    `json:"server_interface_id"`
	PeerID                *int   `json:"peer_id,omitempty"`
	PeerCountryCode       string `json:"peer_country_code,omitempty"`
	RoutingProviderPeerID int    `json:"routing_provider_peer_id"`
	RoutingPolicy         string `json:"routing_policy"` // manual, lowest_latency, round_robin, geo_nearest
	Priority              int    `json:"priority"`
}

// HandleSetRoutingRule sets a routing rule for a client peer or country
func (api *SimplifiedOverlayProviderAPI) HandleSetRoutingRule(w http.ResponseWriter, r *http.Request) {
	var req SetRoutingRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid request body", nil)
		return
	}

	// Validate: either peer_id or peer_country_code must be set, not both
	if (req.PeerID == nil && req.PeerCountryCode == "") || (req.PeerID != nil && req.PeerCountryCode != "") {
		respondWithError(w, http.StatusBadRequest, "exactly one of peer_id or peer_country_code must be set", nil)
		return
	}

	db := api.getDB()

	// Get exit peer details for history logging
	var exitPeerName, exitEndpoint, exitCountry string
	var exitLatency sql.NullFloat64
	_ = db.QueryRowContext(r.Context(), `
		SELECT peer_name, COALESCE(endpoint, ''), COALESCE(provider_country_code, country_code, ''), latency_ms
		FROM wireguard_peers WHERE id = $1
	`, req.RoutingProviderPeerID).Scan(&exitPeerName, &exitEndpoint, &exitCountry, &exitLatency)

	// Upsert the routing rule
	var ruleID int
	if req.PeerID != nil {
		err := db.QueryRowContext(r.Context(), `
			INSERT INTO peer_routing_rules (server_interface_id, peer_id, routing_provider_peer_id, routing_policy, priority, enabled)
			VALUES ($1, $2, $3, $4, $5, true)
			ON CONFLICT (server_interface_id, peer_id) WHERE peer_id IS NOT NULL AND enabled = true
			DO UPDATE SET routing_provider_peer_id = $3, routing_policy = $4, priority = $5, updated_at = NOW()
			RETURNING id
		`, req.ServerInterfaceID, *req.PeerID, req.RoutingProviderPeerID, req.RoutingPolicy, req.Priority).Scan(&ruleID)
		if err != nil {
			logger.Error("Failed to set routing rule: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to set routing rule", nil)
			return
		}

		// Log client assignment to history
		var clientPeerName string
		_ = db.QueryRowContext(r.Context(), `SELECT peer_name FROM wireguard_peers WHERE id = $1`, *req.PeerID).Scan(&clientPeerName)

		var latencyVal interface{} = nil
		if exitLatency.Valid {
			latencyVal = exitLatency.Float64
		}
		_, _ = db.ExecContext(r.Context(), `
			INSERT INTO overlay_endpoint_history
			(event_type, peer_id, peer_name, exit_peer_id, exit_peer_name, exit_endpoint, exit_country, routing_policy, latency_ms, trigger_reason)
			VALUES ('client_assignment', $1, $2, $3, $4, $5, $6, $7, $8, 'manual')
		`, *req.PeerID, clientPeerName, req.RoutingProviderPeerID, exitPeerName, exitEndpoint, exitCountry, req.RoutingPolicy, latencyVal)
	} else {
		err := db.QueryRowContext(r.Context(), `
			INSERT INTO peer_routing_rules (server_interface_id, peer_country_code, routing_provider_peer_id, routing_policy, priority, enabled)
			VALUES ($1, $2, $3, $4, $5, true)
			ON CONFLICT (server_interface_id, peer_country_code) WHERE peer_country_code IS NOT NULL AND enabled = true
			DO UPDATE SET routing_provider_peer_id = $3, routing_policy = $4, priority = $5, updated_at = NOW()
			RETURNING id
		`, req.ServerInterfaceID, req.PeerCountryCode, req.RoutingProviderPeerID, req.RoutingPolicy, req.Priority).Scan(&ruleID)
		if err != nil {
			logger.Error("Failed to set routing rule: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to set routing rule", nil)
			return
		}
	}

	response := map[string]interface{}{
		"success": true,
		"rule_id": ruleID,
		"message": "Routing rule set successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleGetRoutingRules gets routing rules for a server interface
func (api *SimplifiedOverlayProviderAPI) HandleGetRoutingRules(w http.ResponseWriter, r *http.Request) {
	interfaceIDStr := r.URL.Query().Get("interface_id")
	if interfaceIDStr == "" {
		respondWithError(w, http.StatusBadRequest, "interface_id is required", nil)
		return
	}

	interfaceID, err := strconv.Atoi(interfaceIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid interface_id", nil)
		return
	}

	db := api.getDB()

	rows, err := db.QueryContext(r.Context(), `
		SELECT
			prr.id, prr.server_interface_id, prr.peer_id, prr.peer_country_code,
			prr.routing_provider_peer_id, prr.routing_policy, prr.priority, prr.enabled,
			prr.created_at, prr.updated_at,
			pp.peer_name as provider_name, pp.provider_country_code as provider_country
		FROM peer_routing_rules prr
		LEFT JOIN overlay_provider_peers pp ON prr.routing_provider_peer_id = pp.id
		WHERE prr.server_interface_id = $1
		ORDER BY prr.priority
	`, interfaceID)

	if err != nil {
		logger.Error("Failed to get routing rules: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get routing rules", nil)
		return
	}
	defer rows.Close()

	type RoutingRule struct {
		ID                    int       `json:"id"`
		ServerInterfaceID     int       `json:"server_interface_id"`
		PeerID                *int      `json:"peer_id,omitempty"`
		PeerCountryCode       *string   `json:"peer_country_code,omitempty"`
		RoutingProviderPeerID *int      `json:"routing_provider_peer_id,omitempty"`
		RoutingPolicy         string    `json:"routing_policy"`
		Priority              int       `json:"priority"`
		Enabled               bool      `json:"enabled"`
		CreatedAt             time.Time `json:"created_at"`
		UpdatedAt             time.Time `json:"updated_at"`
		ProviderName          *string   `json:"provider_name,omitempty"`
		ProviderCountry       *string   `json:"provider_country,omitempty"`
	}

	var rules []RoutingRule
	for rows.Next() {
		var rule RoutingRule
		var peerID, providerPeerID sql.NullInt64
		var peerCountryCode, providerName, providerCountry sql.NullString

		err := rows.Scan(
			&rule.ID, &rule.ServerInterfaceID, &peerID, &peerCountryCode,
			&providerPeerID, &rule.RoutingPolicy, &rule.Priority, &rule.Enabled,
			&rule.CreatedAt, &rule.UpdatedAt,
			&providerName, &providerCountry,
		)
		if err != nil {
			logger.Error("Scan routing rule failed: %v", err)
			continue
		}

		if peerID.Valid {
			id := int(peerID.Int64)
			rule.PeerID = &id
		}
		if peerCountryCode.Valid {
			rule.PeerCountryCode = &peerCountryCode.String
		}
		if providerPeerID.Valid {
			id := int(providerPeerID.Int64)
			rule.RoutingProviderPeerID = &id
		}
		if providerName.Valid {
			rule.ProviderName = &providerName.String
		}
		if providerCountry.Valid {
			rule.ProviderCountry = &providerCountry.String
		}

		rules = append(rules, rule)
	}

	response := map[string]interface{}{
		"rules": rules,
		"total": len(rules),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleDeleteRoutingRule deletes a routing rule
func (api *SimplifiedOverlayProviderAPI) HandleDeleteRoutingRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ruleIDStr := vars["rule_id"]

	ruleID, err := strconv.Atoi(ruleIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid rule_id", nil)
		return
	}

	db := api.getDB()

	result, err := db.ExecContext(r.Context(), `DELETE FROM peer_routing_rules WHERE id = $1`, ruleID)
	if err != nil {
		logger.Error("Failed to delete routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete routing rule", nil)
		return
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		respondWithError(w, http.StatusNotFound, "routing rule not found", nil)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Routing rule deleted successfully",
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleHealthCheckProviderPeer performs a health check on a provider peer
func (api *SimplifiedOverlayProviderAPI) HandleHealthCheckProviderPeer(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	peerID, err := strconv.Atoi(peerIDStr)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "invalid peer_id", nil)
		return
	}

	db := api.getDB()

	// Get peer health status from database
	// Note: Actual namespace status is queried via agent during activation
	var namespace sql.NullString
	var currentHealthStatus sql.NullString
	err = db.QueryRowContext(r.Context(), `
		SELECT network_namespace, health_status FROM wireguard_peers WHERE id = $1
	`, peerID).Scan(&namespace, &currentHealthStatus)

	if err == sql.ErrNoRows {
		respondWithError(w, http.StatusNotFound, "provider peer not found", nil)
		return
	}
	if err != nil {
		logger.Error("Failed to get peer: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get peer", nil)
		return
	}

	nsName := ""
	if namespace.Valid {
		nsName = namespace.String
	}

	// Return current health status from database
	healthStatus := "offline"
	if currentHealthStatus.Valid {
		healthStatus = currentHealthStatus.String
	}
	if nsName == "" {
		healthStatus = "inactive"
	}

	// Update health status in database
	_, _ = db.ExecContext(r.Context(), `
		UPDATE wireguard_peers SET last_health_check = NOW() WHERE id = $1
	`, peerID)

	response := map[string]interface{}{
		"peer_id":          peerID,
		"health_status":    healthStatus,
		"namespace":        nsName,
		"namespace_exists": nsName != "",
		"checked_at":       time.Now(),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleListProviderInterfaces lists all interfaces with role 'overlay_providers'
func (api *SimplifiedOverlayProviderAPI) HandleListProviderInterfaces(w http.ResponseWriter, r *http.Request) {
	db := api.getDB()

	// Multi-protocol query: WireGuard, OpenVPN, and IPSec overlay provider interfaces
	rows, err := db.QueryContext(r.Context(), `
		-- WireGuard overlay provider interfaces
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role,
			i.listen_port, i.public_key, i.address, i.dns, i.mtu, i.status,
			i.created_at, i.updated_at,
			'wireguard' as vpn_type,
			COUNT(p.id) as peer_count,
			COUNT(CASE WHEN p.health_status = 'healthy' THEN 1 END) as healthy_peers
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON i.id = p.interface_id
		WHERE i.interface_role = 'overlay_providers'
		GROUP BY i.id

		UNION ALL

		-- OpenVPN overlay provider interfaces
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, i.interface_role,
			i.listen_port, '' as public_key, COALESCE(i.server_network, '') as address,
			COALESCE(array_to_string(i.push_dns, ','), '') as dns, 0 as mtu, i.status,
			i.created_at, i.updated_at,
			'openvpn' as vpn_type,
			COUNT(c.id) as peer_count,
			COUNT(CASE WHEN c.connected_since IS NOT NULL THEN 1 END) as healthy_peers
		FROM openvpn_interfaces i
		LEFT JOIN openvpn_clients c ON i.id = c.interface_id
		WHERE i.interface_role = 'overlay_providers' OR i.interface_type = 'overlay_providers'
		GROUP BY i.id

		UNION ALL

		-- IPSec overlay provider interfaces
		SELECT
			i.id, i.agent_id, i.interface_name, i.interface_type, COALESCE(i.interface_role, i.interface_type) as interface_role,
			i.listen_port, '' as public_key, COALESCE(i.virtual_ip_pool::text, '') as address,
			COALESCE(array_to_string(i.push_dns, ','), '') as dns, 0 as mtu, i.status,
			i.created_at, i.updated_at,
			'ipsec' as vpn_type,
			COUNT(conn.id) as peer_count,
			COUNT(CASE WHEN conn.health_status = 'healthy' THEN 1 END) as healthy_peers
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_connections conn ON i.id = conn.interface_id
		WHERE i.interface_role = 'overlay_providers' OR i.interface_type = 'overlay_providers'
		GROUP BY i.id

		ORDER BY interface_name
	`)

	if err != nil {
		logger.Error("Failed to list provider interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list provider interfaces", nil)
		return
	}
	defer rows.Close()

	type ProviderInterface struct {
		ID            int       `json:"id"`
		AgentID       string    `json:"agent_id"`
		InterfaceName string    `json:"interface_name"`
		Name          string    `json:"name"` // Alias for interface_name (frontend compatibility)
		InterfaceType string    `json:"interface_type"`
		InterfaceRole string    `json:"interface_role"`
		ListenPort    *int      `json:"listen_port,omitempty"`
		PublicKey     string    `json:"public_key,omitempty"`
		Address       string    `json:"address"`
		DNS           string    `json:"dns,omitempty"`
		MTU           int       `json:"mtu"`
		Status        string    `json:"status"`
		CreatedAt     time.Time `json:"created_at"`
		UpdatedAt     time.Time `json:"updated_at"`
		VpnType       string    `json:"vpn_type"` // wireguard, openvpn, ipsec
		PeerCount     int       `json:"peer_count"`
		HealthyPeers  int       `json:"healthy_peers"`
	}

	var interfaces []ProviderInterface
	for rows.Next() {
		var iface ProviderInterface
		var listenPort sql.NullInt64
		var dns sql.NullString

		err := rows.Scan(
			&iface.ID, &iface.AgentID, &iface.InterfaceName, &iface.InterfaceType, &iface.InterfaceRole,
			&listenPort, &iface.PublicKey, &iface.Address, &dns, &iface.MTU, &iface.Status,
			&iface.CreatedAt, &iface.UpdatedAt,
			&iface.VpnType, &iface.PeerCount, &iface.HealthyPeers,
		)
		if err != nil {
			logger.Error("Scan provider interface failed: %v", err)
			continue
		}

		if listenPort.Valid {
			port := int(listenPort.Int64)
			iface.ListenPort = &port
		}
		if dns.Valid {
			iface.DNS = dns.String
		}
		// Set Name alias for frontend compatibility
		iface.Name = iface.InterfaceName

		interfaces = append(interfaces, iface)
	}

	response := map[string]interface{}{
		"interfaces": interfaces,
		"total":      len(interfaces),
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// HandleSyncOverlayStatus syncs connection status for all overlay peers
func (api *SimplifiedOverlayProviderAPI) HandleSyncOverlayStatus(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	db := api.getDB()

	// Get all overlay_providers interfaces with their agents
	rows, err := db.QueryContext(ctx, `
		SELECT DISTINCT i.agent_id
		FROM wireguard_interfaces i
		WHERE i.interface_role = 'overlay_providers'
		  AND i.agent_id IS NOT NULL
		  AND i.agent_id != ''
	`)
	if err != nil {
		logger.Error("Failed to get overlay agents: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get overlay interfaces", nil)
		return
	}
	defer rows.Close()

	var agentIDs []string
	for rows.Next() {
		var agentID string
		if err := rows.Scan(&agentID); err != nil {
			continue
		}
		agentIDs = append(agentIDs, agentID)
	}

	if len(agentIDs) == 0 {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": true,
			"message": "No overlay interfaces found",
			"synced":  0,
		})
		return
	}

	// Sync status for each agent
	var synced int
	var errors []string
	for _, agentID := range agentIDs {
		if err := api.namespaceManager.SyncOverlayPeerStatus(ctx, agentID); err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", agentID, err))
		} else {
			synced++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": len(errors) == 0,
		"message": fmt.Sprintf("Synced %d/%d agents", synced, len(agentIDs)),
		"synced":  synced,
		"errors":  errors,
	})
}

// RegisterSimplifiedOverlayRoutes registers the simplified overlay provider API routes
func (api *SimplifiedOverlayProviderAPI) RegisterRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	authChain := createSimplifiedOverlayAuthChain(authMiddleware)

	// Provider interfaces
	router.HandleFunc("/api/v1/overlay/interfaces", authChain(api.HandleListProviderInterfaces)).Methods("GET", "OPTIONS")

	// Provider peers
	router.HandleFunc("/api/v1/overlay/providers", authChain(api.HandleListProviderPeers)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/{peer_id:[0-9]+}", authChain(api.HandleGetProviderPeer)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/{peer_id:[0-9]+}", authChain(api.HandleUpdateProviderPeer)).Methods("PATCH", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/{peer_id}/health", authChain(api.HandleHealthCheckProviderPeer)).Methods("POST", "OPTIONS")

	// Activation/deactivation
	router.HandleFunc("/api/v1/overlay/providers/activate", authChain(api.HandleActivateProviderPeer)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/{peer_id}/deactivate", authChain(api.HandleDeactivateProviderPeer)).Methods("POST", "OPTIONS")

	// Provider selection
	router.HandleFunc("/api/v1/overlay/select-provider", authChain(api.HandleSelectBestProvider)).Methods("POST", "OPTIONS")

	// Routing rules
	router.HandleFunc("/api/v1/overlay/routing-rules", authChain(api.HandleGetRoutingRules)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing-rules", authChain(api.HandleSetRoutingRule)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/routing-rules/{rule_id}", authChain(api.HandleDeleteRoutingRule)).Methods("DELETE", "OPTIONS")

	// Status sync - updates connection status for all overlay peers
	router.HandleFunc("/api/v1/overlay/sync-status", authChain(api.HandleSyncOverlayStatus)).Methods("POST", "OPTIONS")

	// Endpoint history - health changes and client routing assignments
	router.HandleFunc("/api/v1/overlay/endpoint-history/unified", authChain(api.historyHandler.HandleGetOverlayEndpointHistory)).Methods("GET", "OPTIONS")
}

// createSimplifiedOverlayAuthChain creates authentication middleware chain
func createSimplifiedOverlayAuthChain(authMiddleware *AuthMiddleware) func(http.HandlerFunc) http.HandlerFunc {
	return func(handler http.HandlerFunc) http.HandlerFunc {
		return authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.RateLimitMiddleware(
					authMiddleware.RequireAdmin(handler))))
	}
}
