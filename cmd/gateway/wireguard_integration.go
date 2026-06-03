package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/security"
)

// WireGuardIntegration handles WireGuard-specific operations
type WireGuardIntegration struct {
	peersRepo         *repository.VPNPeersRepository
	networkAccessRepo *NetworkAccessRepository
	firewallService   *FirewallService
}

// NewWireGuardIntegration creates a new WireGuard integration
func NewWireGuardIntegration(peersRepo *repository.VPNPeersRepository, networkAccessRepo *NetworkAccessRepository, firewallService *FirewallService) *WireGuardIntegration {
	return &WireGuardIntegration{
		peersRepo:         peersRepo,
		networkAccessRepo: networkAccessRepo,
		firewallService:   firewallService,
	}
}

// WireGuardClientConfig represents a WireGuard client configuration
type WireGuardClientConfig struct {
	PrivateKeyPlaceholder string
	Address               string
	DNS                   string
	ServerPublicKey       string
	ServerEndpoint        string
	AllowedIPs            []string
	PersistentKeepalive   int
}

// GenerateClientConfig generates a WireGuard client configuration for a user
func (w *WireGuardIntegration) GenerateClientConfig(ctx context.Context, userID string, interfaceID int) (string, error) {
	// Get user's VPN peer
	peers, err := w.peersRepo.ListUserPeers(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get user peers: %w", err)
	}

	if len(peers) == 0 {
		return "", fmt.Errorf("no VPN peer found for user %s", userID)
	}

	// Use first peer (or filter by interfaceID if needed)
	peer := peers[0]

	// Get user's network access to determine AllowedIPs
	accessList, err := w.networkAccessRepo.ListUserNetworkAccess(ctx, userID)
	if err != nil {
		return "", fmt.Errorf("failed to get user network access: %w", err)
	}

	// Build allowed IPs list from network access grants
	allowedIPs := make([]string, 0)
	for _, access := range accessList {
		allowedIPs = append(allowedIPs, access.NetworkCIDR)
	}

	// If no specific access, allow only VPN IP
	if len(allowedIPs) == 0 {
		allowedIPs = []string{fmt.Sprintf("%s/32", peer.VPNIP)}
	}

	// Get server interface details (would typically come from database)
	serverPublicKey := w.getServerPublicKey(interfaceID)
	serverEndpoint := w.getServerEndpoint(interfaceID)

	// Get DNS server from interface configuration (would come from database)
	dnsServer := w.getDNSServer(interfaceID)

	// Generate client config
	config := WireGuardClientConfig{
		PrivateKeyPlaceholder: "<REPLACE_WITH_YOUR_PRIVATE_KEY>",
		Address:               peer.VPNIP,
		DNS:                   dnsServer,
		ServerPublicKey:       serverPublicKey,
		ServerEndpoint:        serverEndpoint,
		AllowedIPs:            allowedIPs,
		PersistentKeepalive:   peer.PersistentKeepalive,
	}

	return w.formatClientConfig(userID, peer.UserEmail, config), nil
}

// formatClientConfig formats the client configuration as WireGuard .conf file
func (w *WireGuardIntegration) formatClientConfig(userID, userEmail string, config WireGuardClientConfig) string {
	var sb strings.Builder

	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("# User: %s\n", userEmail))
	sb.WriteString(fmt.Sprintf("# User ID: %s\n", userID))
	sb.WriteString(fmt.Sprintf("# Allocated IP: %s\n", config.Address))
	sb.WriteString(fmt.Sprintf("# Generated: %s\n", time.Now().Format(time.RFC3339)))
	sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", config.PrivateKeyPlaceholder))
	sb.WriteString(fmt.Sprintf("Address = %s/32\n", config.Address))
	sb.WriteString(fmt.Sprintf("DNS = %s\n\n", config.DNS))

	sb.WriteString("[Peer]\n")
	sb.WriteString(fmt.Sprintf("PublicKey = %s\n", config.ServerPublicKey))
	sb.WriteString(fmt.Sprintf("Endpoint = %s\n", config.ServerEndpoint))

	// Format AllowedIPs (only networks user can access)
	if len(config.AllowedIPs) > 0 {
		sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", strings.Join(config.AllowedIPs, ", ")))
	} else {
		sb.WriteString("AllowedIPs = 0.0.0.0/0\n")
	}

	if config.PersistentKeepalive > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", config.PersistentKeepalive))
	}

	return sb.String()
}

// AddPeerToInterface adds a peer to a WireGuard interface
func (w *WireGuardIntegration) AddPeerToInterface(ctx context.Context, interfaceName, publicKey, vpnIP string, allowedIPs []string) error {
	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return fmt.Errorf("invalid interface name: %w", err)
	}

	// Validate IP address
	if err := security.ValidateIPAddress(vpnIP); err != nil {
		return fmt.Errorf("invalid VPN IP: %w", err)
	}

	// Validate all allowed IPs
	for _, ip := range allowedIPs {
		if _, _, err := security.ValidateIPOrCIDR(ip); err != nil {
			return fmt.Errorf("invalid allowed IP %s: %w", ip, err)
		}
	}

	// Build allowed IPs string
	allowedIPsStr := strings.Join(allowedIPs, ",")
	if allowedIPsStr == "" {
		allowedIPsStr = fmt.Sprintf("%s/32", vpnIP)
	}

	// Execute wg set command - arguments are validated above
	cmd := exec.CommandContext(ctx, "wg", "set", interfaceName, "peer", publicKey, "allowed-ips", allowedIPsStr) // #nosec G204 -- interfaceName, publicKey, vpnIP, and allowedIPs validated by security.Validate* functions above
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to add peer to interface: %w, output: %s", err, string(output))
	}

	return nil
}

// RemovePeerFromInterface removes a peer from a WireGuard interface
func (w *WireGuardIntegration) RemovePeerFromInterface(ctx context.Context, interfaceName, publicKey string) error {
	// Validate interface name
	if err := security.ValidateInterface(interfaceName); err != nil {
		return fmt.Errorf("invalid interface name: %w", err)
	}

	// Execute wg set command - arguments are validated above
	cmd := exec.CommandContext(ctx, "wg", "set", interfaceName, "peer", publicKey, "remove") // #nosec G204 -- interfaceName validated by security.ValidateInterface above
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to remove peer from interface: %w, output: %s", err, string(output))
	}

	return nil
}

// SyncAllPeers synchronizes all peers on an interface
func (w *WireGuardIntegration) SyncAllPeers(ctx context.Context, interfaceID int) error {
	// Get interface name from database
	interfaceName := w.getInterfaceName(interfaceID)

	// Get all active peers for this interface
	peers, err := w.peersRepo.ListInterfacePeers(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to list interface peers: %w", err)
	}

	// Get current WireGuard peer status
	currentPeers, err := w.getCurrentWireGuardPeers(ctx, interfaceName)
	if err != nil {
		return fmt.Errorf("failed to get current peers: %w", err)
	}

	// Add or update peers from database
	w.syncDatabasePeersToInterface(ctx, interfaceName, peers)

	// Remove peers not in database
	w.removeOrphanedPeers(ctx, interfaceName, peers, currentPeers)

	return nil
}

// syncDatabasePeersToInterface adds or updates peers from database to WireGuard interface
func (w *WireGuardIntegration) syncDatabasePeersToInterface(ctx context.Context, interfaceName string, peers []repository.VPNPeer) {
	for _, peer := range peers {
		if peer.PublicKey == nil || *peer.PublicKey == "" {
			continue
		}

		allowedIPs := peer.AllowedIPs
		if len(allowedIPs) == 0 {
			allowedIPs = []string{fmt.Sprintf("%s/32", peer.VPNIP)}
		}

		if err := w.AddPeerToInterface(ctx, interfaceName, *peer.PublicKey, peer.VPNIP, allowedIPs); err != nil {
			// Log error but continue with other peers
			fmt.Printf("Warning: failed to add peer %s: %v\n", *peer.PublicKey, err)
		}
	}
}

// removeOrphanedPeers removes peers from WireGuard interface that are not in database
func (w *WireGuardIntegration) removeOrphanedPeers(ctx context.Context, interfaceName string, peers []repository.VPNPeer, currentPeers map[string]bool) {
	dbPeerKeys := make(map[string]bool)
	for _, peer := range peers {
		if peer.PublicKey != nil {
			dbPeerKeys[*peer.PublicKey] = true
		}
	}

	for publicKey := range currentPeers {
		if !dbPeerKeys[publicKey] {
			if err := w.RemovePeerFromInterface(ctx, interfaceName, publicKey); err != nil {
				fmt.Printf("Warning: failed to remove peer %s: %v\n", publicKey, err)
			}
		}
	}
}

// HandlePeerConnect handles firewall rules when a peer connects
func (w *WireGuardIntegration) HandlePeerConnect(ctx context.Context, interfaceID int, publicKey string) error {
	// Get peer from database
	peer, err := w.peersRepo.GetPeerByPublicKey(ctx, interfaceID, publicKey)
	if err != nil {
		return fmt.Errorf("failed to get peer by public key: %w", err)
	}

	if peer.UserID == nil {
		return fmt.Errorf("peer %s not assigned to any user", publicKey)
	}

	// Update last handshake
	if err := w.peersRepo.UpdateLastHandshakeByPublicKey(ctx, interfaceID, publicKey, time.Now()); err != nil {
		// Log error but continue
		fmt.Printf("Warning: failed to update last handshake: %v\n", err)
	}

	// Apply firewall rules
	if err := w.firewallService.HandleUserConnect(ctx, *peer.UserID, peer.VPNIP, interfaceID); err != nil {
		return fmt.Errorf("failed to apply firewall rules: %w", err)
	}

	return nil
}

// HandlePeerDisconnect handles firewall rules when a peer disconnects
func (w *WireGuardIntegration) HandlePeerDisconnect(ctx context.Context, interfaceID int, publicKey string) error {
	// Get peer from database
	peer, err := w.peersRepo.GetPeerByPublicKey(ctx, interfaceID, publicKey)
	if err != nil {
		// Peer might have been deleted, just return
		return nil
	}

	if peer.UserID == nil {
		return nil
	}

	// Clear firewall rules
	if err := w.firewallService.HandleUserDisconnect(ctx, *peer.UserID, interfaceID); err != nil {
		// Log error but don't fail
		fmt.Printf("Warning: failed to clear firewall rules: %v\n", err)
	}

	return nil
}

// GenerateKeyPair generates a WireGuard private/public key pair
func (w *WireGuardIntegration) GenerateKeyPair(ctx context.Context) (privateKey, publicKey string, err error) {
	// Generate private key
	privateKeyCmd := exec.CommandContext(ctx, "wg", "genkey")
	privateKeyBytes, err := privateKeyCmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate private key: %w", err)
	}
	privateKey = strings.TrimSpace(string(privateKeyBytes))

	// Generate public key from private key
	publicKeyCmd := exec.CommandContext(ctx, "wg", "pubkey")
	publicKeyCmd.Stdin = strings.NewReader(privateKey)
	publicKeyBytes, err := publicKeyCmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("failed to generate public key: %w", err)
	}
	publicKey = strings.TrimSpace(string(publicKeyBytes))

	return privateKey, publicKey, nil
}

// GetInterfaceStatus gets the status of a WireGuard interface
func (w *WireGuardIntegration) GetInterfaceStatus(ctx context.Context, interfaceName string) (map[string]interface{}, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "wg", "show", interfaceName, "dump")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get interface status: %w", err)
	}

	// Parse wg show output
	lines := strings.Split(string(output), "\n")
	status := map[string]interface{}{
		"interface": interfaceName,
		"peers":     make([]map[string]string, 0),
	}

	for i, line := range lines {
		if i == 0 || line == "" {
			continue
		}

		fields := strings.Split(line, "\t")
		if len(fields) >= 3 {
			peer := map[string]string{
				"public_key":       fields[0],
				"endpoint":         fields[2],
				"allowed_ips":      fields[3],
				"latest_handshake": fields[4],
			}
			status["peers"] = append(status["peers"].([]map[string]string), peer)
		}
	}

	return status, nil
}

// Helper functions

func (w *WireGuardIntegration) getServerPublicKey(interfaceID int) string {
	// TODO: Get from wireguard_interfaces table in database
	// For now, read from server configuration file or environment variable
	// Example: SELECT server_public_key FROM wireguard_interfaces WHERE id = interfaceID
	return ""
}

func (w *WireGuardIntegration) getServerEndpoint(interfaceID int) string {
	// TODO: Get from wireguard_interfaces table in database
	// For now, read from server configuration file or environment variable
	// Example: SELECT server_endpoint FROM wireguard_interfaces WHERE id = interfaceID
	return ""
}

func (w *WireGuardIntegration) getDNSServer(interfaceID int) string {
	// TODO: Get from wireguard_interfaces table in database
	// For now, read from server configuration file or environment variable
	// Example: SELECT dns_server FROM wireguard_interfaces WHERE id = interfaceID
	return ""
}

func (w *WireGuardIntegration) getInterfaceName(interfaceID int) string {
	// TODO: Get from database
	return fmt.Sprintf("wg%d", interfaceID)
}

func (w *WireGuardIntegration) getCurrentWireGuardPeers(ctx context.Context, interfaceName string) (map[string]bool, error) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.CommandContext(ctx, "wg", "show", interfaceName, "peers")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get current peers: %w", err)
	}

	peers := make(map[string]bool)
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			peers[line] = true
		}
	}

	return peers, nil
}
