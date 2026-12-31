package main

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// OverlayNamespaceManager handles network namespace operations for overlay peers
// ARCHITECTURE: Gateway sends commands to Agent via WebSocket - Agent executes system commands
// Frontend -> Gateway (API/DB) -> WebSocket -> Agent (System Commands)
type OverlayNamespaceManager struct {
	getDB           func() *sql.DB
	gateway         *Gateway
	configGenerator *WireGuardConfigGenerator
	policyRouter    *PolicyRoutingManager
	subnetAllocator *OverlaySubnetAllocator
}

// NewOverlayNamespaceManager creates a new namespace manager
func NewOverlayNamespaceManager(getDB func() *sql.DB, gateway *Gateway) *OverlayNamespaceManager {
	return &OverlayNamespaceManager{
		getDB:           getDB,
		gateway:         gateway,
		configGenerator: NewWireGuardConfigGenerator(getDB),
		policyRouter:    NewPolicyRoutingManager(getDB),
		subnetAllocator: NewOverlaySubnetAllocator(getDB),
	}
}

// NamespaceStatus represents the status of a namespace
type NamespaceStatus struct {
	Namespace      string `json:"namespace"`
	Exists         bool   `json:"exists"`
	InterfaceUp    bool   `json:"interface_up"`
	ConnectivityOK bool   `json:"connectivity_ok"` // CRITICAL: Actual ping-based connectivity test
	VethPairUp     bool   `json:"veth_pair_up"`
	RoutingTable   int    `json:"routing_table,omitempty"`
}

// sendAgentCommand sends a command to the appropriate agent and waits for response
// ARCHITECTURE: Gateway -> WebSocket -> Agent (executes system commands)
func (m *OverlayNamespaceManager) sendAgentCommand(ctx context.Context, agentID, command string, args map[string]interface{}) (map[string]interface{}, error) {
	if m.gateway == nil {
		return nil, fmt.Errorf("gateway not initialized")
	}

	// Use 60 second timeout for namespace operations
	result, err := m.gateway.SendCommandAndWait(agentID, command, args, 60*time.Second)
	if err != nil {
		return nil, fmt.Errorf("agent command %s failed: %w", command, err)
	}

	return result, nil
}

// getAgentIDForInterface gets the agent ID for a given interface
func (m *OverlayNamespaceManager) getAgentIDForInterface(ctx context.Context, interfaceID int) (string, error) {
	agentID, err := repository.NewWireGuardSQL(m.getDB()).GetInterfaceAgentID(ctx, interfaceID)
	if err != nil {
		return "", fmt.Errorf("failed to get agent_id for interface %d: %w", interfaceID, err)
	}
	if agentID == "" {
		return "", fmt.Errorf("no agent_id set for interface %d", interfaceID)
	}
	return agentID, nil
}

// CreateNamespaceViaAgent creates a namespace via agent WebSocket command
// Naming: namespace = ns-{peer_name}, veth = v0-{peer_id}, v1-{peer_id}
// Note: veth names use peer_id because Linux limits interface names to 15 chars
func (m *OverlayNamespaceManager) CreateNamespaceViaAgent(ctx context.Context, agentID, peerName string, peerID int) error {
	_, err := m.sendAgentCommand(ctx, agentID, "overlay_namespace_create", map[string]interface{}{
		"peer_name": peerName,
		"peer_id":   peerID,
	})
	if err != nil {
		return fmt.Errorf("failed to create namespace for peer %s: %w", peerName, err)
	}

	logger.Info("Created namespace ns-%s via agent %s", peerName, agentID)
	return nil
}

// SetupRoutingViaAgent configures veth routing via agent
// After routing is set up, triggers a debounced DNS sync to update CoreDNS bind IPs
func (m *OverlayNamespaceManager) SetupRoutingViaAgent(ctx context.Context, agentID, peerName string, peerID int, subnetIndex int, vethSubnetCIDR string, vpnEndpoint string) error {
	args := map[string]interface{}{
		"peer_name":    peerName,
		"peer_id":      peerID,
		"subnet_index": subnetIndex,
		"vpn_endpoint": vpnEndpoint,
	}
	// Single source of truth: send the Gateway-computed veth CIDR (from the agent's
	// configured overlay network, persisted in wireguard_peers.overlay_veth_subnet) so the
	// agent applies it verbatim instead of recomputing. The agent has no DB access; its
	// local /28-centric math diverges from a configured /30. This matches the bulk
	// autostart/auth-handler paths, which already send veth_subnet (49 exits stayed healed).
	if vethSubnetCIDR != "" {
		args["veth_subnet"] = vethSubnetCIDR
	}
	_, err := m.sendAgentCommand(ctx, agentID, "overlay_namespace_setup_routing", args)
	if err != nil {
		return fmt.Errorf("failed to setup routing for peer %s: %w", peerName, err)
	}

	logger.Info("Setup routing for peer %s via agent %s", peerName, agentID)

	// Trigger debounced DNS sync to update CoreDNS with new veth IP
	// This ensures CoreDNS can serve DNS for the newly created namespace
	m.gateway.RequestDebouncedDNSSync(agentID)

	return nil
}

// StartWireGuardViaAgent starts WireGuard in namespace via agent
// peerID is required for calculating the veth subnet for endpoint route persistence
func (m *OverlayNamespaceManager) StartWireGuardViaAgent(ctx context.Context, agentID, peerName string, peerID int, configContent string) error {
	_, err := m.sendAgentCommand(ctx, agentID, "overlay_namespace_start_wireguard", map[string]interface{}{
		"peer_name":      peerName,
		"peer_id":        peerID,
		"config_content": configContent,
	})
	if err != nil {
		return fmt.Errorf("failed to start WireGuard for peer %s: %w", peerName, err)
	}

	logger.Info("Started WireGuard for peer %s via agent %s", peerName, agentID)
	return nil
}

// StopWireGuardViaAgent stops WireGuard in namespace via agent
func (m *OverlayNamespaceManager) StopWireGuardViaAgent(ctx context.Context, agentID, peerName string) error {
	_, err := m.sendAgentCommand(ctx, agentID, "overlay_namespace_stop_wireguard", map[string]interface{}{
		"peer_name": peerName,
	})
	if err != nil {
		return fmt.Errorf("failed to stop WireGuard for peer %s: %w", peerName, err)
	}

	logger.Info("Stopped WireGuard for peer %s via agent %s", peerName, agentID)
	return nil
}

// DeleteNamespaceViaAgent deletes namespace and resources via agent
func (m *OverlayNamespaceManager) DeleteNamespaceViaAgent(ctx context.Context, agentID, peerName string, peerID int) error {
	_, err := m.sendAgentCommand(ctx, agentID, "overlay_namespace_delete", map[string]interface{}{
		"peer_name": peerName,
		"peer_id":   peerID,
	})
	if err != nil {
		return fmt.Errorf("failed to delete namespace for peer %s: %w", peerName, err)
	}

	logger.Info("Deleted namespace for peer %s (ID: %d) via agent %s", peerName, peerID, agentID)
	return nil
}

// GetNamespaceStatusViaAgent gets namespace status via agent
// Returns connectivity_ok which indicates actual ping-based connectivity test result
func (m *OverlayNamespaceManager) GetNamespaceStatusViaAgent(ctx context.Context, agentID, peerName string) (*NamespaceStatus, error) {
	result, err := m.sendAgentCommand(ctx, agentID, "overlay_namespace_status", map[string]interface{}{
		"peer_name": peerName,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get namespace status for peer %s: %w", peerName, err)
	}

	status := &NamespaceStatus{
		Namespace: fmt.Sprintf("ns-%s", peerName),
	}

	// Parse result
	if resultData, ok := result["result"].(map[string]interface{}); ok {
		if exists, ok := resultData["namespace_exists"].(bool); ok {
			status.Exists = exists
		}
		if wgUp, ok := resultData["wireguard_up"].(bool); ok {
			status.InterfaceUp = wgUp
		}
		// CRITICAL: Parse actual connectivity test result
		// This catches cases where interface is UP but VPN has no real connectivity
		if connectivityOK, ok := resultData["connectivity_ok"].(bool); ok {
			status.ConnectivityOK = connectivityOK
		}
	}

	return status, nil
}

// ActivatePeerNamespace activates a peer by creating namespace and starting WireGuard
// ARCHITECTURE: Gateway sends WebSocket commands to Agent - Agent executes system commands
// Naming convention: namespace = ns-{peer_name}, config = {peer_name}.conf
func (m *OverlayNamespaceManager) ActivatePeerNamespace(
	ctx context.Context,
	peerID int,
	interfaceID int,
) error {
	db := m.getDB()

	// Get peer details including peer_name for naming
	var peerName, endpoint sql.NullString
	var countryCode sql.NullString
	var privateKey sql.NullString
	var wgInterfaceIP sql.NullString
	var allowedIPs sql.NullString
	var dns sql.NullString
	var mtu sql.NullInt64
	var peerPublicKey, peerEndpoint sql.NullString
	var presharedKey sql.NullString
	var keepalive sql.NullInt64
	err := repository.NewWireGuardSQL(db).GetPeerForNamespaceActivationRow(ctx, peerID, interfaceID).Scan(
		&peerName, &endpoint, &countryCode,
		&privateKey, &wgInterfaceIP, &allowedIPs, &dns, &mtu,
		&peerPublicKey, &peerEndpoint, &presharedKey, &keepalive,
	)

	if err != nil {
		return fmt.Errorf("failed to get peer details: %w", err)
	}

	if !peerName.Valid || peerName.String == "" {
		return fmt.Errorf("peer_name is required for namespace activation")
	}

	peerNameStr := peerName.String
	endpointStr := ""
	if endpoint.Valid {
		endpointStr = endpoint.String
	}

	// Get agent ID for this interface
	agentID, err := m.getAgentIDForInterface(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to get agent ID: %w", err)
	}

	logger.Info("Activating peer %s (ID: %d) via agent %s (endpoint: %s)",
		peerNameStr, peerID, agentID, endpointStr)

	// The site watches and restores only the exits on its own list. Send it
	// afterwards, also when the start fails: then the site tries again itself.
	defer m.gateway.requestOverlayPeersSync(agentID)

	// Step 1: Create namespace via agent (pass peerID for veth naming)
	if err := m.CreateNamespaceViaAgent(ctx, agentID, peerNameStr, peerID); err != nil {
		return fmt.Errorf("failed to create namespace: %w", err)
	}

	// Step 2: Allocate unique veth subnet with collision avoidance
	// Uses OverlaySubnetAllocator which:
	// - Loads prefix length from agent_configurations (e.g., /28 for 14 usable IPs)
	// - Checks database for existing allocations to avoid collisions
	// - Persists allocation in wireguard_peers.overlay_veth_subnet
	subnet, subnetIndex, err := m.subnetAllocator.AllocateSubnetForAgent(ctx, peerID, agentID)
	if err != nil {
		logger.Error("Failed to allocate subnet for peer %d: %v", peerID, err)
		// Continue with fallback - agent will handle
	} else {
		logger.Debug("Allocated subnet %s (index: %d) for peer %s", subnet, subnetIndex, peerNameStr)
	}

	// Setup veth routing via agent. Pass the allocated CIDR (subnet) so the agent applies
	// it verbatim; it falls back to the index only if allocation failed (subnet == "").
	if endpointStr != "" {
		if err := m.SetupRoutingViaAgent(ctx, agentID, peerNameStr, peerID, subnetIndex, subnet, endpointStr); err != nil {
			logger.Error("Failed to setup veth routing: %v", err)
			// Non-fatal - continue, but tunnel might not connect
		}
	}

	// Steps 3-4: decrypt the stored keys and render the WireGuard config.
	configContent, err := m.renderProviderPeerConfig(agentID, peerNameStr, privateKey, wgInterfaceIP,
		allowedIPs, dns, mtu, peerPublicKey, peerEndpoint, presharedKey, keepalive)
	if err != nil {
		return err
	}

	// Step 5: Start WireGuard via agent (peerID needed for endpoint route persistence in config)
	if err := m.StartWireGuardViaAgent(ctx, agentID, peerNameStr, peerID, configContent); err != nil {
		return fmt.Errorf("failed to start WireGuard: %w", err)
	}

	// Update namespace and set peer as active in database
	nsName := fmt.Sprintf("ns-%s", peerNameStr)
	_ = repository.NewWireGuardSQL(db).SetPeerNamespaceActive(ctx, nsName, peerID)

	logger.Info("Successfully activated peer %s in namespace %s via agent %s", peerNameStr, nsName, agentID)
	return nil
}

// renderProviderPeerConfig decrypts a provider peer's stored private key and
// preshared key and renders its WireGuard config. Keys are tried with the agent
// key first (encrypted by the agent monitor), then with the gateway master key
// (imported keys). A private key that cannot be decrypted is an error; a
// preshared key that cannot be decrypted is logged and left out.
func (m *OverlayNamespaceManager) renderProviderPeerConfig(
	agentID, peerName string,
	privateKey, wgInterfaceIP, allowedIPs, dns sql.NullString,
	mtu sql.NullInt64,
	peerPublicKey, peerEndpoint, presharedKey sql.NullString,
	keepalive sql.NullInt64,
) (string, error) {
	var decryptedPrivateKey sql.NullString
	if privateKey.Valid && privateKey.String != "" {
		decrypted, err := m.gateway.agentKeyManager.DecryptWithAgentKey(agentID, privateKey.String)
		if err != nil {
			decrypted, err = m.gateway.agentKeyManager.decryptKey(privateKey.String)
			if err != nil {
				return "", fmt.Errorf("failed to decrypt private key: %w", err)
			}
		}
		decryptedPrivateKey = sql.NullString{String: decrypted, Valid: true}
	}

	var decryptedPresharedKey sql.NullString
	if presharedKey.Valid && presharedKey.String != "" {
		decrypted, err := m.gateway.agentKeyManager.DecryptWithAgentKey(agentID, presharedKey.String)
		if err != nil {
			decrypted, err = m.gateway.agentKeyManager.decryptKey(presharedKey.String)
			if err != nil {
				// Not fatal - just log and continue without preshared key
				logger.Error("Failed to decrypt preshared key: %v", err)
				decryptedPresharedKey = sql.NullString{Valid: false}
			} else {
				decryptedPresharedKey = sql.NullString{String: decrypted, Valid: true}
			}
		} else {
			decryptedPresharedKey = sql.NullString{String: decrypted, Valid: true}
		}
	}

	return m.generateWireGuardConfigContent(peerName, decryptedPrivateKey, wgInterfaceIP, allowedIPs, dns, mtu,
		peerPublicKey, peerEndpoint, decryptedPresharedKey, keepalive), nil
}

// ReapplyWireGuardConfig rewrites a provider peer's WireGuard config on its agent
// from the database and restarts the tunnel inside its EXISTING namespace (the
// agent re-applies with down/up when the interface already exists). Unlike
// ActivatePeerNamespace it does not create the namespace, allocate a veth subnet
// or touch routing, so it cannot tear down a working namespace. Used to repair a
// key drift between the database and the agent.
func (m *OverlayNamespaceManager) ReapplyWireGuardConfig(ctx context.Context, peerID, interfaceID int) error {
	var peerName, endpoint, countryCode, privateKey, wgInterfaceIP, allowedIPs, dns sql.NullString
	var peerPublicKey, peerEndpoint, presharedKey sql.NullString
	var mtu, keepalive sql.NullInt64
	err := repository.NewWireGuardSQL(m.getDB()).GetPeerForNamespaceActivationRow(ctx, peerID, interfaceID).Scan(
		&peerName, &endpoint, &countryCode,
		&privateKey, &wgInterfaceIP, &allowedIPs, &dns, &mtu,
		&peerPublicKey, &peerEndpoint, &presharedKey, &keepalive,
	)
	if err != nil {
		return fmt.Errorf("failed to get peer details: %w", err)
	}
	if !peerName.Valid || peerName.String == "" {
		return fmt.Errorf("peer_name is required to re-apply a config")
	}
	if !privateKey.Valid || privateKey.String == "" {
		// Without a stored key the agent would invent a random one: never re-apply.
		return fmt.Errorf("peer %s has no stored private key", peerName.String)
	}

	agentID, err := m.getAgentIDForInterface(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to get agent ID: %w", err)
	}

	configContent, err := m.renderProviderPeerConfig(agentID, peerName.String, privateKey, wgInterfaceIP,
		allowedIPs, dns, mtu, peerPublicKey, peerEndpoint, presharedKey, keepalive)
	if err != nil {
		return err
	}
	return m.StartWireGuardViaAgent(ctx, agentID, peerName.String, peerID, configContent)
}

// generateWireGuardConfigContent creates the WireGuard configuration content
func (m *OverlayNamespaceManager) generateWireGuardConfigContent(
	peerName string,
	privateKey, wgInterfaceIP, allowedIPs, dns sql.NullString,
	mtu sql.NullInt64,
	peerPublicKey, peerEndpoint, presharedKey sql.NullString,
	keepalive sql.NullInt64,
) string {
	var sb strings.Builder

	// [Interface] section
	sb.WriteString("[Interface]\n")
	sb.WriteString(fmt.Sprintf("# VPN Provider Peer: %s\n", peerName))

	if privateKey.Valid && privateKey.String != "" {
		sb.WriteString(fmt.Sprintf("PrivateKey = %s\n", privateKey.String))
	}

	if wgInterfaceIP.Valid && wgInterfaceIP.String != "" {
		// Include both IPv4 and IPv6 addresses, formatted for WireGuard config
		address := strings.ReplaceAll(wgInterfaceIP.String, ",", ", ")
		sb.WriteString(fmt.Sprintf("Address = %s\n", address))
	}

	// SKIP DNS for VPN exit points - they need system DNS to resolve endpoints BEFORE WireGuard starts
	// DNS servers in config would only be reachable AFTER WireGuard connects (catch-22 problem)
	// if dns.Valid && dns.String != "" {
	// 	sb.WriteString(fmt.Sprintf("DNS = %s\n", dns.String))
	// }

	if mtu.Valid && mtu.Int64 > 0 {
		sb.WriteString(fmt.Sprintf("MTU = %d\n", mtu.Int64))
	}

	// Disable wg-quick's automatic routing table management
	sb.WriteString("Table = off\n")

	// PostUp/PreDown for default routes inside namespace
	sb.WriteString(fmt.Sprintf("PostUp = ip route replace default dev %s\n", peerName))
	sb.WriteString(fmt.Sprintf("PostUp = ip -6 route replace default dev %s 2>/dev/null || true\n", peerName))
	sb.WriteString(fmt.Sprintf("PreDown = ip route del default dev %s 2>/dev/null || true\n", peerName))
	sb.WriteString(fmt.Sprintf("PreDown = ip -6 route del default dev %s 2>/dev/null || true\n", peerName))

	sb.WriteString("\n")

	// [Peer] section
	sb.WriteString("[Peer]\n")

	if peerPublicKey.Valid && peerPublicKey.String != "" {
		sb.WriteString(fmt.Sprintf("PublicKey = %s\n", peerPublicKey.String))
	}

	if peerEndpoint.Valid && peerEndpoint.String != "" {
		// Write DNS endpoint as comment for agent to resolve and failover
		// Agent will replace Endpoint line with resolved IP before wg-quick up
		sb.WriteString(fmt.Sprintf("# DNS-Endpoint: %s\n", peerEndpoint.String))
		sb.WriteString(fmt.Sprintf("Endpoint = %s\n", peerEndpoint.String))
	}

	// AllowedIPs from config (routing rules)
	if allowedIPs.Valid && allowedIPs.String != "" {
		// Format: replace commas with ", " for proper WireGuard config format
		ips := strings.ReplaceAll(allowedIPs.String, ",", ", ")
		sb.WriteString(fmt.Sprintf("AllowedIPs = %s\n", ips))
	} else {
		// Fallback: full tunnel
		sb.WriteString("AllowedIPs = 0.0.0.0/0, ::/0\n")
	}

	// PresharedKey for additional security (if configured)
	if presharedKey.Valid && presharedKey.String != "" {
		sb.WriteString(fmt.Sprintf("PresharedKey = %s\n", presharedKey.String))
	}

	if keepalive.Valid && keepalive.Int64 > 0 {
		sb.WriteString(fmt.Sprintf("PersistentKeepalive = %d\n", keepalive.Int64))
	}

	return sb.String()
}

// getRoutingInterfaces gets the list of server interfaces that should route through this peer
func (m *OverlayNamespaceManager) getRoutingInterfaces(ctx context.Context, peerID int) ([]string, error) {
	db := m.getDB()

	// Query peer_routing_rules table to find which server interfaces link to this provider peer
	// Uses new routing_provider_peer_id column
	rows, err := repository.NewWireGuardSQL(db).ListRoutingInterfacesByProviderPeerRows(ctx, peerID)

	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	var interfaces []string
	for rows.Next() {
		var ifaceName string
		if err := rows.Scan(&ifaceName); err != nil {
			continue
		}
		interfaces = append(interfaces, ifaceName)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return interfaces, nil
}

// DeactivatePeerNamespace deactivates a peer by stopping WireGuard and removing namespace
// ARCHITECTURE: Gateway sends WebSocket commands to Agent - Agent executes system commands
func (m *OverlayNamespaceManager) DeactivatePeerNamespace(
	ctx context.Context,
	peerID int,
	interfaceID int,
) error {
	db := m.getDB()

	// Get peer name for namespace naming
	peerNameStr, err := repository.NewWireGuardSQL(db).GetPeerName(ctx, peerID)
	if err != nil {
		return fmt.Errorf("failed to get peer name: %w", err)
	}
	if peerNameStr == "" {
		return fmt.Errorf("peer_name is required for namespace deactivation")
	}

	// Get agent ID for this interface
	agentID, err := m.getAgentIDForInterface(ctx, interfaceID)
	if err != nil {
		return fmt.Errorf("failed to get agent ID: %w", err)
	}

	logger.Info("Deactivating peer %s (ID: %d) via agent %s", peerNameStr, peerID, agentID)

	// Delete namespace and all resources via agent
	if err := m.DeleteNamespaceViaAgent(ctx, agentID, peerNameStr, peerID); err != nil {
		logger.Error("Failed to delete namespace for peer %s: %v", peerNameStr, err)
		// Don't return error - namespace might already be gone
	}

	// Clear namespace and set peer as inactive in database
	_ = repository.NewWireGuardSQL(db).ClearPeerNamespaceInactive(ctx, peerID)

	logger.Info("Successfully deactivated peer %s", peerNameStr)
	return nil
}

// ListActiveNamespacesFromDB lists all active namespaces from database
// Note: Gateway doesn't execute system commands - it queries database state
func (m *OverlayNamespaceManager) ListActiveNamespacesFromDB(ctx context.Context) ([]string, error) {
	db := m.getDB()

	rows, err := repository.NewWireGuardSQL(db).ListActiveOverlayProviderNamespacesRows(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to query namespaces: %w", err)
	}
	defer rows.Close()

	var namespaces []string
	for rows.Next() {
		var ns string
		if err := rows.Scan(&ns); err != nil {
			continue
		}
		namespaces = append(namespaces, ns)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to query namespaces: %w", err)
	}

	return namespaces, nil
}

// CleanupOrphanedNamespaces clears namespace field for peers that should be deactivated
// Note: Actual namespace cleanup is done via agent commands
func (m *OverlayNamespaceManager) CleanupOrphanedNamespaces(ctx context.Context) error {
	db := m.getDB()

	// Clear namespace field for unhealthy peers
	err := repository.NewWireGuardSQL(db).CleanupOrphanedNamespacesForUnhealthyPeers(ctx)
	if err != nil {
		return fmt.Errorf("failed to cleanup orphaned namespaces: %w", err)
	}

	logger.Info("Cleaned up orphaned namespace entries in database")
	return nil
}

// SyncOverlayPeerStatus syncs overlay peer status from agent namespace data
// Called periodically or via API to update is_connected/last_handshake for overlay peers
func (m *OverlayNamespaceManager) SyncOverlayPeerStatus(ctx context.Context, agentID string) error {
	db := m.getDB()

	// Get overlay peers with active namespaces for this agent
	rows, err := repository.NewWireGuardSQL(db).ListOverlayPeersWithActiveNamespaceByAgentRows(ctx, agentID)
	if err != nil {
		return fmt.Errorf("failed to query overlay peers: %w", err)
	}
	defer rows.Close()

	type overlayPeer struct {
		ID        int
		PeerName  string
		Namespace string
	}
	var peers []overlayPeer
	for rows.Next() {
		var p overlayPeer
		if err := rows.Scan(&p.ID, &p.PeerName, &p.Namespace); err != nil {
			continue
		}
		peers = append(peers, p)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("failed to query overlay peers: %w", err)
	}

	if len(peers) == 0 {
		return nil
	}

	// Query namespace status via agent for each peer
	for _, peer := range peers {
		status, err := m.GetNamespaceStatusViaAgent(ctx, agentID, peer.PeerName)
		if err != nil {
			logger.Error("Failed to get namespace status for %s: %v", peer.PeerName, err)
			continue
		}

		// NOTE: is_connected AND health_status are managed by DirectHealthChecker (REAL namespace ping tests)
		// DirectHealthChecker is the SOLE source of truth for overlay peer connection status
		// We only update last_handshake here for tracking purposes (not is_connected)
		if status.InterfaceUp {
			_ = repository.NewWireGuardSQL(db).TouchPeerLastHandshake(ctx, peer.ID)
		}
		// For down interfaces, don't update anything - let DirectHealthChecker handle it

		logger.Debug("Synced overlay peer %s (ID: %d): interface_up=%v (connection status managed by DirectHealthChecker)", peer.PeerName, peer.ID, status.InterfaceUp)
	}

	return nil
}

// resolveEndpointToIP resolves DNS hostname to IP address for VPN exit point endpoints
// This is necessary because network namespaces don't have DNS resolution capabilities
func resolveEndpointToIP(endpoint string) string {
	// Split endpoint into host:port
	colonIdx := strings.LastIndex(endpoint, ":")
	if colonIdx == -1 {
		logger.Info("[DNS] Endpoint has no port, returning as-is: %s", endpoint)
		return endpoint
	}

	host := endpoint[:colonIdx]
	port := endpoint[colonIdx+1:]

	// Check if already an IP address
	if net.ParseIP(host) != nil {
		logger.Info("[DNS] Endpoint already contains IP address: %s", endpoint)
		return endpoint
	}

	// Resolve DNS hostname to IP
	logger.Info("[DNS] Resolving hostname: %s", host)
	ips, err := net.LookupIP(host)
	if err != nil {
		logger.Warning("[DNS] Resolution failed for %s, using hostname: %v", host, err)
		return endpoint
	}

	if len(ips) == 0 {
		logger.Warning("[DNS] No IP addresses found for %s, using hostname", host)
		return endpoint
	}

	// Prefer IPv4
	var resolvedIP string
	for _, ip := range ips {
		if ip.To4() != nil {
			resolvedIP = ip.String()
			break
		}
	}

	// Fallback to first IP if no IPv4 found
	if resolvedIP == "" {
		resolvedIP = ips[0].String()
	}

	resolvedEndpoint := fmt.Sprintf("%s:%s", resolvedIP, port)
	logger.Info("[DNS] Resolved endpoint: %s -> %s", endpoint, resolvedEndpoint)
	return resolvedEndpoint
}
