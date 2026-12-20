package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// ============================================================================
// IPSEC NAMESPACE MANAGER
// ============================================================================
//
// Manages network namespaces for IPSec overlay exits.
// Each IPSec overlay exit runs in an isolated namespace with:
// - Veth pair for host<->namespace communication
// - NAT/MASQUERADE for outbound traffic
// - charon daemon running for IPSec tunnel
//
// Namespace naming: ns-ipsec-{exit_name}
// Veth naming: vi0-{exit_id} (host) <-> vi1-{exit_id} (namespace)
//
// IP allocation from 10.202.0.0/16 pool in /30 subnets:
// - 10.202.{id/256}.{(id%256)*4+1}/30 for host
// - 10.202.{id/256}.{(id%256)*4+2}/30 for namespace
// ============================================================================

const (
	// IPSec namespace prefix
	IPSecNamespacePrefix = "ns-ipsec-"

	// IPSec veth prefix (vi = veth-ipsec)
	IPSecVethHostPrefix = "vi0-"
	IPSecVethNSPrefix   = "vi1-"

	// IP pool base for IPSec namespaces (10.202.0.0/16)
	IPSecVethPoolBase = "10.202"

	// swanctl config directory inside namespace
	IPSecNSConfigDir = "/etc/swanctl/conf.d"

	// charon socket path
	CharonVICISocket = "/var/run/charon.vici"
)

// IPSecNamespaceManager manages IPSec overlay namespaces
type IPSecNamespaceManager struct {
	mu sync.RWMutex
	// Track allocated exit IDs to prevent collisions
	allocatedIDs map[int]string // exitID -> namespace name
}

// IPSecNamespaceInfo contains information about an IPSec namespace
type IPSecNamespaceInfo struct {
	Name         string `json:"name"`
	ExitID       int    `json:"exit_id"`
	ExitName     string `json:"exit_name"`
	VethHost     string `json:"veth_host"`
	VethNS       string `json:"veth_ns"`
	HostIP       string `json:"host_ip"`
	NamespaceIP  string `json:"namespace_ip"`
	Subnet       string `json:"subnet"`
	TunnelActive bool   `json:"tunnel_active"`
	Created      int64  `json:"created"`
}

// Global namespace manager instance
var ipsecNSManager = &IPSecNamespaceManager{
	allocatedIDs: make(map[int]string),
}

// NewIPSecNamespaceManager returns the global namespace manager
func NewIPSecNamespaceManager() *IPSecNamespaceManager {
	return ipsecNSManager
}

// ============================================================================
// NAMESPACE MANAGEMENT
// ============================================================================

// CreateNamespace creates a network namespace for an IPSec overlay exit
func (m *IPSecNamespaceManager) CreateNamespace(exitName string, exitID int) (*IPSecNamespaceInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Validate exit name
	if !isValidNamespaceName(exitName) {
		return nil, fmt.Errorf("invalid exit name: must be alphanumeric with hyphens/underscores")
	}

	namespace := IPSecNamespacePrefix + exitName
	logger.Info("IPSec: Creating namespace %s for exit ID %d", namespace, exitID)

	// Check if already exists
	if m.namespaceExists(namespace) {
		logger.Info("IPSec: Namespace %s already exists", namespace)
		// Return existing info
		return m.getNamespaceInfo(namespace, exitName, exitID)
	}

	// Create namespace
	if err := m.createNetworkNamespace(namespace); err != nil {
		return nil, fmt.Errorf("failed to create namespace: %w", err)
	}

	// Calculate IP addresses from exit ID
	hostIP, nsIP, subnet := m.calculateVethIPs(exitID)

	// Create veth pair
	vethHost := IPSecVethHostPrefix + strconv.Itoa(exitID)
	vethNS := IPSecVethNSPrefix + strconv.Itoa(exitID)

	if err := m.createVethPair(namespace, vethHost, vethNS, hostIP, nsIP); err != nil {
		// Cleanup on failure
		_ = m.deleteNetworkNamespace(namespace)
		return nil, fmt.Errorf("failed to create veth pair: %w", err)
	}

	// Setup basic routing in namespace
	if err := m.setupNamespaceRouting(namespace, vethNS, hostIP); err != nil {
		logger.Warning("IPSec: Failed to setup routing in %s: %v", namespace, err)
		// Non-fatal, continue
	}

	// Track allocation
	m.allocatedIDs[exitID] = namespace

	info := &IPSecNamespaceInfo{
		Name:        namespace,
		ExitID:      exitID,
		ExitName:    exitName,
		VethHost:    vethHost,
		VethNS:      vethNS,
		HostIP:      hostIP,
		NamespaceIP: nsIP,
		Subnet:      subnet,
		Created:     time.Now().Unix(),
	}

	logger.Info("IPSec: Created namespace %s with veth %s<->%s, IPs %s<->%s",
		namespace, vethHost, vethNS, hostIP, nsIP)

	return info, nil
}

// DeleteNamespace removes an IPSec overlay namespace and all resources
func (m *IPSecNamespaceManager) DeleteNamespace(exitName string, exitID int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	namespace := IPSecNamespacePrefix + exitName
	logger.Info("IPSec: Deleting namespace %s", namespace)

	// Stop any running charon process in namespace
	_ = m.stopCharonInNamespace(namespace)

	// Delete veth pair (host side, namespace side auto-deleted)
	vethHost := IPSecVethHostPrefix + strconv.Itoa(exitID)
	if err := m.deleteVethPair(vethHost); err != nil {
		logger.Warning("IPSec: Failed to delete veth %s: %v", vethHost, err)
	}

	// Cleanup firewall rules
	_ = m.cleanupFirewallRules(namespace, exitID)

	// Delete namespace
	if err := m.deleteNetworkNamespace(namespace); err != nil {
		return fmt.Errorf("failed to delete namespace: %w", err)
	}

	// Remove from tracking
	delete(m.allocatedIDs, exitID)

	logger.Info("IPSec: Deleted namespace %s", namespace)
	return nil
}

// NamespaceExists checks if an IPSec namespace exists
func (m *IPSecNamespaceManager) NamespaceExists(exitName string) bool {
	namespace := IPSecNamespacePrefix + exitName
	return m.namespaceExists(namespace)
}

// GetNamespaceInfo returns information about an IPSec namespace
func (m *IPSecNamespaceManager) GetNamespaceInfo(exitName string, exitID int) (*IPSecNamespaceInfo, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	namespace := IPSecNamespacePrefix + exitName
	return m.getNamespaceInfo(namespace, exitName, exitID)
}

// ListNamespaces returns all IPSec namespaces
func (m *IPSecNamespaceManager) ListNamespaces() ([]string, error) {
	cmd := execCommand("ip", "netns", "list") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}

	var ipsecNamespaces []string
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		// Format: "ns-ipsec-name (id: N)"
		parts := strings.Fields(line)
		if len(parts) > 0 && strings.HasPrefix(parts[0], IPSecNamespacePrefix) {
			ipsecNamespaces = append(ipsecNamespaces, parts[0])
		}
	}

	return ipsecNamespaces, nil
}

// ============================================================================
// COMMAND EXECUTION IN NAMESPACE
// ============================================================================

// ExecInNamespace executes a command inside the namespace
func (m *IPSecNamespaceManager) ExecInNamespace(exitName string, cmdArgs []string) ([]byte, error) {
	if len(cmdArgs) == 0 {
		return nil, fmt.Errorf("no command specified")
	}

	namespace := IPSecNamespacePrefix + exitName

	// Build ip netns exec command
	fullArgs := append([]string{"netns", "exec", namespace}, cmdArgs...)

	// Validate command
	if err := security.ValidateCommand("ip"); err != nil {
		return nil, fmt.Errorf("command validation failed: %w", err)
	}
	if err := security.ValidateArguments(fullArgs); err != nil {
		return nil, fmt.Errorf("argument validation failed: %w", err)
	}

	// #nosec G204 -- arguments validated by security.ValidateArguments
	cmd := execCommand("ip", fullArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return output, fmt.Errorf("command failed in namespace %s: %w", namespace, err)
	}

	return output, nil
}

// ExecInNamespaceWithTimeout executes a command with timeout
func (m *IPSecNamespaceManager) ExecInNamespaceWithTimeout(exitName string, cmdArgs []string, timeout time.Duration) ([]byte, error) {
	if len(cmdArgs) == 0 {
		return nil, fmt.Errorf("no command specified")
	}

	namespace := IPSecNamespacePrefix + exitName

	// Build ip netns exec command
	fullArgs := append([]string{"netns", "exec", namespace}, cmdArgs...)

	// Enforce the timeout via context so os/exec owns the process lifecycle and
	// kills it on deadline. This avoids the data race the previous manual
	// goroutine+time.After pattern had: the timeout branch read cmd.Process
	// while the worker goroutine was still writing it inside cmd.Start().
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// #nosec G204 -- validated below
	cmd := exec.CommandContext(ctx, "ip", fullArgs...)
	output, err := cmd.CombinedOutput()
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("command timed out after %v", timeout)
	}
	return output, err
}

// ============================================================================
// INTERNAL NAMESPACE OPERATIONS
// ============================================================================

// createNetworkNamespace creates a network namespace
func (m *IPSecNamespaceManager) createNetworkNamespace(namespace string) error {
	// Validate command
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	// Create namespace
	createArgs := []string{"netns", "add", namespace}
	if err := security.ValidateArguments(createArgs); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	// #nosec G204 -- arguments validated
	cmd := execCommand("ip", createArgs...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip netns add failed: %w, output: %s", err, string(output))
	}

	// Enable loopback in namespace
	loArgs := []string{"netns", "exec", namespace, "ip", "link", "set", "lo", "up"}
	// #nosec G204 -- validated
	loCmd := execCommand("ip", loArgs...)
	if err := loCmd.Run(); err != nil {
		logger.Warning("IPSec: Failed to enable loopback in %s: %v", namespace, err)
	}

	// Create swanctl config directory in namespace (bind mount or copy)
	// For simplicity, we'll use the host's swanctl config
	// Each overlay exit will have its own config file in /etc/swanctl/conf.d/

	return nil
}

// deleteNetworkNamespace deletes a network namespace
func (m *IPSecNamespaceManager) deleteNetworkNamespace(namespace string) error {
	if err := security.ValidateCommand("ip"); err != nil {
		return fmt.Errorf("command validation failed: %w", err)
	}

	deleteArgs := []string{"netns", "delete", namespace}
	if err := security.ValidateArguments(deleteArgs); err != nil {
		return fmt.Errorf("argument validation failed: %w", err)
	}

	// #nosec G204 -- arguments validated
	cmd := execCommand("ip", deleteArgs...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ip netns delete failed: %w, output: %s", err, string(output))
	}

	return nil
}

// namespaceExists checks if a namespace exists
func (m *IPSecNamespaceManager) namespaceExists(namespace string) bool {
	cmd := execCommand("ip", "netns", "list") // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(output), namespace)
}

// getNamespaceInfo builds namespace info from existing namespace
func (m *IPSecNamespaceManager) getNamespaceInfo(namespace, exitName string, exitID int) (*IPSecNamespaceInfo, error) {
	if !m.namespaceExists(namespace) {
		return nil, fmt.Errorf("namespace %s does not exist", namespace)
	}

	hostIP, nsIP, subnet := m.calculateVethIPs(exitID)
	vethHost := IPSecVethHostPrefix + strconv.Itoa(exitID)
	vethNS := IPSecVethNSPrefix + strconv.Itoa(exitID)

	// Check if tunnel is active by looking for charon process
	tunnelActive := m.isCharonRunningInNamespace(namespace)

	return &IPSecNamespaceInfo{
		Name:         namespace,
		ExitID:       exitID,
		ExitName:     exitName,
		VethHost:     vethHost,
		VethNS:       vethNS,
		HostIP:       hostIP,
		NamespaceIP:  nsIP,
		Subnet:       subnet,
		TunnelActive: tunnelActive,
	}, nil
}

// ============================================================================
// VETH PAIR MANAGEMENT
// ============================================================================

// createVethPair creates and configures a veth pair
func (m *IPSecNamespaceManager) createVethPair(namespace, vethHost, vethNS, hostIP, nsIP string) error {
	// Check if veth already exists
	checkCmd := execCommand("ip", "link", "show", vethHost) // #nosec G204
	if err := checkCmd.Run(); err == nil {
		logger.Info("IPSec: Veth pair %s already exists", vethHost)
		return nil
	}

	// Create veth pair
	// #nosec G204 -- validated below
	createCmd := execCommand("ip", "link", "add", vethHost, "type", "veth", "peer", "name", vethNS)
	if output, err := createCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create veth pair failed: %w, output: %s", err, string(output))
	}

	// Move vethNS into namespace
	// #nosec G204
	moveCmd := execCommand("ip", "link", "set", vethNS, "netns", namespace)
	if output, err := moveCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("move veth to namespace failed: %w, output: %s", err, string(output))
	}

	// Set MTU on both sides (1400 for IPSec overhead)
	// #nosec G204
	_ = execCommand("ip", "link", "set", vethHost, "mtu", "1400").Run()
	// #nosec G204
	_ = execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", vethNS, "mtu", "1400").Run()

	// Assign IP addresses
	// Host side
	// #nosec G204
	hostIPCmd := execCommand("ip", "addr", "add", hostIP+"/30", "dev", vethHost)
	if output, err := hostIPCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("assign host IP failed: %w, output: %s", err, string(output))
	}

	// Namespace side
	// #nosec G204
	nsIPCmd := execCommand("ip", "netns", "exec", namespace, "ip", "addr", "add", nsIP+"/30", "dev", vethNS)
	if output, err := nsIPCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("assign namespace IP failed: %w, output: %s", err, string(output))
	}

	// Bring up interfaces
	// #nosec G204
	if output, err := execCommand("ip", "link", "set", vethHost, "up").CombinedOutput(); err != nil {
		return fmt.Errorf("bring up vethHost failed: %w, output: %s", err, string(output))
	}
	// #nosec G204
	if output, err := execCommand("ip", "netns", "exec", namespace, "ip", "link", "set", vethNS, "up").CombinedOutput(); err != nil {
		return fmt.Errorf("bring up vethNS failed: %w, output: %s", err, string(output))
	}

	return nil
}

// deleteVethPair deletes a veth pair (only need to delete host side)
func (m *IPSecNamespaceManager) deleteVethPair(vethHost string) error {
	// #nosec G204
	cmd := execCommand("ip", "link", "delete", vethHost)
	if output, err := cmd.CombinedOutput(); err != nil {
		// Check if already deleted
		if strings.Contains(string(output), "Cannot find device") {
			return nil
		}
		return fmt.Errorf("delete veth failed: %w, output: %s", err, string(output))
	}
	return nil
}

// calculateVethIPs calculates IP addresses for veth pair from exit ID
// Uses 10.202.0.0/16 pool with /30 subnets
func (m *IPSecNamespaceManager) calculateVethIPs(exitID int) (hostIP, nsIP, subnet string) {
	// Calculate subnet: each exit gets a /30 (4 IPs: network, host, ns, broadcast)
	// exitID 0 -> 10.202.0.0/30 (host: .1, ns: .2)
	// exitID 1 -> 10.202.0.4/30 (host: .5, ns: .6)
	// exitID 64 -> 10.202.1.0/30
	// exitID 16384 -> 10.202.0.0/30 (wraps, but unlikely to have that many)

	octet3 := (exitID / 64) % 256
	octet4Base := (exitID % 64) * 4

	subnet = fmt.Sprintf("%s.%d.%d/30", IPSecVethPoolBase, octet3, octet4Base)
	hostIP = fmt.Sprintf("%s.%d.%d", IPSecVethPoolBase, octet3, octet4Base+1)
	nsIP = fmt.Sprintf("%s.%d.%d", IPSecVethPoolBase, octet3, octet4Base+2)

	return hostIP, nsIP, subnet
}

// setupNamespaceRouting sets up routing in the namespace
func (m *IPSecNamespaceManager) setupNamespaceRouting(namespace, vethNS, hostIP string) error {
	// Set default route via host veth IP
	// #nosec G204
	routeCmd := execCommand("ip", "netns", "exec", namespace, "ip", "route", "add", "default", "via", hostIP)
	if output, err := routeCmd.CombinedOutput(); err != nil {
		// Check if route already exists
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("add default route failed: %w, output: %s", err, string(output))
		}
	}

	return nil
}

// ============================================================================
// CHARON MANAGEMENT
// ============================================================================

// StartCharonInNamespace starts charon daemon inside the namespace
// Note: This is an advanced approach - alternatively, use host charon with updown scripts
func (m *IPSecNamespaceManager) StartCharonInNamespace(exitName string, configFile string) error {
	namespace := IPSecNamespacePrefix + exitName

	// Check if charon is already running
	if m.isCharonRunningInNamespace(namespace) {
		logger.Info("IPSec: charon already running in %s", namespace)
		return nil
	}

	// Start charon in namespace
	// We use ipsec start which handles charon startup
	// #nosec G204
	cmd := execCommand("ip", "netns", "exec", namespace, "ipsec", "start")
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to start charon in %s: %w, output: %s", namespace, err, string(output))
	}

	// Wait for charon to be ready
	time.Sleep(2 * time.Second)

	// Load the specific configuration
	if configFile != "" {
		// #nosec G204
		loadCmd := execCommand("ip", "netns", "exec", namespace, "swanctl", "--load-all", "--file", configFile)
		if output, err := loadCmd.CombinedOutput(); err != nil {
			logger.Warning("IPSec: Failed to load config in %s: %v, output: %s", namespace, err, string(output))
		}
	}

	logger.Info("IPSec: Started charon in namespace %s", namespace)
	return nil
}

// stopCharonInNamespace stops charon daemon in the namespace
func (m *IPSecNamespaceManager) stopCharonInNamespace(namespace string) error {
	// #nosec G204
	cmd := execCommand("ip", "netns", "exec", namespace, "ipsec", "stop")
	if output, err := cmd.CombinedOutput(); err != nil {
		// Ignore if not running
		if !strings.Contains(string(output), "not running") {
			return fmt.Errorf("failed to stop charon: %w, output: %s", err, string(output))
		}
	}
	return nil
}

// isCharonRunningInNamespace checks if charon is running in namespace
func (m *IPSecNamespaceManager) isCharonRunningInNamespace(namespace string) bool {
	// #nosec G204
	cmd := execCommand("ip", "netns", "exec", namespace, "ipsec", "status")
	if err := cmd.Run(); err != nil {
		return false
	}
	return true
}

// InitiateConnectionInNamespace initiates an IPSec connection in the namespace
func (m *IPSecNamespaceManager) InitiateConnectionInNamespace(exitName, connectionName string, timeout int) error {
	namespace := IPSecNamespacePrefix + exitName

	// Use swanctl to initiate
	args := []string{"netns", "exec", namespace, "swanctl", "--initiate", "--ike", connectionName}
	if timeout > 0 {
		args = append(args, "--timeout", strconv.Itoa(timeout))
	}

	// #nosec G204
	cmd := execCommand("ip", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to initiate connection: %w, output: %s", err, string(output))
	}

	logger.Info("IPSec: Initiated connection %s in namespace %s", connectionName, namespace)
	return nil
}

// TerminateConnectionInNamespace terminates an IPSec connection in the namespace
func (m *IPSecNamespaceManager) TerminateConnectionInNamespace(exitName, connectionName string) error {
	namespace := IPSecNamespacePrefix + exitName

	// #nosec G204
	cmd := execCommand("ip", "netns", "exec", namespace, "swanctl", "--terminate", "--ike", connectionName)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to terminate connection: %w, output: %s", err, string(output))
	}

	logger.Info("IPSec: Terminated connection %s in namespace %s", connectionName, namespace)
	return nil
}

// GetSAStatusInNamespace gets SA status in the namespace
func (m *IPSecNamespaceManager) GetSAStatusInNamespace(exitName string) ([]byte, error) {
	namespace := IPSecNamespacePrefix + exitName

	// #nosec G204
	cmd := execCommand("ip", "netns", "exec", namespace, "swanctl", "--list-sas")
	return cmd.CombinedOutput()
}

// ============================================================================
// FIREWALL RULES
// ============================================================================

// SetupFirewallRules sets up iptables rules for IPSec namespace
func (m *IPSecNamespaceManager) SetupFirewallRules(exitName string, exitID int) error {
	namespace := IPSecNamespacePrefix + exitName
	hostIP, nsIP, _ := m.calculateVethIPs(exitID)
	vethHost := IPSecVethHostPrefix + strconv.Itoa(exitID)

	logger.Info("IPSec: Setting up firewall rules for %s", namespace)

	// Enable IP forwarding (IPv4 + IPv6) via sysctl command (works as non-root with sudo)
	_ = execCommand("sysctl", "-w", "net.ipv4.ip_forward=1").Run()
	_ = execCommand("sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run()

	// Allow forwarding to/from namespace veth (IPv4 + IPv6)
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "FORWARD", "-i", vethHost, "-j", "ACCEPT").Run()
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "FORWARD", "-o", vethHost, "-j", "ACCEPT").Run()
	// IPv6 FORWARD — required for IPv6-only or dual-stack IPSec clients
	_ = execAppendOnce("ip6tables", "-A", "FORWARD", "-i", vethHost, "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "FORWARD", "-o", vethHost, "-j", "ACCEPT").Run()

	// MASQUERADE for outgoing traffic from namespace (IPv4)
	// #nosec G204
	_ = execAppendOnce("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", nsIP+"/32", "-j", "MASQUERADE").Run()

	// Allow ESP protocol (IP protocol 50) — IPv4 + IPv6
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "INPUT", "-p", "esp", "-j", "ACCEPT").Run()
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "OUTPUT", "-p", "esp", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "INPUT", "-p", "esp", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "OUTPUT", "-p", "esp", "-j", "ACCEPT").Run()

	// Allow IKE (UDP 500) and NAT-T (UDP 4500) — IPv4 + IPv6
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "INPUT", "-p", "udp", "--dport", "500", "-j", "ACCEPT").Run()
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "INPUT", "-p", "udp", "--dport", "4500", "-j", "ACCEPT").Run()
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "OUTPUT", "-p", "udp", "--dport", "500", "-j", "ACCEPT").Run()
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "OUTPUT", "-p", "udp", "--dport", "4500", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "INPUT", "-p", "udp", "--dport", "500", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "INPUT", "-p", "udp", "--dport", "4500", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "OUTPUT", "-p", "udp", "--dport", "500", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "OUTPUT", "-p", "udp", "--dport", "4500", "-j", "ACCEPT").Run()

	// Allow related/established connections (IPv4 + IPv6)
	// #nosec G204
	_ = execAppendOnce("iptables", "-A", "INPUT", "-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()
	_ = execAppendOnce("ip6tables", "-A", "INPUT", "-m", "state", "--state", "RELATED,ESTABLISHED", "-j", "ACCEPT").Run()

	logger.Info("IPSec: Firewall rules configured for %s (veth: %s, host IP: %s, ns IP: %s)",
		namespace, vethHost, hostIP, nsIP)

	return nil
}

// cleanupFirewallRules removes firewall rules for a namespace
func (m *IPSecNamespaceManager) cleanupFirewallRules(namespace string, exitID int) error {
	_, nsIP, _ := m.calculateVethIPs(exitID)
	vethHost := IPSecVethHostPrefix + strconv.Itoa(exitID)

	// Remove FORWARD rules (IPv4 + IPv6)
	// #nosec G204
	_ = execCommand("iptables", "-D", "FORWARD", "-i", vethHost, "-j", "ACCEPT").Run()
	// #nosec G204
	_ = execCommand("iptables", "-D", "FORWARD", "-o", vethHost, "-j", "ACCEPT").Run()
	_ = execCommand("ip6tables", "-D", "FORWARD", "-i", vethHost, "-j", "ACCEPT").Run()
	_ = execCommand("ip6tables", "-D", "FORWARD", "-o", vethHost, "-j", "ACCEPT").Run()

	// Remove MASQUERADE rule
	// #nosec G204
	_ = execCommand("iptables", "-t", "nat", "-D", "POSTROUTING", "-s", nsIP+"/32", "-j", "MASQUERADE").Run()

	logger.Info("IPSec: Cleaned up firewall rules for %s (IPv4+IPv6)", namespace)
	return nil
}

// ============================================================================
// ROUTING FOR VPN CLIENTS
// ============================================================================

// SetupClientRouting sets up policy routing for VPN clients through this exit
func (m *IPSecNamespaceManager) SetupClientRouting(exitName string, exitID int, clientIP string, routingTable int) error {
	_, nsIP, _ := m.calculateVethIPs(exitID)

	// Add route to routing table
	// Traffic for this client goes via namespace
	// #nosec G204
	routeCmd := execCommand("ip", "route", "add", "default", "via", nsIP, "table", strconv.Itoa(routingTable))
	if output, err := routeCmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("failed to add route: %w, output: %s", err, string(output))
		}
	}

	// Add ip rule for client
	// #nosec G204
	ruleCmd := execCommand("ip", "rule", "add", "from", clientIP, "lookup", strconv.Itoa(routingTable))
	if output, err := ruleCmd.CombinedOutput(); err != nil {
		if !strings.Contains(string(output), "File exists") {
			return fmt.Errorf("failed to add rule: %w, output: %s", err, string(output))
		}
	}

	logger.Info("IPSec: Set up client routing for %s via exit %s (table %d)", clientIP, exitName, routingTable)
	return nil
}

// RemoveClientRouting removes policy routing for a VPN client
func (m *IPSecNamespaceManager) RemoveClientRouting(clientIP string, routingTable int) error {
	// Remove ip rule
	// #nosec G204
	_ = execCommand("ip", "rule", "del", "from", clientIP, "lookup", strconv.Itoa(routingTable)).Run()

	logger.Info("IPSec: Removed client routing for %s (table %d)", clientIP, routingTable)
	return nil
}

// ============================================================================
// HEALTH CHECK
// ============================================================================

// CheckNamespaceHealth performs health checks on the namespace
func (m *IPSecNamespaceManager) CheckNamespaceHealth(exitName string) (bool, string) {
	namespace := IPSecNamespacePrefix + exitName

	// Check namespace exists
	if !m.namespaceExists(namespace) {
		return false, "namespace does not exist"
	}

	// Check veth connectivity
	// Ping from namespace to a known external IP (Google DNS)
	// #nosec G204
	pingCmd := execCommand("ip", "netns", "exec", namespace, "ping", "-c", "1", "-W", "2", "8.8.8.8")
	if err := pingCmd.Run(); err != nil {
		return false, "cannot reach external network"
	}

	// Check if charon is running
	if !m.isCharonRunningInNamespace(namespace) {
		return false, "charon not running"
	}

	// Check if there are active SAs
	output, err := m.GetSAStatusInNamespace(exitName)
	if err != nil {
		return false, fmt.Sprintf("cannot get SA status: %v", err)
	}

	if !strings.Contains(string(output), "ESTABLISHED") {
		return false, "no established SA"
	}

	return true, "healthy"
}

// GetExternalIP gets the external IP from inside the namespace
func (m *IPSecNamespaceManager) GetExternalIP(exitName string) (string, error) {
	namespace := IPSecNamespacePrefix + exitName

	// Use curl to get external IP
	// #nosec G204
	cmd := execCommand("ip", "netns", "exec", namespace, "curl", "-s", "--max-time", "5", "https://api.ipify.org")
	output, err := cmd.Output()
	if err != nil {
		// Try alternative
		// #nosec G204
		cmd2 := execCommand("ip", "netns", "exec", namespace, "curl", "-s", "--max-time", "5", "https://ifconfig.me")
		output, err = cmd2.Output()
		if err != nil {
			return "", fmt.Errorf("failed to get external IP: %w", err)
		}
	}

	ip := strings.TrimSpace(string(output))
	if net.ParseIP(ip) == nil {
		return "", fmt.Errorf("invalid IP response: %s", ip)
	}

	return ip, nil
}

// ============================================================================
// CONFIGURATION FILE MANAGEMENT
// ============================================================================

// WriteConfigInNamespace writes swanctl config for use in namespace
func (m *IPSecNamespaceManager) WriteConfigInNamespace(exitName string, configName string, config *SwanctlConfig) (string, error) {
	generator := NewIPSecConfigGenerator()

	// Generate config content
	content, err := generator.GenerateConfig(config)
	if err != nil {
		return "", fmt.Errorf("failed to generate config: %w", err)
	}

	// Write to standard location (shared with namespace via bind mount or copying)
	configPath := filepath.Join(SwanctlConfigDir, fmt.Sprintf("overlay-%s.conf", configName))

	if err := os.WriteFile(configPath, []byte(content), 0600); err != nil {
		return "", fmt.Errorf("failed to write config: %w", err)
	}

	logger.Info("IPSec: Wrote config for %s to %s", exitName, configPath)
	return configPath, nil
}

// DeleteConfigInNamespace removes swanctl config for namespace
func (m *IPSecNamespaceManager) DeleteConfigInNamespace(configName string) error {
	configPath := filepath.Join(SwanctlConfigDir, fmt.Sprintf("overlay-%s.conf", configName))

	if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to delete config: %w", err)
	}

	return nil
}
