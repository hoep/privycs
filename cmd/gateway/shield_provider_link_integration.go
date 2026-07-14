package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// SHIELD-PROVIDER LINK AUTOMATIC INTEGRATION
// ============================================================================
//
// This file provides automatic Shield-Provider Link creation and activation
// when overlay_clients interfaces are created with a provider selection.
//
// Supports all 4 protocol combinations:
// - WireGuard Shield → WireGuard Provider
// - WireGuard Shield → OpenVPN Provider
// - OpenVPN Shield → WireGuard Provider
// - OpenVPN Shield → OpenVPN Provider
//
// Called from:
// - interfaces_api.go (WireGuard interface creation)
// - openvpn_interfaces_api.go (OpenVPN interface creation)
//
// COMPLIANCE: CLAUDE.md - Clean Architecture, Gateway-only DB access

// ShieldInterfaceConfig contains parameters for auto-linking
type ShieldInterfaceConfig struct {
	// Shield Interface (just created)
	ShieldInterfaceID   int
	ShieldInterfaceType string // "wireguard" or "openvpn"
	ShieldInterfaceName string
	ShieldAgentID       string
	ShieldClientSubnet  string // e.g., "10.100.113.0/24" or "10.8.0.0/24"

	// Provider Selection
	ProviderInterfaceID int    // The selected provider INTERFACE (not peer/exit)
	ProviderVPNType     string // "wireguard" or "openvpn"
	RoutingPolicy       string // "lowest_latency", "geo_nearest", "round_robin", "manual"
}

// AutoCreateShieldProviderLink creates and activates a Shield-Provider Link
// Called automatically after overlay_clients interface creation
func (g *Gateway) AutoCreateShieldProviderLink(ctx context.Context, config ShieldInterfaceConfig) error {
	logger.Info("Auto-creating Shield-Provider Link: %s %s (%s) -> %s provider interface %d",
		config.ShieldInterfaceType, config.ShieldInterfaceName, config.ShieldClientSubnet,
		config.ProviderVPNType, config.ProviderInterfaceID)

	// Step 1: Select initial exit based on routing policy
	exitSelection, err := g.selectInitialExit(ctx, config)
	if err != nil {
		return fmt.Errorf("failed to select initial exit: %w", err)
	}

	logger.Info("Selected initial exit: %s (ID: %d, Namespace: %s)",
		exitSelection.ExitName, exitSelection.ExitID, exitSelection.Namespace)

	// Step 2: Ensure the exit namespace is active
	if err := g.ensureExitNamespaceActive(ctx, config, exitSelection); err != nil {
		return fmt.Errorf("failed to ensure exit namespace active: %w", err)
	}

	// Step 3: Create Shield-Provider Link in database
	linkID, err := g.createShieldProviderLinkRecord(ctx, config, exitSelection)
	if err != nil {
		return fmt.Errorf("failed to create link record: %w", err)
	}

	// Step 4: Activate the link (send routing commands to agent)
	if err := g.activateShieldProviderLinkInternal(ctx, linkID); err != nil {
		// Update link status to error
		g.updateShieldLinkStatus(ctx, linkID, "error", err.Error())
		return fmt.Errorf("failed to activate link: %w", err)
	}

	logger.Info("Shield-Provider Link %d created and activated successfully", linkID)
	return nil
}

// ExitSelectionResult contains the selected exit details
type ExitSelectionResult struct {
	ExitID       int
	ExitName     string
	ExitProtocol string // "wireguard" or "openvpn"
	Namespace    string
	VethHost     string
	VethNs       string
	VethHostIP   string
	VethNsIP     string
	TunnelDevice string
	AgentID      string
}

// selectInitialExit selects an exit based on routing policy from the provider interface
func (g *Gateway) selectInitialExit(ctx context.Context, config ShieldInterfaceConfig) (*ExitSelectionResult, error) {
	db := g.dbManager.GetDB()

	if config.ProviderVPNType == "wireguard" {
		return g.selectWireGuardExit(ctx, db, config)
	}
	return g.selectOpenVPNExit(ctx, db, config)
}

// selectWireGuardExit selects a WireGuard peer from the provider interface
func (g *Gateway) selectWireGuardExit(ctx context.Context, db *sql.DB, config ShieldInterfaceConfig) (*ExitSelectionResult, error) {
	var query string
	var args []interface{}

	// Build query based on routing policy
	baseQuery := `
		SELECT
			p.id,
			p.peer_name,
			p.network_namespace,
			i.agent_id,
			p.latency_ms
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE i.id = $1
		  AND i.interface_role = 'overlay_providers'
		  AND p.network_namespace IS NOT NULL
		  AND p.is_connected = true
		  AND p.health_status IN ('healthy', 'degraded')
	`

	switch config.RoutingPolicy {
	case "lowest_latency":
		query = baseQuery + " ORDER BY p.latency_ms ASC NULLS LAST LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	case "geo", "geo_nearest":
		// The country tiebreaker this branch used to carry read the shield
		// agent's country from "(SELECT country_code FROM agents WHERE
		// agent_id = $2)". There is no agents table in the schema and never
		// was (agent_configurations is the agent registry), so every geo /
		// geo_nearest shield link failed at PARSE with
		//   ERROR:  relation "agents" does not exist
		// and AutoCreateShieldProviderLink aborted with "no healthy WireGuard
		// exits found" -- misattributing a schema error to an empty pool.
		//
		// The tiebreaker cannot be restored as written: agent_configurations
		// carries no country column at all (its location column holds a
		// datacenter code such as "DC1-A", not an ISO country code), and
		// guessing one from an unrelated column would silently route clients
		// through the wrong exit. Populating an agent country is an owner
		// schema decision -- the same conclusion repository.AgentSQL.ListActive
		// reached for the Connect gateway list.
		//
		// Until then this falls back to lowest latency, which is exactly the
		// fallback the original comment documented, and is only the INITIAL
		// exit: real geo routing based on the client's own location is done by
		// UnifiedRoutingEngine (cmd/gateway/unified_routing_pool.go, GeoIP on
		// the client's last-seen IP), which is unaffected.
		logger.Warning("Shield-Provider Link: routing policy %q cannot apply a country tiebreaker "+
			"(agent %s has no country in the schema) -- selecting the lowest-latency WireGuard exit instead",
			config.RoutingPolicy, config.ShieldAgentID)
		query = baseQuery + " ORDER BY p.latency_ms ASC NULLS LAST LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	case "round_robin":
		// For round_robin, select random healthy exit
		query = baseQuery + " ORDER BY RANDOM() LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	default: // manual or unknown
		query = baseQuery + " ORDER BY p.latency_ms ASC NULLS LAST LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	}

	var exitID int
	var exitName, namespace, agentID string
	var latencyMs sql.NullFloat64

	err := db.QueryRowContext(ctx, query, args...).Scan(
		&exitID, &exitName, &namespace, &agentID, &latencyMs,
	)
	if err != nil {
		// Only sql.ErrNoRows means "the provider interface has no healthy
		// exit". Anything else is a query failure -- that is exactly how
		// "relation agents does not exist" masqueraded as an empty exit pool
		// for months -- so say so loudly instead of letting it hide behind the
		// no-exits wording. The wording itself is kept (callers and tests
		// match on it) and the cause stays wrapped with %w.
		if !errors.Is(err, sql.ErrNoRows) {
			logger.Error("Shield-Provider Link: WireGuard exit selection QUERY FAILED "+
				"(policy=%s, provider interface %d) -- this is a query error, not an empty pool: %v",
				config.RoutingPolicy, config.ProviderInterfaceID, err)
		}
		return nil, fmt.Errorf("no healthy WireGuard exits found on provider interface %d: %w",
			config.ProviderInterfaceID, err)
	}

	// Calculate veth IPs based on peer ID
	hostIP, nsIP, _, _ := CalculateVethSubnet(exitID)

	return &ExitSelectionResult{
		ExitID:       exitID,
		ExitName:     exitName,
		ExitProtocol: "wireguard",
		Namespace:    namespace,
		VethHost:     fmt.Sprintf("v0-%d", exitID),
		VethNs:       fmt.Sprintf("v1-%d", exitID),
		VethHostIP:   hostIP,
		VethNsIP:     nsIP,
		TunnelDevice: "wg0",
		AgentID:      agentID,
	}, nil
}

// selectOpenVPNExit selects an OpenVPN exit from the provider
func (g *Gateway) selectOpenVPNExit(ctx context.Context, db *sql.DB, config ShieldInterfaceConfig) (*ExitSelectionResult, error) {
	baseQuery := `
		SELECT
			e.id,
			e.exit_name,
			COALESCE(e.network_namespace, CONCAT('ns-ovpn-', e.exit_name)),
			e.veth_host,
			e.veth_namespace,
			e.veth_subnet,
			p.agent_id,
			e.latency_ms
		FROM openvpn_overlay_exits e
		JOIN openvpn_overlay_providers p ON e.provider_id = p.id
		WHERE p.id = $1
		  AND e.is_active = true
		  AND e.health_status IN ('healthy', 'degraded')
	`

	var query string
	var args []interface{}
	switch config.RoutingPolicy {
	case "lowest_latency":
		query = baseQuery + " ORDER BY e.latency_ms ASC NULLS LAST LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	case "geo", "geo_nearest":
		// Same defect and same resolution as selectWireGuardExit's geo branch:
		// the country tiebreaker read "(SELECT country_code FROM agents ...)",
		// a table that does not exist, so every geo / geo_nearest OpenVPN
		// shield link failed with
		//   ERROR:  relation "agents" does not exist
		// The agent registry (agent_configurations) has no country column, so
		// the tiebreaker stays retired until the owner adds one; selection
		// falls back to lowest latency (the documented fallback) and the real
		// geo decision continues to be made per client by UnifiedRoutingEngine.
		logger.Warning("Shield-Provider Link: routing policy %q cannot apply a country tiebreaker "+
			"(agent %s has no country in the schema) -- selecting the lowest-latency OpenVPN exit instead",
			config.RoutingPolicy, config.ShieldAgentID)
		query = baseQuery + " ORDER BY e.latency_ms ASC NULLS LAST LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	case "round_robin":
		query = baseQuery + " ORDER BY RANDOM() LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	default:
		query = baseQuery + " ORDER BY e.latency_ms ASC NULLS LAST LIMIT 1"
		args = []interface{}{config.ProviderInterfaceID}
	}

	var exitID int
	var exitName, namespace, agentID string
	var vethHost, vethNs, vethSubnet sql.NullString
	var latencyMs sql.NullInt64

	err := db.QueryRowContext(ctx, query, args...).Scan(
		&exitID, &exitName, &namespace, &vethHost, &vethNs, &vethSubnet, &agentID, &latencyMs,
	)
	if err != nil {
		// Same two-tier diagnosis as selectWireGuardExit: a non-ErrNoRows
		// error is a query failure, not an empty pool, and must be visible.
		if !errors.Is(err, sql.ErrNoRows) {
			logger.Error("Shield-Provider Link: OpenVPN exit selection QUERY FAILED "+
				"(policy=%s, provider %d) -- this is a query error, not an empty pool: %v",
				config.RoutingPolicy, config.ProviderInterfaceID, err)
		}
		return nil, fmt.Errorf("no healthy OpenVPN exits found on provider %d: %w",
			config.ProviderInterfaceID, err)
	}

	// Calculate veth IPs for OpenVPN (10.201.x.x range)
	hostIP := fmt.Sprintf("10.201.%d.1/30", exitID%255)
	nsIP := fmt.Sprintf("10.201.%d.2/30", exitID%255)

	if vethSubnet.Valid && vethSubnet.String != "" {
		hostIP = vethSubnet.String
	}

	return &ExitSelectionResult{
		ExitID:       exitID,
		ExitName:     exitName,
		ExitProtocol: "openvpn",
		Namespace:    namespace,
		VethHost:     vethHost.String,
		VethNs:       vethNs.String,
		VethHostIP:   hostIP,
		VethNsIP:     nsIP,
		TunnelDevice: "tun0",
		AgentID:      agentID,
	}, nil
}

// ensureExitNamespaceActive ensures the selected exit's namespace is running
func (g *Gateway) ensureExitNamespaceActive(ctx context.Context, config ShieldInterfaceConfig, exit *ExitSelectionResult) error {
	// Check if namespace exists by querying agent
	agent := g.GetAgentByID(exit.AgentID)
	if agent == nil {
		return fmt.Errorf("agent %s not connected", exit.AgentID)
	}

	// For WireGuard exits, check if the peer's namespace is active
	if exit.ExitProtocol == "wireguard" {
		// Send status check command
		result, err := g.SendCommandAndWait(exit.AgentID, "overlay_namespace_status", map[string]interface{}{
			"peer_name": exit.ExitName,
			"peer_id":   exit.ExitID,
		}, 15*time.Second)

		if err != nil || result == nil {
			// Namespace doesn't exist - activate it
			logger.Info("Activating WireGuard namespace for %s", exit.ExitName)
			return g.activateWireGuardExitNamespace(ctx, exit)
		}

		// Check if namespace is up
		if namespaceUp, ok := result["namespace_up"].(bool); ok && namespaceUp {
			logger.Debug("Namespace %s already active", exit.Namespace)
			return nil
		}

		// Namespace exists but not up - activate it
		return g.activateWireGuardExitNamespace(ctx, exit)
	}

	// For OpenVPN exits, check status
	result, err := g.SendCommandAndWait(exit.AgentID, "ovpn_overlay_status", map[string]interface{}{
		"exit_id":   exit.ExitID,
		"exit_name": exit.ExitName,
	}, 15*time.Second)

	if err != nil || result == nil {
		// Activate OpenVPN exit
		logger.Info("Activating OpenVPN namespace for %s", exit.ExitName)
		return g.activateOpenVPNExitNamespace(ctx, exit)
	}

	if isActive, ok := result["is_active"].(bool); ok && isActive {
		logger.Debug("OpenVPN exit %s already active", exit.ExitName)
		return nil
	}

	return g.activateOpenVPNExitNamespace(ctx, exit)
}

// activateWireGuardExitNamespace activates a WireGuard exit namespace
func (g *Gateway) activateWireGuardExitNamespace(ctx context.Context, exit *ExitSelectionResult) error {
	manager := NewOverlayNamespaceManager(g.dbManager.GetDB, g)

	// Get interface ID for the peer
	db := g.dbManager.GetDB()
	interfaceID, err := repository.NewWireGuardSQL(db).GetPeerInterfaceID(ctx, exit.ExitID)
	if err != nil {
		return fmt.Errorf("failed to get interface ID for peer: %w", err)
	}

	// Activate peer namespace
	return manager.ActivatePeerNamespace(ctx, exit.ExitID, interfaceID)
}

// activateOpenVPNExitNamespace activates an OpenVPN exit namespace
// Triggers debounced DNS sync after activation to update CoreDNS bind IPs
func (g *Gateway) activateOpenVPNExitNamespace(ctx context.Context, exit *ExitSelectionResult) error {
	_, err := g.SendCommandAndWait(exit.AgentID, "ovpn_overlay_activate", map[string]interface{}{
		"exit_id":   exit.ExitID,
		"exit_name": exit.ExitName,
	}, 60*time.Second)

	if err == nil {
		// Trigger debounced DNS sync to update CoreDNS with new veth IP
		g.RequestDebouncedDNSSync(exit.AgentID)
	}

	return err
}

// createShieldProviderLinkRecord creates the link record in database
func (g *Gateway) createShieldProviderLinkRecord(ctx context.Context, config ShieldInterfaceConfig, exit *ExitSelectionResult) (int, error) {
	db := g.dbManager.GetDB()

	// Get next routing table number
	routingTableBase, err := repository.NewShieldProviderLinkSQL(db).NextRoutingTableNumber(ctx)
	if err != nil {
		routingTableBase = 6000
	}

	// Prepare provider ID columns
	var wgPeerID, ovpnExitID sql.NullInt64
	if exit.ExitProtocol == "wireguard" {
		wgPeerID = sql.NullInt64{Int64: int64(exit.ExitID), Valid: true}
	} else {
		ovpnExitID = sql.NullInt64{Int64: int64(exit.ExitID), Valid: true}
	}

	query := `INSERT INTO overlay_shield_provider_links (
		shield_interface_id, shield_interface_type, shield_interface_name,
		shield_agent_id, shield_client_subnet,
		provider_type, provider_agent_id,
		provider_wg_peer_id, provider_ovpn_exit_id,
		provider_namespace, provider_veth_host, provider_veth_ns,
		provider_veth_host_ip, provider_veth_ns_ip, provider_tunnel_device,
		routing_table_base, link_status
	) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, 'pending')
	RETURNING id`

	var linkID int
	err = db.QueryRowContext(ctx, query,
		config.ShieldInterfaceID, config.ShieldInterfaceType, config.ShieldInterfaceName,
		config.ShieldAgentID, config.ShieldClientSubnet,
		exit.ExitProtocol, exit.AgentID,
		wgPeerID, ovpnExitID,
		exit.Namespace, exit.VethHost, exit.VethNs,
		exit.VethHostIP, exit.VethNsIP, exit.TunnelDevice,
		routingTableBase,
	).Scan(&linkID)

	if err != nil {
		return 0, fmt.Errorf("failed to insert link: %w", err)
	}

	return linkID, nil
}

// activateShieldProviderLinkInternal activates a link by sending commands to agent
func (g *Gateway) activateShieldProviderLinkInternal(ctx context.Context, linkID int) error {
	db := g.dbManager.GetDB()

	// Get link details
	var link struct {
		ShieldAgentID        string
		ShieldClientSubnet   string
		ProviderType         string
		ProviderNamespace    string
		ProviderVethHost     string
		ProviderVethNs       string
		ProviderVethHostIP   string
		ProviderVethNsIP     string
		ProviderTunnelDevice string
		RoutingTableBase     int
		RoutingPriority      int
	}

	err := db.QueryRowContext(ctx, `
		SELECT shield_agent_id, shield_client_subnet,
		       provider_type, provider_namespace,
		       provider_veth_host, provider_veth_ns,
		       provider_veth_host_ip, provider_veth_ns_ip,
		       provider_tunnel_device, routing_table_base, routing_priority
		FROM overlay_shield_provider_links WHERE id = $1
	`, linkID).Scan(
		&link.ShieldAgentID, &link.ShieldClientSubnet,
		&link.ProviderType, &link.ProviderNamespace,
		&link.ProviderVethHost, &link.ProviderVethNs,
		&link.ProviderVethHostIP, &link.ProviderVethNsIP,
		&link.ProviderTunnelDevice, &link.RoutingTableBase, &link.RoutingPriority,
	)
	if err != nil {
		return fmt.Errorf("failed to get link details: %w", err)
	}

	// Update status to activating
	g.updateShieldLinkStatus(ctx, linkID, "activating", "")

	// Send activation command to agent
	requestID := uuid.New().String()
	result, err := g.SendCommandAndWait(link.ShieldAgentID, "shield_provider_link_activate", map[string]interface{}{
		"link_id":                linkID,
		"request_id":             requestID,
		"shield_client_subnet":   link.ShieldClientSubnet,
		"provider_type":          link.ProviderType,
		"provider_namespace":     link.ProviderNamespace,
		"provider_veth_host":     link.ProviderVethHost,
		"provider_veth_ns":       link.ProviderVethNs,
		"provider_veth_host_ip":  link.ProviderVethHostIP,
		"provider_veth_ns_ip":    link.ProviderVethNsIP,
		"provider_tunnel_device": link.ProviderTunnelDevice,
		"routing_table_base":     link.RoutingTableBase,
		"routing_priority":       link.RoutingPriority,
	}, 60*time.Second)

	if err != nil {
		return fmt.Errorf("agent command failed: %w", err)
	}

	// Check result
	if success, ok := result["success"].(bool); !ok || !success {
		errMsg := "unknown error"
		if e, ok := result["error"].(string); ok {
			errMsg = e
		}
		return fmt.Errorf("agent reported failure: %s", errMsg)
	}

	// Update status to active
	routingRules := 0
	natRules := 0
	if rr, ok := result["routing_rules_created"].(float64); ok {
		routingRules = int(rr)
	}
	if nr, ok := result["nat_rules_created"].(float64); ok {
		natRules = int(nr)
	}

	_, err = db.ExecContext(ctx, `
		UPDATE overlay_shield_provider_links SET
			link_status = 'active',
			routing_rules_count = $1,
			nat_rules_count = $2,
			activated_at = NOW(),
			updated_at = NOW()
		WHERE id = $3
	`, routingRules, natRules, linkID)

	return err
}

// updateShieldLinkStatus updates the status of a shield-provider link
func (g *Gateway) updateShieldLinkStatus(ctx context.Context, linkID int, status, lastError string) {
	db := g.dbManager.GetDB()
	_, _ = db.ExecContext(ctx, `
		UPDATE overlay_shield_provider_links
		SET link_status = $1, last_error = NULLIF($2, ''), updated_at = NOW()
		WHERE id = $3
	`, status, lastError, linkID)
}

// CalculateVethSubnet calculates veth IP addresses for a peer ID
// Returns: hostIP, nsIP, hostIPWithMask, nsIPWithMask
func CalculateVethSubnet(peerID int) (string, string, string, string) {
	// Use peer ID to calculate unique /30 subnet in 10.200.x.x range
	// Each peer gets: 10.200.{subnetIndex}.{offset}/30
	subnetIndex := (peerID / 64) % 256
	offset := (peerID % 64) * 4

	hostIP := fmt.Sprintf("10.200.%d.%d", subnetIndex, offset+1)
	nsIP := fmt.Sprintf("10.200.%d.%d", subnetIndex, offset+2)

	return hostIP, nsIP, hostIP + "/30", nsIP + "/30"
}
