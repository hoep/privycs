package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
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

	// Use the overlay_provider_peers view (dynamic filter built in the repo)
	rows, err := repository.NewOverlayRoutingSQL(db).ListProviderPeersRows(r.Context(), repository.ProviderPeerListFilter{
		InterfaceID: interfaceID,
		CountryCode: countryCode,
		HealthyOnly: healthyOnly,
	})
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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to list provider peers: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list provider peers", nil)
		return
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

	err = repository.NewOverlayRoutingSQL(db).GetProviderPeerByIDRow(r.Context(), peerID).Scan(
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
	interfaceID, err := repository.NewOverlayRoutingSQL(db).GetProviderPeerInterfaceID(r.Context(), req.PeerID)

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
	interfaceID, err := repository.NewWireGuardSQL(db).GetPeerInterfaceID(r.Context(), peerID)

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
	_ = repository.NewOverlayRoutingSQL(db).SetPeerOfflineHealth(r.Context(), peerID)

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
	err = repository.NewOverlayRoutingSQL(db).UpdateProviderPeerMetadata(r.Context(),
		req.CountryCode, req.City, req.LatencyMs, peerID)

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
	err := repository.NewOverlayRoutingSQL(db).SelectBestProviderPeerRow(r.Context(),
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

	err = repository.NewOverlayRoutingSQL(db).GetProviderPeerByIDRow(r.Context(), int(peerID.Int64)).Scan(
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

	overlayRepo := repository.NewOverlayRoutingSQL(db)

	// Get exit peer details for history logging
	var exitPeerName, exitEndpoint, exitCountry string
	var exitLatency sql.NullFloat64
	_ = overlayRepo.GetExitPeerHistoryDetailsRow(r.Context(), req.RoutingProviderPeerID).
		Scan(&exitPeerName, &exitEndpoint, &exitCountry, &exitLatency)

	// Upsert the routing rule
	var ruleID int
	if req.PeerID != nil {
		err := overlayRepo.UpsertRoutingRuleByPeerRow(r.Context(),
			req.ServerInterfaceID, *req.PeerID, req.RoutingProviderPeerID, req.RoutingPolicy, req.Priority).Scan(&ruleID)
		if err != nil {
			logger.Error("Failed to set routing rule: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to set routing rule", nil)
			return
		}

		// Log client assignment to history
		clientPeerName, _ := repository.NewWireGuardSQL(db).GetPeerName(r.Context(), *req.PeerID)

		var latencyVal interface{} = nil
		if exitLatency.Valid {
			latencyVal = exitLatency.Float64
		}
		_ = overlayRepo.InsertClientAssignmentHistory(r.Context(),
			*req.PeerID, clientPeerName, req.RoutingProviderPeerID, exitPeerName, exitEndpoint, exitCountry, req.RoutingPolicy, latencyVal)
	} else {
		err := overlayRepo.UpsertRoutingRuleByCountryRow(r.Context(),
			req.ServerInterfaceID, req.PeerCountryCode, req.RoutingProviderPeerID, req.RoutingPolicy, req.Priority).Scan(&ruleID)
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

	rows, err := repository.NewOverlayRoutingSQL(db).ListRoutingRulesByInterfaceRows(r.Context(), interfaceID)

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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get routing rules: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get routing rules", nil)
		return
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

	rowsAffected, err := repository.NewOverlayRoutingSQL(db).DeleteRoutingRuleByID(r.Context(), ruleID)
	if err != nil {
		logger.Error("Failed to delete routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete routing rule", nil)
		return
	}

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
	err = repository.NewOverlayRoutingSQL(db).GetPeerNamespaceAndHealthRow(r.Context(), peerID).
		Scan(&namespace, &currentHealthStatus)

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
	_ = repository.NewOverlayRoutingSQL(db).TouchPeerHealthCheck(r.Context(), peerID)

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
	rows, err := repository.NewOverlayRoutingSQL(db).ListProviderInterfacesMultiProtocolRows(r.Context())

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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to list provider interfaces: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list provider interfaces", nil)
		return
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
	rows, err := repository.NewOverlayRoutingSQL(db).ListOverlayProviderAgentIDsRows(ctx)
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
	if err := rows.Err(); err != nil {
		logger.Error("Failed to get overlay agents: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get overlay interfaces", nil)
		return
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

	// Provider server catalog (provider_catalog_api.go)
	router.HandleFunc("/api/v1/overlay/providers/interfaces/{id:[0-9]+}/catalog", authChain(api.HandleGetProviderCatalog)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/interfaces/{id:[0-9]+}/catalog", authChain(api.HandleUpdateProviderCatalog)).Methods("PUT", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/catalog-status", authChain(api.HandleListExitCatalogStatus)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/interfaces/{id:[0-9]+}/catalog/exits/{exitId:[0-9]+}", authChain(api.HandleSetExitCatalogExcluded)).Methods("PUT", "OPTIONS")
	// Provider accounts (provider_accounts_api.go)
	router.HandleFunc("/api/v1/overlay/providers/accounts", authChain(api.HandleListProviderAccounts)).Methods("GET", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/accounts", authChain(api.HandleCreateProviderAccount)).Methods("POST")
	router.HandleFunc("/api/v1/overlay/providers/accounts/{id:[0-9]+}", authChain(api.HandleDeleteProviderAccount)).Methods("DELETE", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/providers/accounts/{id:[0-9]+}/sync", authChain(api.HandleSyncProviderAccount)).Methods("POST", "OPTIONS")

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
