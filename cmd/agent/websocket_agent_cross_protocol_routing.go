package main

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT CROSS-PROTOCOL ROUTING COMMANDS
// ============================================================================
//
// This file implements cross-protocol overlay routing commands for the agent.
// It enables routing between different VPN protocols:
// - WireGuard clients → WireGuard exits
// - WireGuard clients → OpenVPN exits
// - OpenVPN clients → WireGuard exits
// - OpenVPN clients → OpenVPN exits
//
// Architecture:
//   Gateway (DB + Business Logic) → WebSocket → Agent (System Commands)
//
// Traffic Flow:
//   Client (WG/OVPN) → ip rules → VPN Exit Namespace (WG/OVPN) → Internet
//
// Command: apply_cross_protocol_routing
//   - client_id, client_protocol, client_network
//   - exit_id, exit_protocol
//   - namespace, veth_host, veth_ns, veth_subnet, tunnel_ip
//
// Compliance: CLAUDE.md - Agent uses system commands, no DB access
// ============================================================================

// applyCrossProtocolRoutingCommand applies routing for any client type to any exit type
// This is the unified routing command that handles all protocol combinations
func (w *WebSocketAgent) applyCrossProtocolRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()
	logger.Info("applyCrossProtocolRoutingCommand received with args: %v", args)

	// Parse client information
	clientID, _ := args["client_id"].(float64)
	clientProtocol, _ := args["client_protocol"].(string)
	clientNetwork, _ := args["client_network"].(string)

	// Parse exit information
	exitID, _ := args["exit_id"].(float64)
	exitProtocol, _ := args["exit_protocol"].(string)

	// Parse namespace routing parameters
	namespace, _ := args["namespace"].(string)
	// veth_host is the gateway-sent host-side veth device name (e.g.
	// "v0-ovpn-4" for an OpenVPN exit). It is the exit-side routing device and
	// is preferred over a locally-computed name so the IPv4 table dev is robust
	// to any future naming divergence from the gateway.
	vethHost, _ := args["veth_host"].(string)
	vethNs, _ := args["veth_ns"].(string)
	tunnelIP, _ := args["tunnel_ip"].(string)
	gatewayIP, _ := args["gateway_ip"].(string)

	// Parse MTU configuration for overlay routing
	overlayMTU, _ := args["overlay_mtu"].(float64)

	// Request tracking
	requestID, _ := args["request_id"].(string)

	// Validate required fields
	if clientID == 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_id required (request_id: %s)", requestID)}
	}
	if clientProtocol == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_protocol required (request_id: %s)", requestID)}
	}
	if clientNetwork == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_network required (request_id: %s)", requestID)}
	}
	if exitID == 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("exit_id required (request_id: %s)", requestID)}
	}
	if exitProtocol == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("exit_protocol required (request_id: %s)", requestID)}
	}
	if namespace == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("namespace required (request_id: %s)", requestID)}
	}

	clientIDInt := int(clientID)
	exitIDInt := int(exitID)

	logger.Info("Applying cross-protocol routing: %s client %d (%s) -> %s exit %d (ns: %s)",
		clientProtocol, clientIDInt, clientNetwork, exitProtocol, exitIDInt, namespace)

	// Extract the IP address from the client network (remove CIDR if present)
	clientIP := extractClientIPFromNetwork(clientNetwork)
	if clientIP == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("invalid client_network format (request_id: %s)", requestID)}
	}

	// Determine the gateway IP for the namespace veth pair.
	//
	// IMPORTANT: for OpenVPN / IPSec exits the gateway sends veth_ns as a
	// DEVICE NAME (e.g. "v1-ovpn-4"), not an IP, so extractIPFromVeth returns
	// "". The previous code took the `vethNs != ""` branch and assigned that
	// empty string, never reaching the protocol-specific resolver below — so
	// vethGatewayIP stayed empty, setupCrossProtocolRoutingTable failed, Step 2
	// never ran, and the client's `from <ip> lookup <table>` source rule was
	// never installed. Result: WG-client -> OpenVPN/IPSec-exit shielded clients
	// had NO internet (no overlay egress rule). Only fall back when veth_ns
	// actually carried an IP.
	var vethGatewayIP string
	if gatewayIP != "" {
		vethGatewayIP = gatewayIP
	} else if ip := extractIPFromVeth(vethNs); ip != "" {
		// veth_ns carried an actual IP — use it directly.
		vethGatewayIP = ip
	} else if exitProtocol == "wireguard" {
		var err error
		vethGatewayIP, err = w.getVethGatewayIP(exitIDInt)
		if err != nil {
			return &CommandResult{Success: false, Error: fmt.Sprintf("failed to get veth gateway: %v (request_id: %s)", err, requestID)}
		}
	} else {
		// OpenVPN / IPSec exit: resolve the namespace-side veth IP from state.
		vethGatewayIP = w.getOpenVPNNamespaceGateway(namespace, exitIDInt)
	}

	if vethGatewayIP == "" {
		return &CommandResult{Success: false, Error: fmt.Sprintf("could not resolve veth gateway IP for %s exit %d (request_id: %s)", exitProtocol, exitIDInt, requestID)}
	}

	// Create routing table for this client
	// Use a different table base for OpenVPN clients to avoid conflicts
	var tableNum int
	if clientProtocol == "wireguard" {
		tableNum = overlayClientTableBase + clientIDInt
	} else {
		// OpenVPN clients get tables starting at 5000 to avoid conflict with WireGuard peers
		tableNum = 5000 + clientIDInt
	}

	// Resolve the client's IPv6 VIP ONCE. Everything below keys off this: a
	// client that has no IPv6 has no IPv6 to route, so the IPv6 steps are not
	// part of this command's contract for it and must not be able to fail it.
	// A client that HAS an IPv6 VIP must get every IPv6 step, or its v6 traffic
	// falls through to the main table and egresses the host's WAN — the overlay
	// is bypassed while the database says the client is shielded.
	//
	// For OpenVPN clients the IPv6 is read from the live status file
	// (VirtAddrV6 column). WireGuard and IPSec clients wire IPv6 from their own
	// routing handlers, so resolveClientIPv6 returns "" for them by design.
	clientIPv6 := w.resolveClientIPv6(clientProtocol, clientIDInt, clientIP)
	dualStack := clientIPv6 != ""

	// steps records, step by step, what actually landed in the kernel. Steps
	// that carry the command's contract ("this client's traffic egresses via
	// this exit and the replies come back") are FATAL: if they fail, the
	// command must say so instead of returning Success with a half-built path.
	// Steps that are tuning, or that do not apply to this client, are recorded
	// as warnings and reported in the result — visible, but never a false alarm.
	steps := &xprotoStepLog{}

	// Step 1: Setup routing table with route to namespace gateway
	if err := w.setupCrossProtocolRoutingTable(tableNum, vethGatewayIP, exitIDInt, exitProtocol, vethHost); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to setup routing table: %v (request_id: %s)", err, requestID)}
	}

	// Step 1b: A dual-stack client whose table has no IPv6 default route is the
	// leak case. The v6 source rule below sends its traffic to this table; an
	// `ip rule` whose table yields no match does NOT drop the packet, it falls
	// through to the next rule and ends up in `main` — straight out the host's
	// WAN interface. setupCrossProtocolRoutingTable only installs the v6 default
	// when it can resolve the exit veth's link-local (a WireGuard-exit shape:
	// v0-<exitID>); it logs a warning and returns nil otherwise. Read the kernel
	// rather than trusting that intent, and fail the command when a client that
	// has IPv6 has no IPv6 exit route.
	if dualStack && !w.tableHasIPv6Default(tableNum) {
		steps.fail("ipv6_default_route", fmt.Errorf(
			"table %d has no IPv6 default route for %s exit %d: client IPv6 %s would fall through to the main table and egress the host WAN instead of the exit",
			tableNum, exitProtocol, exitIDInt, clientIPv6))
	}

	// Step 2: Add ip rule to use the routing table for this client's traffic
	if err := w.addClientRoutingRule(clientIP, tableNum); err != nil {
		return &CommandResult{Success: false, Error: fmt.Sprintf("failed to add routing rule: %v (request_id: %s)", err, requestID)}
	}

	// Step 2b: Same for IPv6 — LOAD-BEARING whenever the client has an IPv6 VIP.
	// Without the source rule the client's IPv6 never enters the overlay table
	// at all: it takes the main netns default route and leaks out eth0 while
	// IPv4 is correctly overlay-routed.
	if dualStack {
		if err := w.addClientRoutingRuleIPv6(clientIPv6, tableNum); err != nil {
			steps.fail("ipv6_source_rule", fmt.Errorf("client IPv6 %s not routed to table %d: %w", clientIPv6, tableNum, err))
		} else {
			logger.Info("Cross-protocol IPv6 source rule: from %s/128 -> table %d", clientIPv6, tableNum)
		}
	}

	// Step 3: Ensure NAT MASQUERADE is set up in exit namespace.
	// LOAD-BEARING. This is NOT a "might already be set up" case: the helper
	// short-circuits on `iptables -C` and returns nil when the rule is already
	// there, so an error here means the rule is genuinely absent AND could not
	// be installed. Without it, packets leave the exit tunnel carrying the
	// client's VIP as source and the upstream drops them — the client has no
	// internet while the database says routed.
	if err := w.ensureCrossProtocolNATMasquerade(namespace, exitProtocol, tunnelIP); err != nil {
		steps.fail("nat_masquerade", err)
	}

	// Step 3b: IPv6 MASQUERADE in the exit namespace. Required whenever the
	// client is dual-stack so replies from the internet (destined to the
	// namespace's egress IPv6) can be un-NATed back to the client's VIP.
	//
	// Fatal only for a dual-stack client. For a v4-only client this call is
	// namespace-level preparation that no traffic of THIS client depends on,
	// and ensureNATMasqueradeIPv6 derives the tunnel interface from an `ns-`
	// prefix (a WireGuard-exit shape) — failing a v4-only client's routing on
	// that would be a false alarm about IPv6 it does not have.
	if err := w.ensureNATMasqueradeIPv6(exitIDInt, namespace, exitProtocol); err != nil {
		if dualStack {
			steps.fail("ipv6_nat_masquerade", fmt.Errorf("namespace %s: %w", namespace, err))
		} else {
			steps.warn("ipv6_nat_masquerade", fmt.Errorf("namespace %s: %w (client is IPv4-only, not load-bearing here)", namespace, err))
		}
	}

	// Step 4: Add return route in namespace for client subnet.
	// LOAD-BEARING: without it the exit namespace has no path back to the client
	// subnet and every reply is dropped. The helper skips routes that already
	// exist, so an error is a real, un-installable route — not an idempotent
	// no-op. (It also carries the DNS-network routes, which the namespace needs
	// to answer the client's resolver traffic.)
	// IMPORTANT: ensureNamespaceReturnRoute expects namespace-side IP (vethGatewayIP)
	// It internally calls namespaceToHostIP() to get the host IP for the gateway.
	// Do NOT pass hostSideIP here - that would cause double subtraction resulting in network address!
	clientSubnet := w.getClientSubnet(clientIP)
	if err := w.ensureNamespaceReturnRoute(namespace, clientSubnet, vethGatewayIP); err != nil {
		steps.fail("namespace_return_route", err)
	}

	// Step 4a: Same for IPv6 — LOAD-BEARING for a dual-stack client. Without this
	// return route, de-MASQUERADE'd replies (dst rewritten to the client's IPv6)
	// take the namespace's v6 default route via the upstream WG tunnel — looping
	// back to the provider where they're dropped. The symmetric IPv4 route at
	// Step 4 above prevents this for IPv4; this prevents it for IPv6. The symptom
	// of it missing is exactly the silent one this command used to report as
	// success: SYN goes out, SYN-ACK reaches the namespace, the reply never
	// reaches the client.
	if dualStack {
		clientSubnetIPv6 := w.getClientSubnetIPv6(clientIPv6)
		if clientSubnetIPv6 == "" {
			steps.fail("ipv6_namespace_return_route", fmt.Errorf("cannot derive /64 for client IPv6 %s", clientIPv6))
		} else if err := w.ensureNamespaceReturnRouteIPv6(namespace, clientSubnetIPv6, exitIDInt, exitProtocol); err != nil {
			steps.fail("ipv6_namespace_return_route", fmt.Errorf("%s in %s: %w", clientSubnetIPv6, namespace, err))
		}
	}

	// Step 4b: Ensure MASQUERADE for client subnet on ALL interfaces.
	// LOAD-BEARING. Domain routing (ip rules at priority 750) can route client
	// traffic through overlay exit namespaces (e.g., domain_route_1 for streaming
	// services). Without a catch-all MASQUERADE, the overlay namespace receives
	// packets with the original client source IP (e.g., 10.100.120.x) but has no
	// return route for that subnet — responses get lost. MASQUERADE in the main
	// namespace rewrites the source to the veth IP before the packet enters the
	// namespace, ensuring the return path works correctly. Idempotent: the helper
	// returns nil when the rule is already present.
	if err := w.ensureVIPSubnetMasquerade(clientSubnet); err != nil {
		steps.fail("client_subnet_masquerade", err)
	}

	// Step 5: For OpenVPN clients, ensure the client's traffic can reach the
	// namespace. LOAD-BEARING: forwarding must be on and the client's forwarded
	// traffic must survive the FORWARD chain, or nothing this command installed
	// ever carries a packet.
	if clientProtocol == "openvpn" {
		if err := w.ensureOpenVPNClientRouting(clientIP, clientNetwork); err != nil {
			steps.fail("openvpn_client_forwarding", err)
		}
	}

	// Step 6: Apply overlay MTU to OpenVPN tun interface when routing through
	// WireGuard exit. This prevents fragmentation when OpenVPN (default MTU 1500)
	// traffic goes through a WireGuard overlay (typically MTU 1420).
	//
	// NOT load-bearing, and deliberately so: the routing contract (traffic
	// egresses via the exit, replies return) holds without it — an unclamped MTU
	// degrades throughput, it does not put the client on the wrong network. The
	// MTU is also a property of a tun device SHARED by every client on that
	// OpenVPN interface, so a failure here is not this client's failure. It is
	// reported in the result instead of being dropped.
	var appliedMTU int
	if clientProtocol == "openvpn" && exitProtocol == "wireguard" && overlayMTU > 0 {
		mtuInt := int(overlayMTU)
		if err := w.applyOpenVPNInterfaceMTU(clientNetwork, mtuInt); err != nil {
			steps.warn("overlay_mtu", fmt.Errorf("MTU %d not applied to the OpenVPN interface for %s: %w (routing is in place; expect fragmentation)", mtuInt, clientNetwork, err))
		} else {
			appliedMTU = mtuInt
			logger.Info("Applied MTU %d to OpenVPN interface for client network %s", mtuInt, clientNetwork)
		}
	}

	// Verify v4 and v6 defaults in this table point to the same dev.
	w.assertOverlayDefaultsAligned(tableNum)

	executionTime := time.Since(startTime).Milliseconds()

	result := map[string]interface{}{
		"request_id":        requestID,
		"client_id":         clientIDInt,
		"client_protocol":   clientProtocol,
		"client_network":    clientNetwork,
		"client_ip":         clientIP,
		"exit_id":           exitIDInt,
		"exit_protocol":     exitProtocol,
		"namespace":         namespace,
		"routing_table":     tableNum,
		"veth_gateway":      vethGatewayIP,
		"ipv6_routed":       dualStack,
		"execution_time_ms": executionTime,
	}
	if dualStack {
		result["client_ipv6"] = clientIPv6
	}

	// Include applied MTU if set
	if appliedMTU > 0 {
		result["applied_mtu"] = appliedMTU
	}

	// Warnings are reported on success too: an operator who is told "routed"
	// must still be able to see what did not land.
	if len(steps.warnings) > 0 {
		result["warnings"] = steps.warnings
	}

	if len(steps.failures) > 0 {
		result["failed_steps"] = steps.failures
		errMsg := fmt.Sprintf("cross-protocol routing NOT fully applied for %s client %d -> %s exit %d (table %d): %s (request_id: %s)",
			clientProtocol, clientIDInt, exitProtocol, exitIDInt, tableNum, strings.Join(steps.failures, "; "), requestID)
		logger.Error("%s", errMsg)
		return &CommandResult{
			Success: false,
			Error:   errMsg,
			Result:  result,
		}
	}

	logger.Info("Cross-protocol routing applied: %s client %d -> %s exit %d via table %d in %dms",
		clientProtocol, clientIDInt, exitProtocol, exitIDInt, tableNum, executionTime)

	return &CommandResult{
		Success: true,
		Result:  result,
	}
}

// xprotoStepLog accumulates the per-step truth of one cross-protocol routing
// apply.
//
// It exists because of the defect this file is being repaired for: seven
// load-bearing setup steps logged their failure to logger.Warning and the
// command returned Success:true regardless. The gateway then recorded the
// client as routed through the exit while the kernel had no NAT rule, no
// return route, or no IPv6 rule at all — a client silently on the wrong
// network, or leaking IPv6 past the overlay, with nothing anywhere saying so.
//
// A failure here is a step that carries the command's contract. A warning is a
// step that does not apply to this client, or that only degrades performance:
// recording those as failures would train the operator to ignore the result,
// which is its own kind of lie.
type xprotoStepLog struct {
	failures []string
	warnings []string
}

func (s *xprotoStepLog) fail(step string, err error) {
	logger.Error("Cross-protocol routing step %s FAILED: %v", step, err)
	s.failures = append(s.failures, fmt.Sprintf("%s: %v", step, err))
}

func (s *xprotoStepLog) warn(step string, err error) {
	logger.Warning("Cross-protocol routing step %s degraded: %v", step, err)
	s.warnings = append(s.warnings, fmt.Sprintf("%s: %v", step, err))
}

// tableHasIPv6Default reports whether the routing table actually carries an
// IPv6 default route. It reads the kernel instead of trusting the return value
// of the setup call: setupCrossProtocolRoutingTable installs the v6 default
// only when it can resolve the exit veth's link-local address and returns nil
// when it cannot, so "no error" does not mean "IPv6 exit route present".
func (w *WebSocketAgent) tableHasIPv6Default(tableNum int) bool {
	out, err := execCommand("ip", "-6", "route", "show", "default",
		"table", strconv.Itoa(tableNum)).Output() // #nosec G204
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "default")
}

// extractClientIPFromNetwork extracts the IP address from a network string
// Supports both IPv4 and IPv6:
// e.g., "10.8.0.2/24" -> "10.8.0.2", "fd43:43:45::6/128" -> "fd43:43:45::6"
func extractClientIPFromNetwork(network string) string {
	if network == "" {
		return ""
	}
	// Remove CIDR notation if present
	if idx := strings.Index(network, "/"); idx != -1 {
		network = network[:idx]
	}
	// Validate it looks like an IP (IPv4 or IPv6)
	if net.ParseIP(network) != nil {
		return network
	}
	return ""
}

// extractIPFromVeth extracts IP address from veth specification
// e.g., "10.200.1.2/30" -> "10.200.1.2", "v1-123" -> ""
func extractIPFromVeth(veth string) string {
	if veth == "" {
		return ""
	}
	// If it's already an IP address
	if strings.Count(veth, ".") == 3 {
		// Remove CIDR if present
		if idx := strings.Index(veth, "/"); idx != -1 {
			return veth[:idx]
		}
		return veth
	}
	return ""
}

// getOpenVPNNamespaceGateway returns the gateway IP for an OpenVPN exit namespace
// IMPORTANT: Uses Gateway-allocated VethSubnet from state (NOT calculated!)
func (w *WebSocketAgent) getOpenVPNNamespaceGateway(namespace string, exitID int) string {
	// Step 1: Try to get from state (Gateway-allocated subnet)
	if entry, ok := w.overlayState.GetNamespaceByPeerID(exitID); ok && entry.VethSubnet != "" {
		_, nsIPWithMask, _, _ := parseSubnetToVethIPs(entry.VethSubnet)
		nsIP := strings.Split(nsIPWithMask, "/")[0]
		logger.Debug("getOpenVPNNamespaceGateway: Using Gateway-allocated subnet %s for exit %d (ns IP: %s)", entry.VethSubnet, exitID, nsIP)
		return nsIP
	}

	// Step 2: Fallback - calculate (may be wrong!)
	logger.Warning("getOpenVPNNamespaceGateway: No VethSubnet in state for exit %d, using calculation (may be incorrect!)", exitID)
	_, nsIPWithMask, _, _ := CalculateVethSubnet(exitID)
	nsIP := strings.Split(nsIPWithMask, "/")[0]
	return nsIP
}

// setupCrossProtocolRoutingTable creates a routing table for cross-protocol routing
func (w *WebSocketAgent) setupCrossProtocolRoutingTable(tableNum int, gatewayIP string, exitID int, exitProtocol, vethHost string) error {
	tableName := fmt.Sprintf("xproto_client_%d", tableNum)

	// Ensure routing table is defined in /etc/iproute2/rt_tables
	w.ensureRoutingTableDefined(tableNum, tableName)

	// Resolve the exit-side host veth device. Prefer the gateway-sent veth_host
	// (authoritative) and fall back to the protocol-aware computed name. Both
	// agree by construction (exitVethNames reproduces GetOvpnVethNames, the same
	// value the gateway stores in openvpn_overlay_exits.veth_host).
	hostVeth := vethHost
	if hostVeth == "" {
		hostVeth, _ = exitVethNames(exitProtocol, exitID)
	}

	table := strconv.Itoa(tableNum)

	// Calculate veth subnet from gateway IP
	vethSubnet := w.calculateVethSubnet(gatewayIP)

	// Flush existing routes in the table
	flushCmd := execCommand("ip", "route", "flush", "table", table) // #nosec G204
	_ = flushCmd.Run()

	// Add route to veth subnet
	subnetCmd := execCommand("ip", "route", "add", vethSubnet,
		"dev", hostVeth, "table", table) // #nosec G204
	if output, err := subnetCmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to add veth subnet route: %v (%s)", err, string(output))
	}

	// Add default route via veth gateway
	routeCmd := execCommand("ip", "route", "add", "default",
		"via", gatewayIP, "dev", hostVeth, "table", table) // #nosec G204
	if output, err := routeCmd.CombinedOutput(); err != nil {
		// Try replace if add fails
		replaceCmd := execCommand("ip", "route", "replace", "default",
			"via", gatewayIP, "dev", hostVeth, "table", table) // #nosec G204
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("add route failed: %v (%s), replace also failed: %v (%s)",
				err, string(output), err2, string(output2))
		}
	}

	logger.Debug("Setup cross-protocol routing table %d (IPv4): default via %s dev %s (subnet %s)",
		tableNum, gatewayIP, hostVeth, vethSubnet)

	// Flush IPv6 routes UNCONDITIONALLY before any conditional install.
	// If we only flush inside the `if ipv6LL != ""` branch, a transient
	// link-local lookup miss (kernel hasn't generated fe80 yet on a freshly-
	// brought-up namespace veth) leaves a stale v6-default from the previous
	// exit alive in this table — and the client's v4 and v6 traffic leaves
	// through different namespaces. Same drift class as the IPSec bug fixed
	// on 2026-05-06 in ipsec_overlay_client_routing.go.
	flushV6 := execCommand("ip", "-6", "route", "flush", "table", table) // #nosec G204
	_ = flushV6.Run()

	// Add IPv6 routes in the same table using link-local of the veth device.
	// Link-local addresses (fe80::) are auto-assigned by the kernel on every interface.
	ipv6LL := getNamespaceVethLinkLocalIPv6ForExit(exitProtocol, exitID)
	if ipv6LL != "" {
		// Add IPv6 default route via link-local
		routeV6 := execCommand("ip", "-6", "route", "add", "default",
			"via", ipv6LL, "dev", hostVeth, "table", table) // #nosec G204
		if output, err := routeV6.CombinedOutput(); err != nil {
			replaceV6 := execCommand("ip", "-6", "route", "replace", "default",
				"via", ipv6LL, "dev", hostVeth, "table", table) // #nosec G204
			if _, err2 := replaceV6.CombinedOutput(); err2 != nil {
				logger.Warning("Failed to add IPv6 default route in table %s: %v (%s)", table, err, string(output))
			}
		}
		logger.Debug("Setup cross-protocol routing table %d (IPv6): default via %s dev %s", tableNum, ipv6LL, hostVeth)
	} else {
		logger.Warning("No IPv6 link-local for exit %d; v6 default in table %d intentionally absent (v4-only routing). v4/v6 cannot diverge because v6 was flushed.",
			exitID, tableNum)
	}

	return nil
}

// resolveExitTunnelInterface returns the egress tunnel interface inside an exit
// namespace, protocol-aware. This is the single detector shared by the IPv4
// (ensureCrossProtocolNATMasquerade) and IPv6 (ensureNATMasqueradeIPv6)
// MASQUERADE paths.
//   - WireGuard: namespace is ns-{peer_name}, interface is {peer_name}
//     (strings.TrimPrefix(namespace, "ns-")).
//   - OpenVPN: interface is typically tun0/tap0; default to tun0 and detect the
//     live tun/tap device via `ip netns exec <ns> ip link show type tun`.
//
// Returns an error when the resolved interface equals the namespace (an
// unusable name — e.g. a namespace missing the ns- prefix for WireGuard).
func (w *WebSocketAgent) resolveExitTunnelInterface(namespace, exitProtocol string) (string, error) {
	var tunnelInterface string
	if exitProtocol == "wireguard" {
		tunnelInterface = strings.TrimPrefix(namespace, "ns-")
	} else {
		tunnelInterface = "tun0"
		detectCmd := execCommand("ip", "netns", "exec", namespace,
			"ip", "link", "show", "type", "tun") // #nosec G204
		if output, err := detectCmd.Output(); err == nil {
			for _, line := range strings.Split(string(output), "\n") {
				if strings.Contains(line, ": tun") || strings.Contains(line, ": tap") {
					parts := strings.Split(line, ":")
					if len(parts) >= 2 {
						tunnelInterface = strings.TrimSpace(strings.Split(parts[1], "@")[0])
						break
					}
				}
			}
		}
	}

	if tunnelInterface == namespace {
		return "", fmt.Errorf("invalid namespace format: %s", namespace)
	}
	return tunnelInterface, nil
}

// ensureCrossProtocolNATMasquerade ensures MASQUERADE is set up in the exit namespace
func (w *WebSocketAgent) ensureCrossProtocolNATMasquerade(namespace, exitProtocol, tunnelIP string) error {
	tunnelInterface, err := w.resolveExitTunnelInterface(namespace, exitProtocol)
	if err != nil {
		return err
	}

	// Check if MASQUERADE rule exists
	checkCmd := execCommand("ip", "netns", "exec", namespace,
		"iptables", "-t", "nat", "-C", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if checkCmd.Run() == nil {
		logger.Debug("MASQUERADE rule already exists in namespace %s", namespace)
		return nil
	}

	// Add MASQUERADE rule
	addCmd := execAppendOnce("ip", "netns", "exec", namespace,
		"iptables", "-t", "nat", "-A", "POSTROUTING",
		"-o", tunnelInterface, "-j", "MASQUERADE") // #nosec G204
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("iptables MASQUERADE failed: %w (%s)", err, string(output))
	}

	logger.Info("Added NAT MASQUERADE in namespace %s on interface %s", namespace, tunnelInterface)
	return nil
}

// ensureOpenVPNClientRouting ensures OpenVPN client traffic can reach the namespace
// OpenVPN clients connect to the server interface, and their traffic needs routing
//
// This function used to swallow every failure and return nil unconditionally, so
// the caller's `if err := ...` was dead code and a client whose FORWARD accept
// never went in was still reported as routed. It now returns an error for the
// two conditions that actually carry the client's traffic:
//
//   - IPv4 forwarding must be ON. `sysctl -w` failing is NOT itself a failure:
//     in an unprivileged container the write is refused while forwarding is
//     already enabled, and treating that idempotent no-op as an error would be
//     a false alarm. So on a write failure we read the live value and only fail
//     when forwarding is genuinely off.
//   - The client's FORWARD ACCEPT must be installed. The per-client
//     PRIVYCS-ACCESS chain default-denies, so without this rule the client's
//     forwarded traffic is dropped no matter how correct the routing table is.
func (w *WebSocketAgent) ensureOpenVPNClientRouting(clientIP, clientNetwork string) error {
	// Enable IP forwarding (IPv4 + IPv6, normally already enabled at startup)
	if err := execCommand("sysctl", "-w", "net.ipv4.ip_forward=1").Run(); err != nil { // #nosec G204
		// Verify rather than assume: only an actually-disabled forwarding is fatal.
		if !w.sysctlFlagEnabled("/proc/sys/net/ipv4/ip_forward") {
			return fmt.Errorf("IPv4 forwarding is off and could not be enabled (%v): forwarded client traffic cannot leave the host", err)
		}
		logger.Debug("sysctl net.ipv4.ip_forward write refused but forwarding already enabled: %v", err)
	}
	if err := execCommand("sysctl", "-w", "net.ipv6.conf.all.forwarding=1").Run(); err != nil { // #nosec G204
		// Not fatal: an IPv4-only host legitimately has no IPv6 forwarding, and a
		// dual-stack client's IPv6 path is verified by its own steps in
		// applyCrossProtocolRoutingCommand (source rule, exit route, return route).
		logger.Debug("sysctl net.ipv6.conf.all.forwarding not set: %v", err)
	}

	// IPv4 FORWARD rule (idempotent: -C short-circuits when it already exists)
	checkCmd := execCommand("iptables", "-C", "FORWARD",
		"-s", clientIP, "-j", "ACCEPT") // #nosec G204
	if checkCmd.Run() != nil {
		addCmd := execCommand("iptables", "-I", "FORWARD",
			"-s", clientIP, "-j", "ACCEPT") // #nosec G204
		if output, err := addCmd.CombinedOutput(); err != nil {
			return fmt.Errorf("FORWARD ACCEPT for OpenVPN client %s not installed: %w (%s)", clientIP, err, string(output))
		}
	}

	// IPv6 FORWARD rule — only meaningful for an IPv6 source address. The caller
	// passes the client's IPv4 VIP, and feeding an IPv4 address to ip6tables is a
	// command that can never succeed; it used to be issued on every apply and its
	// guaranteed failure logged at Debug. The FORWARD accept for a dual-stack
	// client's IPv6 VIP is installed by addClientRoutingRuleIPv6 (Step 2b), which
	// calls ensureClientForwardAccept with the v6 address. Kept here, correctly
	// family-gated, for any caller that does pass an IPv6 source.
	if strings.Contains(clientIP, ":") {
		checkCmd6 := execCommand("ip6tables", "-C", "FORWARD",
			"-s", clientIP, "-j", "ACCEPT") // #nosec G204
		if checkCmd6.Run() != nil {
			addCmd6 := execCommand("ip6tables", "-I", "FORWARD",
				"-s", clientIP, "-j", "ACCEPT") // #nosec G204
			if output, err := addCmd6.CombinedOutput(); err != nil {
				return fmt.Errorf("FORWARD ACCEPT for OpenVPN client %s not installed (IPv6): %w (%s)", clientIP, err, string(output))
			}
		}
	}

	// Add MSS clamping for traffic going to veth interfaces (prevents MTU fragmentation issues)
	// This is needed because WireGuard tunnels in namespaces have MTU 1420, but OpenVPN uses 1500.
	// Host-global TCP tuning, not part of this client's routing contract: its
	// failures are logged inside the helper and must not fail a per-client apply.
	w.ensureMSSClamping()

	return nil
}

// sysctlFlagEnabled reports whether a boolean sysctl flag reads as enabled.
// Used to distinguish "the write was refused because the value is already set"
// (an idempotent no-op — success) from "forwarding is genuinely off" (a real
// failure that must fail the command).
func (w *WebSocketAgent) sysctlFlagEnabled(procPath string) bool {
	out, err := execCommand("cat", procPath).Output() // #nosec G204
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(out)) == "1"
}

// ensureMSSClamping adds MSS clamping rule to prevent TCP fragmentation issues
// when traffic crosses from high-MTU interfaces (OpenVPN 1500) to low-MTU tunnels (WireGuard 1420)
func (w *WebSocketAgent) ensureMSSClamping() {
	// IPv4 MSS clamping
	// #nosec G204 -- no user input in this command
	checkCmd := execCommand("iptables", "-t", "mangle", "-C", "FORWARD",
		"-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--clamp-mss-to-pmtu")
	if checkCmd.Run() != nil {
		addCmd := execAppendOnce("iptables", "-t", "mangle", "-A", "FORWARD",
			"-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--clamp-mss-to-pmtu")
		if output, err := addCmd.CombinedOutput(); err != nil {
			logger.Warning("Failed to add MSS clamping rule (IPv4): %v (%s)", err, string(output))
		} else {
			logger.Info("Added MSS clamping rule (IPv4) for TCP fragmentation prevention")
		}
	}

	// IPv6 MSS clamping — same logic, prevents fragmentation for IPv6 VPN traffic
	checkCmd6 := execCommand("ip6tables", "-t", "mangle", "-C", "FORWARD",
		"-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--clamp-mss-to-pmtu")
	if checkCmd6.Run() != nil {
		addCmd6 := execAppendOnce("ip6tables", "-t", "mangle", "-A", "FORWARD",
			"-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--clamp-mss-to-pmtu")
		if _, err := addCmd6.CombinedOutput(); err != nil {
			logger.Debug("IPv6 MSS clamping rule skipped: %v", err)
		} else {
			logger.Info("Added MSS clamping rule (IPv6) for TCP fragmentation prevention")
		}
	}

	w.ensureS2SEgressMSSClamp()
}

// ensureS2SEgressMSSClamp fixes a PMTU blackhole on double-encapsulated traffic
// (a shielded client decapsulated here, then re-encapsulated over a site-to-site
// router tunnel toward a peer). --clamp-mss-to-pmtu above uses the nominal router
// MTU (1420), but s2s peers reached over an IPv6 endpoint carry a 40-byte (not
// 20-byte) underlay header, so the real path MTU is ~1400 -- the 1420-derived MSS
// overshoots and large TCP segments are silently dropped (WireGuard has no
// OpenVPN-style mssfix). We clamp a fixed lower MSS on each s2s-router egress.
//
// NAME-AGNOSTIC: the routers are identified by authoritative ROLE ("routing")
// from the InterfaceRegistry -- NOT by a name prefix. This correctly covers
// routing interfaces that are not named wgRouter* (e.g. wg_DC1_US), which the
// old "-o wgRouter+" match missed. Per-interface, delete-then-add (idempotent).
func (w *WebSocketAgent) ensureS2SEgressMSSClamp() {
	if w == nil || w.interfaceRegistry == nil {
		return
	}

	// Remove the legacy name-prefix clamp (-o wgRouter+), now superseded by the
	// per-interface role-based rules. Delete repeatedly to clear any duplicates
	// left by the earlier concurrent-call race.
	legacy := []string{"-o", "wgRouter+", "-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--set-mss", "1340"}
	for i := 0; i < 8; i++ {
		// #nosec G204 -- fixed arguments, no user input
		if execCommand("iptables", append([]string{"-t", "mangle", "-D", "FORWARD"}, legacy...)...).Run() != nil {
			break
		}
	}

	routers := w.interfaceRegistry.Filter(func(m InterfaceMeta) bool {
		return m.Role == "routing" && (m.Protocol == "wireguard" || m.Protocol == "amneziawg")
	})
	clamped := 0
	for _, r := range routers {
		if r.Name == "" {
			continue
		}
		// Only clamp routers that have at least one IPv6-ENDPOINT peer. That is
		// the sole case where the real path MTU (~1400, due to the 40-byte v6
		// underlay header) drops below the nominal interface MTU (1420). An s2s
		// router whose peers are all reached over IPv4 gets the full ~1420 and
		// must NOT be clamped -- doing so needlessly shrinks its TCP segments.
		// Also drop any stale clamp on a now-IPv4-only router.
		if !w.routerHasIPv6Peer(r.Name, r.Protocol) {
			stale4 := []string{"-o", r.Name, "-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--set-mss", "1340"}
			stale6 := []string{"-o", r.Name, "-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--set-mss", "1320"}
			// #nosec G204 -- interface name from the gateway-pushed registry
			_ = execCommand("iptables", append([]string{"-t", "mangle", "-D", "FORWARD"}, stale4...)...).Run()
			// #nosec G204 -- interface name from the gateway-pushed registry
			_ = execCommand("ip6tables", append([]string{"-t", "mangle", "-D", "FORWARD"}, stale6...)...).Run()
			continue
		}
		clamped++
		v4 := []string{"-o", r.Name, "-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--set-mss", "1340"}
		// #nosec G204 -- interface name is from the gateway-pushed registry, not user input
		_ = execCommand("iptables", append([]string{"-t", "mangle", "-D", "FORWARD"}, v4...)...).Run()
		if output, err := execAppendOnce("iptables", append([]string{"-t", "mangle", "-A", "FORWARD"}, v4...)...).CombinedOutput(); err != nil {
			logger.Warning("s2s egress MSS clamp (IPv4) for %s failed: %v (%s)", r.Name, err, string(output))
		}
		v6 := []string{"-o", r.Name, "-p", "tcp", "--tcp-flags", "SYN,RST", "SYN", "-j", "TCPMSS", "--set-mss", "1320"}
		// #nosec G204 -- interface name is from the gateway-pushed registry, not user input
		_ = execCommand("ip6tables", append([]string{"-t", "mangle", "-D", "FORWARD"}, v6...)...).Run()
		_, _ = execAppendOnce("ip6tables", append([]string{"-t", "mangle", "-A", "FORWARD"}, v6...)...).CombinedOutput()
	}
	if clamped > 0 || len(routers) > 0 {
		logger.Info("[s2s-mss] clamped %d IPv6-underlay routing interface(s) of %d routing total (name-agnostic)", clamped, len(routers))
	}
}

// routerHasIPv6Peer reports whether the interface currently has at least one peer
// reached over an IPv6 underlay endpoint. WireGuard renders IPv6 endpoints
// bracketed ("[2a03:...]:51820"); IPv4 endpoints are bare ("1.2.3.4:51820"). Only
// IPv6-underlay paths suffer the reduced real PMTU that needs the MSS clamp.
func (w *WebSocketAgent) routerHasIPv6Peer(name, protocol string) bool {
	bin := "wg"
	if protocol == "amneziawg" {
		bin = "awg"
	}
	// #nosec G204 -- bin is a fixed allow-listed value; name is from the registry
	out, err := execCommand(bin, "show", name, "endpoints").CombinedOutput()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), "[")
}

// removeCrossProtocolRoutingCommand removes cross-protocol routing for a client
func (w *WebSocketAgent) removeCrossProtocolRoutingCommand(args map[string]interface{}) *CommandResult {
	startTime := time.Now()

	clientID, _ := args["client_id"].(float64)
	clientProtocol, _ := args["client_protocol"].(string)
	clientIP, _ := args["client_ip"].(string)
	requestID, _ := args["request_id"].(string)

	if clientID == 0 {
		return &CommandResult{Success: false, Error: fmt.Sprintf("client_id required (request_id: %s)", requestID)}
	}

	clientIDInt := int(clientID)

	// Calculate table number based on protocol
	var tableNum int
	if clientProtocol == "wireguard" || clientProtocol == "" {
		tableNum = overlayClientTableBase + clientIDInt
	} else {
		tableNum = 5000 + clientIDInt
	}

	logger.Info("Removing cross-protocol routing for %s client %d", clientProtocol, clientIDInt)

	// Remove ip rules
	if clientIP != "" {
		_ = w.removeBypassRulesForClient(clientIP)

		// Remove main routing rule
		priority := strconv.Itoa(overlayClientRulePriority)
		delCmd := execCommand("ip", "rule", "del", "from", clientIP+"/32",
			"priority", priority) // #nosec G204
		_ = delCmd.Run()

		// Remove fwmark rule
		mark := fmt.Sprintf("0x%x", tableNum)
		fwmarkPriority := strconv.Itoa(overlayClientRulePriority - 1)
		delFwmarkCmd := execCommand("ip", "rule", "del", "fwmark", mark,
			"priority", fwmarkPriority) // #nosec G204
		_ = delFwmarkCmd.Run()

		// Remove mangle mark rule
		delMarkCmd := execCommand("iptables", "-t", "mangle", "-D", "PREROUTING",
			"-s", clientIP, "-j", "MARK", "--set-mark", mark) // #nosec G204
		_ = delMarkCmd.Run()
	}

	// Flush routing table
	flushCmd := execCommand("ip", "route", "flush", "table", strconv.Itoa(tableNum)) // #nosec G204
	_ = flushCmd.Run()

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Removed cross-protocol routing for client %d in %dms", clientIDInt, executionTime)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"request_id":        requestID,
			"client_id":         clientIDInt,
			"client_protocol":   clientProtocol,
			"routing_table":     tableNum,
			"execution_time_ms": executionTime,
		},
	}
}

// ============================================================================
// MTU MANAGEMENT FOR CROSS-PROTOCOL ROUTING
// ============================================================================

// applyOpenVPNInterfaceMTU finds the OpenVPN tun interface serving a client network
// and sets its MTU to match the overlay provider MTU (e.g., WireGuard 1420)
// This prevents packet fragmentation when OpenVPN traffic transits WireGuard overlay
func (w *WebSocketAgent) applyOpenVPNInterfaceMTU(clientNetwork string, mtu int) error {
	if mtu <= 0 || mtu > 65535 {
		return fmt.Errorf("invalid MTU value: %d", mtu)
	}

	// Find the tun interface that serves this client network
	tunInterface, err := w.findTunInterfaceForNetwork(clientNetwork)
	if err != nil {
		return fmt.Errorf("failed to find tun interface: %w", err)
	}

	if tunInterface == "" {
		return fmt.Errorf("no tun interface found for network %s", clientNetwork)
	}

	// Get current MTU
	currentMTU, err := w.getInterfaceMTU(tunInterface)
	if err != nil {
		logger.Warning("Could not get current MTU for %s: %v", tunInterface, err)
	}

	// Only apply if MTU is different
	if currentMTU == mtu {
		logger.Debug("MTU already set to %d on %s, skipping", mtu, tunInterface)
		return nil
	}

	// Apply MTU using ip link set
	cmd := execCommand("ip", "link", "set", tunInterface, "mtu", strconv.Itoa(mtu)) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("failed to set MTU on %s: %v (output: %s)", tunInterface, err, string(output))
	}

	logger.Info("Set MTU %d on OpenVPN interface %s (was %d)", mtu, tunInterface, currentMTU)
	return nil
}

// findTunInterfaceForNetwork finds the tun interface that has an IP in the same subnet as clientNetwork
// e.g., clientNetwork "10.100.121.1/24" -> find interface with IP in 10.100.121.0/24
func (w *WebSocketAgent) findTunInterfaceForNetwork(clientNetwork string) (string, error) {
	// Parse client network to get subnet
	clientIP := extractClientIPFromNetwork(clientNetwork)
	if clientIP == "" {
		return "", fmt.Errorf("invalid client network format: %s", clientNetwork)
	}

	// Get subnet prefix (first 3 octets for /24)
	parts := strings.Split(clientIP, ".")
	if len(parts) < 3 {
		return "", fmt.Errorf("invalid client IP format: %s", clientIP)
	}
	subnetPrefix := strings.Join(parts[:3], ".") + "."

	// List all tun interfaces and find one with matching subnet
	cmd := execCommand("ip", "-o", "addr", "show") // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to list interfaces: %v", err)
	}

	// Parse output to find tun interface with matching subnet
	// Format: "5: tun1    inet 10.100.121.254/24 brd 10.100.121.255 scope global tun1"
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if !strings.Contains(line, "tun") {
			continue
		}
		if !strings.Contains(line, " inet ") {
			continue
		}

		// Extract interface name and IP
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}

		ifName := strings.TrimSuffix(fields[1], ":")
		if !strings.HasPrefix(ifName, "tun") {
			continue
		}

		// Find inet address
		for i, f := range fields {
			if f == "inet" && i+1 < len(fields) {
				ipAddr := fields[i+1]
				// Check if IP is in the same subnet as client
				ip := strings.Split(ipAddr, "/")[0]
				if strings.HasPrefix(ip, subnetPrefix) {
					return ifName, nil
				}
			}
		}
	}

	return "", fmt.Errorf("no tun interface found for subnet %s*", subnetPrefix)
}

// getInterfaceMTU returns the current MTU of an interface
func (w *WebSocketAgent) getInterfaceMTU(ifName string) (int, error) {
	cmd := execCommand("cat", fmt.Sprintf("/sys/class/net/%s/mtu", ifName)) // #nosec G204
	output, err := cmd.CombinedOutput()
	if err != nil {
		return 0, err
	}

	mtu, err := strconv.Atoi(strings.TrimSpace(string(output)))
	if err != nil {
		return 0, fmt.Errorf("invalid MTU value: %s", string(output))
	}

	return mtu, nil
}

// ============================================================================
// ROUTING TABLE DIAGNOSTICS
// ============================================================================

// checkRoutingTableEmptyCommand checks if a routing table is empty (has no routes)
// This is used by the gateway to detect clients that have ip rules but empty routing tables
// Args: table_num (int) - the routing table number to check
func (w *WebSocketAgent) checkRoutingTableEmptyCommand(args map[string]interface{}) *CommandResult {
	tableNum, _ := args["table_num"].(float64)

	if tableNum == 0 {
		return &CommandResult{Success: false, Error: "table_num required"}
	}

	tableNumInt := int(tableNum)
	tableName := strconv.Itoa(tableNumInt)

	// Check if routing table has any routes
	cmd := execCommand("ip", "route", "show", "table", tableName) // #nosec G204
	output, err := cmd.Output()
	if err != nil {
		// Table might not exist or be empty
		return &CommandResult{
			Success: true,
			Result: map[string]interface{}{
				"table_num": tableNumInt,
				"is_empty":  true,
				"error":     err.Error(),
			},
		}
	}

	routes := strings.TrimSpace(string(output))
	isEmpty := routes == ""

	// Count routes if not empty
	routeCount := 0
	if !isEmpty {
		routeCount = len(strings.Split(routes, "\n"))
	}

	logger.Debug("Routing table %d check: isEmpty=%v, routeCount=%d", tableNumInt, isEmpty, routeCount)

	return &CommandResult{
		Success: true,
		Result: map[string]interface{}{
			"table_num":   tableNumInt,
			"is_empty":    isEmpty,
			"route_count": routeCount,
			"routes":      routes,
		},
	}
}

// resolveClientIPv6 returns the IPv6 VIP currently assigned to a dual-stack
// VPN client, or "" if none is available or the mapping cannot be resolved.
//
// For OpenVPN clients the IPv6 is read from the live status files under
// /var/log/openvpn/ and /run/openvpn-server/, matching the row whose
// Virtual Address (IPv4) equals the supplied clientIPv4. The status file
// format emits a dedicated "Virtual IPv6 Address" column on every
// CLIENT_LIST line since OpenVPN 2.5.
//
// For WireGuard and IPSec the mapping is already handled inside their own
// routing command handlers (they both call addClientRoutingRuleIPv6
// directly with the known VIP pair). This function returns "" for those
// protocols so the caller does not double-apply.
func (w *WebSocketAgent) resolveClientIPv6(clientProtocol string, clientID int, clientIPv4 string) string {
	if clientProtocol != "openvpn" {
		return ""
	}
	if clientIPv4 == "" {
		return ""
	}
	// Strip any CIDR suffix.
	ip4 := clientIPv4
	if slash := strings.Index(ip4, "/"); slash != -1 {
		ip4 = ip4[:slash]
	}

	// Candidate locations for OpenVPN status files. The globbing mirrors
	// what openvpn_log_monitor.go searches, so we stay consistent with
	// connected-clients tracking.
	candidates := []string{
		"/var/log/openvpn/status.log",
		"/var/log/openvpn/openvpn-status.log",
		"/run/openvpn/status.log",
	}
	if matches, err := glob("/var/log/openvpn/status-*.log"); err == nil {
		candidates = append(candidates, matches...)
	}
	if matches, err := glob("/var/log/openvpn/*/status.log"); err == nil {
		candidates = append(candidates, matches...)
	}
	if matches, err := glob("/run/openvpn-server/status-*.log"); err == nil {
		candidates = append(candidates, matches...)
	}

	for _, path := range candidates {
		out, err := execCommand("cat", path).Output()
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(out), "\n") {
			if !strings.HasPrefix(line, "CLIENT_LIST,") {
				continue
			}
			// Format: CLIENT_LIST,CommonName,RealAddr,VirtAddr,VirtIPv6,BytesIn,...
			fields := strings.Split(line, ",")
			if len(fields) < 5 {
				continue
			}
			if strings.TrimSpace(fields[3]) != ip4 {
				continue
			}
			ip6 := strings.TrimSpace(fields[4])
			if ip6 == "" {
				continue
			}
			return ip6
		}
	}
	_ = clientID // reserved for future DB lookup
	return ""
}
