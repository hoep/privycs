package main

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hoep/privycs/internal/assignedroutes"
	"github.com/hoep/privycs/pkg/logger"
	"github.com/hoep/privycs/pkg/security"
)

// RouteEntry represents a single route in the kernel routing table
type RouteEntry struct {
	DestinationCIDR string `json:"destination_cidr"`
	Gateway         string `json:"gateway"`
	Metric          int    `json:"metric"`
	Interface       string `json:"interface_name"`
	RoutingTableID  int    `json:"routing_table_id"`
	// Assigned marks a route that comes from a route assignment.
	Assigned bool `json:"assigned,omitempty"`
}

// AgentRouteExpanded represents a route from Gateway (matches Gateway's struct)
type AgentRouteExpanded struct {
	RouteTemplateID     string    `json:"route_template_id"`
	TemplateName        string    `json:"template_name"`
	DestinationCIDR     string    `json:"destination_cidr"`
	DestinationName     string    `json:"destination_name"`
	Gateway             *string   `json:"gateway"`
	Metric              int       `json:"metric"`
	InterfaceName       *string   `json:"interface_name"`
	RoutingTableID      int       `json:"routing_table_id"`
	FailoverEnabled     bool      `json:"failover_enabled"`
	FailoverGateway     *string   `json:"failover_gateway"`
	HealthCheckEnabled  bool      `json:"health_check_enabled"`
	HealthCheckInterval int       `json:"health_check_interval"`
	HealthCheckTimeout  int       `json:"health_check_timeout"`
	AssignmentID        string    `json:"assignment_id"`
	TargetType          string    `json:"target_type"`
	AssignmentEnabled   bool      `json:"assignment_enabled"`
	AssignmentCreatedAt time.Time `json:"assignment_created_at"`
	NetworkType         *string   `json:"network_type"`
	Location            *string   `json:"location"`
}

// RouteDelta lists the site's own routes that are missing from the kernel
type RouteDelta struct {
	RoutesToAdd []AgentRouteExpanded `json:"routes_to_add"`
}

// handleRoutingSync processes routing synchronization from Gateway
//
// The message has two parts. "routes" are routes the site had before, as it
// reported them; missing ones are put back, existing ones are left alone.
// "assigned_routes" is the full set of routes assigned in the UI.
func (w *WebSocketAgent) handleRoutingSync(msg GatewayMessage) {
	logger.Info("Received routing sync from Gateway")

	// Parse routes from message
	routesData, ok := msg.Data["routes"].([]interface{})
	if !ok {
		logger.Error("Invalid routing sync message - routes field missing or invalid")
		w.sendRoutingSyncResponse(false, 0, 0, "Invalid routes data format")
		return
	}

	// Convert to AgentRouteExpanded structs
	desiredRoutes := []AgentRouteExpanded{}
	for _, routeData := range routesData {
		routeJSON, err := json.Marshal(routeData)
		if err != nil {
			logger.Warning("Failed to marshal route data: %v", err)
			continue
		}

		var route AgentRouteExpanded
		if err := json.Unmarshal(routeJSON, &route); err != nil {
			logger.Warning("Failed to unmarshal route: %v", err)
			continue
		}

		desiredRoutes = append(desiredRoutes, route)
	}

	logger.Info("Parsed %d routes from Gateway", len(desiredRoutes))

	// Get current kernel routing state
	currentRoutes, err := w.getCurrentKernelRoutes()
	if err != nil {
		logger.Error("Failed to query kernel routing table: %v", err)
		w.sendRoutingSyncResponse(false, 0, 0, fmt.Sprintf("Failed to query kernel routes: %v", err))
		return
	}

	logger.Debug("Current kernel routing table has %d routes", len(currentRoutes))

	// Calculate delta between desired and actual state
	delta := w.calculateRouteDelta(desiredRoutes, currentRoutes)

	logger.Info("Routing delta calculated - Add: %d", len(delta.RoutesToAdd))

	// Apply routing changes atomically
	appliedCount := w.applyRoutingChanges(delta)

	assigned, removedCount, hasAssigned, assignedErr := w.applyAssignedRoutes(msg.Data)
	if hasAssigned {
		logger.Info("Assigned routes: %d configured, %d removed", len(assigned), removedCount)
	}
	if assignedErr != nil {
		logger.Error("Assigned routes could not be applied: %v", assignedErr)
	}

	// Ask the kernel what it actually holds before claiming success. `ip route
	// add` returning 0 is not proof the route survived: the device can vanish
	// between the delta and the apply, the table can be gone, another writer can
	// win a conflict. Reporting "applied" for a route the kernel does not have
	// leaves the gateway believing routing is in place while traffic takes a
	// different path.
	verification := w.verifyRoutesInKernel(delta.RoutesToAdd)
	if !verification.Success {
		detail := verification.Error
		if detail == "" {
			detail = fmt.Sprintf("%d of %d routes are not present in the kernel: %v",
				len(verification.Missing), len(delta.RoutesToAdd), verification.Missing)
		}
		logger.Error("Routing sync could not be verified: %s", detail)
		// Reported as a failure so the gateway retries rather than recording a
		// success it cannot rely on. Nothing is rolled back: the routes that DID
		// land are correct and still wanted, and removing them would turn a
		// partial success into an outage.
		w.sendRoutingSyncResult(false, appliedCount, removedCount, detail, assigned)
		return
	}

	logger.Info("Routing sync completed and verified - Applied: %d, Removed: %d, verified in kernel: %d",
		appliedCount, removedCount, len(verification.VerifiedOK))

	// A sync from an older agent/gateway may already have pinned an OpenVPN
	// client subnet to a swapped tunN; re-pin each to the device that holds
	// its server IP (no-op when correct).
	if routingSyncRepinsOpenVPN {
		w.ensureAllOpenVPNServerSubnetRoutes()
	}

	if assignedErr != nil {
		w.sendRoutingSyncResult(false, appliedCount, removedCount, assignedErr.Error(), assigned)
		return
	}
	w.sendRoutingSyncResult(true, appliedCount, removedCount, "", assigned)
}

// sendRoutingSyncResponse sends routing sync acknowledgment to Gateway
func (w *WebSocketAgent) sendRoutingSyncResponse(success bool, appliedCount int, removedCount int, errorMsg string) {
	w.sendRoutingSyncResult(success, appliedCount, removedCount, errorMsg, nil)
}

// sendRoutingSyncResult is sendRoutingSyncResponse with what became of each
// assigned route.
func (w *WebSocketAgent) sendRoutingSyncResult(success bool, appliedCount int, removedCount int, errorMsg string, assigned []assignedroutes.Result) {
	response := GatewayMessage{
		Type:      "routing_sync",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success":       success,
			"applied_count": appliedCount,
			"removed_count": removedCount,
			"error":         errorMsg,
			"timestamp":     time.Now().Unix(),
		},
	}
	if assigned != nil {
		response.Data["assigned_routes"] = assigned
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send routing sync response to Gateway: %v", err)
	}
}

// getCurrentKernelRoutes queries the kernel routing table for BOTH address
// families.
//
// `ip route show` has a silent default family of inet, so the IPv4-only call this
// used to make never returned a single IPv6 prefix. Every network the agents
// auto-discovered was therefore IPv4, and the IPv6 subnets of the sites had to be
// entered by hand -- which in turn meant no access grant ever covered them and
// IPv6 traffic to those sites was dropped by the PRIVYCS-ACCESS default-deny.
// The `-6` query is the whole fix; the parser, the relevance filter
// (isRelevantNetwork) and the network_cidr column all already handle IPv6.
//
// A host with no IPv6 must not lose IPv4 discovery, so a failing v6 query is
// logged and skipped rather than propagated.
func (w *WebSocketAgent) getCurrentKernelRoutes() ([]RouteEntry, error) {
	routes := []RouteEntry{}

	// Query main routing table (table 254)
	mainRoutes, err := w.getRoutesFromTable(254)
	if err != nil {
		return nil, fmt.Errorf("failed to query main routing table: %w", err)
	}
	routes = append(routes, mainRoutes...)

	v6Routes, err := w.getRoutesFromTableFamily(254, true)
	if err != nil {
		logger.Warning("IPv6 route discovery skipped: %v", err)
	} else {
		routes = append(routes, v6Routes...)
	}

	// Query custom routing tables (0-252) if any exist
	// For now, we focus on main table - custom tables can be added later
	logger.Debug("Queried kernel routing table: %d routes found", len(routes))

	return routes, nil
}

// getRoutesFromTable queries a specific routing table by ID (IPv4).
func (w *WebSocketAgent) getRoutesFromTable(tableID int) ([]RouteEntry, error) {
	return w.getRoutesFromTableFamily(tableID, false)
}

// getRoutesFromTableFamily queries a specific routing table for one address family.
func (w *WebSocketAgent) getRoutesFromTableFamily(tableID int, ipv6 bool) ([]RouteEntry, error) {
	family := "-4"
	if ipv6 {
		family = "-6"
	}

	// tableID is an integer, validated by strconv.Itoa - safe from injection
	var cmd *exec.Cmd
	if tableID == 254 {
		// Main routing table (default)
		cmd = execCommand("ip", family, "route", "show") // #nosec G204 -- family is a literal, no variables
	} else {
		// Custom routing table - tableID is integer, safe
		cmd = execCommand("ip", family, "route", "show", "table", strconv.Itoa(tableID)) // #nosec G204 -- tableID is integer, safe from injection
	}

	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("ip route command failed: %w, output: %s", err, string(output))
	}

	return w.parseIPRouteOutputFamily(string(output), tableID, ipv6)
}

// parseIPRouteOutput parses output from `ip route show` (IPv4).
func (w *WebSocketAgent) parseIPRouteOutput(output string, tableID int) ([]RouteEntry, error) {
	return w.parseIPRouteOutputFamily(output, tableID, false)
}

// parseIPRouteOutputFamily parses `ip [-4|-6] route show` output for one family.
func (w *WebSocketAgent) parseIPRouteOutputFamily(output string, tableID int, ipv6 bool) ([]RouteEntry, error) {
	routes := []RouteEntry{}
	lines := strings.Split(output, "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		route, err := w.parseRouteLineFamily(line, tableID, ipv6)
		if err != nil {
			logger.Warning("Failed to parse route line: %s - %v", line, err)
			continue
		}

		routes = append(routes, route)
	}

	return routes, nil
}

// parseRouteLine parses a single line from `ip route show` output (IPv4).
// Example formats:
//
//	10.0.0.0/16 via 192.168.1.1 dev eth0 metric 100
//	192.168.1.0/24 dev eth0 proto kernel scope link src 192.168.1.2 metric 100
//	default via 192.168.1.1 dev eth0 metric 100
func (w *WebSocketAgent) parseRouteLine(line string, tableID int) (RouteEntry, error) {
	return w.parseRouteLineFamily(line, tableID, false)
}

// parseRouteLineFamily parses one route line for the given address family.
// IPv6 lines have the same shape but a different default route and host prefix:
//
//	2001:db8:f604:8b00::/56 dev eth0 proto kernel metric 256 pref medium
//	2001:db8:a:1c61::2 dev eth0 metric 1024 pref medium      <- host route, /128
//	default via fe80::1 dev eth0 metric 1024 pref medium
//
// The trailing "pref medium" matches no case in the field loop and is ignored.
func (w *WebSocketAgent) parseRouteLineFamily(line string, tableID int, ipv6 bool) (RouteEntry, error) {
	fields := strings.Fields(line)
	if len(fields) < 2 {
		return RouteEntry{}, fmt.Errorf("invalid route format: %s", line)
	}

	route := RouteEntry{
		RoutingTableID: tableID,
		Metric:         0, // Default metric if not specified
	}

	defaultCIDR, hostSuffix := "0.0.0.0/0", "/32"
	if ipv6 {
		defaultCIDR, hostSuffix = "::/0", "/128"
	}

	// Parse destination (first field)
	destination := fields[0]
	if destination == "default" {
		route.DestinationCIDR = defaultCIDR
	} else {
		// Ensure CIDR format. A bare address is a host route -- /32 or /128
		// depending on the family; mislabelling a v6 host route as /32 would make
		// isRelevantNetwork keep it and register a phantom "network".
		if !strings.Contains(destination, "/") {
			destination += hostSuffix
		}
		route.DestinationCIDR = destination
	}

	// Parse remaining fields
	for i := 1; i < len(fields); i++ {
		switch fields[i] {
		case "via":
			if i+1 < len(fields) {
				route.Gateway = fields[i+1]
				i++
			}
		case "dev":
			if i+1 < len(fields) {
				route.Interface = fields[i+1]
				i++
			}
		case "metric":
			if i+1 < len(fields) {
				if metric, err := strconv.Atoi(fields[i+1]); err == nil {
					route.Metric = metric
				}
				i++
			}
		case "proto":
			if i+1 < len(fields) {
				route.Assigned = assignedroutes.IsOwnerProto(fields[i+1])
				i++
			}
		}
	}

	return route, nil
}

// calculateRouteDelta finds the site's own routes that are gone.
//
// The gateway only knows them from the last report, so an existing route is
// never changed to match: the site may have got a new router while the gateway
// was out of reach, and putting the old next hop back cut it off. The default
// route and link-local routes are not touched at all.
func (w *WebSocketAgent) calculateRouteDelta(desiredRoutes []AgentRouteExpanded, currentRoutes []RouteEntry) RouteDelta {
	delta := RouteDelta{RoutesToAdd: []AgentRouteExpanded{}}

	existing := make(map[string]bool, len(currentRoutes))
	for _, route := range currentRoutes {
		existing[w.getRouteKey(route.DestinationCIDR, route.RoutingTableID)] = true
	}
	for _, route := range desiredRoutes {
		if !isRestorableRoute(route) || existing[w.getRouteKey(route.DestinationCIDR, route.RoutingTableID)] {
			continue
		}
		delta.RoutesToAdd = append(delta.RoutesToAdd, route)
	}
	return delta
}

// isRestorableRoute reports whether a route may be put back from the gateway's
// copy: a route with a next hop that is neither the default route nor
// link-local. Device routes come from whatever configures the device, and the
// device name in the gateway's copy may mean another one by now: after an
// OpenVPN restart tun0 and tun1 can be swapped (incident 2026-07-12).
func isRestorableRoute(route AgentRouteExpanded) bool {
	if route.Gateway == nil || *route.Gateway == "" {
		return false
	}
	switch route.DestinationCIDR {
	case "default", "0.0.0.0/0", "::/0":
		return false
	}
	for _, prefix := range []string{"127.", "169.254.", "fe80:", "ff"} {
		if strings.HasPrefix(route.DestinationCIDR, prefix) {
			return false
		}
	}
	return true
}

// routingSyncRepinsOpenVPN gates the host-mutating OpenVPN route guard after
// a routing sync; off under `go test` so tests never touch the host's routes.
var routingSyncRepinsOpenVPN = !testing.Testing()

// getRouteKey generates unique key for route identification
func (w *WebSocketAgent) getRouteKey(destinationCIDR string, tableID int) string {
	return fmt.Sprintf("%s@table%d", destinationCIDR, tableID)
}

// applyRoutingChanges puts the missing routes back and returns how many.
func (w *WebSocketAgent) applyRoutingChanges(delta RouteDelta) int {
	appliedCount := 0
	for _, route := range delta.RoutesToAdd {
		if err := w.addRoute(route); err != nil {
			logger.Warning("Failed to add route %s: %v", route.DestinationCIDR, err)
			continue
		}
		appliedCount++
		logger.Info("Put back route: %s via %s", route.DestinationCIDR, w.stringOrDefault(route.Gateway, "N/A"))
	}
	return appliedCount
}

// addRoute adds route to kernel routing table using ip route add
func (w *WebSocketAgent) addRoute(route AgentRouteExpanded) error {
	// Validate destination CIDR
	if _, _, err := security.ValidateIPOrCIDR(route.DestinationCIDR); err != nil {
		return fmt.Errorf("invalid destination CIDR: %w", err)
	}

	args := []string{"route", "add", route.DestinationCIDR}

	// Add gateway if specified
	if route.Gateway != nil && *route.Gateway != "" {
		// Validate gateway IP
		if err := security.ValidateIPAddress(*route.Gateway); err != nil {
			return fmt.Errorf("invalid gateway IP: %w", err)
		}
		args = append(args, "via", *route.Gateway)
	}

	// Add interface if specified
	if route.InterfaceName != nil && *route.InterfaceName != "" {
		// Validate interface name
		if err := security.ValidateInterface(*route.InterfaceName); err != nil {
			return fmt.Errorf("invalid interface name: %w", err)
		}
		args = append(args, "dev", *route.InterfaceName)
	}

	// Add metric (integer, safe)
	if route.Metric > 0 {
		args = append(args, "metric", strconv.Itoa(route.Metric))
	}

	// Add routing table ID if not main table (integer, safe)
	if route.RoutingTableID != 254 {
		args = append(args, "table", strconv.Itoa(route.RoutingTableID))
	}

	// Execute ip route add command with sudo - arguments are validated (execCommand adds sudo)
	cmd := execCommand("ip", args...) // #nosec G204 -- destination, gateway, and interface validated by security.Validate* functions above, metric and tableID are integers
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("ip route add failed: %w, output: %s", err, string(output))
	}

	return nil
}

// stringOrDefault returns string value or default if nil
func (w *WebSocketAgent) stringOrDefault(s *string, defaultValue string) string {
	if s == nil {
		return defaultValue
	}
	return *s
}

// ============================================================================
// ROUTE DISCOVERY AND REPORTING TO GATEWAY
// ============================================================================

// discoverAndReportRoutes collects current kernel routes and sends them to Gateway
// This enables the Gateway to display actual system routes in the UI
func (w *WebSocketAgent) discoverAndReportRoutes() error {
	logger.Debug("Starting route discovery...")

	// Get current kernel routes
	routes, err := w.getCurrentKernelRoutes()
	if err != nil {
		return fmt.Errorf("failed to get current routes: %w", err)
	}

	logger.Info("Discovered %d routes from kernel routing table", len(routes))

	// Send routes to Gateway
	return w.sendRoutesToGateway(routes)
}

// sendRoutesToGateway sends current routes to Gateway via WebSocket
func (w *WebSocketAgent) sendRoutesToGateway(routes []RouteEntry) error {
	// Filter out overlay veth infrastructure routes before sending to Gateway
	filteredRoutes := w.filterOverlayVethRoutes(routes)

	msg := GatewayMessage{
		Type:    "route_discovery",
		AgentID: w.config.AgentID,
		Data: map[string]interface{}{
			"routes": filteredRoutes,
			"count":  len(filteredRoutes),
		},
	}

	if err := w.sendMessage(msg); err != nil {
		return fmt.Errorf("failed to send routes to Gateway: %w", err)
	}

	logger.Debug("Sent %d routes to Gateway (filtered %d veth routes)", len(filteredRoutes), len(routes)-len(filteredRoutes))
	return nil
}

// filterOverlayVethRoutes removes internal veth infrastructure routes from the list
// These are internal to the VPN exit namespace system and should not be displayed
func (w *WebSocketAgent) filterOverlayVethRoutes(routes []RouteEntry) []RouteEntry {
	filtered := make([]RouteEntry, 0, len(routes))

	for _, route := range routes {
		// Skip overlay veth subnets (configurable base subnet)
		if w.isOverlayVethSubnet(route.DestinationCIDR) {
			continue
		}

		// Skip veth interfaces (v0-*, v1-*, veth*)
		if strings.HasPrefix(route.Interface, "v0-") ||
			strings.HasPrefix(route.Interface, "v1-") ||
			strings.HasPrefix(route.Interface, "veth") {
			continue
		}

		filtered = append(filtered, route)
	}

	return filtered
}

// startRouteDiscoveryLoop starts periodic route discovery and reporting
func (w *WebSocketAgent) startRouteDiscoveryLoop(interval time.Duration) {
	logger.Info("Starting route discovery loop with interval: %v", interval)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Initial discovery immediately
	if err := w.discoverAndReportRoutes(); err != nil {
		logger.Warning("Initial route discovery failed: %v", err)
	}

	// Periodic discovery
	for range ticker.C {
		w.recheckAssignedRoutes()
		if err := w.discoverAndReportRoutes(); err != nil {
			logger.Warning("Route discovery failed: %v", err)
		}
	}
}
