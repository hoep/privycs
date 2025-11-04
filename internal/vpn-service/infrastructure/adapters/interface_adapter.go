package adapters

import (
	"fmt"
	"net"
	"strconv"
	"strings"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// InterfaceCreateRequest represents the gateway API request for interface creation
// This mirrors the structure from cmd/gateway but avoids circular dependencies
type InterfaceCreateRequest struct {
	Name       string
	Role       string
	Mode       string
	PrivateKey string
	Address    []string
	ListenPort int
	DNS        []string
	MTU        int
	Table      string
	PreUp      string
	PostUp     string
	PreDown    string
	PostDown   string
	NATConfig  *NATConfigRequest
	Peers      []PeerRequest
}

// NATConfigRequest represents NAT configuration in API requests
type NATConfigRequest struct {
	ExternalInterface string
	EnableIPv4NAT     bool
	EnableIPv6NAT     bool
}

// PeerRequest represents peer configuration in API requests
type PeerRequest struct {
	PublicKey           string
	PresharedKey        string
	AllowedIPs          []string
	Endpoint            string
	PersistentKeepalive *int
}

// ToVPNInterface converts an InterfaceCreateRequest to a VPNInterface domain entity
// This adapter handles the transformation from API layer to domain layer with proper validation
func ToVPNInterface(req InterfaceCreateRequest) (*entities.VPNInterface, error) {
	if req.Name == "" {
		return nil, fmt.Errorf("interface name cannot be empty")
	}

	// Create base interface entity
	iface := &entities.VPNInterface{
		Name:   req.Name,
		Type:   entities.VPNTypeWireGuard, // Default to WireGuard for this adapter
		Status: entities.InterfaceStatusDown,
		Config: entities.InterfaceConfig{
			PrivateKey: req.PrivateKey,
			Address:    req.Address,
			ListenPort: req.ListenPort,
			DNS:        req.DNS,
			MTU:        req.MTU,
			Table:      req.Table,
		},
	}

	// Parse and validate Role if provided
	if req.Role != "" {
		role := entities.InterfaceRole(req.Role)
		if err := entities.ValidateInterfaceRole(role); err != nil {
			return nil, fmt.Errorf("invalid interface role %q: %w", req.Role, err)
		}
		iface.Role = role
	} else {
		// Default to server role for backward compatibility
		iface.Role = entities.InterfaceRoleServer
	}

	// Parse and validate Mode if provided
	if req.Mode != "" {
		mode := entities.InterfaceMode(req.Mode)
		if err := entities.ValidateInterfaceMode(mode); err != nil {
			return nil, fmt.Errorf("invalid interface mode %q: %w", req.Mode, err)
		}
		iface.Mode = mode
	} else {
		// Default to server mode for backward compatibility
		iface.Mode = entities.InterfaceModeServer
	}

	// Validate Role×Mode combination
	hasEndpoints := hasAnyEndpoint(req.Peers)
	if err := entities.ValidateRoleModeCombination(iface.Role, iface.Mode, req.ListenPort, hasEndpoints); err != nil {
		return nil, fmt.Errorf("invalid Role×Mode combination: %w", err)
	}

	// Convert NAT configuration if provided
	if req.NATConfig != nil {
		iface.NATConfig = &entities.NATConfig{
			ExternalInterface: req.NATConfig.ExternalInterface,
			EnableIPv4NAT:     req.NATConfig.EnableIPv4NAT,
			EnableIPv6NAT:     req.NATConfig.EnableIPv6NAT,
		}
	} else {
		// Create default NAT config based on Role
		// Server role always gets NAT enabled, others depend on Mode
		enableNAT := iface.Role == entities.InterfaceRoleServer ||
			(iface.Role == entities.InterfaceRoleOverlay && iface.Mode == entities.InterfaceModeClient)

		iface.NATConfig = &entities.NATConfig{
			EnableIPv4NAT: enableNAT,
			EnableIPv6NAT: false, // IPv6 NAT disabled by default
		}
	}

	return iface, nil
}

// ToPeerConfig converts a PeerRequest to a domain Peer entity
// This is exported for use by the config generator integration
func ToPeerConfig(interfaceID string, req PeerRequest, index int) (*entities.Peer, error) {
	if req.PublicKey == "" {
		return nil, fmt.Errorf("peer public key cannot be empty")
	}

	if len(req.AllowedIPs) == 0 {
		return nil, fmt.Errorf("peer allowed IPs cannot be empty")
	}

	// Convert AllowedIPs from strings to net.IPNet
	allowedIPNets := make([]net.IPNet, 0, len(req.AllowedIPs))
	for _, ipStr := range req.AllowedIPs {
		_, ipNet, err := net.ParseCIDR(ipStr)
		if err != nil {
			return nil, fmt.Errorf("invalid allowed IP %q: %w", ipStr, err)
		}
		allowedIPNets = append(allowedIPNets, *ipNet)
	}

	// Generate peer name if not provided
	peerName := fmt.Sprintf("peer-%d", index)

	// Create peer using the domain constructor
	peer, err := entities.NewPeer(interfaceID, peerName, req.PublicKey, allowedIPNets)
	if err != nil {
		return nil, err
	}

	// Set optional fields
	peer.PresharedKey = req.PresharedKey

	// Parse endpoint if provided
	if req.Endpoint != "" {
		endpoint, err := parseEndpoint(req.Endpoint)
		if err != nil {
			return nil, fmt.Errorf("invalid endpoint %q: %w", req.Endpoint, err)
		}
		peer.Endpoint = endpoint
	}

	// Set persistent keepalive if provided
	if req.PersistentKeepalive != nil {
		peer.PersistentKeepalive = *req.PersistentKeepalive
	}

	return peer, nil
}

// parseEndpoint parses an endpoint string (host:port) into *net.UDPAddr
func parseEndpoint(endpoint string) (*net.UDPAddr, error) {
	if endpoint == "" {
		return nil, nil
	}

	// Split into host and port
	parts := strings.Split(endpoint, ":")
	if len(parts) != 2 {
		return nil, fmt.Errorf("endpoint must be in format host:port")
	}

	host := parts[0]
	portStr := parts[1]

	// Parse port
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid port: %w", err)
	}

	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("port must be between 1 and 65535")
	}

	// Resolve host to IP
	ips, err := net.LookupIP(host)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve host %q: %w", host, err)
	}

	if len(ips) == 0 {
		return nil, fmt.Errorf("no IP addresses found for host %q", host)
	}

	// Use the first IPv4 address if available, otherwise use the first address
	var ip net.IP
	for _, resolvedIP := range ips {
		if resolvedIP.To4() != nil {
			ip = resolvedIP
			break
		}
	}
	if ip == nil {
		ip = ips[0]
	}

	return &net.UDPAddr{
		IP:   ip,
		Port: port,
	}, nil
}

// hasAnyEndpoint checks if any peer has an endpoint configured
func hasAnyEndpoint(peers []PeerRequest) bool {
	for _, peer := range peers {
		if peer.Endpoint != "" {
			return true
		}
	}
	return false
}

// FromVPNInterface converts a VPNInterface domain entity back to API response format
// This is used when returning interface data to API clients
// Peers must be provided separately as they are not part of the VPNInterface entity
func FromVPNInterface(iface *entities.VPNInterface, peers []*entities.Peer, postUp, postDown []string) map[string]interface{} {
	if iface == nil {
		return nil
	}

	response := map[string]interface{}{
		"id":          iface.ID,
		"name":        iface.Name,
		"role":        string(iface.Role),
		"mode":        string(iface.Mode),
		"type":        string(iface.Type),
		"status":      string(iface.Status),
		"address":     iface.Config.Address,
		"listen_port": iface.Config.ListenPort,
		"public_key":  iface.Config.PublicKey,
		"dns":         iface.Config.DNS,
		"mtu":         iface.Config.MTU,
		"table":       iface.Config.Table,
		"post_up":     postUp,
		"post_down":   postDown,
		"created_at":  iface.CreatedAt,
		"updated_at":  iface.UpdatedAt,
	}

	// Add NAT config if present
	if iface.NATConfig != nil {
		response["nat_config"] = map[string]interface{}{
			"external_interface": iface.NATConfig.ExternalInterface,
			"enable_ipv4_nat":    iface.NATConfig.EnableIPv4NAT,
			"enable_ipv6_nat":    iface.NATConfig.EnableIPv6NAT,
		}
	}

	// Add peers if provided
	if len(peers) > 0 {
		peerMaps := make([]map[string]interface{}, 0, len(peers))
		for _, peer := range peers {
			if peer == nil {
				continue
			}

			// Convert AllowedIPs from []net.IPNet to []string
			allowedIPStrs := make([]string, 0, len(peer.AllowedIPs))
			for _, ipNet := range peer.AllowedIPs {
				allowedIPStrs = append(allowedIPStrs, ipNet.String())
			}

			peerMap := map[string]interface{}{
				"id":          peer.ID,
				"name":        peer.Name,
				"public_key":  peer.PublicKey,
				"allowed_ips": allowedIPStrs,
				"status":      string(peer.Status),
			}

			if peer.Endpoint != nil {
				peerMap["endpoint"] = peer.Endpoint.String()
			}

			if peer.PersistentKeepalive > 0 {
				peerMap["persistent_keepalive"] = peer.PersistentKeepalive
			}

			if peer.Description != "" {
				peerMap["description"] = peer.Description
			}

			peerMaps = append(peerMaps, peerMap)
		}
		response["peers"] = peerMaps
	}

	return response
}
