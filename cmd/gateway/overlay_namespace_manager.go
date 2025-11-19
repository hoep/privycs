package main

import (
	"context"
	"database/sql"
	"fmt"
	"os/exec"
	"strings"

	"github.com/hoep/privycs/pkg/logger"
)

// OverlayNamespaceManager handles network namespace operations for overlay peers
type OverlayNamespaceManager struct {
	getDB func() *sql.DB
}

// NewOverlayNamespaceManager creates a new namespace manager
func NewOverlayNamespaceManager(getDB func() *sql.DB) *OverlayNamespaceManager {
	return &OverlayNamespaceManager{
		getDB: getDB,
	}
}

// NamespaceStatus represents the status of a namespace
type NamespaceStatus struct {
	Namespace    string `json:"namespace"`
	Exists       bool   `json:"exists"`
	InterfaceUp  bool   `json:"interface_up"`
	VethPairUp   bool   `json:"veth_pair_up"`
	RoutingTable int    `json:"routing_table,omitempty"`
}

// CreateNamespace creates a new network namespace
func (m *OverlayNamespaceManager) CreateNamespace(ctx context.Context, namespace string) error {
	// Check if namespace already exists
	checkCmd := exec.CommandContext(ctx, "ip", "netns", "list")
	output, err := checkCmd.Output()
	if err == nil && strings.Contains(string(output), namespace) {
		logger.Info("Namespace already exists: %s", namespace)
		return nil
	}

	// Create namespace
	cmd := exec.CommandContext(ctx, "ip", "netns", "add", namespace)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create namespace %s: %w", namespace, err)
	}

	logger.Info("Created network namespace: %s", namespace)

	// Enable loopback in namespace
	loCmd := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "ip", "link", "set", "lo", "up")
	if err := loCmd.Run(); err != nil {
		logger.Error("Failed to enable loopback in namespace %s: %v", namespace, err)
	}

	return nil
}

// DeleteNamespace deletes a network namespace
func (m *OverlayNamespaceManager) DeleteNamespace(ctx context.Context, namespace string) error {
	cmd := exec.CommandContext(ctx, "ip", "netns", "del", namespace)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete namespace %s: %w", namespace, err)
	}

	logger.Info("Deleted network namespace: %s", namespace)
	return nil
}

// SetupVethPair creates a veth pair connecting namespace to default namespace
// veth0-{peer_id} (default ns) <-> veth1-{peer_id} (peer namespace)
func (m *OverlayNamespaceManager) SetupVethPair(ctx context.Context, namespace string, peerID int) error {
	veth0 := fmt.Sprintf("veth0-p%d", peerID)
	veth1 := fmt.Sprintf("veth1-p%d", peerID)

	// Create veth pair
	cmd := exec.CommandContext(ctx, "ip", "link", "add", veth0, "type", "veth", "peer", "name", veth1)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create veth pair: %w", err)
	}

	// Move veth1 into namespace
	moveCmd := exec.CommandContext(ctx, "ip", "link", "set", veth1, "netns", namespace)
	if err := moveCmd.Run(); err != nil {
		return fmt.Errorf("failed to move %s to namespace: %w", veth1, err)
	}

	// Bring up veth0 in default namespace
	upCmd0 := exec.CommandContext(ctx, "ip", "link", "set", veth0, "up")
	if err := upCmd0.Run(); err != nil {
		return fmt.Errorf("failed to bring up %s: %w", veth0, err)
	}

	// Bring up veth1 in namespace
	upCmd1 := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "ip", "link", "set", veth1, "up")
	if err := upCmd1.Run(); err != nil {
		return fmt.Errorf("failed to bring up %s in namespace: %w", veth1, err)
	}

	logger.Info("Created veth pair: %s (default) <-> %s (%s)", veth0, veth1, namespace)
	return nil
}

// StartWireGuardInNamespace starts a WireGuard interface in the specified namespace
func (m *OverlayNamespaceManager) StartWireGuardInNamespace(
	ctx context.Context,
	namespace string,
	interfaceName string,
	configPath string,
) error {
	// Start WireGuard in namespace
	cmd := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "wg-quick", "up", configPath)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to start WireGuard in namespace: %w", err)
	}

	logger.Info("Started WireGuard interface %s in namespace %s", interfaceName, namespace)
	return nil
}

// StopWireGuardInNamespace stops a WireGuard interface in the specified namespace
func (m *OverlayNamespaceManager) StopWireGuardInNamespace(
	ctx context.Context,
	namespace string,
	interfaceName string,
) error {
	cmd := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "wg-quick", "down", interfaceName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to stop WireGuard in namespace: %w", err)
	}

	logger.Info("Stopped WireGuard interface %s in namespace %s", interfaceName, namespace)
	return nil
}

// GetNamespaceStatus checks the status of a namespace
func (m *OverlayNamespaceManager) GetNamespaceStatus(ctx context.Context, namespace string) (*NamespaceStatus, error) {
	status := &NamespaceStatus{
		Namespace: namespace,
	}

	// Check if namespace exists
	checkCmd := exec.CommandContext(ctx, "ip", "netns", "list")
	output, err := checkCmd.Output()
	if err != nil {
		return status, fmt.Errorf("failed to list namespaces: %w", err)
	}

	status.Exists = strings.Contains(string(output), namespace)
	if !status.Exists {
		return status, nil
	}

	// Check if overlay0 interface is up in namespace
	ifCmd := exec.CommandContext(ctx, "ip", "netns", "exec", namespace, "ip", "link", "show", "overlay0")
	ifOutput, err := ifCmd.Output()
	if err == nil {
		status.InterfaceUp = strings.Contains(string(ifOutput), "state UP")
	}

	return status, nil
}

// ActivatePeerNamespace activates a peer by creating namespace and starting WireGuard
func (m *OverlayNamespaceManager) ActivatePeerNamespace(
	ctx context.Context,
	peerID int,
	interfaceID int,
) error {
	db := m.getDB()

	// Get peer details
	var namespace, endpoint, countryCode string
	var configPath sql.NullString
	err := db.QueryRowContext(ctx, `
		SELECT
			p.network_namespace,
			p.endpoint,
			p.country_code,
			i.interface_name
		FROM wireguard_peers p
		JOIN wireguard_interfaces i ON p.interface_id = i.id
		WHERE p.id = $1 AND p.interface_id = $2
	`, peerID, interfaceID).Scan(&namespace, &endpoint, &countryCode, &configPath)

	if err != nil {
		return fmt.Errorf("failed to get peer details: %w", err)
	}

	if namespace == "" {
		return fmt.Errorf("peer %d has no namespace assigned", peerID)
	}

	logger.Info("Activating peer %d in namespace %s (country: %s, endpoint: %s)",
		peerID, namespace, countryCode, endpoint)

	// Create namespace
	if err := m.CreateNamespace(ctx, namespace); err != nil {
		return fmt.Errorf("failed to create namespace: %w", err)
	}

	// Setup veth pair for routing
	if err := m.SetupVethPair(ctx, namespace, peerID); err != nil {
		return fmt.Errorf("failed to setup veth pair: %w", err)
	}

	// TODO: Generate WireGuard config for this peer and start it in namespace
	// This requires implementing the config generation logic

	logger.Info("Successfully activated peer %d in namespace %s", peerID, namespace)
	return nil
}

// DeactivatePeerNamespace deactivates a peer by stopping WireGuard and removing namespace
func (m *OverlayNamespaceManager) DeactivatePeerNamespace(
	ctx context.Context,
	peerID int,
	namespace string,
) error {
	logger.Info("Deactivating peer %d in namespace %s", peerID, namespace)

	// Stop WireGuard in namespace (if running)
	_ = m.StopWireGuardInNamespace(ctx, namespace, "overlay0")

	// Delete veth pair (automatically deleted when namespace is removed)

	// Delete namespace
	if err := m.DeleteNamespace(ctx, namespace); err != nil {
		logger.Error("Failed to delete namespace %s: %v", namespace, err)
		// Don't return error - namespace might already be gone
	}

	logger.Info("Successfully deactivated peer %d", peerID)
	return nil
}

// ListActiveNamespaces lists all active overlay namespaces
func (m *OverlayNamespaceManager) ListActiveNamespaces(ctx context.Context) ([]string, error) {
	cmd := exec.CommandContext(ctx, "ip", "netns", "list")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var namespaces []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "ns-overlay-peer") {
			// Extract namespace name (format: "ns-overlay-peer123 (id: 0)")
			parts := strings.Fields(line)
			if len(parts) > 0 {
				namespaces = append(namespaces, parts[0])
			}
		}
	}

	return namespaces, nil
}

// CleanupOrphanedNamespaces removes namespaces for peers that no longer exist
func (m *OverlayNamespaceManager) CleanupOrphanedNamespaces(ctx context.Context) error {
	db := m.getDB()

	// Get all active namespaces
	activeNamespaces, err := m.ListActiveNamespaces(ctx)
	if err != nil {
		return err
	}

	// Get all peer namespaces from database
	rows, err := db.QueryContext(ctx, `
		SELECT network_namespace
		FROM wireguard_peers
		WHERE network_namespace IS NOT NULL
		  AND network_namespace != ''
		  AND peer_type = 'overlay'
	`)
	if err != nil {
		return fmt.Errorf("failed to query peer namespaces: %w", err)
	}
	defer rows.Close()

	validNamespaces := make(map[string]bool)
	for rows.Next() {
		var ns string
		if err := rows.Scan(&ns); err != nil {
			continue
		}
		validNamespaces[ns] = true
	}

	// Delete namespaces that don't have corresponding database entries
	for _, ns := range activeNamespaces {
		if !validNamespaces[ns] {
			logger.Info("Cleaning up orphaned namespace: %s", ns)
			_ = m.DeleteNamespace(ctx, ns)
		}
	}

	return nil
}
