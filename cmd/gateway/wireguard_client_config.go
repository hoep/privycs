package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

// ============================================================================
// WIREGUARD CLIENT CONFIG API
// ============================================================================
//
// This API provides complete client configuration data including decrypted
// private keys for WireGuard client setup.
//
// SECURITY: Admin authentication required
// COMPLIANCE: CLAUDE.md - Private key encryption/decryption handled securely

// ClientConfigData contains all data needed for WireGuard client configuration
type ClientConfigData struct {
	// Peer configuration
	PeerID         string  `json:"peer_id"`
	PeerName       string  `json:"peer_name"`
	PeerPrivateKey string  `json:"peer_private_key"` // Decrypted for client use
	PeerPublicKey  string  `json:"peer_public_key"`
	PeerAddress    string  `json:"peer_address"` // allowed_ips
	PresharedKey   *string `json:"preshared_key,omitempty"` // Decrypted if present

	// Server configuration
	ServerPublicKey string `json:"server_public_key"`
	ServerEndpoint  string `json:"server_endpoint"`
	ServerPort      int    `json:"server_port"`

	// Interface configuration
	InterfaceID   int    `json:"interface_id"`
	InterfaceName string `json:"interface_name"`
	DNS           string `json:"dns,omitempty"`

	// Optional settings
	PersistentKeepalive int `json:"persistent_keepalive"`
}

// handleGetPeerClientConfig returns complete client configuration data
func (g *Gateway) handleGetPeerClientConfig(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	peerIDStr := vars["peer_id"]

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	db := g.dbManager.GetDB()

	// Query peer with interface details AND agent endpoint configuration
	query := `
		SELECT
			p.id,
			p.peer_name,
			p.private_key_encrypted,
			p.public_key,
			p.allowed_ips,
			p.preshared_key_encrypted,
			p.persistent_keepalive,
			i.id as interface_id,
			i.interface_name,
			i.public_key as server_public_key,
			i.listen_port,
			i.dns,
			i.agent_id,
			ac.public_fqdn,
			ac.public_ipv4,
			ac.public_ipv6,
			ac.endpoint_preference,
			ac.dns_ipv4_primary,
			ac.dns_ipv4_secondary,
			ac.dns_ipv6_primary,
			ac.dns_ipv6_secondary
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		LEFT JOIN agent_configurations ac ON i.agent_id = ac.agent_id
		WHERE p.id = $1
	`

	var config ClientConfigData
	var privateKeyEncrypted *string
	var presharedKeyEncrypted *string
	var dns *string
	var agentID string
	var publicFQDN *string
	var publicIPv4 *string
	var publicIPv6 *string
	var endpointPreference *string
	var dnsIPv4Primary *string
	var dnsIPv4Secondary *string
	var dnsIPv6Primary *string
	var dnsIPv6Secondary *string

	err := db.QueryRowContext(ctx, query, peerIDStr).Scan(
		&config.PeerID,
		&config.PeerName,
		&privateKeyEncrypted,
		&config.PeerPublicKey,
		&config.PeerAddress,
		&presharedKeyEncrypted,
		&config.PersistentKeepalive,
		&config.InterfaceID,
		&config.InterfaceName,
		&config.ServerPublicKey,
		&config.ServerPort,
		&dns,
		&agentID,
		&publicFQDN,
		&publicIPv4,
		&publicIPv6,
		&endpointPreference,
		&dnsIPv4Primary,
		&dnsIPv4Secondary,
		&dnsIPv6Primary,
		&dnsIPv6Secondary,
	)

	if err != nil {
		log.Printf("[ERROR] Failed to fetch peer config: %v", err)
		http.Error(w, `{"error":"peer not found"}`, http.StatusNotFound)
		return
	}

	// Determine server endpoint based on agent configuration
	serverEndpoint := determineEndpoint(publicFQDN, publicIPv4, publicIPv6, endpointPreference)
	if serverEndpoint == "" {
		// Fallback to request host if no agent endpoint configured
		serverEndpoint = r.Host
		if serverEndpoint == "" || strings.HasPrefix(serverEndpoint, "localhost") {
			serverEndpoint = "gateway.privycs.com"
		}
		// Remove port from host if present
		if colonIndex := strings.Index(serverEndpoint, ":"); colonIndex != -1 {
			serverEndpoint = serverEndpoint[:colonIndex]
		}
	}
	config.ServerEndpoint = serverEndpoint

	// Decrypt private key using agent encryption key (if available)
	if privateKeyEncrypted != nil && *privateKeyEncrypted != "" {
		// Try to decrypt with Agent Key first (for keys encrypted by Agent Monitor)
		decryptedKey, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *privateKeyEncrypted)
		if err != nil {
			// Fallback: try Gateway Master Key (for imported keys)
			decryptedKey, err = g.agentKeyManager.decryptKey(*privateKeyEncrypted)
			if err != nil {
				log.Printf("[ERROR] Failed to decrypt peer private key with both agent and master key: %v", err)
				http.Error(w, `{"error":"failed to decrypt private key"}`, http.StatusInternalServerError)
				return
			}
		}
		config.PeerPrivateKey = decryptedKey
	} else {
		// Private key not stored in database (client-generated key)
		log.Printf("[WARN] Peer %s does not have encrypted private key in database", peerIDStr)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"success": false,
			"error":   "private key not available - peer uses client-generated key",
		})
		return
	}

	// Decrypt preshared key if present
	if presharedKeyEncrypted != nil && *presharedKeyEncrypted != "" {
		// Try to decrypt with Agent Key first (for keys encrypted by Agent Monitor)
		decryptedPSK, err := g.agentKeyManager.DecryptWithAgentKey(agentID, *presharedKeyEncrypted)
		if err != nil {
			// Fallback: try Gateway Master Key (for imported keys)
			decryptedPSK, err = g.agentKeyManager.decryptKey(*presharedKeyEncrypted)
			if err != nil {
				log.Printf("[ERROR] Failed to decrypt preshared key with both agent and master key: %v", err)
				http.Error(w, `{"error":"failed to decrypt preshared key"}`, http.StatusInternalServerError)
				return
			}
		}
		config.PresharedKey = &decryptedPSK
	}

	// Use DNS servers from agent configuration (preferred) or interface fallback
	var dnsServers []string
	if dnsIPv4Primary != nil && *dnsIPv4Primary != "" {
		dnsServers = append(dnsServers, *dnsIPv4Primary)
	}
	if dnsIPv4Secondary != nil && *dnsIPv4Secondary != "" {
		dnsServers = append(dnsServers, *dnsIPv4Secondary)
	}
	if dnsIPv6Primary != nil && *dnsIPv6Primary != "" {
		dnsServers = append(dnsServers, *dnsIPv6Primary)
	}
	if dnsIPv6Secondary != nil && *dnsIPv6Secondary != "" {
		dnsServers = append(dnsServers, *dnsIPv6Secondary)
	}

	// Build DNS string from agent config
	if len(dnsServers) > 0 {
		config.DNS = strings.Join(dnsServers, ", ")
	} else if dns != nil && *dns != "" {
		// Fallback to interface DNS if no agent DNS configured
		config.DNS = *dns
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"config":  config,
	})

	log.Printf("[ClientConfig] Generated for peer %s (%s)", config.PeerName, config.PeerID)
}

// determineEndpoint selects the best endpoint based on agent configuration
// Priority: FQDN > IPv4 > IPv6 (or custom based on endpoint_preference)
func determineEndpoint(fqdn, ipv4, ipv6, preference *string) string {
	// Parse preference (default: auto = fqdn->ipv4->ipv6)
	pref := "auto"
	if preference != nil && *preference != "" {
		pref = *preference
	}

	switch pref {
	case "fqdn":
		// Only use FQDN
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
	case "ipv4":
		// Only use IPv4
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
	case "ipv6":
		// Only use IPv6
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
	case "auto", "fqdn->ipv4->ipv6":
		// Default: Try FQDN first, then IPv4, then IPv6
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
	case "ipv4->ipv6->fqdn":
		// IPv4 first, then IPv6, then FQDN
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
	case "ipv6->ipv4->fqdn":
		// IPv6 first, then IPv4, then FQDN
		if ipv6 != nil && *ipv6 != "" {
			return *ipv6
		}
		if ipv4 != nil && *ipv4 != "" {
			return *ipv4
		}
		if fqdn != nil && *fqdn != "" {
			return *fqdn
		}
	}

	// No endpoint found
	return ""
}

// RegisterWireGuardClientConfigRoutes registers client config API routes
func (g *Gateway) RegisterWireGuardClientConfigRoutes(router *mux.Router, authMiddleware *AuthMiddleware) {
	router.HandleFunc("/api/v1/wireguard/peers/{peer_id}/client-config",
		authMiddleware.CORSMiddleware(
			authMiddleware.SecurityHeadersMiddleware(
				authMiddleware.LoggingMiddleware(
					authMiddleware.RequireAdmin(g.handleGetPeerClientConfig))))).Methods("GET", "OPTIONS")

	log.Printf("[INFO] Registered WireGuard client config API routes")
}
