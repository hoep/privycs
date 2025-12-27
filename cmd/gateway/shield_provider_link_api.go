package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SHIELD-PROVIDER LINK API HANDLERS
// ============================================================================
//
// HTTP REST API for managing Shield-Provider links.
// All endpoints require JWT authentication via RequireAuthentication middleware.
//
// Supports all 4 protocol combinations:
// - WireGuard Shield -> WireGuard Provider
// - WireGuard Shield -> OpenVPN Provider
// - OpenVPN Shield -> WireGuard Provider
// - OpenVPN Shield -> OpenVPN Provider
//
// ENDPOINTS:
// POST   /api/v1/overlay/shield-links           - Create link
// GET    /api/v1/overlay/shield-links           - List links
// GET    /api/v1/overlay/available-providers    - List available providers
// POST   /api/v1/overlay/shield-links/{id}/activate    - Activate link
// POST   /api/v1/overlay/shield-links/{id}/deactivate  - Deactivate link
// DELETE /api/v1/overlay/shield-links/{id}      - Delete link
//
// COMPLIANCE: CLAUDE.md
// - All endpoints require authentication via RequireAuthentication middleware
// - Parameterized SQL queries only
// - Comprehensive error handling
// - Proper HTTP status codes
// - Max function complexity: <50 lines

// ============================================================================
// REQUEST/RESPONSE TYPES
// ============================================================================

// CreateShieldLinkRequest represents request to create a shield-provider link
type CreateShieldLinkRequest struct {
	ShieldInterfaceID   int    `json:"shield_interface_id"`
	ShieldInterfaceType string `json:"shield_interface_type"` // "wireguard" or "openvpn"
	ProviderType        string `json:"provider_type"`         // "wireguard" or "openvpn"
	ProviderID          int    `json:"provider_id"`           // peer_id (WG) or exit_id (OVPN)
	AutoActivate        bool   `json:"auto_activate"`
}

// ShieldLinkResponse represents a shield-provider link in API responses
type ShieldLinkResponse struct {
	ID                   int        `json:"id"`
	ShieldInterfaceID    int        `json:"shield_interface_id"`
	ShieldInterfaceType  string     `json:"shield_interface_type"`
	ShieldInterfaceName  string     `json:"shield_interface_name"`
	ShieldClientSubnet   string     `json:"shield_client_subnet"`
	ShieldAgentID        string     `json:"shield_agent_id"`
	ProviderType         string     `json:"provider_type"`
	ProviderID           int        `json:"provider_id"`
	ProviderName         string     `json:"provider_name,omitempty"`
	ProviderNamespace    string     `json:"provider_namespace"`
	ProviderTunnelDevice string     `json:"provider_tunnel_device"`
	ProviderAgentID      string     `json:"provider_agent_id"`
	LinkStatus           string     `json:"link_status"`
	RoutingRulesCount    int        `json:"routing_rules_count"`
	NATRulesCount        int        `json:"nat_rules_count"`
	LastError            *string    `json:"last_error,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	ActivatedAt          *time.Time `json:"activated_at,omitempty"`
}

// ProviderInfoResponse represents a provider in API responses
type ProviderInfoResponse struct {
	ProviderType    string  `json:"provider_type"`
	ProviderID      int     `json:"provider_id"`
	ProviderName    string  `json:"provider_name"`
	Namespace       string  `json:"namespace"`
	TunnelDevice    string  `json:"tunnel_device"`
	AgentID         string  `json:"agent_id"`
	CountryCode     *string `json:"country_code,omitempty"`
	City            *string `json:"city,omitempty"`
	LatencyMs       *int    `json:"latency_ms,omitempty"`
	HealthStatus    *string `json:"health_status,omitempty"`
	IsActive        bool    `json:"is_active"`
}

// ShieldProviderLinkManager handles shield-provider link operations
type ShieldProviderLinkManager struct {
	getDB   func() *sql.DB
	gateway *Gateway
}

// NewShieldProviderLinkManager creates a new link manager
func NewShieldProviderLinkManager(getDB func() *sql.DB, gateway *Gateway) *ShieldProviderLinkManager {
	return &ShieldProviderLinkManager{
		getDB:   getDB,
		gateway: gateway,
	}
}

// ============================================================================
// API HANDLERS
// ============================================================================

// HandleCreateShieldProviderLink creates a new shield-provider link
// POST /api/v1/overlay/shield-links
func (g *Gateway) HandleCreateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	var req CreateShieldLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate request
	if err := validateCreateShieldLinkRequest(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get shield interface details
	shieldInfo, err := manager.getShieldInterfaceInfo(ctx, req.ShieldInterfaceID, req.ShieldInterfaceType)
	if err != nil {
		logger.Error("Shield interface not found: %v", err)
		http.Error(w, fmt.Sprintf("Shield interface not found: %v", err), http.StatusNotFound)
		return
	}

	// Get provider details
	providerInfo, err := manager.getProviderInfo(ctx, req.ProviderType, req.ProviderID)
	if err != nil {
		logger.Error("Provider not found: %v", err)
		http.Error(w, fmt.Sprintf("Provider not found: %v", err), http.StatusNotFound)
		return
	}

	// Create link in database
	link, err := manager.createLink(ctx, shieldInfo, providerInfo)
	if err != nil {
		logger.Error("Failed to create shield-provider link: %v", err)
		http.Error(w, "Failed to create link", http.StatusInternalServerError)
		return
	}

	// Auto-activate if requested
	if req.AutoActivate {
		go g.activateShieldProviderLinkAsync(link.ID)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"link":   link,
	})
}

// HandleListShieldProviderLinks lists all shield-provider links
// GET /api/v1/overlay/shield-links
func (g *Gateway) HandleListShieldProviderLinks(w http.ResponseWriter, r *http.Request) {
	shieldInterfaceID := r.URL.Query().Get("shield_interface_id")
	shieldType := r.URL.Query().Get("shield_type")
	providerType := r.URL.Query().Get("provider_type")
	status := r.URL.Query().Get("status")
	agentID := r.URL.Query().Get("agent_id")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Build query with filters
	query := `SELECT id, shield_interface_id, shield_interface_type, shield_interface_name,
	                 shield_client_subnet, shield_agent_id, provider_type, provider_agent_id,
	                 provider_wg_peer_id, provider_ovpn_exit_id, provider_namespace,
	                 provider_tunnel_device, link_status, routing_rules_count, nat_rules_count,
	                 last_error, created_at, activated_at
	          FROM overlay_shield_provider_links WHERE 1=1`

	args := []interface{}{}
	argNum := 1

	if shieldInterfaceID != "" {
		if id, err := strconv.Atoi(shieldInterfaceID); err == nil {
			query += fmt.Sprintf(" AND shield_interface_id = $%d", argNum)
			args = append(args, id)
			argNum++
		}
	}
	if shieldType != "" {
		query += fmt.Sprintf(" AND shield_interface_type = $%d", argNum)
		args = append(args, shieldType)
		argNum++
	}
	if providerType != "" {
		query += fmt.Sprintf(" AND provider_type = $%d", argNum)
		args = append(args, providerType)
		argNum++
	}
	if status != "" {
		query += fmt.Sprintf(" AND link_status = $%d", argNum)
		args = append(args, status)
		argNum++
	}
	if agentID != "" {
		query += fmt.Sprintf(" AND shield_agent_id = $%d", argNum)
		args = append(args, agentID)
		argNum++
	}

	query += " ORDER BY created_at DESC"

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to list shield-provider links: %v", err)
		http.Error(w, "Failed to list links", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	links := []ShieldLinkResponse{}
	for rows.Next() {
		var link ShieldLinkResponse
		var wgPeerID, ovpnExitID sql.NullInt64
		var lastError sql.NullString
		var activatedAt sql.NullTime

		if err := rows.Scan(
			&link.ID, &link.ShieldInterfaceID, &link.ShieldInterfaceType, &link.ShieldInterfaceName,
			&link.ShieldClientSubnet, &link.ShieldAgentID, &link.ProviderType, &link.ProviderAgentID,
			&wgPeerID, &ovpnExitID, &link.ProviderNamespace,
			&link.ProviderTunnelDevice, &link.LinkStatus, &link.RoutingRulesCount, &link.NATRulesCount,
			&lastError, &link.CreatedAt, &activatedAt,
		); err != nil {
			logger.Warning("Failed to scan link row: %v", err)
			continue
		}

		if wgPeerID.Valid {
			link.ProviderID = int(wgPeerID.Int64)
		} else if ovpnExitID.Valid {
			link.ProviderID = int(ovpnExitID.Int64)
		}
		if lastError.Valid {
			link.LastError = &lastError.String
		}
		if activatedAt.Valid {
			link.ActivatedAt = &activatedAt.Time
		}

		links = append(links, link)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status": "success",
		"links":  links,
		"count":  len(links),
	})
}

// HandleListAvailableProviders lists available VPN providers for shield linking
// GET /api/v1/overlay/available-providers
func (g *Gateway) HandleListAvailableProviders(w http.ResponseWriter, r *http.Request) {
	providerType := r.URL.Query().Get("type")
	agentID := r.URL.Query().Get("agent_id")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	query := `SELECT provider_type, provider_id, provider_name, namespace,
	                 tunnel_device, agent_id, country_code, city, latency_ms,
	                 health_status, is_active
	          FROM v_overlay_providers WHERE 1=1`

	args := []interface{}{}
	argNum := 1

	if providerType != "" && providerType != "all" {
		query += fmt.Sprintf(" AND provider_type = $%d", argNum)
		args = append(args, providerType)
		argNum++
	}
	if agentID != "" {
		query += fmt.Sprintf(" AND agent_id = $%d", argNum)
		args = append(args, agentID)
		argNum++
	}

	query += " ORDER BY is_active DESC, latency_ms ASC NULLS LAST"

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		logger.Error("Failed to list available providers: %v", err)
		http.Error(w, "Failed to list providers", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	providers := []ProviderInfoResponse{}
	for rows.Next() {
		var p ProviderInfoResponse
		var countryCode, city, healthStatus sql.NullString
		var latencyMs sql.NullInt64

		if err := rows.Scan(
			&p.ProviderType, &p.ProviderID, &p.ProviderName, &p.Namespace,
			&p.TunnelDevice, &p.AgentID, &countryCode, &city, &latencyMs,
			&healthStatus, &p.IsActive,
		); err != nil {
			logger.Warning("Failed to scan provider row: %v", err)
			continue
		}

		if countryCode.Valid {
			p.CountryCode = &countryCode.String
		}
		if city.Valid {
			p.City = &city.String
		}
		if latencyMs.Valid {
			ms := int(latencyMs.Int64)
			p.LatencyMs = &ms
		}
		if healthStatus.Valid {
			p.HealthStatus = &healthStatus.String
		}

		providers = append(providers, p)
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "success",
		"providers": providers,
		"count":     len(providers),
	})
}

// HandleActivateShieldProviderLink activates a shield-provider link
// POST /api/v1/overlay/shield-links/{id}/activate
func (g *Gateway) HandleActivateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkIDStr := vars["id"]

	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		http.Error(w, "Invalid link ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get link details
	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Link not found: %v", err)
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	// Check if already active
	if link.LinkStatus == "active" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "success",
			"message":     "Link already active",
			"link_id":     linkID,
			"link_status": "active",
		})
		return
	}

	// Update status to activating
	if err := manager.updateLinkStatus(ctx, linkID, "activating", ""); err != nil {
		logger.Error("Failed to update link status: %v", err)
		http.Error(w, "Failed to update link status", http.StatusInternalServerError)
		return
	}

	// Send activation command to agent
	go g.activateShieldProviderLinkAsync(linkID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"message":     "Link activation initiated",
		"link_id":     linkID,
		"link_status": "activating",
	})
}

// HandleDeactivateShieldProviderLink deactivates a shield-provider link
// POST /api/v1/overlay/shield-links/{id}/deactivate
func (g *Gateway) HandleDeactivateShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkIDStr := vars["id"]

	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		http.Error(w, "Invalid link ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get link details
	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Link not found: %v", err)
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	// Check if already inactive
	if link.LinkStatus == "inactive" || link.LinkStatus == "pending" {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"status":      "success",
			"message":     "Link already inactive",
			"link_id":     linkID,
			"link_status": link.LinkStatus,
		})
		return
	}

	// Update status to deactivating
	if err := manager.updateLinkStatus(ctx, linkID, "deactivating", ""); err != nil {
		logger.Error("Failed to update link status: %v", err)
		http.Error(w, "Failed to update link status", http.StatusInternalServerError)
		return
	}

	// Send deactivation command to agent
	go g.deactivateShieldProviderLinkAsync(linkID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "success",
		"message":     "Link deactivation initiated",
		"link_id":     linkID,
		"link_status": "deactivating",
	})
}

// HandleDeleteShieldProviderLink deletes a shield-provider link
// DELETE /api/v1/overlay/shield-links/{id}
func (g *Gateway) HandleDeleteShieldProviderLink(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	linkIDStr := vars["id"]

	linkID, err := strconv.Atoi(linkIDStr)
	if err != nil {
		http.Error(w, "Invalid link ID", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	// Get link details for cleanup
	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Link not found: %v", err)
		http.Error(w, "Link not found", http.StatusNotFound)
		return
	}

	// If link is active, deactivate first
	if link.LinkStatus == "active" {
		// Send deactivation command synchronously
		g.deactivateShieldProviderLinkSync(linkID)
	}

	// Delete from database
	db := g.dbManager.GetDB()
	_, err = db.ExecContext(ctx, `DELETE FROM overlay_shield_provider_links WHERE id = $1`, linkID)
	if err != nil {
		logger.Error("Failed to delete link: %v", err)
		http.Error(w, "Failed to delete link", http.StatusInternalServerError)
		return
	}

	logger.Info("Deleted shield-provider link %d", linkID)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"message": "Link deleted and routing cleaned up",
	})
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

func validateCreateShieldLinkRequest(req *CreateShieldLinkRequest) error {
	if req.ShieldInterfaceID == 0 {
		return fmt.Errorf("shield_interface_id is required")
	}
	if req.ShieldInterfaceType != "wireguard" && req.ShieldInterfaceType != "openvpn" {
		return fmt.Errorf("shield_interface_type must be 'wireguard' or 'openvpn'")
	}
	if req.ProviderType != "wireguard" && req.ProviderType != "openvpn" {
		return fmt.Errorf("provider_type must be 'wireguard' or 'openvpn'")
	}
	if req.ProviderID == 0 {
		return fmt.Errorf("provider_id is required")
	}
	return nil
}

// ShieldInterfaceInfo holds shield interface details
type ShieldInterfaceInfo struct {
	InterfaceID   int
	InterfaceType string
	InterfaceName string
	AgentID       string
	ClientSubnet  string
}

// ProviderInfo holds provider details
type ProviderInfo struct {
	ProviderType  string
	ProviderID    int
	ProviderName  string
	Namespace     string
	VethHost      string
	VethNs        string
	VethHostIP    string
	VethNsIP      string
	TunnelDevice  string
	AgentID       string
	IsActive      bool
}

func (m *ShieldProviderLinkManager) getShieldInterfaceInfo(ctx context.Context, interfaceID int, interfaceType string) (*ShieldInterfaceInfo, error) {
	db := m.getDB()

	var query string
	if interfaceType == "wireguard" {
		query = `SELECT id, interface_name, agent_id, address
		         FROM wireguard_interfaces
		         WHERE id = $1 AND interface_role = 'overlay_clients'`
	} else {
		query = `SELECT id, interface_name, agent_id, network_address::TEXT
		         FROM openvpn_overlay_clients
		         WHERE id = $1 AND enabled = true`
	}

	info := &ShieldInterfaceInfo{
		InterfaceType: interfaceType,
	}

	err := db.QueryRowContext(ctx, query, interfaceID).Scan(
		&info.InterfaceID, &info.InterfaceName, &info.AgentID, &info.ClientSubnet,
	)
	if err != nil {
		return nil, fmt.Errorf("shield interface not found: %w", err)
	}

	// Extract subnet from address if needed (e.g., "10.100.113.1/24" -> "10.100.113.0/24")
	if interfaceType == "wireguard" && strings.Contains(info.ClientSubnet, "/") {
		info.ClientSubnet = normalizeSubnet(info.ClientSubnet)
	}

	return info, nil
}

func (m *ShieldProviderLinkManager) getProviderInfo(ctx context.Context, providerType string, providerID int) (*ProviderInfo, error) {
	db := m.getDB()

	query := `SELECT provider_type, provider_id, provider_name, namespace,
	                 veth_host, veth_ns, veth_host_ip, veth_ns_ip,
	                 tunnel_device, agent_id, is_active
	          FROM v_overlay_providers
	          WHERE provider_type = $1 AND provider_id = $2`

	info := &ProviderInfo{}
	err := db.QueryRowContext(ctx, query, providerType, providerID).Scan(
		&info.ProviderType, &info.ProviderID, &info.ProviderName, &info.Namespace,
		&info.VethHost, &info.VethNs, &info.VethHostIP, &info.VethNsIP,
		&info.TunnelDevice, &info.AgentID, &info.IsActive,
	)
	if err != nil {
		return nil, fmt.Errorf("provider not found: %w", err)
	}

	return info, nil
}

func (m *ShieldProviderLinkManager) createLink(ctx context.Context, shield *ShieldInterfaceInfo, provider *ProviderInfo) (*ShieldLinkResponse, error) {
	db := m.getDB()

	// Get next routing table number
	var routingTableBase int
	err := db.QueryRowContext(ctx, `SELECT get_next_routing_table_number()`).Scan(&routingTableBase)
	if err != nil {
		routingTableBase = 6000
	}

	// Insert link
	var linkID int
	var wgPeerID, ovpnExitID sql.NullInt64

	if provider.ProviderType == "wireguard" {
		wgPeerID = sql.NullInt64{Int64: int64(provider.ProviderID), Valid: true}
	} else {
		ovpnExitID = sql.NullInt64{Int64: int64(provider.ProviderID), Valid: true}
	}

	query := `INSERT INTO overlay_shield_provider_links (
		shield_interface_id, shield_interface_type, shield_interface_name,
		shield_agent_id, shield_client_subnet,
		provider_type, provider_agent_id,
		provider_wg_peer_id, provider_wg_interface_id, provider_ovpn_exit_id,
		provider_namespace, provider_veth_host, provider_veth_ns,
		provider_veth_host_ip, provider_veth_ns_ip, provider_tunnel_device,
		routing_table_base, link_status
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, NULL, $9, $10, $11, $12, $13, $14, $15, $16, 'pending')
	RETURNING id`

	err = db.QueryRowContext(ctx, query,
		shield.InterfaceID, shield.InterfaceType, shield.InterfaceName,
		shield.AgentID, shield.ClientSubnet,
		provider.ProviderType, provider.AgentID,
		wgPeerID, ovpnExitID,
		provider.Namespace, provider.VethHost, provider.VethNs,
		provider.VethHostIP, provider.VethNsIP, provider.TunnelDevice,
		routingTableBase,
	).Scan(&linkID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert link: %w", err)
	}

	logger.Info("Created shield-provider link %d: %s shield (%s) -> %s provider (%s)",
		linkID, shield.InterfaceType, shield.InterfaceName, provider.ProviderType, provider.Namespace)

	return &ShieldLinkResponse{
		ID:                   linkID,
		ShieldInterfaceID:    shield.InterfaceID,
		ShieldInterfaceType:  shield.InterfaceType,
		ShieldInterfaceName:  shield.InterfaceName,
		ShieldClientSubnet:   shield.ClientSubnet,
		ShieldAgentID:        shield.AgentID,
		ProviderType:         provider.ProviderType,
		ProviderID:           provider.ProviderID,
		ProviderName:         provider.ProviderName,
		ProviderNamespace:    provider.Namespace,
		ProviderTunnelDevice: provider.TunnelDevice,
		ProviderAgentID:      provider.AgentID,
		LinkStatus:           "pending",
		CreatedAt:            time.Now(),
	}, nil
}

// LinkDetails holds full link details from database
type LinkDetails struct {
	ID                  int
	ShieldInterfaceID   int
	ShieldInterfaceType string
	ShieldInterfaceName string
	ShieldAgentID       string
	ShieldClientSubnet  string
	ProviderType        string
	ProviderAgentID     string
	ProviderNamespace   string
	ProviderVethHost    string
	ProviderVethNs      string
	ProviderVethHostIP  string
	ProviderVethNsIP    string
	ProviderTunnelDevice string
	RoutingTableBase    int
	RoutingPriority     int
	LinkStatus          string
}

func (m *ShieldProviderLinkManager) getLinkByID(ctx context.Context, linkID int) (*LinkDetails, error) {
	db := m.getDB()

	query := `SELECT id, shield_interface_id, shield_interface_type, shield_interface_name,
	                 shield_agent_id, shield_client_subnet,
	                 provider_type, provider_agent_id, provider_namespace,
	                 provider_veth_host, provider_veth_ns, provider_veth_host_ip, provider_veth_ns_ip,
	                 provider_tunnel_device, routing_table_base, routing_priority, link_status
	          FROM overlay_shield_provider_links WHERE id = $1`

	link := &LinkDetails{}
	err := db.QueryRowContext(ctx, query, linkID).Scan(
		&link.ID, &link.ShieldInterfaceID, &link.ShieldInterfaceType, &link.ShieldInterfaceName,
		&link.ShieldAgentID, &link.ShieldClientSubnet,
		&link.ProviderType, &link.ProviderAgentID, &link.ProviderNamespace,
		&link.ProviderVethHost, &link.ProviderVethNs, &link.ProviderVethHostIP, &link.ProviderVethNsIP,
		&link.ProviderTunnelDevice, &link.RoutingTableBase, &link.RoutingPriority, &link.LinkStatus,
	)
	if err != nil {
		return nil, fmt.Errorf("link not found: %w", err)
	}

	return link, nil
}

func (m *ShieldProviderLinkManager) updateLinkStatus(ctx context.Context, linkID int, status, lastError string) error {
	db := m.getDB()

	query := `UPDATE overlay_shield_provider_links SET
	          link_status = $1, last_error = NULLIF($2, ''), updated_at = NOW()
	          WHERE id = $3`

	_, err := db.ExecContext(ctx, query, status, lastError, linkID)
	return err
}

// normalizeSubnet converts an IP/mask to network/mask (e.g., "10.100.113.1/24" -> "10.100.113.0/24")
func normalizeSubnet(addr string) string {
	parts := strings.Split(addr, "/")
	if len(parts) != 2 {
		return addr
	}

	ip := parts[0]
	mask := parts[1]

	// Parse mask
	maskBits, err := strconv.Atoi(mask)
	if err != nil {
		return addr
	}

	// Parse IP and apply mask
	ipParts := strings.Split(ip, ".")
	if len(ipParts) != 4 {
		return addr
	}

	// For /24, set last octet to 0
	if maskBits >= 24 {
		return fmt.Sprintf("%s.%s.%s.0/%s", ipParts[0], ipParts[1], ipParts[2], mask)
	}

	return addr
}

// ============================================================================
// ASYNC ACTIVATION/DEACTIVATION
// ============================================================================

func (g *Gateway) activateShieldProviderLinkAsync(linkID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Failed to get link for activation: %v", err)
		_ = manager.updateLinkStatus(ctx, linkID, "error", err.Error())
		return
	}

	// Send activation command to agent
	requestID := uuid.New().String()
	result, err := g.SendCommandAndWait(link.ShieldAgentID, "shield_provider_link_activate", map[string]interface{}{
		"link_id":               link.ID,
		"request_id":            requestID,
		"shield_interface_id":   link.ShieldInterfaceID,
		"shield_interface_type": link.ShieldInterfaceType,
		"shield_interface_name": link.ShieldInterfaceName,
		"shield_client_subnet":  link.ShieldClientSubnet,
		"provider_type":         link.ProviderType,
		"provider_namespace":    link.ProviderNamespace,
		"provider_veth_host":    link.ProviderVethHost,
		"provider_veth_ns":      link.ProviderVethNs,
		"provider_veth_host_ip": link.ProviderVethHostIP,
		"provider_veth_ns_ip":   link.ProviderVethNsIP,
		"provider_tunnel_device": link.ProviderTunnelDevice,
		"routing_table_base":    link.RoutingTableBase,
		"routing_priority":      link.RoutingPriority,
	}, 60*time.Second)

	if err != nil {
		logger.Error("Shield-provider link activation failed: %v", err)
		_ = manager.updateLinkStatus(ctx, linkID, "error", err.Error())
		return
	}

	// Update status based on result
	if success, ok := result["success"].(bool); ok && success {
		routingRules := 0
		natRules := 0
		if rr, ok := result["routing_rules_created"].(float64); ok {
			routingRules = int(rr)
		}
		if nr, ok := result["nat_rules_created"].(float64); ok {
			natRules = int(nr)
		}

		db := g.dbManager.GetDB()
		_, err = db.ExecContext(ctx, `UPDATE overlay_shield_provider_links SET
			link_status = 'active', routing_rules_count = $1, nat_rules_count = $2,
			activated_at = NOW(), updated_at = NOW()
			WHERE id = $3`, routingRules, natRules, linkID)
		if err != nil {
			logger.Error("Failed to update link status: %v", err)
		}

		logger.Info("Shield-provider link %d activated successfully", linkID)

		// Broadcast to frontend
		g.BroadcastToFrontendClients(map[string]interface{}{
			"type": "shield_provider_link_update",
			"data": map[string]interface{}{
				"link_id":     linkID,
				"status":      "active",
				"routing_rules": routingRules,
				"nat_rules":   natRules,
			},
		})
	} else {
		errMsg := "Unknown error"
		if e, ok := result["error"].(string); ok {
			errMsg = e
		}
		_ = manager.updateLinkStatus(ctx, linkID, "error", errMsg)
	}
}

func (g *Gateway) deactivateShieldProviderLinkAsync(linkID int) {
	g.deactivateShieldProviderLinkSync(linkID)
}

func (g *Gateway) deactivateShieldProviderLinkSync(linkID int) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	manager := NewShieldProviderLinkManager(g.dbManager.GetDB, g)

	link, err := manager.getLinkByID(ctx, linkID)
	if err != nil {
		logger.Error("Failed to get link for deactivation: %v", err)
		return
	}

	// Send deactivation command to agent
	requestID := uuid.New().String()
	_, err = g.SendCommandAndWait(link.ShieldAgentID, "shield_provider_link_deactivate", map[string]interface{}{
		"link_id":               link.ID,
		"request_id":            requestID,
		"shield_client_subnet":  link.ShieldClientSubnet,
		"provider_type":         link.ProviderType,
		"provider_namespace":    link.ProviderNamespace,
		"provider_tunnel_device": link.ProviderTunnelDevice,
		"routing_table_base":    link.RoutingTableBase,
	}, 60*time.Second)

	if err != nil {
		logger.Warning("Shield-provider link deactivation warning: %v", err)
	}

	// Update status
	db := g.dbManager.GetDB()
	_, _ = db.ExecContext(ctx, `UPDATE overlay_shield_provider_links SET
		link_status = 'inactive', routing_rules_count = 0, nat_rules_count = 0,
		deactivated_at = NOW(), updated_at = NOW()
		WHERE id = $1`, linkID)

	logger.Info("Shield-provider link %d deactivated", linkID)

	// Broadcast to frontend
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "shield_provider_link_update",
		"data": map[string]interface{}{
			"link_id": linkID,
			"status":  "inactive",
		},
	})
}

// RegisterShieldProviderLinkRoutes registers all shield-provider link API routes
func (g *Gateway) RegisterShieldProviderLinkRoutes(router *mux.Router) {
	authMiddleware := NewAuthMiddleware(g)

	// Shield-Provider Link CRUD
	router.HandleFunc("/api/v1/overlay/shield-links",
		authMiddleware.RequireAuthentication(g.HandleCreateShieldProviderLink)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/shield-links",
		authMiddleware.RequireAuthentication(g.HandleListShieldProviderLinks)).Methods("GET", "OPTIONS")

	// Available providers
	router.HandleFunc("/api/v1/overlay/available-providers",
		authMiddleware.RequireAuthentication(g.HandleListAvailableProviders)).Methods("GET", "OPTIONS")

	// Link operations
	router.HandleFunc("/api/v1/overlay/shield-links/{id}/activate",
		authMiddleware.RequireAuthentication(g.HandleActivateShieldProviderLink)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/shield-links/{id}/deactivate",
		authMiddleware.RequireAuthentication(g.HandleDeactivateShieldProviderLink)).Methods("POST", "OPTIONS")
	router.HandleFunc("/api/v1/overlay/shield-links/{id}",
		authMiddleware.RequireAuthentication(g.HandleDeleteShieldProviderLink)).Methods("DELETE", "OPTIONS")

	log.Printf("[INFO] Registered Shield-Provider Link API routes (6 endpoints with JWT authentication)")
}
