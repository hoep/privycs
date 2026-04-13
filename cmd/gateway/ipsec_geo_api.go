package main

import (
	"context"
	"encoding/json"
	"github.com/hoep/privycs/pkg/logger"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// IPSEC GEO-LOCATION GRAPH API
// ============================================================================
//
// This endpoint provides geo-location graph data for IPSec clients visualization.
// Returns nodes (interfaces, connections) and links for ECharts graph display.
// Mirrors the OpenVPN/WireGuard geo-graph API structure for consistency.

// RegisterIPSecGeoRoutes registers IPSec geo-location API routes
func (g *Gateway) RegisterIPSecGeoRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/ipsec/clients/geo-graph",
		authMiddleware.RequireAdmin(g.HandleIPSecClientsGeoGraph)).Methods("GET")
}

// HandleIPSecClientsGeoGraph returns geo-location graph data for IPSec clients visualization
func (g *Gateway) HandleIPSecClientsGeoGraph(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, ok := GetUserClaims(r)
	if !ok {
		respondWithError(w, http.StatusUnauthorized, "authentication required", nil)
		return
	}

	response, err := g.buildIPSecClientsGeoGraph(ctx)
	if err != nil {
		logger.Error("Failed to build IPSec clients geo graph: %v", err)
		respondWithError(w, http.StatusInternalServerError, "failed to build geo graph", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// buildIPSecClientsGeoGraph constructs the graph data from database
func (g *Gateway) buildIPSecClientsGeoGraph(ctx context.Context) (*GeoGraphResponse, error) {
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
		logger.Warning("Failed to query agent IPs for IPSec: %v", err)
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

	// Query IPSec interfaces and their connections
	query := `
		SELECT
			i.id as interface_id,
			i.interface_name,
			i.interface_type,
			i.interface_role,
			i.agent_id,
			i.status,
			i.listen_port,
			c.id as connection_id,
			c.connection_name,
			c.remote_address,
			c.remote_id,
			c.is_connected,
			c.connected_since
		FROM ipsec_interfaces i
		LEFT JOIN ipsec_connections c ON c.interface_id = i.id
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
			interfaceType  *string
			interfaceRole  *string
			agentID        string
			status         string
			listenPort     *int
			connectionID   *int
			connectionName *string
			remoteAddress  *string
			remoteID       *string
			isConnected    *bool
			connectedSince *time.Time
		)

		err := rows.Scan(
			&interfaceID,
			&interfaceName,
			&interfaceType,
			&interfaceRole,
			&agentID,
			&status,
			&listenPort,
			&connectionID,
			&connectionName,
			&remoteAddress,
			&remoteID,
			&isConnected,
			&connectedSince,
		)
		if err != nil {
			logger.Error("Failed to scan IPSec row: %v", err)
			continue
		}

		// Add interface node if not exists
		if !interfaceMap[interfaceID] {
			interfaceIP := agentIPs[agentID]
			if interfaceIP == "" {
				interfaceIP = "127.0.0.1"
			}

			iRole := "roadwarrior"
			if interfaceRole != nil && *interfaceRole != "" {
				iRole = *interfaceRole
			}

			iType := "ikev2"
			if interfaceType != nil && *interfaceType != "" {
				iType = *interfaceType
			}

			// Category: 0=IPSec Road Warrior, 1=IPSec Site-to-Site, 2=IPSec Overlay
			categoryIdx := 0
			switch iRole {
			case "site-to-site":
				categoryIdx = 1
			case "overlay_clients", "overlay_providers", "overlay":
				categoryIdx = 2
			}

			nodes = append(nodes, GeoGraphNode{
				ID:            "interface-" + strconv.Itoa(interfaceID),
				Name:          interfaceName,
				Type:          "interface",
				IP:            interfaceIP,
				InterfaceType: iType,
				InterfaceRole: iRole,
				SymbolSize:    30,
				Category:      categoryIdx,
			})

			interfaceMap[interfaceID] = true
		}

		// Add connection node if exists
		if connectionID != nil {
			cName := "Connection"
			if connectionName != nil && *connectionName != "" {
				cName = *connectionName
			} else if remoteID != nil && *remoteID != "" {
				cName = *remoteID
			}

			// Get connection IP from remote_address
			clientIP := ""
			if remoteAddress != nil && *remoteAddress != "" {
				clientIP = ipsecExtractIP(*remoteAddress)
			}

			connected := false
			if isConnected != nil {
				connected = *isConnected
			}

			// Category: 3=Client-Connected, 4=Client-Disconnected
			categoryIdx := 4
			if connected {
				categoryIdx = 3
			}

			nodes = append(nodes, GeoGraphNode{
				ID:            "ipsec-conn-" + strconv.Itoa(*connectionID),
				Name:          cName,
				Type:          "peer",
				IP:            clientIP,
				Endpoint:      ipsecStringPtrVal(remoteAddress),
				InterfaceID:   interfaceID,
				InterfaceType: "ipsec",
				InterfaceRole: ipsecStringPtrVal(interfaceRole),
				PeerType:      "client",
				IsConnected:   connected,
				SymbolSize:    20,
				Category:      categoryIdx,
			})

			// Link connection to interface
			links = append(links, GeoGraphLink{
				Source: "interface-" + strconv.Itoa(interfaceID),
				Target: "ipsec-conn-" + strconv.Itoa(*connectionID),
			})
		}
	}

	// Build categories (matching IPSec theme - blue/indigo)
	categories := []GeoGraphCategory{
		{Name: "IPSec Road Warrior"},
		{Name: "IPSec Site-to-Site"},
		{Name: "IPSec Overlay"},
		{Name: "Client - Connected"},
		{Name: "Client - Disconnected"},
	}

	return &GeoGraphResponse{
		Nodes:      nodes,
		Links:      links,
		Categories: categories,
	}, nil
}

// ipsecExtractIP extracts IP from address string (removes port and CIDR notation)
func ipsecExtractIP(address string) string {
	if address == "" {
		return ""
	}

	// Remove port (e.g., "1.2.3.4:12345" -> "1.2.3.4")
	if idx := strings.LastIndex(address, ":"); idx != -1 {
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

// ipsecStringPtrVal safely gets string value from pointer
func ipsecStringPtrVal(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
