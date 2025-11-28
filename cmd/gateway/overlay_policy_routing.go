package main

import (
	"context"
	"database/sql"
	"fmt"
	"os/exec"
	"strconv"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// PolicyRoutingManager handles policy-based routing for overlay namespaces
type PolicyRoutingManager struct {
	getDB        func() *sql.DB
	baseTableID  int // Starting routing table ID (e.g., 100)
	basePriority int // Starting rule priority (e.g., 1000)
}

// NewPolicyRoutingManager creates a new policy routing manager
func NewPolicyRoutingManager(getDB func() *sql.DB) *PolicyRoutingManager {
	return &PolicyRoutingManager{
		getDB:        getDB,
		baseTableID:  100,  // Routing tables 100-999 for overlay peers
		basePriority: 1000, // Rule priorities 1000-9999
	}
}

// RoutingRule represents a policy routing rule
type RoutingRule struct {
	PeerID     int
	Namespace  string
	TableID    int
	Priority   int
	SourceCIDR string // e.g., "10.8.0.0/24" for clients from specific WireGuard interface
	Mark       int    // Firewall mark for advanced routing
}

// SetupPeerRouting configures policy-based routing for a peer namespace
func (m *PolicyRoutingManager) SetupPeerRouting(ctx context.Context, peerID int, namespace string, sourceInterfaces []string) error {
	// Calculate unique table ID and priority for this peer
	tableID := m.baseTableID + peerID
	priority := m.basePriority + peerID

	logger.Info("Setting up policy routing for peer %d (table: %d, priority: %d)", peerID, tableID, priority)

	// 1. Create routing table for this peer
	if err := m.createRoutingTable(ctx, tableID, namespace); err != nil {
		return fmt.Errorf("failed to create routing table: %w", err)
	}

	// 2. Add default route via namespace in routing table
	if err := m.addDefaultRouteViaNamespace(ctx, tableID, peerID, namespace); err != nil {
		return fmt.Errorf("failed to add default route: %w", err)
	}

	// 3. Add policy rules to select this table
	for _, sourceIface := range sourceInterfaces {
		if err := m.addPolicyRule(ctx, priority, tableID, sourceIface); err != nil {
			logger.Error("Failed to add policy rule for %s: %v", sourceIface, err)
			// Continue with other interfaces
		}
	}

	logger.Info("Successfully configured policy routing for peer %d", peerID)
	return nil
}

// createRoutingTable creates a custom routing table for a peer
func (m *PolicyRoutingManager) createRoutingTable(ctx context.Context, tableID int, namespace string) error {
	// Add table name to /etc/iproute2/rt_tables if not exists
	tableName := fmt.Sprintf("overlay_peer_%d", tableID-m.baseTableID)

	// Check if already exists
	// #nosec G204 -- tableName is constructed from controlled tableID integer
	checkCmd := exec.CommandContext(ctx, "grep", "-q", tableName, "/etc/iproute2/rt_tables")
	if err := checkCmd.Run(); err != nil {
		// Doesn't exist, add it (requires root)
		// #nosec G204 -- tableID and tableName are controlled values from baseTableID calculation
		appendCmd := exec.CommandContext(ctx, "sudo", "sh", "-c",
			fmt.Sprintf("echo '%d %s' >> /etc/iproute2/rt_tables", tableID, tableName))
		if err := appendCmd.Run(); err != nil {
			logger.Error("Failed to add routing table name: %v", err)
			// Non-fatal - table can still be referenced by ID
		}
	}

	logger.Info("Created routing table %d (%s) for namespace %s", tableID, tableName, namespace)
	return nil
}

// addDefaultRouteViaNamespace adds default route through namespace's veth
func (m *PolicyRoutingManager) addDefaultRouteViaNamespace(ctx context.Context, tableID int, peerID int, namespace string) error {
	// Get veth pair name
	vethHost := fmt.Sprintf("veth0-p%d", peerID)

	// Delete existing default route in table (if any) - requires root
	// #nosec G204 -- tableID is controlled integer from baseTableID calculation
	delCmd := exec.CommandContext(ctx, "sudo", "ip", "route", "del", "default", "table", strconv.Itoa(tableID))
	_ = delCmd.Run() // Ignore error - route might not exist

	// Add default route via veth in this table (requires root)
	// Traffic will go through veth0-p{id} (host side) → veth1-p{id} (namespace side) → overlay0 (in namespace)
	// #nosec G204 -- vethHost and tableID are controlled values from peerID calculation
	addCmd := exec.CommandContext(ctx, "sudo", "ip", "route", "add", "default", "dev", vethHost, "table", strconv.Itoa(tableID))
	if err := addCmd.Run(); err != nil {
		return fmt.Errorf("failed to add default route: %w", err)
	}

	logger.Info("Added default route via %s in table %d", vethHost, tableID)
	return nil
}

// addPolicyRule adds an ip rule to select custom routing table
func (m *PolicyRoutingManager) addPolicyRule(ctx context.Context, priority int, tableID int, sourceInterface string) error {
	// Get source CIDR from interface (optional - can also match by interface directly)
	// For now, match by interface

	// Check if rule already exists (requires root)
	// #nosec G204 -- standard ip rule command with no dynamic arguments
	listCmd := exec.CommandContext(ctx, "sudo", "ip", "rule", "list")
	output, err := listCmd.Output()
	if err != nil {
		logger.Error("Failed to list ip rules: %v", err)
	} else {
		ruleSpec := fmt.Sprintf("%d:", priority)
		if strings.Contains(string(output), ruleSpec) {
			logger.Info("Policy rule %d already exists, skipping", priority)
			return nil
		}
	}

	// Add rule: from interface → lookup table (requires root)
	// ip rule add iif wg-server0 table 101 priority 1001
	// #nosec G204 -- sourceInterface, tableID, and priority are controlled values from function parameters and baseTableID calculation
	cmd := exec.CommandContext(ctx, "sudo", "ip", "rule", "add",
		"iif", sourceInterface,
		"table", strconv.Itoa(tableID),
		"priority", strconv.Itoa(priority))

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to add policy rule: %w", err)
	}

	logger.Info("Added policy rule: iif %s → table %d (priority %d)", sourceInterface, tableID, priority)
	return nil
}

// DeletePeerRouting removes all routing configuration for a peer
func (m *PolicyRoutingManager) DeletePeerRouting(ctx context.Context, peerID int) error {
	tableID := m.baseTableID + peerID
	priority := m.basePriority + peerID

	logger.Info("Deleting policy routing for peer %d", peerID)

	// Delete policy rules
	if err := m.deletePolicyRule(ctx, priority); err != nil {
		logger.Error("Failed to delete policy rule: %v", err)
	}

	// Flush routing table (requires root)
	// #nosec G204 -- tableID is controlled integer from baseTableID calculation
	flushCmd := exec.CommandContext(ctx, "sudo", "ip", "route", "flush", "table", strconv.Itoa(tableID))
	if err := flushCmd.Run(); err != nil {
		logger.Error("Failed to flush routing table %d: %v", tableID, err)
	}

	logger.Info("Deleted policy routing for peer %d", peerID)
	return nil
}

// deletePolicyRule deletes an ip rule by priority
func (m *PolicyRoutingManager) deletePolicyRule(ctx context.Context, priority int) error {
	// ip rule del priority {priority} (requires root)
	// #nosec G204 -- priority is controlled integer from basePriority calculation
	cmd := exec.CommandContext(ctx, "sudo", "ip", "rule", "del", "priority", strconv.Itoa(priority))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete policy rule: %w", err)
	}

	logger.Info("Deleted policy rule with priority %d", priority)
	return nil
}

// UpdateRoutingPolicyForInterface updates which namespace routes traffic for an interface
func (m *PolicyRoutingManager) UpdateRoutingPolicyForInterface(
	ctx context.Context,
	interfaceID int,
	selectedPeerID int,
) error {
	db := m.getDB()

	// Get interface details
	var interfaceName string
	err := db.QueryRowContext(ctx, `
		SELECT interface_name
		FROM wireguard_interfaces
		WHERE id = $1
	`, interfaceID).Scan(&interfaceName)

	if err != nil {
		return fmt.Errorf("failed to get interface: %w", err)
	}

	// Get selected peer's routing table
	tableID := m.baseTableID + selectedPeerID
	priority := m.basePriority + selectedPeerID

	logger.Info("Updating routing policy: interface %s → peer %d (table %d)",
		interfaceName, selectedPeerID, tableID)

	// Remove old rule (if exists) - we'll re-add with correct table
	_ = m.deletePolicyRule(ctx, priority)

	// Add new rule
	if err := m.addPolicyRule(ctx, priority, tableID, interfaceName); err != nil {
		return fmt.Errorf("failed to add policy rule: %w", err)
	}

	logger.Info("Successfully updated routing policy for interface %s", interfaceName)
	return nil
}

// ListActivePolicyRules lists all active policy routing rules
func (m *PolicyRoutingManager) ListActivePolicyRules(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, "sudo", "ip", "rule", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list rules: %w", err)
	}

	var rules []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		// Filter for our priority range (1000-9999)
		if strings.Contains(line, "lookup overlay_peer") ||
			(strings.Contains(line, "table") && strings.Contains(line, "priority")) {
			rules = append(rules, line)
		}
	}

	return rules, nil
}

// GetPeerRoutingTable returns the routing table ID for a peer
func (m *PolicyRoutingManager) GetPeerRoutingTable(peerID int) int {
	return m.baseTableID + peerID
}

// GetPeerRoutingPriority returns the routing priority for a peer
func (m *PolicyRoutingManager) GetPeerRoutingPriority(peerID int) int {
	return m.basePriority + peerID
}
