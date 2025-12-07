package main

import (
	"context"
	"encoding/json"
	"log"
	"net"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// PEERS GEO-LOCATION GRAPH API
// ============================================================================
//
// This endpoint provides geo-location graph data for peers visualization.
// Returns nodes (agents, interfaces, peers) and links for ECharts graph display.

// GeoGraphNode represents a node in the geo-location graph
type GeoGraphNode struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	Type          string  `json:"type"` // "agent", "interface", "peer"
	IP            string  `json:"ip,omitempty"`
	Endpoint      string  `json:"endpoint,omitempty"`       // For peer nodes - full endpoint with port
	InterfaceID   int     `json:"interface_id,omitempty"`   // For peer nodes - which interface they belong to
	InterfaceType string  `json:"interface_type,omitempty"` // For interface/peer nodes
	InterfaceRole string  `json:"interface_role,omitempty"` // For interface/peer nodes
	PeerType      string  `json:"peer_type,omitempty"`      // "client", "router"
	IsConnected   bool    `json:"is_connected,omitempty"`   // For peer nodes
	HealthStatus  string  `json:"health_status,omitempty"`  // For peer nodes - "healthy", "unhealthy", "unknown"
	LatencyMs     float64 `json:"latency_ms,omitempty"`     // For peer nodes - latency in milliseconds
	SymbolSize    int     `json:"symbolSize"`
	Category      int     `json:"category"` // Index in categories array
}

// GeoGraphLink represents a connection between nodes
type GeoGraphLink struct {
	Source string `json:"source"`
	Target string `json:"target"`
}

// GeoGraphCategory represents a category for graph legend
type GeoGraphCategory struct {
	Name string `json:"name"`
}

// GeoGraphResponse represents the complete graph data response
type GeoGraphResponse struct {
	Nodes      []GeoGraphNode     `json:"nodes"`
	Links      []GeoGraphLink     `json:"links"`
	Categories []GeoGraphCategory `json:"categories"`
}

// RegisterPeersGeoRoutes registers peers geo-location API routes
func (g *Gateway) RegisterPeersGeoRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/peers/geo-graph",
		authMiddleware.RequireAuthentication(g.HandlePeersGeoGraph)).Methods("GET")
}

// HandlePeersGeoGraph returns geo-location graph data for peers visualization
func (g *Gateway) HandlePeersGeoGraph(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	_, ok := GetUserClaims(r)
	if !ok {
		http.Error(w, `{"error":"authentication required"}`, http.StatusUnauthorized)
		return
	}

	response, err := g.buildPeersGeoGraph(ctx)
	if err != nil {
		log.Printf("[ERROR] Failed to build peers geo graph: %v", err)
		http.Error(w, `{"error":"failed to build geo graph"}`, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
}

// resolveHostToIP resolves a hostname or returns the IP if already an IP address
func resolveHostToIP(host string) string {
	if host == "" {
		return ""
	}

	// Check if it's already an IP address
	if net.ParseIP(host) != nil {
		return host
	}

	// It's a hostname, resolve it
	ips, err := net.LookupIP(host)
	if err != nil {
		log.Printf("[WARN] Failed to resolve hostname %s: %v", host, err)
		return ""
	}

	// Return first IPv4 address
	for _, ip := range ips {
		if ipv4 := ip.To4(); ipv4 != nil {
			log.Printf("[DEBUG] Resolved %s to %s", host, ipv4.String())
			return ipv4.String()
		}
	}

	// Fallback to first IP (might be IPv6)
	if len(ips) > 0 {
		log.Printf("[DEBUG] Resolved %s to %s (IPv6)", host, ips[0].String())
		return ips[0].String()
	}

	return ""
}

// buildPeersGeoGraph constructs the graph data from database
func (g *Gateway) buildPeersGeoGraph(ctx context.Context) (*GeoGraphResponse, error) {
	db := g.dbManager.GetDB()

	// Query to get all data: agents, interfaces, and peers with geo IPs
	query := `
		SELECT
			i.id as interface_id,
			i.interface_name,
			i.interface_type,
			i.interface_role,
			i.agent_id,
			p.id as peer_id,
			p.peer_name,
			p.peer_type,
			p.public_key,
			p.endpoint,
			p.last_handshake,
			COALESCE(
				NULLIF(SPLIT_PART(p.endpoint, ':', 1), ''),
				NULLIF(p.endpoint, '')
			) as connected_ip,
			COALESCE(p.latency_ms, 0) as latency_ms,
			p.health_status
		FROM wireguard_interfaces i
		LEFT JOIN wireguard_peers p ON p.interface_id = i.id
		ORDER BY i.agent_id, i.id, p.id
	`

	rows, err := db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// Build graph structure
	agentMap := make(map[string]bool)
	interfaceMap := make(map[int]bool)
	nodes := []GeoGraphNode{}
	links := []GeoGraphLink{}

	// Track agent IPs for geolocation
	agentIPs := make(map[string]string)

	// Get agent public IPs from agent_configurations table
	ipQuery := `SELECT agent_id, public_ipv4, public_fqdn FROM agent_configurations`
	ipRows, err := db.QueryContext(ctx, ipQuery)
	if err != nil {
		log.Printf("[WARN] Failed to query agent IPs: %v", err)
	} else {
		defer ipRows.Close()
		for ipRows.Next() {
			var (
				agentID    string
				publicIPv4 *string
				publicFQDN *string
			)
			if err := ipRows.Scan(&agentID, &publicIPv4, &publicFQDN); err == nil {
				// Prefer public_ipv4, fallback to resolved FQDN
				if publicIPv4 != nil && *publicIPv4 != "" {
					agentIPs[agentID] = *publicIPv4
				} else if publicFQDN != nil && *publicFQDN != "" {
					// Resolve FQDN to IP
					resolvedIP := resolveHostToIP(*publicFQDN)
					if resolvedIP != "" {
						agentIPs[agentID] = resolvedIP
					}
				}
			}
		}
	}

	// Process rows
	for rows.Next() {
		var (
			interfaceID   int
			interfaceName string
			interfaceType *string
			interfaceRole *string
			agentID       string
			peerID        *int
			peerName      *string
			peerType      *string
			publicKey     *string
			endpoint      *string
			lastHandshake *time.Time
			connectedIP   *string
			latencyMs     float64
			healthStatus  *string
		)

		err := rows.Scan(
			&interfaceID,
			&interfaceName,
			&interfaceType,
			&interfaceRole,
			&agentID,
			&peerID,
			&peerName,
			&peerType,
			&publicKey,
			&endpoint,
			&lastHandshake,
			&connectedIP,
			&latencyMs,
			&healthStatus,
		)
		if err != nil {
			log.Printf("[ERROR] Failed to scan row: %v", err)
			continue
		}

		// Add agent node if not exists
		if !agentMap[agentID] {
			agentIP := agentIPs[agentID]
			if agentIP == "" {
				agentIP = "127.0.0.1" // Fallback for disconnected agents
			}

			nodes = append(nodes, GeoGraphNode{
				ID:         "agent-" + agentID,
				Name:       "Agent " + agentID[:8],
				Type:       "agent",
				IP:         agentIP,
				SymbolSize: 40,
				Category:   0, // Agent category
			})
			agentMap[agentID] = true
		}

		// Get interface type and role (needed for both interface and peer nodes)
		iType := "unknown"
		if interfaceType != nil {
			iType = *interfaceType
		}
		iRole := ""
		if interfaceRole != nil {
			iRole = *interfaceRole
		}

		// Add interface node if not exists
		if !interfaceMap[interfaceID] {
			categoryIdx := g.getInterfaceCategoryIndex(iType, iRole)

			// Interface uses same IP as its agent (same server)
			interfaceIP := agentIPs[agentID]
			if interfaceIP == "" {
				interfaceIP = "127.0.0.1"
			}

			log.Printf("[DEBUG] Adding interface node: id=%d, name=%s, type=%s, role=%s, ip=%s", interfaceID, interfaceName, iType, iRole, interfaceIP)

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

			// Link interface to agent
			links = append(links, GeoGraphLink{
				Source: "agent-" + agentID,
				Target: "interface-" + strconv.Itoa(interfaceID),
			})

			interfaceMap[interfaceID] = true
		}

		// Add peer node if exists
		if peerID != nil {
			pName := "Peer"
			if peerName != nil && *peerName != "" {
				pName = *peerName
			}

			pType := "client"
			if peerType != nil {
				pType = *peerType
			}

			// Determine if connected (handshake within last 3 minutes)
			isConnected := false
			if lastHandshake != nil {
				isConnected = time.Since(*lastHandshake) < 3*time.Minute
			}

			// Get peer IP for geolocation (resolve hostnames to IPs)
			peerIP := ""
			if connectedIP != nil && *connectedIP != "" {
				peerIP = resolveHostToIP(*connectedIP)
			}

			categoryIdx := g.getPeerCategoryIndex(pType)

			// Get endpoint value
			endpointValue := ""
			if endpoint != nil && *endpoint != "" {
				endpointValue = *endpoint
			}

			// Get health_status value
			healthStatusValue := ""
			if healthStatus != nil && *healthStatus != "" {
				healthStatusValue = *healthStatus
			}

			nodes = append(nodes, GeoGraphNode{
				ID:            "peer-" + strconv.Itoa(*peerID),
				Name:          pName,
				Type:          "peer",
				IP:            peerIP,
				Endpoint:      endpointValue,
				InterfaceID:   interfaceID,
				InterfaceType: iType,
				InterfaceRole: iRole,
				PeerType:      pType,
				IsConnected:   isConnected,
				HealthStatus:  healthStatusValue,
				LatencyMs:     latencyMs,
				SymbolSize:    20,
				Category:      categoryIdx,
			})

			// Link peer to interface
			links = append(links, GeoGraphLink{
				Source: "interface-" + strconv.Itoa(interfaceID),
				Target: "peer-" + strconv.Itoa(*peerID),
			})
		}
	}

	// Build categories
	categories := []GeoGraphCategory{
		{Name: "Agent"},
		{Name: "Interface - Server"},
		{Name: "Interface - Routing"},
		{Name: "Interface - Overlay"},
		{Name: "Peer - Client"},
		{Name: "Peer - Router"},
	}

	return &GeoGraphResponse{
		Nodes:      nodes,
		Links:      links,
		Categories: categories,
	}, nil
}

// getInterfaceCategoryIndex returns category index for interface type
func (g *Gateway) getInterfaceCategoryIndex(interfaceType, interfaceRole string) int {
	// Category indices: 0=Agent, 1=Interface-Server, 2=Interface-Routing, 3=Interface-Overlay
	if interfaceRole != "" {
		switch interfaceRole {
		case "server":
			return 1
		case "routing":
			return 2
		case "overlay":
			return 3
		}
	}
	if interfaceType == "server" {
		return 1
	}
	return 1 // Default to server
}

// getPeerCategoryIndex returns category index for peer type
func (g *Gateway) getPeerCategoryIndex(peerType string) int {
	// Category indices: 4=Peer-Client, 5=Peer-Router
	if peerType == "router" {
		return 5
	}
	return 4 // Default to client
}
