package vpn

import (
	"database/sql"
	"net"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/security"
)

// SubnetGateway represents a discovered subnet gateway
type SubnetGateway struct {
	ID              int       `json:"id"`
	AgentID         string    `json:"agent_id"`
	InterfaceName   string    `json:"interface_name"`
	SubnetCIDR      string    `json:"subnet_cidr"`
	GatewayIP       string    `json:"gateway_ip"`
	DiscoveryMethod string    `json:"discovery_method"`
	DiscoveredAt    time.Time `json:"discovered_at"`
	LastVerified    time.Time `json:"last_verified"`
	LastPingMs      int       `json:"last_ping_ms"`
	SuccessCount    int       `json:"success_count"`
	FailureCount    int       `json:"failure_count"`
	AvgLatencyMs    float64   `json:"avg_latency_ms"`
	IsActive        bool      `json:"is_active"`
	Notes           string    `json:"notes"`
}

// Global gateway cache to avoid repeated discovery
var (
	gatewayCache         = make(map[string]gatewayInfo)
	lastGatewayCheck     = make(map[string]time.Time)
	gatewayCheckInterval = 5 * time.Minute
	configLoader         = NewConfigLoader()
)

type gatewayInfo struct {
	ip       string
	lastSeen time.Time
	latency  float64
}

// getSubnetGateways gets cached or discovers new gateways for routing subnets
func (ws *MetricsWebSocketService) getSubnetGateways(interfaceName string, allowedIPs []string) []string {
	var gateways []string
	currentTime := time.Now()

	for _, allowedIP := range allowedIPs {
		if !ws.shouldProcessSubnet(allowedIP) {
			continue
		}

		gateway := ws.processSubnetGateway(interfaceName, allowedIP, currentTime)
		if gateway != "" {
			gateways = append(gateways, gateway)
		}
	}

	return gateways
}

// shouldProcessSubnet checks if subnet should be processed (not /32 hosts)
func (ws *MetricsWebSocketService) shouldProcessSubnet(allowedIP string) bool {
	return !strings.Contains(allowedIP, "/32")
}

// processSubnetGateway handles gateway discovery for a single subnet
func (ws *MetricsWebSocketService) processSubnetGateway(interfaceName, allowedIP string, currentTime time.Time) string {
	cacheKey := interfaceName + ":" + allowedIP

	// Try cache first
	if gateway := ws.tryGetCachedGateway(cacheKey, allowedIP, currentTime); gateway != "" {
		return gateway
	}

	// Discover new gateway
	return ws.discoverAndCacheGateway(cacheKey, allowedIP, currentTime)
}

// tryGetCachedGateway attempts to get gateway from cache
func (ws *MetricsWebSocketService) tryGetCachedGateway(cacheKey, allowedIP string, currentTime time.Time) string {
	cached, exists := gatewayCache[cacheKey]
	if !exists {
		return ""
	}

	if ws.shouldValidateCache(cacheKey, currentTime) {
		return ws.validateCachedGateway(cacheKey, allowedIP, cached, currentTime)
	}

	// Use cached without validation (within interval)
	return cached.ip
}

// shouldValidateCache checks if cache needs validation
func (ws *MetricsWebSocketService) shouldValidateCache(cacheKey string, currentTime time.Time) bool {
	lastCheck, hasCheck := lastGatewayCheck[cacheKey]
	return !hasCheck || currentTime.Sub(lastCheck) > gatewayCheckInterval
}

// validateCachedGateway validates cached gateway with ping
func (ws *MetricsWebSocketService) validateCachedGateway(cacheKey, allowedIP string, cached gatewayInfo, currentTime time.Time) string {
	latency := ws.pingTarget(cached.ip)
	lastGatewayCheck[cacheKey] = currentTime

	if latency > 0 {
		ws.updateGatewayCache(cacheKey, cached.ip, latency, currentTime)
		return cached.ip
	}

	// Gateway failed, remove from cache
	delete(gatewayCache, cacheKey)
	delete(lastGatewayCheck, cacheKey)
	return ""
}

// updateGatewayCache updates gateway cache with new data
func (ws *MetricsWebSocketService) updateGatewayCache(cacheKey, ip string, latency float64, currentTime time.Time) {
	gatewayCache[cacheKey] = gatewayInfo{
		ip:       ip,
		lastSeen: currentTime,
		latency:  latency,
	}
}

// discoverAndCacheGateway discovers new gateway and caches it
func (ws *MetricsWebSocketService) discoverAndCacheGateway(cacheKey, allowedIP string, currentTime time.Time) string {
	gateway := ws.discoverSubnetGateway(allowedIP)
	if gateway == "" {
		return ""
	}

	latency := ws.pingTarget(gateway)
	ws.updateGatewayCache(cacheKey, gateway, latency, currentTime)
	lastGatewayCheck[cacheKey] = currentTime

	return gateway
}

// getCachedGateway retrieves cached gateway for subnet
func (ws *MetricsWebSocketService) getCachedGateway(interfaceName, subnetCIDR string) string {
	if ws.db == nil {
		return ""
	}

	var gatewayIP string
	err := ws.db.QueryRow(`
		SELECT gateway_ip
		FROM wireguard_subnet_gateways
		WHERE agent_id = $1 AND interface_name = $2 AND subnet_cidr = $3 AND is_active = true
	`, ws.agentID, interfaceName, subnetCIDR).Scan(&gatewayIP)

	if err != nil {
		if err != sql.ErrNoRows {
		}
		return ""
	}

	return gatewayIP
}

// cacheGateway stores discovered gateway in database
func (ws *MetricsWebSocketService) cacheGateway(interfaceName, subnetCIDR, gatewayIP string) {
	if ws.db == nil {
		return
	}

	latency := ws.pingTarget(gatewayIP)
	_, err := ws.db.Exec(`
		SELECT cache_discovered_gateway($1, $2, $3, $4, $5, $6)
	`, ws.agentID, interfaceName, subnetCIDR, gatewayIP, int(latency), "ping")

	if err != nil {
	}
}

// updateGatewayStats updates gateway performance statistics
func (ws *MetricsWebSocketService) updateGatewayStats(interfaceName, subnetCIDR, gatewayIP string, pingMs int, success bool) {
	if ws.db == nil {
		return
	}

	_, err := ws.db.Exec(`
		SELECT update_gateway_stats($1, $2, $3, $4, $5)
	`, ws.agentID, interfaceName, subnetCIDR, pingMs, success)

	if err != nil {
	}
}

// discoverSubnetGateway discovers gateway for a subnet using standard conventions
func (ws *MetricsWebSocketService) discoverSubnetGateway(subnetCIDR string) string {
	baseIP := ws.parseSubnetBase(subnetCIDR)
	if baseIP == "" {
		return ""
	}

	candidates := ws.buildGatewayCandidates(baseIP)
	return ws.testGatewayCandidates(subnetCIDR, candidates)
}

// parseSubnetBase parses subnet CIDR and returns base IP
func (ws *MetricsWebSocketService) parseSubnetBase(subnetCIDR string) string {
	if !strings.Contains(subnetCIDR, "/") {
		return ""
	}

	_, ipNet, err := net.ParseCIDR(subnetCIDR)
	if err != nil {
		return ""
	}

	networkStr := ipNet.IP.String()
	parts := strings.Split(networkStr, ".")
	if len(parts) != 4 {
		return ""
	}

	return strings.Join(parts[:3], ".")
}

// buildGatewayCandidates builds list of candidate gateway IPs
func (ws *MetricsWebSocketService) buildGatewayCandidates(baseIP string) []string {
	config, _ := configLoader.LoadGatewayConfig()
	candidates := make([]string, len(config.GatewayCandidates.StandardIPs))

	for i, suffix := range config.GatewayCandidates.StandardIPs {
		candidates[i] = baseIP + suffix
	}

	return candidates
}

// testGatewayCandidates tests candidate IPs and returns first working gateway
func (ws *MetricsWebSocketService) testGatewayCandidates(subnetCIDR string, candidates []string) string {

	for _, candidate := range candidates {
		if latency := ws.pingTarget(candidate); latency > 0 {
			return candidate
		}
	}

	return ""
}

// pingGateway pings target with timeout
func (ws *MetricsWebSocketService) pingGateway(target string) float64 {
	config, _ := configLoader.LoadGatewayConfig()

	// Validate command
	if err := security.ValidateCommand(config.PingConfig.Command); err != nil {
		return 0
	}

	args := []string{"-c", "1", "-W", strconv.Itoa(config.PingConfig.TimeoutSeconds), target}
	if err := security.ValidateArguments(args); err != nil {
		return 0
	}

	cmd := exec.Command(config.PingConfig.Command, args...) // #nosec G204 -- arguments validated by security.ValidateArguments
	output, err := cmd.Output()
	if err != nil {
		return 0
	}

	return ws.parsePingLatency(output)
}

// parsePingLatency extracts latency from ping output
func (ws *MetricsWebSocketService) parsePingLatency(output []byte) float64 {
	lines := strings.Split(string(output), "\n")
	for _, line := range lines {
		if strings.Contains(line, "time=") {
			parts := strings.Split(line, "time=")
			if len(parts) >= 2 {
				timeStr := strings.Split(parts[1], " ")[0]
				if latency, err := strconv.ParseFloat(timeStr, 64); err == nil {
					return latency
				}
			}
		}
	}
	return 0
}

// getRoutingSubnets extracts routing subnets from WireGuard/AmneziaWG
// interface. wg and awg use separate netlink families — wg show fails
// silently with "Operation not supported" for AWG interfaces, so we
// fall back to awg show on error.
func (ws *MetricsWebSocketService) getRoutingSubnets(interfaceName string) []string {
	var subnets []string

	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	output, err := exec.Command("sudo", "wg", "show", interfaceName).Output()
	if err != nil {
		// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
		awgOut, awgErr := exec.Command("sudo", "awg", "show", interfaceName).Output()
		if awgErr != nil {
			return subnets
		}
		output = awgOut
	}

	return ws.parseRoutingSubnets(output)
}

// parseRoutingSubnets parses routing subnets from WireGuard output
func (ws *MetricsWebSocketService) parseRoutingSubnets(output []byte) []string {
	var subnets []string
	lines := strings.Split(string(output), "\n")

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "allowed ips:") {
			allowedIPs := strings.TrimSpace(strings.TrimPrefix(line, "allowed ips:"))
			subnets = append(subnets, ws.filterNetworkRanges(allowedIPs)...)
		}
	}

	return subnets
}

// filterNetworkRanges filters network ranges from allowed IPs
func (ws *MetricsWebSocketService) filterNetworkRanges(allowedIPs string) []string {
	var ranges []string

	for _, ipRange := range strings.Split(allowedIPs, ",") {
		ipRange = strings.TrimSpace(ipRange)
		if strings.Contains(ipRange, "/") && !strings.Contains(ipRange, "/32") {
			ranges = append(ranges, ipRange)
		}
	}

	return ranges
}
