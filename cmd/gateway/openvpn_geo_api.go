package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// OPENVPN GEO-LOCATION GRAPH API
// ============================================================================
//
// This endpoint provides geo-location graph data for OpenVPN clients visualization.
// Returns nodes (interfaces, clients) and links for ECharts graph display.
// Mirrors the WireGuard peers/geo-graph API structure for consistency.

// RegisterOpenVPNGeoRoutes registers OpenVPN geo-location API routes
func (g *Gateway) RegisterOpenVPNGeoRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/openvpn/clients/geo-graph",
		authMiddleware.RequireAuthentication(g.HandleOpenVPNClientsGeoGraph)).Methods("GET")
}

// HandleOpenVPNClientsGeoGraph returns geo-location graph data for OpenVPN clients visualization
func (g *Gateway) HandleOpenVPNClientsGeoGraph(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
		return
	}

	response, err := g.buildOpenVPNClientsGeoGraph(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to build OpenVPN clients geo graph: %v", err)
		http.Error(w, `{"error":"failed to build geo graph"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// buildOpenVPNClientsGeoGraph constructs the graph data from database
func (g *Gateway) buildOpenVPNClientsGeoGraph(ctx context.Context) (*GeoGraphResponse, error) {
	db := g.dbManager.GetDB()

	// Track nodes and links
	interfaceMap := make(map[int]bool)
	nodes := []GeoGraphNode{}
	links := []GeoGraphLink{}

	// Get interface public IPs from agent_configurations table
	agentIPs := make(map[string]string)
	ipQuery := `SELECT agent_id, public_ipv4, public_fqdn FROM agent_configurations`
	ipRows, err := db.QueryContext(ctx, ipQuery)
	if err != nil {
		log.Printf("[WARN] Failed to query agent IPs for OpenVPN: %v", err)
	} else {
		defer ipRows.Close()
		for ipRows.Next() {
			var (
				agentID    string
				publicIPv4 *string
				publicFQDN *string
			)
			if err := ipRows.Scan(&agentID, &publicIPv4, &publicFQDN); err == nil {
				if publicIPv4 != nil && *publicIPv4 != "" {
					agentIPs[agentID] = *publicIPv4
				} else if publicFQDN != nil && *publicFQDN != "" {
					resolvedIP := resolveHostToIP(*publicFQDN)
					if resolvedIP != "" {
						agentIPs[agentID] = resolvedIP
					}
				}
			}
		}
	}

	// Query OpenVPN interfaces and their clients
	query := `
		SELECT
			i.id as interface_id,
			i.interface_name,
			i.interface_role,
			i.agent_id,
			i.status,
			i.listen_address,
			i.listen_port,
			c.id as client_id,
			c.client_name,
			c.certificate_cn,
			c.is_connected,
			c.real_address,
			c.virtual_address,
			c.connected_since
		FROM openvpn_interfaces i
		LEFT JOIN openvpn_clients c ON c.interface_id = i.id
		WHERE i.status = 'active'
		ORDER BY i.agent_id, i.id, c.id
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var (
			interfaceID    int
			interfaceName  string
			interfaceRole  *string
			agentID        string
			status         string
			listenAddress  *string
			listenPort     *int
			clientID       *int
			clientName     *string
			certificateCN  *string
			isConnected    *bool
			realAddress    *string
			virtualAddress *string
			connectedSince *time.Time
		)

		err := rows.Scan(
			&interfaceID,
			&interfaceName,
			&interfaceRole,
			&agentID,
			&status,
			&listenAddress,
			&listenPort,
			&clientID,
			&clientName,
			&certificateCN,
			&isConnected,
			&realAddress,
			&virtualAddress,
			&connectedSince,
		)
		if err != nil {
			log.Printf("[ERROR] Failed to scan OpenVPN row: %v", err)
			continue
		}

		// Add interface node if not exists
		if !interfaceMap[interfaceID] {
			// Get interface IP (use agent's public IP)
			interfaceIP := agentIPs[agentID]
			if interfaceIP == "" {
				interfaceIP = "127.0.0.1"
			}

			iRole := "server"
			if interfaceRole != nil && *interfaceRole != "" {
				iRole = *interfaceRole
			}

			// Category: 0=Interface-Server, 1=Interface-Overlay
			categoryIdx := 0
			if iRole == "overlay_providers" || iRole == "overlay" {
				categoryIdx = 1
			}

			log.Printf("[DEBUG] Adding OpenVPN interface node: id=%d, name=%s, role=%s, ip=%s", interfaceID, interfaceName, iRole, interfaceIP)

			nodes = append(nodes, GeoGraphNode{
				ID:            "interface-" + strconv.Itoa(interfaceID),
				Name:          interfaceName,
				Type:          "interface",
				IP:            interfaceIP,
				InterfaceType: "openvpn",
				InterfaceRole: iRole,
				SymbolSize:    30,
				Category:      categoryIdx,
			})

			interfaceMap[interfaceID] = true
		}

		// Add client node if exists
		if clientID != nil {
			cName := "Client"
			if clientName != nil && *clientName != "" {
				cName = *clientName
			} else if certificateCN != nil && *certificateCN != "" {
				cName = *certificateCN
			}

			// Get client IP from real_address (strip port if present)
			clientIP := ""
			if realAddress != nil && *realAddress != "" {
				clientIP = extractIPFromAddress(*realAddress)
			}

			connected := false
			if isConnected != nil {
				connected = *isConnected
			}

			// Category: 2=Client-Connected, 3=Client-Disconnected
			categoryIdx := 3
			if connected {
				categoryIdx = 2
			}

			nodes = append(nodes, GeoGraphNode{
				ID:            "client-" + strconv.Itoa(*clientID),
				Name:          cName,
				Type:          "peer", // Use "peer" type for compatibility with PeersGeoGraph renderer
				IP:            clientIP,
				Endpoint:      stringPtrValue(realAddress),
				InterfaceID:   interfaceID,
				InterfaceType: "openvpn",
				InterfaceRole: stringPtrValue(interfaceRole),
				PeerType:      "client",
				IsConnected:   connected,
				SymbolSize:    20,
				Category:      categoryIdx,
			})

			// Link client to interface
			links = append(links, GeoGraphLink{
				Source: "interface-" + strconv.Itoa(interfaceID),
				Target: "client-" + strconv.Itoa(*clientID),
			})
		}
	}

	// Build categories (matching OpenVPN theme - orange)
	categories := []GeoGraphCategory{
		{Name: "OpenVPN Interface"},
		{Name: "OpenVPN Overlay"},
		{Name: "Client - Connected"},
		{Name: "Client - Disconnected"},
	}

	return &GeoGraphResponse{
		Nodes:      nodes,
		Links:      links,
		Categories: categories,
	}, nil
}

// extractIPFromAddress extracts IP from address string (removes port and CIDR notation)
func extractIPFromAddress(address string) string {
	if address == "" {
		return ""
	}

	// Remove port (e.g., "1.2.3.4:12345" -> "1.2.3.4")
	if idx := strings.LastIndex(address, ":"); idx != -1 {
		// Check if this looks like IPv6 or IP:port
		if !strings.Contains(address[:idx], ":") {
			address = address[:idx]
		}
	}

	// Remove CIDR notation (e.g., "1.2.3.4/32" -> "1.2.3.4")
	if idx := strings.Index(address, "/"); idx != -1 {
		address = address[:idx]
	}

	return address
}

// stringPtrValue safely gets string value from pointer (local helper)
func stringPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
