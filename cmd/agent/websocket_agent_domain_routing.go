package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// WEBSOCKET AGENT DOMAIN ROUTING HANDLER
// ============================================================================
//
// Hybrid CIDR-rule + ipset-fwmark routing for domain-based VPN exit selection.
//
// Traffic flow:
//   1. For CIDRs:  ip rule add to CIDR lookup TABLE priority 750
//   2. For domains: dnsmasq + agent populate per-group ipset (dr-N).
//      One mangle PREROUTING rule per group marks matching dst IPs with a
//      fwmark; one ip rule per group matches the fwmark and looks up the
//      group's table. O(1) ipset hash lookup + 1 ip rule evaluation, instead
//      of O(N) linear walk through thousands of per-IP /32 rules.
//   3. Routing table default route goes through VPN exit veth gateway
//
// Why this works for ALL VPN protocols (WireGuard, OpenVPN, IPSec/xfrm):
//   - mangle PREROUTING fires before the FIB routing decision for forwarded
//     traffic, so the fwmark is set in time for the ip rule lookup.
//   - For xfrm-decapsulated IPSec packets, the set_mark_in attribute in
//     swanctl.conf forces a fresh FIB lookup post-decap; the mangle PREROUTING
//     mark set by ipset match is preserved across the re-route.
//
// Constant ranges (avoid conflicts with overlay routing and per-peer marks):
//   tables:    500 + group_id
//   ip rule:   priority 750
//   fwmark:    0x80000000 | (group_id & 0xFF), mask 0x800000FF
//              Bit 31 is reserved for "domain routing mark active" and never
//              overlaps with per-peer source marks (which are ≤ 0x7FFFFFFF).
//
// Domain re-resolution runs every 60 seconds to track DNS changes (CDN rotation).

const (
	// Domain routing constants (avoid conflicts with overlay routing)
	domainRoutingTableBase = 500

	// Destination-based ip rule priority for all domain routing rules.
	// Uses "to CIDR lookup TABLE" for CIDR rules and "fwmark X lookup TABLE"
	// for ipset-matched domain IPs. Priority 750 is between overlay exceptions
	// (500) and overlay source rules (999).
	domainRoutingRulePriority = 750

	// Domain routing fwmark scheme.
	// Bit 31 is the "domain routing" marker bit. The low byte encodes group ID.
	// The mask 0x800000FF makes set_xmark idempotent and prevents collision
	// with per-peer source marks (which can occupy bits 0-21 freely).
	domainRoutingMarkBase = 0x80000000
	domainRoutingMarkMask = 0x800000FF

	// ipset-to-iprule bridge scan interval. dnsmasq populates ipsets with
	// DNS-resolved IPs in real-time. Since v0.8.5 (perf refactor) the bridge
	// no longer creates per-IP rules — it only tracks ipset membership for
	// gateway reporting and runs the routing-table health check.
	ipsetBridgeScanInterval = 2 * time.Second

	// Domain re-resolution interval. CDN providers (Netflix via AWS, etc.) rotate
	// IPs frequently, so we re-resolve all domain entries periodically as fallback.
	domainRoutingResolveInterval = 60 * time.Second

	// DNS interception for IPSec (xfrm bypasses nat table)
	dnsInterceptTable     = 453
	dnsInterceptTableName = "dns_intercept"
	dnsInterceptPriority  = 100
)

// domainRoutingMarkHex returns the fwmark for a routing group, in iptables hex form.
func domainRoutingMarkHex(groupID int) string {
	// #nosec G115 -- groupID&0xFF is in [0,255], always fits in uint32
	return fmt.Sprintf("0x%x", uint32(domainRoutingMarkBase)|uint32(groupID&0xFF))
}

// domainRoutingMarkMaskHex returns the fwmark mask used by the mangle MARK
// rule and the matching ip rule, in iptables hex form.
func domainRoutingMarkMaskHex() string {
	return fmt.Sprintf("0x%x", uint32(domainRoutingMarkMask))
}

// DomainRoutingSyncPayload represents the sync message from gateway
type DomainRoutingSyncPayload struct {
	Groups []DomainRoutingSyncGroupAgent `json:"groups"`
}

// DomainRoutingSyncGroupAgent represents a single routing group in the sync message
type DomainRoutingSyncGroupAgent struct {
	ID                        int      `json:"id"`
	GroupName                 string   `json:"group_name"`
	ExitProtocol              string   `json:"exit_protocol"`
	ExitID                    int      `json:"exit_id"`
	Enabled                   bool     `json:"enabled"`
	Domains                   []string `json:"domains"`
	CIDRs                     []string `json:"cidrs,omitempty"`
	Fwmark                    string   `json:"fwmark"`
	Table                     int      `json:"table"`
	DnsInterceptEnabled       bool     `json:"dns_intercept_enabled"`
	AutoResolveEnabled        bool     `json:"auto_resolve_enabled"`
	ConntrackDiscoveryEnabled bool     `json:"conntrack_discovery_enabled"`
	LearnedIPs                []string `json:"learned_ips,omitempty"`
}

// domainRoutingState tracks resolved IPs and active groups for the resolver goroutine
type domainRoutingState struct {
	mu     sync.Mutex
	syncMu sync.Mutex // Serializes handleDomainRoutingSync to prevent concurrent syncs
	groups []DomainRoutingSyncGroupAgent
	// resolvedIPs tracks current resolved IPs per group to detect changes
	// key: groupID, value: map of domain -> set of IPs
	resolvedIPs map[int]map[string]map[string]bool
	// ipsetBridgeIPs tracks IPs already converted from ipset to ip rules
	// key: ipsetName, value: set of IPs currently having ip rules
	ipsetBridgeIPs map[string]map[string]bool
	// ipsetToTable maps ipset name to routing table name for the bridge
	ipsetToTable map[string]string
	// ipsetDomains maps ipset name to domain list for proactive re-resolution
	ipsetDomains map[string][]string
	// tableExitInfo tracks the exit gateway and veth device per routing table
	// key: tableStr, value: {gatewayIP, vethDev}
	tableExitInfo map[string]tableExitEntry
	// stopChan signals the resolver goroutine to stop
	stopChan chan struct{}
	// stopBridgeChan signals the ipset bridge goroutine to stop
	stopBridgeChan chan struct{}
	running        bool
	bridgeRunning  bool
}

// tableExitEntry stores the gateway info for a routing table so the health check
// can recreate the default route if it disappears (veth flap, namespace restart, etc.)
type tableExitEntry struct {
	GatewayIP string
	VethDev   string
}

var drState = &domainRoutingState{
	resolvedIPs:    make(map[int]map[string]map[string]bool),
	ipsetBridgeIPs: make(map[string]map[string]bool),
	ipsetToTable:   make(map[string]string),
	ipsetDomains:   make(map[string][]string),
	tableExitInfo:  make(map[string]tableExitEntry),
}

// dohProviderIPsFallback is the hardcoded fallback list used only when the
// gateway sync does not include a doh_block_ips field (backwards compatibility).
// The authoritative list lives in the doh_providers DB table and is synced
// DoH blocking was removed: domain routing uses server-side DNS resolution
// with ip rules at the FIB level, making DoH blocking unnecessary.
// The agent resolves domains independently; client DNS path is irrelevant.

// handleDomainRoutingSync processes domain routing configuration from gateway
func (w *WebSocketAgent) handleDomainRoutingSync(msg GatewayMessage) {
	// Serialize domain routing syncs — concurrent syncs (e.g. from agent reconnect)
	// cause the second sync to delete rules created by the first via removeAllDomainRoutingIPRules.
	drState.syncMu.Lock()
	defer drState.syncMu.Unlock()

	startTime := time.Now()
	logger.Info("Received domain routing sync from gateway")

	// Wait for overlay namespace startup to complete before setting up routing tables.
	// Domain routing tables need the exit veth devices (v0-XXXXX) to exist.
	// Without this, ip route add default via X dev v0-XXXXX fails and the table
	// has no default route, breaking all domain-based routing.
	if w.overlayState != nil {
		if ok := w.overlayState.WaitForStartup(120 * time.Second); !ok {
			logger.Warning("Overlay startup did not complete within 120s, domain routing may fail for overlay exits")
		} else {
			logger.Info("Overlay startup confirmed, proceeding with domain routing sync")
		}
	}

	// Parse groups from message
	groupsRaw, ok := msg.Data["groups"]
	if !ok {
		logger.Error("Invalid domain routing sync - missing groups field")
		w.sendDomainRoutingAck(false, "missing groups field", nil)
		return
	}

	groupsJSON, err := json.Marshal(groupsRaw)
	if err != nil {
		logger.Error("Failed to marshal domain routing groups: %v", err)
		w.sendDomainRoutingAck(false, fmt.Sprintf("marshal error: %v", err), nil)
		return
	}

	var groups []DomainRoutingSyncGroupAgent
	if err := json.Unmarshal(groupsJSON, &groups); err != nil {
		logger.Error("Failed to unmarshal domain routing groups: %v", err)
		w.sendDomainRoutingAck(false, fmt.Sprintf("unmarshal error: %v", err), nil)
		return
	}

	logger.Info("Processing %d domain routing groups (hybrid IP+DNS routing)", len(groups))

	// Step 1: Clean up legacy mangle/ipset artifacts from previous approach
	w.cleanupLegacyDomainRoutingArtifacts()

	// Step 2: Clean up groups that are no longer in the sync message
	w.cleanupStaleDomainRoutingGroups(groups)

	// Step 3: Apply each group (routing table + ip rules for CIDRs and resolved domains)
	results := make([]map[string]interface{}, 0, len(groups))
	for _, group := range groups {
		result := w.applyDomainRoutingGroup(group)
		results = append(results, result)
	}

	// Determine which layers are needed based on per-group flags.
	// DNS interception + DoH blocking + ipset bridge are only needed if ANY group has dns_intercept_enabled.
	// Auto-resolve and conntrack run per-group but the resolver goroutine filters internally.
	anyDnsIntercept := false
	for _, g := range groups {
		if g.DnsInterceptEnabled {
			anyDnsIntercept = true
			break
		}
	}

	// Step 4: Setup transparent DNS interception for VPN subnets (only if any group uses DNS interception).
	if anyDnsIntercept {
		w.setupDomainRoutingDNSInterception()
	}

	// Step 5: Remove any leftover DoH blocking rules from FORWARD chain
	// (DoH blocking was removed - domain routing uses server-side resolution)
	w.cleanupAllDoHRules()

	// Step 6: Configure dnsmasq ipset directives for groups with dns_intercept_enabled.
	// Only groups with DNS interception get ipset entries in dnsmasq.
	var dnsInterceptGroups []DomainRoutingSyncGroupAgent
	for _, g := range groups {
		if g.DnsInterceptEnabled {
			dnsInterceptGroups = append(dnsInterceptGroups, g)
		}
	}
	w.configureDnsmasqIpsets(dnsInterceptGroups)

	// Step 7: Start/update the domain resolver goroutine.
	// The resolver handles auto_resolve and conntrack_discovery per-group internally.
	w.startDomainResolver(groups)

	// Step 8: Start/update the ipset-to-iprule bridge goroutine (only if DNS interception is active).
	if anyDnsIntercept {
		w.startIpsetBridge(dnsInterceptGroups)
	} else {
		// Stop bridge if no groups need DNS interception
		w.startIpsetBridge(nil)
	}

	// Step 9: One-shot cleanup of legacy per-IP /32 ip rules left over from
	// the pre-v0.8.5 implementation. Idempotent: cheap when no legacy rules
	// remain. Runs at the end so the new fwmark+ipset infra is fully in
	// place before the old rules disappear (no routing gap).
	w.cleanupLegacyPerIPDomainRoutingRules()

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Domain routing sync completed in %dms (%d groups, ipset+fwmark routing)", executionTime, len(groups))

	w.sendDomainRoutingAck(true, "", results)
}

// applyDomainRoutingGroup sets up routing table and ip rules for a single group
func (w *WebSocketAgent) applyDomainRoutingGroup(group DomainRoutingSyncGroupAgent) map[string]interface{} {
	result := map[string]interface{}{
		"group_id":   group.ID,
		"group_name": group.GroupName,
		"success":    false,
	}

	table := domainRoutingTableBase + group.ID
	tableStr := strconv.Itoa(table)
	tableName := fmt.Sprintf("domain_route_%d", group.ID)

	logger.Info("Applying domain routing group %d (%s): %d domains, %d CIDRs -> %s exit %d",
		group.ID, group.GroupName, len(group.Domains), len(group.CIDRs), group.ExitProtocol, group.ExitID)

	// Step 1: Ensure routing table is defined in rt_tables
	w.ensureRoutingTableDefined(table, tableName)

	// Step 2: Setup routing table with default via exit veth gateway.
	// Retry up to 3 times with increasing delay if the veth device isn't ready yet.
	// This handles the race between overlay namespace startup and domain routing sync.
	var setupErr error
	for attempt := 1; attempt <= 3; attempt++ {
		setupErr = w.setupDomainRoutingTable(group, tableStr)
		if setupErr == nil {
			break
		}
		if attempt < 3 && strings.Contains(setupErr.Error(), "does not exist yet") {
			logger.Warning("Routing table %s setup attempt %d/3 failed (veth not ready), retrying in %ds...",
				tableStr, attempt, attempt*5)
			time.Sleep(time.Duration(attempt*5) * time.Second)
		}
	}
	if setupErr != nil {
		logger.Error("Failed to setup routing table %s after 3 attempts: %v", tableStr, setupErr)
		result["error"] = fmt.Sprintf("routing table setup failed: %v", setupErr)
		return result
	}

	// Step 2b: Ensure the per-group ipset exists (hash:ip). Domain IPs (learned,
	// auto-resolved, dnsmasq-populated) go into this set. The fwmark infra
	// below converts ipset membership into routing decisions in O(1).
	if err := w.ensureDomainRoutingIpset(group.ID); err != nil {
		logger.Warning("Failed to ensure ipset for group %d: %v", group.ID, err)
		result["error"] = fmt.Sprintf("ipset create failed: %v", err)
		return result
	}

	// Step 2c: Install the mangle PREROUTING MARK rule and the fwmark-matching
	// ip rule that together replace the thousands of per-IP /32 rules used
	// before v0.8.5. Idempotent.
	if err := w.ensureDomainRoutingFwmarkInfra(group.ID, tableName); err != nil {
		logger.Warning("Failed to install fwmark routing for group %d: %v", group.ID, err)
		result["error"] = fmt.Sprintf("fwmark install failed: %v", err)
		return result
	}

	// Step 2d: Remove only STALE CIDR ip rules (those not in the current sync payload).
	// Do NOT remove all rules — that would destroy CIDR rules from prior syncs
	// that are still in the current payload, or the fwmark rule we just installed.
	w.removeStaleIPRules(tableName, group.CIDRs)

	// Step 3: Add destination-based ip rules for each CIDR range. CIDR rules
	// remain dst-based (not fwmark-based) because there are few of them
	// (~50 well-known CDN ranges total), they never grow, and CIDR prefix
	// matching at the FIB level is cheap.
	cidrCount := 0
	if len(group.CIDRs) > 0 {
		for _, cidr := range group.CIDRs {
			cidr = strings.TrimSpace(cidr)
			if cidr == "" {
				continue
			}
			if err := w.ensureDomainRoutingIPRule(cidr, tableName); err != nil {
				logger.Warning("Failed to add CIDR ip rule for %s: %v", cidr, err)
			} else {
				cidrCount++
			}
		}
		if cidrCount > 0 {
			logger.Info("Added %d CIDR ip rules for group %d -> table %s", cidrCount, group.ID, tableName)
		}
	}

	// Step 3b: Apply learned IPs from gateway DB. These go into the ipset
	// (NOT as per-IP /32 ip rules — that's the old slow path).
	learnedCount := 0
	if len(group.LearnedIPs) > 0 {
		for _, ip := range group.LearnedIPs {
			ip = strings.TrimSpace(ip)
			if ip == "" {
				continue
			}
			// CIDR-style entries (e.g. "10.0.0.0/24") keep going through ip rules.
			// Bare IPs and /32 entries go into the ipset.
			if strings.Contains(ip, "/") && !strings.HasSuffix(ip, "/32") {
				if err := w.ensureDomainRoutingIPRule(ip, tableName); err != nil {
					logger.Warning("Failed to add learned CIDR ip rule for %s: %v", ip, err)
				} else {
					learnedCount++
				}
				continue
			}
			if err := w.addIPToDomainRoutingIpset(ip, group.ID); err != nil {
				logger.Warning("Failed to add learned ip to ipset for %s: %v", ip, err)
			} else {
				learnedCount++
			}
		}
		if learnedCount > 0 {
			logger.Info("Applied %d learned ips for group %d (ipset dr-%d, table %s)",
				learnedCount, group.ID, group.ID, tableName)
		}
	}

	// Step 4: Resolve domains and populate ipset for each resolved IP.
	// Only perform initial DNS resolution if auto_resolve_enabled on this group.
	// Groups relying solely on DNS interception (dnsmasq ipset) skip server-side resolution.
	domainIPCount := 0
	if len(group.Domains) > 0 && group.AutoResolveEnabled {
		resolvedIPs := w.resolveDomainRoutingDomains(group.Domains)
		for ip := range resolvedIPs {
			if err := w.addIPToDomainRoutingIpset(ip, group.ID); err != nil {
				logger.Warning("Failed to add domain-resolved ip %s to ipset: %v", ip, err)
			} else {
				domainIPCount++
			}
		}
		if domainIPCount > 0 {
			logger.Info("Added %d domain-resolved ips to ipset dr-%d for group %d",
				domainIPCount, group.ID, group.ID)
		}

		// Track resolved IPs for the periodic resolver
		drState.mu.Lock()
		if drState.resolvedIPs[group.ID] == nil {
			drState.resolvedIPs[group.ID] = make(map[string]map[string]bool)
		}
		for domain, ips := range w.resolveDomainRoutingDomainsGrouped(group.Domains) {
			drState.resolvedIPs[group.ID][domain] = ips
		}
		drState.mu.Unlock()
	}

	// Step 5: Track ipset → table mapping for the bridge (membership scan
	// and gateway-learned-IPs reporting still rely on this).
	drState.mu.Lock()
	ipsetName := fmt.Sprintf("dr-%d", group.ID)
	drState.ipsetToTable[ipsetName] = tableName
	if drState.ipsetBridgeIPs[ipsetName] == nil {
		drState.ipsetBridgeIPs[ipsetName] = make(map[string]bool)
	}
	if len(group.Domains) > 0 {
		drState.ipsetDomains[ipsetName] = group.Domains
	}
	drState.mu.Unlock()

	result["success"] = true
	result["table"] = table
	result["cidrs"] = cidrCount
	result["resolved_ips"] = domainIPCount
	return result
}

// resolveDomainRoutingDomains resolves all domains and returns a unique set of IPs
func (w *WebSocketAgent) resolveDomainRoutingDomains(domains []string) map[string]bool {
	ips := make(map[string]bool)
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", "127.0.0.1:53")
		},
	}

	for _, domain := range domains {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		// Strip leading wildcard for resolution (*.netflix.com -> netflix.com)
		lookupDomain := strings.TrimPrefix(domain, "*.")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		addrs, err := resolver.LookupHost(ctx, lookupDomain)
		cancel()
		if err != nil {
			logger.Debug("DNS resolve failed for %s: %v", lookupDomain, err)
			continue
		}
		for _, addr := range addrs {
			// Only IPv4
			if net.ParseIP(addr) != nil && strings.Contains(addr, ".") {
				ips[addr] = true
			}
		}
	}
	return ips
}

// resolveDomainRoutingDomainsGrouped resolves domains and returns IPs grouped by domain
func (w *WebSocketAgent) resolveDomainRoutingDomainsGrouped(domains []string) map[string]map[string]bool {
	grouped := make(map[string]map[string]bool)
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", "127.0.0.1:53")
		},
	}

	for _, domain := range domains {
		domain = strings.TrimSpace(domain)
		if domain == "" {
			continue
		}
		lookupDomain := strings.TrimPrefix(domain, "*.")

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		addrs, err := resolver.LookupHost(ctx, lookupDomain)
		cancel()
		if err != nil {
			continue
		}

		ips := make(map[string]bool)
		for _, addr := range addrs {
			if net.ParseIP(addr) != nil && strings.Contains(addr, ".") {
				ips[addr] = true
			}
		}
		if len(ips) > 0 {
			grouped[domain] = ips
		}
	}
	return grouped
}

// startDomainResolver starts (or restarts) the periodic domain resolution goroutine
func (w *WebSocketAgent) startDomainResolver(groups []DomainRoutingSyncGroupAgent) {
	drState.mu.Lock()
	defer drState.mu.Unlock()

	// Stop existing resolver if running
	if drState.running && drState.stopChan != nil {
		close(drState.stopChan)
		drState.running = false
	}

	// Filter groups that have domains AND need periodic resolution or conntrack discovery
	var domainGroups []DomainRoutingSyncGroupAgent
	for _, g := range groups {
		if g.Enabled && len(g.Domains) > 0 && (g.AutoResolveEnabled || g.ConntrackDiscoveryEnabled) {
			domainGroups = append(domainGroups, g)
		}
	}

	if len(domainGroups) == 0 {
		logger.Info("No domain groups need periodic resolution, resolver not started")
		drState.groups = nil
		return
	}

	drState.groups = domainGroups
	drState.stopChan = make(chan struct{})
	drState.running = true

	go w.domainResolverLoop(drState.stopChan)
	logger.Info("Domain resolver goroutine started for %d groups (interval: %s)", len(domainGroups), domainRoutingResolveInterval)
}

// domainResolverLoop periodically re-resolves domains and updates ip rules
func (w *WebSocketAgent) domainResolverLoop(stopChan chan struct{}) {
	ticker := time.NewTicker(domainRoutingResolveInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			logger.Info("Domain resolver goroutine stopped")
			return
		case <-ticker.C:
			w.reResolveDomainRouting()
		}
	}
}

// reResolveDomainRouting re-resolves all domains and adds/removes ip rules as needed.
// Also performs reverse-DNS discovery on active connections (conntrack) to find
// CDN/OCA IPs that belong to streaming domains.
func (w *WebSocketAgent) reResolveDomainRouting() {
	drState.mu.Lock()
	groups := drState.groups
	drState.mu.Unlock()

	if len(groups) == 0 {
		return
	}

	for _, group := range groups {
		// Resolve current IPs via standard DNS resolution (only if auto_resolve_enabled)
		newGrouped := make(map[string]map[string]bool)
		if group.AutoResolveEnabled {
			newGrouped = w.resolveDomainRoutingDomainsGrouped(group.Domains)
		}

		// Additionally discover IPs via reverse DNS on conntrack entries (only if conntrack_discovery_enabled).
		// This catches CDN IPs (e.g. Netflix OCA at ISP) that the client
		// resolved via DoH but that we can identify by their PTR record
		// matching one of the group's domains (e.g., *.nflxvideo.net).
		if group.ConntrackDiscoveryEnabled {
			conntrackIPs := w.discoverIPsViaConntrack(group)
			for ip := range conntrackIPs {
				if newGrouped["conntrack-discovered"] == nil {
					newGrouped["conntrack-discovered"] = make(map[string]bool)
				}
				newGrouped["conntrack-discovered"][ip] = true
			}
		}

		// Flatten new IPs
		newIPs := make(map[string]bool)
		for _, ips := range newGrouped {
			for ip := range ips {
				newIPs[ip] = true
			}
		}

		// Get previous IPs
		drState.mu.Lock()
		oldGrouped := drState.resolvedIPs[group.ID]
		oldIPs := make(map[string]bool)
		for _, ips := range oldGrouped {
			for ip := range ips {
				oldIPs[ip] = true
			}
		}
		drState.mu.Unlock()

		// Add new IPs that weren't in old set — populate the ipset.
		added := 0
		for ip := range newIPs {
			if !oldIPs[ip] {
				if err := w.addIPToDomainRoutingIpset(ip, group.ID); err != nil {
					logger.Debug("Re-resolve: failed to add ip %s to ipset: %v", ip, err)
				} else {
					added++
				}
			}
		}

		// Remove old IPs that are no longer resolved — drop them from the ipset.
		removed := 0
		for ip := range oldIPs {
			if !newIPs[ip] {
				w.delIPFromDomainRoutingIpset(ip, group.ID)
				removed++
			}
		}

		// Update state
		drState.mu.Lock()
		drState.resolvedIPs[group.ID] = newGrouped
		drState.mu.Unlock()

		if added > 0 || removed > 0 {
			logger.Info("Domain re-resolve group %d (%s): +%d/-%d ipset entries (total resolved: %d)",
				group.ID, group.GroupName, added, removed, len(newIPs))
		}
	}
}

// ============================================================================
// CONNTRACK-BASED IP DISCOVERY - Find CDN IPs via reverse DNS
// ============================================================================

// discoverIPsViaConntrack examines active connections (conntrack) from VPN subnets
// and performs reverse DNS lookups on destination IPs. If the PTR record matches
// one of the group's domain patterns (e.g., *.nflxvideo.net), the IP is added
// to the routing rules. This catches ISP-embedded CDN nodes (like Netflix OCAs
// at Energie AG) that the client resolved via DoH and we can't intercept.
func (w *WebSocketAgent) discoverIPsViaConntrack(group DomainRoutingSyncGroupAgent) map[string]bool {
	discovered := make(map[string]bool)

	// Build domain suffix set for matching (strip wildcards)
	domainSuffixes := make([]string, 0, len(group.Domains))
	for _, d := range group.Domains {
		d = strings.TrimSpace(d)
		d = strings.TrimPrefix(d, "*.")
		if d != "" {
			domainSuffixes = append(domainSuffixes, d)
		}
	}
	if len(domainSuffixes) == 0 {
		return discovered
	}

	// Get VPN subnets for filtering
	ipsecSubnets := w.detectIPSecPoolSubnets()
	if len(ipsecSubnets) == 0 {
		return discovered
	}

	// Query conntrack for ALL established HTTPS connections.
	// We scan all connections because after xfrm decapsulation, the source IP
	// in conntrack may be different from the VPN client's VIP.
	ctCmd := execCommand("conntrack", "-L", "-p", "tcp",
		"--dport", "443")
	output, err := ctCmd.Output()
	if err != nil {
		return discovered
	}

	// Extract unique destination IPs (first dst= field per line = original destination)
	dstIPs := make(map[string]bool)
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		for _, field := range fields {
			if strings.HasPrefix(field, "dst=") {
				ip := strings.TrimPrefix(field, "dst=")
				if net.ParseIP(ip) != nil && strings.Contains(ip, ".") && !strings.HasPrefix(ip, "10.") {
					dstIPs[ip] = true
				}
				break // only first dst= per line
			}
		}
	}

	// Reverse DNS each unique destination IP
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 2 * time.Second}
			return d.DialContext(ctx, "udp", "127.0.0.1:53")
		},
	}

	tableName := fmt.Sprintf("domain_route_%d", group.ID)

	// Filter to only IPs not already routed. This reduces DNS lookups dramatically.
	var unroutedIPs []string
	for ip := range dstIPs {
		// Skip if already routed via our table (either /32 rule or CIDR match)
		routeCmd := execCommand("ip", "route", "get", ip)
		routeOutput, _ := routeCmd.Output()
		if strings.Contains(string(routeOutput), tableName) {
			continue
		}
		unroutedIPs = append(unroutedIPs, ip)
	}

	// Limit reverse DNS lookups to avoid blocking the resolver goroutine
	maxLookups := 50
	if len(unroutedIPs) > maxLookups {
		unroutedIPs = unroutedIPs[:maxLookups]
	}

	for _, ip := range unroutedIPs {
		// Reverse DNS lookup with short timeout
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		names, lookupErr := resolver.LookupAddr(ctx, ip)
		cancel()
		if lookupErr != nil || len(names) == 0 {
			continue
		}

		// Check if any PTR record matches our domain suffixes
		for _, name := range names {
			name = strings.TrimSuffix(strings.ToLower(name), ".")
			for _, suffix := range domainSuffixes {
				if strings.HasSuffix(name, suffix) {
					discovered[ip] = true
					logger.Info("Conntrack discovery: %s -> %s (matches %s)", ip, name, suffix)
					break
				}
			}
			if discovered[ip] {
				break
			}
		}
	}

	return discovered
}

// ============================================================================
// LAYER 1: DOH BLOCKING - Force VPN clients to use plaintext DNS
// ============================================================================

// cleanupStaleDoHRules removes iptables FORWARD DROP rules for DoH providers
// cleanupAllDoHRules removes ALL port-443 DROP rules from the FORWARD chain.
// Called on each sync to clean up legacy DoH blocking rules. Once all agents
// have synced at least once, this becomes a no-op (no rules left to remove).
func (w *WebSocketAgent) cleanupAllDoHRules() {
	removed := 0

	// IPv4 cleanup
	listCmd := execCommand("iptables", "-S", "FORWARD")
	out, err := listCmd.CombinedOutput()
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			if !strings.Contains(line, "--dport 443") || !strings.Contains(line, "-j DROP") {
				continue
			}
			deleteRule := strings.Replace(line, "-A FORWARD", "-D FORWARD", 1)
			delParts := strings.Fields(deleteRule)
			if len(delParts) > 1 {
				delCmd := execCommand("iptables", delParts...)
				if _, delErr := delCmd.CombinedOutput(); delErr == nil {
					removed++
				}
			}
		}
	}

	// IPv6 cleanup — required for IPv6-only or dual-stack clients
	listCmd6 := execCommand("ip6tables", "-S", "FORWARD")
	out6, err6 := listCmd6.CombinedOutput()
	if err6 == nil {
		for _, line := range strings.Split(string(out6), "\n") {
			if !strings.Contains(line, "--dport 443") || !strings.Contains(line, "-j DROP") {
				continue
			}
			deleteRule := strings.Replace(line, "-A FORWARD", "-D FORWARD", 1)
			delParts := strings.Fields(deleteRule)
			if len(delParts) > 1 {
				delCmd := execCommand("ip6tables", delParts...)
				if _, delErr := delCmd.CombinedOutput(); delErr == nil {
					removed++
				}
			}
		}
	}

	if removed > 0 {
		logger.Info("Removed %d legacy DoH blocking rules from FORWARD chain (IPv4+IPv6)", removed)
	}
}

// ============================================================================
// LAYER 2: DNSMASQ IPSET CONFIGURATION - Real-time DNS->IP capture
// ============================================================================

// configureDnsmasqIpsets writes dnsmasq config to populate ipsets with
// DNS-resolved IPs for each domain routing group. When a VPN client queries
// e.g. netflix.com, dnsmasq adds the response IP to the group's ipset.
func (w *WebSocketAgent) configureDnsmasqIpsets(groups []DomainRoutingSyncGroupAgent) {
	// Ensure ipset tool is available
	checkCmd := execCommand("which", "ipset")
	if err := checkCmd.Run(); err != nil {
		logger.Info("ipset not found, attempting automatic installation...")
		installCmd := execCommand("apt-get", "install", "-y", "-qq", "ipset")
		if out, installErr := installCmd.CombinedOutput(); installErr != nil {
			logger.Error("ipset install failed: %v (%s)", installErr, strings.TrimSpace(string(out)))
			return
		}
	}

	// Public DNS servers for domain routing resolution.
	// Domain routing domains must be resolved via public DNS to bypass potential
	// upstream sinkholing (e.g. ad-blockers on CoreDNS forwarders that return
	// 127.0.0.1 for analytics/telemetry domains like fls-na.amazon.com).
	// Without this, dnsmasq populates ipsets with sinkhole IPs instead of real IPs,
	// breaking the ipset-to-iprule bridge and causing traffic to take the wrong exit.
	publicDNS := "8.8.8.8"

	var dnsmasqConf strings.Builder
	dnsmasqConf.WriteString("# Privycs Domain Routing - dnsmasq ipset + server directives\n")
	dnsmasqConf.WriteString("# Auto-generated. Populates ipsets with DNS-resolved IPs.\n")
	dnsmasqConf.WriteString("# The ipset-to-iprule bridge converts these to ip rules for xfrm routing.\n")
	dnsmasqConf.WriteString("# server= directives ensure domains resolve via public DNS, bypassing\n")
	dnsmasqConf.WriteString("# any upstream sinkholing that would break routing IP detection.\n\n")

	activeGroups := 0

	// Note: drState.ipsetToTable is now owned by applyDomainRoutingGroup (which
	// runs first for ALL active groups, not just DNS-intercept groups) and
	// removeDomainRoutingGroupFull (which deletes stale entries). Do NOT reset
	// the map here — that would wipe entries for non-DNS-intercept groups.

	for _, group := range groups {
		if !group.Enabled || len(group.Domains) == 0 {
			continue
		}

		ipsetName := fmt.Sprintf("dr-%d", group.ID)
		tableName := fmt.Sprintf("domain_route_%d", group.ID)

		// Create or flush the ipset (hash:ip for individual resolved IPs)
		createCmd := execCommand("ipset", "create", ipsetName, "hash:ip",
			"timeout", "3600", "-exist")
		if out, err := createCmd.CombinedOutput(); err != nil {
			logger.Error("Failed to create ipset %s: %v (%s)", ipsetName, err, strings.TrimSpace(string(out)))
			continue
		}

		// Build dnsmasq ipset directive: ipset=/domain1/domain2/.../ipsetName
		// Strip wildcard prefixes (*.) for dnsmasq - it matches all subdomains automatically
		var domainParts []string
		for _, domain := range group.Domains {
			domain = strings.TrimSpace(domain)
			if domain == "" {
				continue
			}
			domain = strings.TrimPrefix(domain, "*.")
			domainParts = append(domainParts, "/"+domain)
		}

		if len(domainParts) > 0 {
			dnsmasqConf.WriteString(fmt.Sprintf("# Group %d: %s\n", group.ID, group.GroupName))
			// Forward domain routing domains to public DNS to bypass upstream sinkholing
			dnsmasqConf.WriteString(fmt.Sprintf("server=%s/%s\n",
				strings.Join(domainParts, ""), publicDNS))
			dnsmasqConf.WriteString(fmt.Sprintf("ipset=%s/%s\n",
				strings.Join(domainParts, ""), ipsetName))
			// Block IPv6 (AAAA) responses for routed domains. Without this, clients
			// prefer IPv6 which bypasses our IPv4-only ip rules, causing traffic to
			// exit via the server's own IPv6 address instead of the VPN exit point.
			// Cloudflare, Akamai, and other CDNs all have AAAA records that would
			// bypass domain routing entirely.
			dnsmasqConf.WriteString(fmt.Sprintf("address=%s/::\n\n",
				strings.Join(domainParts, "")))
			activeGroups++

			// Register bridge mapping and domain list for proactive re-resolution
			drState.mu.Lock()
			drState.ipsetToTable[ipsetName] = tableName
			if drState.ipsetBridgeIPs[ipsetName] == nil {
				drState.ipsetBridgeIPs[ipsetName] = make(map[string]bool)
			}
			// Store domains for this ipset so the bridge can proactively resolve them
			drState.ipsetDomains[ipsetName] = group.Domains
			drState.mu.Unlock()
		}
	}

	if activeGroups == 0 {
		// Write empty config
		emptyConf := "# Privycs Domain Routing - no active domain groups\n"
		if err := writeFileWithSudo("/etc/dnsmasq.d/privycs-domain-routing.conf", []byte(emptyConf), 0644); err != nil {
			logger.Error("Failed to write empty dnsmasq domain routing config: %v", err)
		}
		return
	}

	// Unchanged directives (every reconnect re-sends the groups): no restart.
	// The ipsets keep their entries (-exist above), and the refresh timer
	// re-resolves the routed domains every 4 minutes.
	if existing, err := readFileWithSudo("/etc/dnsmasq.d/privycs-domain-routing.conf"); err == nil && string(existing) == dnsmasqConf.String() {
		logger.Info("dnsmasq ipset directives unchanged for %d domain groups; dnsmasq not restarted", activeGroups)
		return
	}

	// Write the dnsmasq config
	if err := writeFileWithSudo("/etc/dnsmasq.d/privycs-domain-routing.conf", []byte(dnsmasqConf.String()), 0644); err != nil {
		logger.Error("Failed to write dnsmasq domain routing config: %v", err)
		return
	}

	// Restart dnsmasq to pick up ipset changes
	if out, err := dnsmasqService("restart"); err != nil {
		logger.Error("Failed to restart dnsmasq after ipset config: %v (%s)", err, strings.TrimSpace(string(out)))
		return
	}

	logger.Info("Configured dnsmasq ipset directives for %d domain groups", activeGroups)
}

// ============================================================================
// LAYER 3: IPSET-TO-IPRULE BRIDGE - Convert dnsmasq ipset entries to ip rules
// ============================================================================

// startIpsetBridge starts (or restarts) the ipset-to-iprule bridge goroutine.
// This periodically reads ipsets populated by dnsmasq and creates matching
// `ip rule add to IP/32 lookup TABLE` entries for xfrm-compatible routing.
func (w *WebSocketAgent) startIpsetBridge(groups []DomainRoutingSyncGroupAgent) {
	drState.mu.Lock()
	defer drState.mu.Unlock()

	// Stop existing bridge if running
	if drState.bridgeRunning && drState.stopBridgeChan != nil {
		close(drState.stopBridgeChan)
		drState.bridgeRunning = false
	}

	// Check if any groups have domains (and thus ipsets)
	hasIpsets := false
	for _, g := range groups {
		if g.Enabled && len(g.Domains) > 0 {
			hasIpsets = true
			break
		}
	}

	if !hasIpsets {
		logger.Info("No domain groups with ipsets, bridge not started")
		return
	}

	drState.stopBridgeChan = make(chan struct{})
	drState.bridgeRunning = true

	go w.ipsetBridgeLoop(drState.stopBridgeChan)
	logger.Info("ipset-to-iprule bridge started (scan interval: %s)", ipsetBridgeScanInterval)
}

// ipsetBridgeLoop periodically scans ipsets and converts entries to ip rules
func (w *WebSocketAgent) ipsetBridgeLoop(stopChan chan struct{}) {
	// Run first scan immediately
	w.ensureRoutingTableDefaultRoutes()
	w.scanIpsetsAndCreateRules()

	ticker := time.NewTicker(ipsetBridgeScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-stopChan:
			logger.Info("ipset-to-iprule bridge stopped")
			return
		case <-ticker.C:
			// Health check: ensure all routing tables still have their default routes.
			// Default routes can disappear when veths flap, namespaces restart, or
			// partial table setup fails. Without the default route, all /32 ip rules
			// are useless because traffic enters the table but has nowhere to go.
			w.ensureRoutingTableDefaultRoutes()
			// Proactively resolve domains via dnsmasq to keep ipsets populated
			// with current CDN IPs (important when clients use external DNS)
			w.proactiveResolve()
			w.scanIpsetsAndCreateRules()
			w.reportLearnedIPsToGateway()
		}
	}
}

// reportLearnedIPsToGateway sends the current ipset contents per group to the gateway
// so it can store them as learned_ips for instant restore on next sync.
func (w *WebSocketAgent) reportLearnedIPsToGateway() {
	drState.mu.Lock()
	ipsByGroup := make(map[string][]string)
	for ipsetName, ips := range drState.ipsetBridgeIPs {
		var ipList []string
		for ip := range ips {
			ipList = append(ipList, ip)
		}
		if len(ipList) > 0 {
			ipsByGroup[ipsetName] = ipList
		}
	}
	drState.mu.Unlock()

	if len(ipsByGroup) == 0 {
		return
	}

	// Convert ipset names (dr-6) to group IDs
	groupIPs := make(map[int][]string)
	for ipsetName, ips := range ipsByGroup {
		// Parse group ID from ipset name "dr-6" -> 6
		var groupID int
		if _, err := fmt.Sscanf(ipsetName, "dr-%d", &groupID); err == nil {
			groupIPs[groupID] = ips
		}
	}

	_ = w.sendMessage(GatewayMessage{
		Type:      "domain_routing_learned_ips",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"groups": groupIPs,
		},
	})
}

// ensureRoutingTableDefaultRoutes verifies that every tracked routing table
// still has a valid default route. If the route is missing (veth flap,
// namespace restart, partial setup failure), it is recreated automatically.
// This is the core fix for intermittent domain routing failures.
func (w *WebSocketAgent) ensureRoutingTableDefaultRoutes() {
	drState.mu.Lock()
	tables := make(map[string]tableExitEntry, len(drState.tableExitInfo))
	for k, v := range drState.tableExitInfo {
		tables[k] = v
	}
	drState.mu.Unlock()

	for tableStr, exit := range tables {
		// Check if default route exists in this table
		checkCmd := execCommand("ip", "route", "show", "table", tableStr, "default")
		output, err := checkCmd.Output()
		if err != nil || strings.TrimSpace(string(output)) == "" {
			// Default route is missing — check if veth device still exists
			linkCmd := execCommand("ip", "link", "show", exit.VethDev)
			if linkCmd.Run() != nil {
				// Veth device gone — namespace might be restarting, skip
				logger.Debug("Table %s: veth %s not present, skipping route repair", tableStr, exit.VethDev)
				continue
			}

			// Veth exists but default route is missing — recreate it
			logger.Warning("Table %s: default route MISSING (via %s dev %s) — repairing",
				tableStr, exit.GatewayIP, exit.VethDev)

			routeCmd := execCommand("ip", "route", "replace", "default",
				"via", exit.GatewayIP, "dev", exit.VethDev, "table", tableStr)
			if out, err := routeCmd.CombinedOutput(); err != nil {
				logger.Error("Table %s: failed to repair default route: %v (%s)",
					tableStr, err, strings.TrimSpace(string(out)))
			} else {
				logger.Info("Table %s: default route repaired (via %s dev %s)",
					tableStr, exit.GatewayIP, exit.VethDev)
			}
		}
	}
}

// proactiveResolve queries dnsmasq for all tracked domains to keep ipsets populated.
// This ensures CDN IPs stay fresh even when no client DNS queries happen.
func (w *WebSocketAgent) proactiveResolve() {
	drState.mu.Lock()
	domainsByIpset := make(map[string][]string, len(drState.ipsetDomains))
	for k, v := range drState.ipsetDomains {
		domainsByIpset[k] = v
	}
	drState.mu.Unlock()

	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", "127.0.0.1:53")
		},
	}

	for _, domains := range domainsByIpset {
		for _, domain := range domains {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			_, _ = resolver.LookupHost(ctx, domain) // Result doesn't matter -- dnsmasq populates ipset
			cancel()
		}
	}
}

// scanIpsetsAndCreateRules tracks the current membership of each domain-routing
// ipset. In the pre-v0.8.5 implementation this function additionally created
// per-IP /32 ip rules for every ipset entry — that's what caused the O(N)
// fib_rules_lookup() bottleneck.
//
// Since v0.8.5, ipsets are matched directly by a single mangle PREROUTING
// rule per group (installed by ensureDomainRoutingFwmarkInfra), so no per-IP
// ip rules are needed. This function now only refreshes drState.ipsetBridgeIPs
// for two consumers:
//   - reportLearnedIPsToGateway() — sends current ipset contents to gateway
//     so they can be re-seeded on next agent start
//   - external observability / debugging
//
// Function name and goroutine wiring are preserved for minimal diff.
func (w *WebSocketAgent) scanIpsetsAndCreateRules() {
	drState.mu.Lock()
	ipsetToTable := make(map[string]string, len(drState.ipsetToTable))
	for k, v := range drState.ipsetToTable {
		ipsetToTable[k] = v
	}
	drState.mu.Unlock()

	for ipsetName := range ipsetToTable {
		listCmd := execCommand("ipset", "list", ipsetName, "-output", "save")
		output, err := listCmd.Output()
		if err != nil {
			logger.Debug("ipset list %s failed: %v", ipsetName, err)
			continue
		}

		currentIPs := make(map[string]bool)
		for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			line = strings.TrimSpace(line)
			if !strings.HasPrefix(line, "add ") {
				continue
			}
			parts := strings.Fields(line)
			if len(parts) < 3 {
				continue
			}
			ip := parts[2]
			if net.ParseIP(ip) != nil {
				currentIPs[ip] = true
			}
		}

		drState.mu.Lock()
		drState.ipsetBridgeIPs[ipsetName] = currentIPs
		drState.mu.Unlock()
	}
}

// ensureDomainRoutingIpset creates the per-group ipset if not present.
// The ipset is hash:ip (single IPv4 addresses). Per-IP entries are added by
// dnsmasq directives (for DNS-intercepted groups) and by the agent's
// auto-resolve / conntrack / learned-IPs paths.
//
// Note: the parameter list MUST match configureDnsmasqIpsets' invocation
// (hash:ip + timeout 3600) so the -exist flag is idempotent when both code
// paths run during the same sync. ipset's -exist is strict about parameter
// equivalence: it errors out if family/hashsize/maxelem differ from the
// existing set, even when the set name and type match.
func (w *WebSocketAgent) ensureDomainRoutingIpset(groupID int) error {
	ipsetName := fmt.Sprintf("dr-%d", groupID)

	// Fast path: if the set already exists, we're done.
	if execCommand("ipset", "list", ipsetName, "-name").Run() == nil {
		return nil
	}

	// Create the set with the same shape as configureDnsmasqIpsets.
	createCmd := execCommand("ipset", "create", ipsetName, "hash:ip",
		"timeout", "3600", "-exist")
	if out, err := createCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ipset create %s failed: %v (%s)", ipsetName, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// ensureDomainRoutingFwmarkInfra installs the two-piece fwmark routing for a
// group: (a) a mangle PREROUTING rule that marks packets whose destination is
// in the group's ipset, and (b) a single ip rule that matches the fwmark and
// looks up the group's routing table. Idempotent; safe to call repeatedly.
//
// Replaces the per-IP /32 ip rules that the old code created from ipset
// membership. With O(N) → O(1) routing lookup, single-stream throughput is
// no longer bounded by fib_rules_lookup() linear traversal.
func (w *WebSocketAgent) ensureDomainRoutingFwmarkInfra(groupID int, tableName string) error {
	ipsetName := fmt.Sprintf("dr-%d", groupID)
	mark := domainRoutingMarkHex(groupID)
	mask := domainRoutingMarkMaskHex()
	xmark := fmt.Sprintf("%s/%s", mark, mask)

	// Step 1: mangle PREROUTING rule that marks packets whose dst is in dr-N.
	// Check existence first using -C (check); add only if missing.
	checkMangle := execCommand("iptables", "-t", "mangle", "-C", "PREROUTING",
		"-m", "set", "--match-set", ipsetName, "dst",
		"-j", "MARK", "--set-xmark", xmark)
	if err := checkMangle.Run(); err != nil {
		addMangle := execAppendOnce("iptables", "-t", "mangle", "-A", "PREROUTING",
			"-m", "set", "--match-set", ipsetName, "dst",
			"-j", "MARK", "--set-xmark", xmark)
		if out, addErr := addMangle.CombinedOutput(); addErr != nil {
			return fmt.Errorf("mangle PREROUTING MARK rule for %s failed: %v (%s)",
				ipsetName, addErr, strings.TrimSpace(string(out)))
		}
		logger.Info("Added mangle PREROUTING MARK rule for %s -> mark %s/%s", ipsetName, mark, mask)
	}

	// Step 2: ip rule matching the fwmark, looking up the group's table.
	// Use a fresh listing each time (the bulk cache only tracks dst-based rules).
	if !w.domainRoutingFwmarkRuleExists(mark, mask, tableName) {
		addRule := execCommand("ip", "rule", "add",
			"fwmark", fmt.Sprintf("%s/%s", mark, mask),
			"lookup", tableName,
			"priority", strconv.Itoa(domainRoutingRulePriority))
		if out, addErr := addRule.CombinedOutput(); addErr != nil {
			return fmt.Errorf("ip rule add fwmark %s lookup %s failed: %v (%s)",
				mark, tableName, addErr, strings.TrimSpace(string(out)))
		}
		logger.Info("Added fwmark ip rule: fwmark %s/%s lookup %s priority %d",
			mark, mask, tableName, domainRoutingRulePriority)
		// Invalidate cache since we added a rule at priority 750.
		domainRoutingRuleCache.mu.Lock()
		domainRoutingRuleCache.age = time.Time{}
		domainRoutingRuleCache.mu.Unlock()
	}

	return nil
}

// domainRoutingFwmarkRuleExists checks whether the fwmark-based ip rule for
// the given table already exists at priority 750.
func (w *WebSocketAgent) domainRoutingFwmarkRuleExists(mark, mask, tableName string) bool {
	listCmd := execCommand("ip", "rule", "show", "priority", strconv.Itoa(domainRoutingRulePriority))
	output, err := listCmd.Output()
	if err != nil {
		return false
	}
	// Linux normalizes fwmark display to "fwmark 0xMARK/0xMASK" (or just "fwmark 0xMARK" if mask is 0xffffffff).
	needle := fmt.Sprintf("fwmark %s/%s", mark, mask)
	needleAlt := fmt.Sprintf("fwmark %s", mark) // when mask was set to 0xffffffff somehow
	wantTable := "lookup " + tableName
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, wantTable) {
			continue
		}
		if strings.Contains(line, needle) || strings.Contains(line, needleAlt) {
			return true
		}
	}
	return false
}

// removeDomainRoutingFwmarkInfra removes the mangle PREROUTING MARK rule and
// the fwmark-based ip rule for a group. Idempotent; safe even if the rules
// were already removed or never installed.
func (w *WebSocketAgent) removeDomainRoutingFwmarkInfra(groupID int, tableName string) {
	ipsetName := fmt.Sprintf("dr-%d", groupID)
	mark := domainRoutingMarkHex(groupID)
	mask := domainRoutingMarkMaskHex()
	xmark := fmt.Sprintf("%s/%s", mark, mask)

	// Remove the fwmark ip rule. Try both mask forms in case Linux normalized.
	for _, args := range [][]string{
		{"rule", "del", "fwmark", fmt.Sprintf("%s/%s", mark, mask),
			"lookup", tableName, "priority", strconv.Itoa(domainRoutingRulePriority)},
		{"rule", "del", "fwmark", mark,
			"lookup", tableName, "priority", strconv.Itoa(domainRoutingRulePriority)},
	} {
		delCmd := execCommand("ip", args...)
		if out, err := delCmd.CombinedOutput(); err == nil {
			logger.Debug("Removed fwmark ip rule: %s lookup %s", mark, tableName)
			break
		} else {
			logger.Debug("ip rule del attempt failed (expected if not present): %v (%s)",
				err, strings.TrimSpace(string(out)))
		}
	}

	// Remove the mangle PREROUTING MARK rule.
	delMangle := execCommand("iptables", "-t", "mangle", "-D", "PREROUTING",
		"-m", "set", "--match-set", ipsetName, "dst",
		"-j", "MARK", "--set-xmark", xmark)
	if out, err := delMangle.CombinedOutput(); err != nil {
		logger.Debug("mangle PREROUTING MARK delete for %s failed (expected if not present): %v (%s)",
			ipsetName, err, strings.TrimSpace(string(out)))
	} else {
		logger.Debug("Removed mangle PREROUTING MARK rule for %s", ipsetName)
	}

	// Invalidate rule cache since we removed a priority-750 rule.
	domainRoutingRuleCache.mu.Lock()
	domainRoutingRuleCache.age = time.Time{}
	domainRoutingRuleCache.mu.Unlock()
}

// addIPToDomainRoutingIpset adds a single IPv4 address to the group's ipset.
// Idempotent: ipset add with -exist treats already-present entries as success.
// Returns nil on success or if the IP is already present.
func (w *WebSocketAgent) addIPToDomainRoutingIpset(ip string, groupID int) error {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return fmt.Errorf("empty ip")
	}
	// Strip any /32 suffix; ipset hash:ip stores bare addresses.
	ip = strings.TrimSuffix(ip, "/32")
	if net.ParseIP(ip) == nil {
		return fmt.Errorf("invalid ip: %s", ip)
	}
	ipsetName := fmt.Sprintf("dr-%d", groupID)
	addCmd := execCommand("ipset", "add", ipsetName, ip, "-exist")
	if out, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("ipset add %s %s failed: %v (%s)", ipsetName, ip, err, strings.TrimSpace(string(out)))
	}
	return nil
}

// delIPFromDomainRoutingIpset removes a single IPv4 address from the group's
// ipset. Best-effort: missing entries are silently ignored.
func (w *WebSocketAgent) delIPFromDomainRoutingIpset(ip string, groupID int) {
	ip = strings.TrimSuffix(strings.TrimSpace(ip), "/32")
	if ip == "" || net.ParseIP(ip) == nil {
		return
	}
	ipsetName := fmt.Sprintf("dr-%d", groupID)
	delCmd := execCommand("ipset", "del", ipsetName, ip, "-exist")
	if out, err := delCmd.CombinedOutput(); err != nil {
		logger.Debug("ipset del %s %s failed (expected if not present): %v (%s)",
			ipsetName, ip, err, strings.TrimSpace(string(out)))
	}
}

// cleanupLegacyPerIPDomainRoutingRules removes the per-IP /32 ip rules left
// behind by the pre-v0.8.5 domain-routing implementation. Those rules looked
// like "750: from all to 98.87.78.53 lookup domain_route_1" (Linux normalizes
// /32 to bare-IP form). Under the new fwmark+ipset architecture they are
// redundant and slow down every routing decision.
//
// Preserves all CIDR-based rules at priority 750 (those with explicit /N
// where N < 32) and all fwmark-based rules.
func (w *WebSocketAgent) cleanupLegacyPerIPDomainRoutingRules() {
	listCmd := execCommand("ip", "rule", "show", "priority", strconv.Itoa(domainRoutingRulePriority))
	output, err := listCmd.Output()
	if err != nil {
		logger.Debug("legacy /32 cleanup: ip rule show failed: %v", err)
		return
	}

	removed := 0
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Skip fwmark-based rules — those are the new architecture.
		if strings.Contains(line, "fwmark") {
			continue
		}
		// Parse: "750: from all to X.X.X.X[/N] lookup table_name"
		parts := strings.Fields(line)
		var dst, table string
		for i, p := range parts {
			if p == "to" && i+1 < len(parts) {
				dst = parts[i+1]
			}
			if p == "lookup" && i+1 < len(parts) {
				table = parts[i+1]
			}
		}
		if dst == "" || table == "" {
			continue
		}
		// Only operate on domain_route_* tables to avoid affecting other systems
		// that may legitimately use priority 750.
		if !strings.HasPrefix(table, "domain_route_") {
			continue
		}
		// A /32 entry shows up either as "X.X.X.X" (Linux normalized) or as
		// "X.X.X.X/32" (rare). Keep CIDRs with explicit /N where N < 32.
		isBareIP := !strings.Contains(dst, "/")
		isExplicit32 := strings.HasSuffix(dst, "/32")
		if !isBareIP && !isExplicit32 {
			continue // CIDR rule, preserve
		}
		// Delete the legacy /32 rule.
		delCmd := execCommand("ip", "rule", "del", "to", dst,
			"lookup", table, "priority", strconv.Itoa(domainRoutingRulePriority))
		if out, delErr := delCmd.CombinedOutput(); delErr != nil {
			logger.Debug("legacy /32 delete failed for %s -> %s: %v (%s)",
				dst, table, delErr, strings.TrimSpace(string(out)))
			continue
		}
		removed++
	}

	if removed > 0 {
		logger.Info("Legacy domain-routing cleanup: removed %d per-IP /32 ip rules at priority %d",
			removed, domainRoutingRulePriority)
		// Invalidate rule cache.
		domainRoutingRuleCache.mu.Lock()
		domainRoutingRuleCache.age = time.Time{}
		domainRoutingRuleCache.mu.Unlock()
	}
}

// ensureDomainRoutingIPRule adds a destination-based ip rule (idempotent).
// Works for both CIDRs (e.g., 45.57.0.0/17) and resolved IPs (e.g., 98.87.78.53/32).
func (w *WebSocketAgent) ensureDomainRoutingIPRule(cidr, tableName string) error {
	// Check if rule already exists (handle ip rule normalizing /32 away)
	if w.domainRoutingIPRuleExists(cidr, tableName) {
		return nil
	}

	addCmd := execCommand("ip", "rule", "add", "to", cidr,
		"lookup", tableName, "priority", strconv.Itoa(domainRoutingRulePriority))
	if out, addErr := addCmd.CombinedOutput(); addErr != nil {
		return fmt.Errorf("ip rule add to %s failed: %v (%s)", cidr, addErr, strings.TrimSpace(string(out)))
	}

	// Invalidate rule cache after adding
	domainRoutingRuleCache.mu.Lock()
	domainRoutingRuleCache.age = time.Time{}
	domainRoutingRuleCache.mu.Unlock()

	return nil
}

// domainRoutingIPRuleExists checks if an ip rule exists for a given CIDR and table.
// Uses a cached snapshot of all ip rules to avoid spawning a process per IP.
func (w *WebSocketAgent) domainRoutingIPRuleExists(cidr, tableName string) bool {
	cache := w.getDomainRoutingRuleCache()
	bareIP := strings.TrimSuffix(cidr, "/32")
	// Check both forms: "to 1.2.3.4/32" and "to 1.2.3.4" (ip rule normalizes /32 away)
	return cache[tableName+":"+cidr] || cache[tableName+":"+bareIP]
}

// domainRoutingRuleCache holds a snapshot of all domain routing ip rules.
// Refreshed once per sync cycle to avoid spawning hundreds of processes.
var domainRoutingRuleCache struct {
	mu    sync.Mutex
	rules map[string]bool // key: "tableName:cidr"
	age   time.Time
}

// getDomainRoutingRuleCache returns a cached set of existing ip rules.
// Refreshes at most once every 5 seconds (covers one full sync cycle).
func (w *WebSocketAgent) getDomainRoutingRuleCache() map[string]bool {
	domainRoutingRuleCache.mu.Lock()
	defer domainRoutingRuleCache.mu.Unlock()

	if domainRoutingRuleCache.rules != nil && time.Since(domainRoutingRuleCache.age) < 5*time.Second {
		return domainRoutingRuleCache.rules
	}

	// One process to fetch ALL rules at the domain routing priority
	listCmd := execCommand("ip", "rule", "show", "priority", strconv.Itoa(domainRoutingRulePriority))
	output, err := listCmd.Output()
	if err != nil {
		// Fallback: return empty cache, individual checks will miss
		domainRoutingRuleCache.rules = make(map[string]bool)
		domainRoutingRuleCache.age = time.Now()
		return domainRoutingRuleCache.rules
	}

	cache := make(map[string]bool, 2000)
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		// Parse: "750: from all to X.X.X.X lookup tableName"
		toIdx := strings.Index(line, "to ")
		lookupIdx := strings.Index(line, "lookup ")
		if toIdx < 0 || lookupIdx < 0 || lookupIdx <= toIdx {
			continue
		}
		cidr := strings.TrimSpace(line[toIdx+3 : lookupIdx])
		table := strings.TrimSpace(line[lookupIdx+7:])
		// Remove any trailing fields after table name
		if spaceIdx := strings.IndexByte(table, ' '); spaceIdx > 0 {
			table = table[:spaceIdx]
		}
		cache[table+":"+cidr] = true
	}

	domainRoutingRuleCache.rules = cache
	domainRoutingRuleCache.age = time.Now()
	logger.Debug("[DomainRouting] Rule cache refreshed: %d entries", len(cache))
	return cache
}

// removeDomainRoutingIPRule removes a single destination-based ip rule
func (w *WebSocketAgent) removeDomainRoutingIPRule(cidr, tableName string) {
	delCmd := execCommand("ip", "rule", "del", "to", cidr,
		"lookup", tableName, "priority", strconv.Itoa(domainRoutingRulePriority))
	if out, err := delCmd.CombinedOutput(); err != nil {
		logger.Debug("Failed to remove ip rule to %s: %v (%s)", cidr, err, strings.TrimSpace(string(out)))
	}

	// Invalidate rule cache after removal
	domainRoutingRuleCache.mu.Lock()
	domainRoutingRuleCache.age = time.Time{}
	domainRoutingRuleCache.mu.Unlock()
}

// removeStaleIPRules removes ip rules for CIDRs that are no longer in the sync payload.
// Only removes rules matching CIDRs from previous syncs, preserves bridge-generated /32 rules.
func (w *WebSocketAgent) removeStaleIPRules(tableName string, currentCIDRs []string) {
	// Build set of current CIDRs
	current := make(map[string]bool)
	for _, cidr := range currentCIDRs {
		cidr = strings.TrimSpace(cidr)
		if cidr != "" {
			current[cidr] = true
		}
	}

	// List existing rules for this table
	listCmd := execCommand("ip", "rule", "show", "priority", strconv.Itoa(domainRoutingRulePriority))
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		if !strings.Contains(line, tableName) {
			continue
		}
		// Extract CIDR from "750: from all to X.X.X.X/Y lookup tableName"
		parts := strings.Fields(line)
		for i, p := range parts {
			if p == "to" && i+1 < len(parts) {
				cidr := parts[i+1]
				// Only remove CIDR rules (those with an explicit prefix like /8-/31).
				// Bare IPs (no slash) are bridge-generated /32 rules — never remove them.
				// ip rule normalizes /32 to bare IP, so "104.18.9.228" = bridge-generated.
				isCIDR := strings.Contains(cidr, "/") && !strings.HasSuffix(cidr, "/32")
				if isCIDR && !current[cidr] {
					w.removeDomainRoutingIPRule(cidr, tableName)
				}
				break
			}
		}
	}
}

// removeAllDomainRoutingIPRules removes all ip rules at our priority for a given table
func (w *WebSocketAgent) removeAllDomainRoutingIPRules(tableName string) {
	listCmd := execCommand("ip", "rule", "show", "priority", strconv.Itoa(domainRoutingRulePriority))
	output, err := listCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.Contains(line, tableName) {
			continue
		}

		parts := strings.Fields(line)
		for i, part := range parts {
			if part == "to" && i+1 < len(parts) {
				cidr := parts[i+1]
				delCmd := execCommand("ip", "rule", "del", "to", cidr,
					"lookup", tableName, "priority", strconv.Itoa(domainRoutingRulePriority))
				if delOut, delErr := delCmd.CombinedOutput(); delErr != nil {
					logger.Debug("Failed to remove ip rule to %s: %v (%s)", cidr, delErr, strings.TrimSpace(string(delOut)))
				} else {
					logger.Debug("Removed ip rule: to %s lookup %s", cidr, tableName)
				}
				break
			}
		}
	}
}

// setupDomainRoutingTable configures the routing table with default route via exit veth
func (w *WebSocketAgent) setupDomainRoutingTable(group DomainRoutingSyncGroupAgent, tableStr string) error {
	gatewayIP, vethDev, err := w.resolveDomainRoutingExitGateway(group)
	if err != nil {
		return fmt.Errorf("failed to resolve exit gateway: %v", err)
	}

	// Verify veth device exists before flushing table (don't destroy working routes
	// if the exit namespace hasn't started yet)
	checkCmd := execCommand("ip", "link", "show", vethDev)
	if checkCmd.Run() != nil {
		return fmt.Errorf("exit device %s does not exist yet (namespace may still be starting)", vethDev)
	}

	flushCmd := execCommand("ip", "route", "flush", "table", tableStr)
	_ = flushCmd.Run()

	// Domain routing rules are destination-specific (only matched domains
	// land in this table), so we still auto-copy directly-connected routes
	// from main: a packet matching the rule could be heading to ANY internal
	// subnet, and without these the default-via-exit would mishandle local
	// destinations. Different from the shielded-client per-client tables —
	// those changed in v0.8.2.1 to drop auto-copy in favour of explicit Bypass
	// entries + DNS /32 pin.
	w.copyLocalRoutesToDomainRoutingTable(tableStr, vethDev)

	routeCmd := execCommand("ip", "route", "add", "default",
		"via", gatewayIP, "dev", vethDev, "table", tableStr)
	if output, err := routeCmd.CombinedOutput(); err != nil {
		replaceCmd := execCommand("ip", "route", "replace", "default",
			"via", gatewayIP, "dev", vethDev, "table", tableStr)
		if output2, err2 := replaceCmd.CombinedOutput(); err2 != nil {
			return fmt.Errorf("add route failed: %v (%s), replace also failed: %v (%s)",
				err, string(output), err2, string(output2))
		}
	}

	// Verify the default route was actually added
	verifyCmd := execCommand("ip", "route", "show", "table", tableStr, "default")
	verifyOut, _ := verifyCmd.Output()
	if strings.TrimSpace(string(verifyOut)) == "" {
		return fmt.Errorf("default route verification failed: route not present in table %s after add", tableStr)
	}

	// Store exit info so the health check can recreate the route if it disappears
	drState.mu.Lock()
	drState.tableExitInfo[tableStr] = tableExitEntry{GatewayIP: gatewayIP, VethDev: vethDev}
	drState.mu.Unlock()

	logger.Info("Setup routing table %s: default via %s dev %s (verified)", tableStr, gatewayIP, vethDev)
	return nil
}

// copyLocalRoutesToDomainRoutingTable mirrors directly-connected and gateway-
// reachable subnet routes from the main table into the given domain-routing
// table. Domain routing matches by destination-CIDR-from-DNS-resolution, so a
// packet that landed in this table could be aimed at any internal subnet —
// without these mirrored routes the default-via-exit would misroute local
// destinations. Skips overlay veth routes to avoid loops.
//
// This function used to live in websocket_agent_overlay_client_routing.go
// and was shared with the shielded-client setup. v0.8.2.1 removed the
// shielded-client caller (auto-copy is no longer the default — Bypass +
// DNS /32 pin replaced it). The helper now lives next to its only caller
// so the scope is clear.
func (w *WebSocketAgent) copyLocalRoutesToDomainRoutingTable(table string, overlayVeth string) {
	listCmd := execCommand("ip", "route", "show", "table", "main") // #nosec G204
	output, err := listCmd.Output()
	if err != nil {
		logger.Warning("Failed to list main routing table for domain-routing local route copy: %v", err)
		return
	}

	copied := 0
	skipped := 0
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "default") {
			continue
		}
		if strings.Contains(line, overlayVeth) || strings.Contains(line, " v0-") || strings.Contains(line, " v1-") {
			continue
		}
		if !strings.Contains(line, "dev ") {
			continue
		}
		if strings.Contains(line, "linkdown") {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		destNet := parts[0]
		addArgs := []string{"route", "add", destNet}
		for i := 1; i < len(parts); i++ {
			switch parts[i] {
			case "via":
				if i+1 < len(parts) {
					addArgs = append(addArgs, "via", parts[i+1])
					i++
				}
			case "dev":
				if i+1 < len(parts) {
					addArgs = append(addArgs, "dev", parts[i+1])
					i++
				}
			case "scope":
				if i+1 < len(parts) {
					addArgs = append(addArgs, "scope", parts[i+1])
					i++
				}
			case "proto", "metric", "src":
				i++
			}
		}
		addArgs = append(addArgs, "table", table)
		addCmd := execCommand("ip", addArgs...) // #nosec G204
		if err := addCmd.Run(); err == nil {
			copied++
		} else {
			skipped++
			logger.Debug("Failed to copy route '%s' to domain-routing table %s: %v", destNet, table, err)
		}
	}
	if copied > 0 || skipped > 0 {
		logger.Info("Copied %d local network routes to domain-routing table %s (%d skipped)", copied, table, skipped)
	}
}

// resolveDomainRoutingExitGateway resolves the veth gateway IP and device name
func (w *WebSocketAgent) resolveDomainRoutingExitGateway(group DomainRoutingSyncGroupAgent) (string, string, error) {
	exitID := group.ExitID

	switch group.ExitProtocol {
	case "wireguard":
		gatewayIP, err := w.getVethGatewayIP(exitID)
		if err != nil {
			return "", "", fmt.Errorf("wireguard exit %d: %v", exitID, err)
		}
		vethDev := fmt.Sprintf("v0-%d", exitID)
		return gatewayIP, vethDev, nil

	case "openvpn":
		gatewayIP, err := w.getVethGatewayIP(exitID)
		if err != nil {
			return "", "", fmt.Errorf("openvpn exit %d: %v", exitID, err)
		}
		vethDev := fmt.Sprintf("v0-%d", exitID)
		return gatewayIP, vethDev, nil

	case "ipsec":
		exitName := group.GroupName
		gatewayIP, err := w.getVethGatewayIPForIPSecExit(exitName, exitID)
		if err != nil {
			return "", "", fmt.Errorf("ipsec exit %d: %v", exitID, err)
		}
		vethDev := fmt.Sprintf("v0-%d", exitID)
		checkCmd := execCommand("ip", "link", "show", vethDev)
		if checkCmd.Run() != nil {
			ipsecVeth := fmt.Sprintf("ipsec-v0-%d", exitID)
			checkCmd2 := execCommand("ip", "link", "show", ipsecVeth)
			if checkCmd2.Run() == nil {
				vethDev = ipsecVeth
			}
		}
		return gatewayIP, vethDev, nil

	case "default":
		gatewayIP, dev, err := w.getSystemDefaultGateway()
		if err != nil {
			return "", "", fmt.Errorf("default gateway: %v", err)
		}
		return gatewayIP, dev, nil

	default:
		return "", "", fmt.Errorf("unsupported exit protocol: %s", group.ExitProtocol)
	}
}

// getSystemDefaultGateway parses "ip route show default" to get the system's default gateway
func (w *WebSocketAgent) getSystemDefaultGateway() (string, string, error) {
	cmd := execCommand("ip", "route", "show", "default")
	output, err := cmd.Output()
	if err != nil {
		return "", "", fmt.Errorf("failed to get default route: %v", err)
	}

	line := strings.TrimSpace(string(output))
	if line == "" {
		return "", "", fmt.Errorf("no default route found")
	}

	lines := strings.Split(line, "\n")
	line = strings.TrimSpace(lines[0])

	parts := strings.Fields(line)
	var gatewayIP, dev string
	for i, part := range parts {
		if part == "via" && i+1 < len(parts) {
			gatewayIP = parts[i+1]
		}
		if part == "dev" && i+1 < len(parts) {
			dev = parts[i+1]
		}
	}

	if gatewayIP == "" || dev == "" {
		return "", "", fmt.Errorf("could not parse default route: %s", line)
	}

	logger.Info("Resolved system default gateway: %s via %s", gatewayIP, dev)
	return gatewayIP, dev, nil
}

// cleanupStaleDomainRoutingGroups removes routing for groups no longer in sync
func (w *WebSocketAgent) cleanupStaleDomainRoutingGroups(currentGroups []DomainRoutingSyncGroupAgent) {
	currentIDs := make(map[int]bool)
	for _, g := range currentGroups {
		currentIDs[g.ID] = true
	}

	// Check existing routing tables for stale domain_route_* entries
	showCmd := execCommand("ip", "rule", "show", "priority", strconv.Itoa(domainRoutingRulePriority))
	output, err := showCmd.Output()
	if err != nil {
		return
	}

	// Find table names that have rules at our priority
	staleTables := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		for i, part := range parts {
			if part == "lookup" && i+1 < len(parts) {
				tableName := parts[i+1]
				if strings.HasPrefix(tableName, "domain_route_") {
					idStr := strings.TrimPrefix(tableName, "domain_route_")
					groupID, parseErr := strconv.Atoi(idStr)
					if parseErr == nil && !currentIDs[groupID] {
						staleTables[tableName] = true
						logger.Info("Cleaning up stale domain routing group %d", groupID)
						w.removeDomainRoutingGroupFull(groupID)
					}
				}
				break
			}
		}
	}
}

// removeDomainRoutingGroupFull removes all routing artifacts for a single group
func (w *WebSocketAgent) removeDomainRoutingGroupFull(groupID int) {
	table := domainRoutingTableBase + groupID
	tableStr := strconv.Itoa(table)
	tableName := fmt.Sprintf("domain_route_%d", groupID)
	ipsetName := fmt.Sprintf("dr-%d", groupID)

	// Remove fwmark routing infra (mangle MARK rule + fwmark ip rule).
	w.removeDomainRoutingFwmarkInfra(groupID, tableName)

	// Remove any remaining dst-based ip rules (CIDRs + any straggler /32s).
	w.removeAllDomainRoutingIPRules(tableName)

	// Flush routing table
	flushTable := execCommand("ip", "route", "flush", "table", tableStr)
	if output, err := flushTable.CombinedOutput(); err != nil {
		logger.Debug("Route table flush for %s: %v (%s)", tableStr, err, strings.TrimSpace(string(output)))
	}

	// Flush the ipset; keep the set itself (cheap, dnsmasq config may still
	// reference it). If the group is truly gone the next sync will GC it.
	flushIpset := execCommand("ipset", "flush", ipsetName)
	if output, err := flushIpset.CombinedOutput(); err != nil {
		logger.Debug("ipset flush %s: %v (%s)", ipsetName, err, strings.TrimSpace(string(output)))
	}

	// Clean up in-memory state
	drState.mu.Lock()
	delete(drState.resolvedIPs, groupID)
	delete(drState.ipsetToTable, ipsetName)
	delete(drState.ipsetBridgeIPs, ipsetName)
	delete(drState.ipsetDomains, ipsetName)
	delete(drState.tableExitInfo, tableStr)
	drState.mu.Unlock()

	logger.Info("Cleaned up domain routing group %d (table=%s, ipset=%s)", groupID, tableName, ipsetName)
}

// cleanupLegacyDomainRoutingArtifacts removes old ipset/mangle/fwmark artifacts
// from the previous dnsmasq+ipset+mangle approach. Run once on first sync.
func (w *WebSocketAgent) cleanupLegacyDomainRoutingArtifacts() {
	// Remove PRIVYCS_DR chain jump from mangle PREROUTING
	for i := 0; i < 3; i++ {
		delJump := execCommand("iptables", "-t", "mangle", "-D", "PREROUTING", "-j", "PRIVYCS_DR")
		if delJump.Run() != nil {
			break
		}
		logger.Info("Removed legacy PRIVYCS_DR jump from mangle PREROUTING")
	}

	// Flush and delete PRIVYCS_DR chain
	flushCmd := execCommand("iptables", "-t", "mangle", "-F", "PRIVYCS_DR")
	if flushCmd.Run() == nil {
		delChain := execCommand("iptables", "-t", "mangle", "-X", "PRIVYCS_DR")
		if delChain.Run() == nil {
			logger.Info("Removed legacy PRIVYCS_DR mangle chain")
		}
	}

	// Remove legacy fwmark ip rules (priority 800)
	for i := 0; i < 20; i++ {
		listCmd := execCommand("ip", "rule", "show", "priority", "800")
		output, err := listCmd.Output()
		if err != nil || len(strings.TrimSpace(string(output))) == 0 {
			break
		}
		// Delete the first rule at priority 800
		line := strings.TrimSpace(strings.Split(string(output), "\n")[0])
		parts := strings.Fields(line)
		// Reconstruct deletion args from the rule line
		var args []string
		args = append(args, "ip", "rule", "del")
		for i, part := range parts {
			if i == 0 {
				continue // skip "800:"
			}
			args = append(args, part)
		}
		if len(args) > 3 {
			delCmd := execCommand(args[0], args[1:]...)
			if delCmd.Run() == nil {
				logger.Info("Removed legacy fwmark ip rule: %s", line)
			}
		}
	}

	// Note: dr-* ipsets are now actively used by the dnsmasq ipset bridge.
	// Only clean up legacy mangle-referenced ipsets (pre-bridge approach).
	// The bridge creates and manages dr-* ipsets via configureDnsmasqIpsets().

	// Note: dnsmasq ipset config is now actively managed by configureDnsmasqIpsets().
	// Do NOT remove /etc/dnsmasq.d/privycs-domain-routing.conf here.
}

// ============================================================================
// DNS INTERCEPTION (kept for WireGuard/OpenVPN plaintext DNS clients)
// ============================================================================

// setupDomainRoutingDNSInterception intercepts DNS traffic from VPN clients
// and redirects it to local dnsmasq. Still useful as a general DNS service
// even though domain routing no longer depends on dnsmasq ipsets.
func (w *WebSocketAgent) setupDomainRoutingDNSInterception() {
	// Check dnsmasq availability
	cmd := execCommand("which", "dnsmasq")
	if err := cmd.Run(); err != nil {
		logger.Info("dnsmasq not found, attempting automatic installation...")
		if installErr := w.installDnsmasq(); installErr != nil {
			logger.Error("dnsmasq auto-install failed: %v", installErr)
			return
		}
	}

	// Ensure dnsmasq is running
	cmd = execCommand("systemctl", "is-active", "dnsmasq")
	output, err := cmd.Output()
	if err != nil || strings.TrimSpace(string(output)) != "active" {
		startCmd := execCommand("systemctl", "start", "dnsmasq")
		if startOutput, startErr := startCmd.CombinedOutput(); startErr != nil {
			logger.Error("dnsmasq start failed: %v (%s)", startErr, strings.TrimSpace(string(startOutput)))
			return
		}
		enableCmd := execCommand("systemctl", "enable", "dnsmasq")
		_ = enableCmd.Run()
	}

	// A running dnsmasq is not a resolving dnsmasq: the base config holds its only
	// default upstreams (it runs with no-resolv), and nothing else re-writes that
	// file. Repair it here so a package update or resolvconf reset cannot leave the
	// agent answering REFUSED for everything outside the privycs server= lists.
	if err := w.ensureDnsmasqBaseConfig(); err != nil {
		logger.Error("dnsmasq base config repair failed: %v", err)
	}

	subnets := w.detectVPNSubnets()
	if len(subnets) == 0 {
		logger.Warning("No VPN subnets detected for DNS interception")
		return
	}

	serverIP := w.getLocalDNSTargetIP()
	if serverIP == "" {
		logger.Error("Cannot set up DNS interception: no local DNS target IP found")
		return
	}

	// Unified DNAT approach for ALL VPN protocols (WireGuard, OpenVPN, IPSec).
	// All DNS from VPN subnets is DNAT'd to dnsmasq, which populates ipsets
	// for domain routing and forwards non-routing queries to upstream DNS.
	for _, subnet := range subnets {
		w.ensureDNSInterceptionDNAT(subnet, serverIP)
	}

	// Ensure IPSec pool configs include dnsmasq IP as primary DNS
	ipsecSubnets := w.detectIPSecPoolSubnets()
	if len(ipsecSubnets) > 0 {
		w.ensureIPSecPoolDNSConfig(serverIP)
	}

	// Ensure routing table 100 has routes for ALL VPN subnets.
	// Table 100 is used by source-based policy routing for the server's local IP
	// (e.g., "ip rule from 10.100.10.150 lookup 100"). Without VPN subnet routes
	// in this table, DNS responses from dnsmasq to VPN clients go via the default
	// route (eth0) instead of the correct tunnel interface, causing DNS failures.
	// WireGuard interfaces add their routes via PostUp commands, but OpenVPN and
	// IPSec interfaces do not - this function handles all VPN types uniformly.
	w.ensureVPNSubnetRoutesInTable100()
}

// installDnsmasq automatically installs and configures dnsmasq
// dnsmasqBaseConfigPath holds the ONLY default upstreams dnsmasq has: the base
// config sets no-resolv, so the "server=" lines in this file are the sole source of
// upstream resolution for every domain outside the privycs server=/domain/... lists.
const dnsmasqBaseConfigPath = "/etc/dnsmasq.d/00-privycs-base.conf"

// dnsmasqHasDefaultUpstream reports whether the config text carries at least one
// DEFAULT upstream -- a "server=<ip>" line, as opposed to a domain-scoped
// "server=/example.com/<ip>" line.
//
// This single property is what makes dnsmasq able to resolve the internet at all.
// Without it, dnsmasq falls back to the resolv-file it was started with (Debian
// passes -r /run/dnsmasq/resolv.conf). When resolvconf does not generate that file,
// dnsmasq ends up with NO upstream whatsoever and answers REFUSED for every domain
// not explicitly listed -- while still reporting "active" and listening on :53, so
// no health check notices. Seen live on agent-privycs-edge2, 2026-07-13.
func dnsmasqHasDefaultUpstream(config string) bool {
	for _, line := range strings.Split(config, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "server=") {
			continue
		}
		if value := strings.TrimPrefix(line, "server="); value != "" && !strings.HasPrefix(value, "/") {
			return true
		}
	}
	return false
}

// resolveDnsmasqUpstreams picks the upstream resolvers for the base config: the
// discovered internal servers, else whatever /etc/resolv.conf names, else public.
//
// Upstreams configured on the site's DNS page take precedence over all of it.
func (w *WebSocketAgent) resolveDnsmasqUpstreams() []string {
	if s := rememberedDnsmasqSettings(); s != nil && len(s.Upstreams) > 0 {
		return append([]string(nil), s.Upstreams...)
	}
	upstreamServers := w.discoverInternalDNSServers()
	if len(upstreamServers) == 0 {
		readCmd := execCommand("cat", "/etc/resolv.conf")
		if output, err := readCmd.Output(); err == nil {
			for _, line := range strings.Split(string(output), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "nameserver ") {
					ns := strings.TrimPrefix(line, "nameserver ")
					ns = strings.TrimSpace(ns)
					if ns != "127.0.0.1" && ns != "::1" {
						upstreamServers = append(upstreamServers, ns)
					}
				}
			}
		}
	}
	if len(upstreamServers) == 0 {
		upstreamServers = []string{"1.1.1.1", "8.8.8.8"}
	}
	return upstreamServers
}

// buildDnsmasqBaseConfig renders the base config for the given upstreams with
// the settings of the last DNS sync (the defaults before the first one).
func buildDnsmasqBaseConfig(upstreamServers []string) string {
	s := dnsmasqSiteSettings{CacheEnabled: true, CacheSize: defaultDnsmasqCacheSize}
	if r := rememberedDnsmasqSettings(); r != nil {
		s = *r
	}
	return buildDnsmasqBaseConfigWith(upstreamServers, s)
}

// buildDnsmasqBaseConfigWith renders the base config for the given upstreams
// and site settings (cache, DNSSEC).
func buildDnsmasqBaseConfigWith(upstreamServers []string, s dnsmasqSiteSettings) string {
	var config strings.Builder
	config.WriteString("# Privycs dnsmasq base config - auto-generated\n")
	config.WriteString("# Local DNS forwarder for VPN clients\n\n")
	for _, ns := range upstreamServers {
		config.WriteString(fmt.Sprintf("server=%s\n", ns))
	}
	config.WriteString("\n# bind-dynamic: listen on interfaces as they appear/disappear (VPN tunnels).\n")
	config.WriteString("bind-dynamic\n")
	config.WriteString("# Disable local-service restriction so VPN clients on non-local subnets can query.\n")
	config.WriteString("except-interface=nonexistent0\n")
	config.WriteString("# NOTE: Do NOT use except-interface for the public-facing interface (e.g. eth0).\n")
	config.WriteString("# IPSec xfrm-decapsulated packets arrive on eth0 and dnsmasq silently drops\n")
	config.WriteString("# queries from excluded interfaces, breaking DNS for all IPSec VPN clients.\n")
	config.WriteString("# Open resolver protection is handled by iptables INPUT chain rules instead\n")
	config.WriteString("# (ensureDNSFirewallProtection in websocket_agent_domain_routing.go).\n")
	config.WriteString("no-resolv\n")
	if s.CacheEnabled {
		config.WriteString(fmt.Sprintf("cache-size=%d\n", s.CacheSize))
		if s.CacheMaxTTL > 0 {
			config.WriteString(fmt.Sprintf("max-cache-ttl=%d\n", s.CacheMaxTTL))
		}
	} else {
		config.WriteString("cache-size=0\n")
	}
	if s.DNSSEC && s.TrustAnchors != "" {
		config.WriteString("dnssec\n")
		config.WriteString(fmt.Sprintf("conf-file=%s\n", s.TrustAnchors))
	}
	return config.String()
}

// ensureDnsmasqBaseConfig restores the base config when it is missing or has lost
// its default upstreams, and is a no-op otherwise -- so it is safe to call on every
// DNS setup pass.
//
// It has to be re-asserted because the base config used to be written by
// installDnsmasq() alone, which only runs when the dnsmasq BINARY is absent. Every
// other privycs dnsmasq file is rewritten on each sync; this one was not. So once a
// package update or a resolvconf takeover removed it, nothing ever put it back and
// the agent served REFUSED for the whole internet until someone noticed by hand.
func (w *WebSocketAgent) ensureDnsmasqBaseConfig() error {
	if existing, err := readFileWithSudo(dnsmasqBaseConfigPath); err == nil && dnsmasqHasDefaultUpstream(string(existing)) {
		return nil
	}

	upstreamServers := w.resolveDnsmasqUpstreams()
	if err := writeFileWithSudo(dnsmasqBaseConfigPath, []byte(buildDnsmasqBaseConfig(upstreamServers)), 0644); err != nil {
		return fmt.Errorf("failed to restore dnsmasq base config: %v", err)
	}
	if output, err := dnsmasqService("restart"); err != nil {
		return fmt.Errorf("failed to restart dnsmasq after base config repair: %v (%s)",
			err, strings.TrimSpace(string(output)))
	}

	logger.Warning("dnsmasq had no default upstream (base config missing or incomplete) - restored with %v; "+
		"every domain outside the privycs server= lists was being answered REFUSED", upstreamServers)
	return nil
}

func (w *WebSocketAgent) installDnsmasq() error {
	upstreamServers := w.resolveDnsmasqUpstreams()

	if err := ensureDnsmasqInstalled(); err != nil {
		return err
	}

	if err := writeFileWithSudo(dnsmasqBaseConfigPath, []byte(buildDnsmasqBaseConfig(upstreamServers)), 0644); err != nil {
		return fmt.Errorf("failed to write dnsmasq base config: %v", err)
	}

	var resolv strings.Builder
	resolv.WriteString("# Privycs DNS - dnsmasq local forwarder\n")
	resolv.WriteString("nameserver 127.0.0.1\n")
	// Public fallback resolvers (globally reachable incl. US) for when the local
	// dnsmasq is down -- e.g. right after a host reboot, before the tunnel and
	// dnsmasq are up. Without a public fallback the host resolv.conf would only
	// point at 127.0.0.1 (+ the VPN-internal upstream, which is UNREACHABLE from a
	// remote agent when the tunnel is down), so the agent could not resolve the
	// gateway and would deadlock on reconnect. glibc honours at most 3 nameservers
	// (MAXNS), so this is 127.0.0.1 + two public fallbacks. dnsmasq still forwards
	// to the configured upstreams (server= lines above) for split-DNS while up, so
	// the VPN-internal resolver is not needed as a HOST nameserver.
	resolv.WriteString("nameserver 1.1.1.1\n")
	resolv.WriteString("nameserver 1.0.0.1\n")

	if err := writeFileWithSudo("/etc/resolv.conf", []byte(resolv.String()), 0644); err != nil {
		return fmt.Errorf("failed to update resolv.conf: %v", err)
	}

	if output, err := dnsmasqService("restart"); err != nil {
		return fmt.Errorf("failed to restart dnsmasq: %v (%s)", err, strings.TrimSpace(string(output)))
	}

	enableCmd := execCommand("systemctl", "enable", "dnsmasq")
	_ = enableCmd.Run()

	logger.Info("dnsmasq installed with upstream servers: %v", upstreamServers)
	return nil
}

// ensureDNSInterceptionDNAT adds iptables DNAT rules for all VPN protocol DNS interception.
// Uses DNAT to explicitly rewrite DNS destination to the dnsmasq listener IP.
// This is used for ALL VPN protocols (WireGuard, OpenVPN, IPSec) because:
//   - REDIRECT only works reliably for veth-based protocols, not xfrm (IPSec)
//   - DNAT is protocol-agnostic and works identically for all VPN types
//   - Rules are inserted at the TOP of PREROUTING (-I) so they match before
//     any interface-based CoreDNS REDIRECT rules (port 5353) that would otherwise
//     bypass dnsmasq and prevent ipset population for domain routing
func (w *WebSocketAgent) ensureDNSInterceptionDNAT(subnet, dnsmasqIP string) {
	// Clean up any legacy rules (old REDIRECT to port 53, old ip rules)
	w.cleanupLegacyDNSInterceptionRules(subnet)
	// Regression cleanup: earlier builds DNAT'd to eth0's PUBLIC IP on leaf
	// agents; the open-resolver firewall DROPs :53 there, black-holing shielded
	// DNS. Drop any such stale rule so only the private-IP DNAT remains.
	w.removeStalePublicDNSDNAT(subnet, dnsmasqIP)

	dest := dnsmasqIP + ":53"
	for _, proto := range []string{"udp", "tcp"} {
		// IPv4 DNAT rule
		checkCmd := execCommand("iptables", "-t", "nat", "-C", "PREROUTING",
			"-s", subnet, "-p", proto, "--dport", "53",
			"-j", "DNAT", "--to-destination", dest)
		if checkCmd.Run() != nil {
			// Insert at TOP of PREROUTING chain so it matches before interface-based
			// CoreDNS REDIRECT rules (port 5353) that would bypass dnsmasq
			addCmd := execCommand("iptables", "-t", "nat", "-I", "PREROUTING", "1",
				"-s", subnet, "-p", proto, "--dport", "53",
				"-j", "DNAT", "--to-destination", dest)
			if output, err := addCmd.CombinedOutput(); err != nil {
				logger.Error("Failed to add DNS DNAT for %s/%s: %v (%s)",
					subnet, proto, err, strings.TrimSpace(string(output)))
			} else {
				logger.Info("Added DNS DNAT: %s %s/53 -> %s (dnsmasq)", subnet, proto, dest)
			}
		}

		// IPv6 DNAT rule — required for dual-stack VPN clients
		// Must use dnsmasq's IPv6 listen address (not IPv4)
		dnsmasqIPv6 := w.detectDnsmasqIPv6()
		if dnsmasqIPv6 != "" {
			dest6 := "[" + dnsmasqIPv6 + "]:53"
			checkCmd6 := execCommand("ip6tables", "-t", "nat", "-C", "PREROUTING",
				"-p", proto, "--dport", "53",
				"-j", "DNAT", "--to-destination", dest6)
			if checkCmd6.Run() != nil {
				addCmd6 := execCommand("ip6tables", "-t", "nat", "-I", "PREROUTING", "1",
					"-p", proto, "--dport", "53",
					"-j", "DNAT", "--to-destination", dest6)
				if _, err := addCmd6.CombinedOutput(); err != nil {
					logger.Debug("IPv6 DNS DNAT skipped: %v", err)
				} else {
					logger.Info("Added IPv6 DNS DNAT: %s/53 -> %s (dnsmasq)", proto, dest6)
				}
			}
		}
	}
}

// detectDnsmasqIPv6 finds the IPv6 address dnsmasq is listening on
func (w *WebSocketAgent) detectDnsmasqIPv6() string {
	// Check for global IPv6 on the management interface (eth1 or eth0)
	cmd := execCommand("ip", "-6", "-o", "addr", "show", "scope", "global")
	output, err := cmd.Output()
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		ifName := strings.TrimRight(fields[1], ":")
		// Skip VPN interfaces -- only management/public interfaces
		if strings.HasPrefix(ifName, "wg") || strings.HasPrefix(ifName, "tun") || strings.HasPrefix(ifName, "v0-") || strings.HasPrefix(ifName, "v1-") {
			continue
		}
		addr := strings.Split(fields[3], "/")[0]
		if addr != "" {
			return addr
		}
	}
	return ""
}

// ensureVPNSubnetRoutesInTable100 adds routes for all VPN interface subnets to
// routing table 100. This table is used by source-based policy routing for the
// server's local IP (e.g., dnsmasq at 10.100.10.150). Without these routes, DNS
// responses from dnsmasq to VPN clients are routed via the default gateway (eth0)
// instead of the correct tunnel interface (tun0/tun1/wg0/etc.), causing DNS to
// fail for VPN clients.
//
// WireGuard overlay_clients interfaces add their routes via PostUp commands in
// the interface config generator. But OpenVPN (tun*) and other interfaces do not
// have this mechanism, so this function ensures all VPN subnets are covered.
func (w *WebSocketAgent) ensureVPNSubnetRoutesInTable100() {
	// Phase 1: Add routes for interface-based VPNs (WireGuard wg*, OpenVPN tun*)
	addrCmd := execCommand("ip", "-4", "-o", "addr", "show")
	output, err := addrCmd.Output()
	if err != nil {
		logger.Warning("Failed to list interfaces for table 100 route setup: %v", err)
		return
	}

	coveredSubnets := make(map[string]bool)

	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		ifName := strings.TrimRight(fields[1], ":")

		// Only process VPN tunnel interfaces (wg*, tun*) - skip physical, loopback, veth
		if !strings.HasPrefix(ifName, "wg") && !strings.HasPrefix(ifName, "tun") {
			continue
		}

		cidr := fields[3]
		parts := strings.Split(cidr, "/")
		if len(parts) != 2 {
			continue
		}

		subnet := w.ipToSubnet(parts[0], parts[1])
		if subnet == "" {
			continue
		}

		coveredSubnets[subnet] = true

		// Check if route already exists in table 100
		checkCmd := execCommand("ip", "route", "show", "table", "100", subnet)
		if checkOutput, err := checkCmd.Output(); err == nil && strings.TrimSpace(string(checkOutput)) != "" {
			continue // route already exists
		}

		// Add route to table 100
		addCmd := execCommand("ip", "route", "add", subnet, "dev", ifName, "scope", "link", "table", "100")
		if addOutput, err := addCmd.CombinedOutput(); err != nil {
			// RTNETLINK "File exists" means route already exists - not an error
			if !strings.Contains(string(addOutput), "File exists") {
				logger.Warning("Failed to add table 100 route for %s dev %s: %v (%s)",
					subnet, ifName, err, strings.TrimSpace(string(addOutput)))
			}
		} else {
			logger.Info("Added table 100 route: %s dev %s (DNS response routing fix)", subnet, ifName)
		}
	}

	// Phase 1b: Same for IPv6 VPN subnets
	addr6Cmd := execCommand("ip", "-6", "-o", "addr", "show", "scope", "global")
	if output6, err := addr6Cmd.Output(); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(output6)), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			ifName := strings.TrimRight(fields[1], ":")
			if !strings.HasPrefix(ifName, "wg") && !strings.HasPrefix(ifName, "tun") {
				continue
			}
			cidr := fields[3]
			if strings.HasPrefix(cidr, "fe80:") {
				continue
			}
			_, ipNet, err := net.ParseCIDR(cidr)
			if err != nil {
				continue
			}
			subnet := ipNet.String()
			checkCmd := execCommand("ip", "-6", "route", "show", "table", "100", subnet)
			if checkOutput, err := checkCmd.Output(); err == nil && strings.TrimSpace(string(checkOutput)) != "" {
				continue
			}
			addCmd := execCommand("ip", "-6", "route", "add", subnet, "dev", ifName, "table", "100")
			if addOutput, err := addCmd.CombinedOutput(); err != nil {
				if !strings.Contains(string(addOutput), "File exists") {
					logger.Warning("Failed to add IPv6 table 100 route for %s dev %s: %v (%s)",
						subnet, ifName, err, strings.TrimSpace(string(addOutput)))
				}
			} else {
				logger.Info("Added IPv6 table 100 route: %s dev %s", subnet, ifName)
			}
		}
	}

	// Phase 1c: mirror the REMOTE side of each point-to-point s2s transit link (a
	// /30 or /31 connected address, e.g. wg_FSN_*) into table 100. These links
	// carry OTHER agents' VPN/shield client subnets (e.g. 10.104.113.0/24 via
	// wg_DC1_DC2_ARM). The gateway-host dnsmasq must be able to REPLY to those
	// clients, and its replies are policy-routed through table 100 (rule
	// `from <dns-ip> lookup 100`); without a route there the reply falls to the LAN
	// default and the client gets no DNS -- the "wgShieldUS works but the next
	// agent doesn't" symptom. Targeting by the /30|/31 point-to-point prefix
	// EXCLUDES the /24 client/router interfaces (wgRouter*, wgShield*, ...), so
	// external-router LANs are NOT pulled in (that was the regression that broke
	// a remote site-to-site).
	p2pLinks := make(map[string]bool)
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		ifName := strings.TrimRight(fields[1], ":")
		if !strings.HasPrefix(ifName, "wg") && !strings.HasPrefix(ifName, "tun") {
			continue
		}
		if p := strings.SplitN(fields[3], "/", 2); len(p) == 2 && (p[1] == "30" || p[1] == "31") {
			p2pLinks[ifName] = true
		}
	}
	for ifName := range p2pLinks {
		routesOut, err := execCommand("ip", "route", "show", "table", "main", "dev", ifName).Output()
		if err != nil {
			continue
		}
		for _, rl := range strings.Split(strings.TrimSpace(string(routesOut)), "\n") {
			f := strings.Fields(strings.TrimSpace(rl))
			if len(f) == 0 || f[0] == "default" || strings.Contains(rl, "169.254.") {
				continue
			}
			dest := f[0]
			if chk, _ := execCommand("ip", "route", "show", "table", "100", dest).Output(); strings.TrimSpace(string(chk)) != "" {
				continue // already present (e.g. the connected transit added by Phase 1)
			}
			if addOut, err := execCommand("ip", "route", "add", dest, "dev", ifName, "scope", "link", "table", "100").CombinedOutput(); err != nil {
				if !strings.Contains(string(addOut), "File exists") {
					logger.Debug("Phase1c: failed to add table 100 route %s dev %s: %v", dest, ifName, err)
				}
			} else {
				logger.Info("Added table 100 route: %s dev %s (s2s DNS reply routing)", dest, ifName)
			}
		}
	}

	// Phase 2: Add routes for IPSec pool subnets (xfrm-based, no physical interface).
	// IPSec uses xfrm policies for encapsulation - there's no tun/wg interface.
	// DNS responses routed via table 100 need to reach the xfrm OUT policy, which
	// lives on the IKE source interface (typically eth0). We determine this by
	// looking at the IKE SA's local address in the xfrm state.
	ipsecSubnets := w.detectIPSecPoolSubnets()
	if len(ipsecSubnets) == 0 {
		return
	}

	// Find the outgoing device for IPSec by checking xfrm state or defaulting to
	// the device that carries the server's public IP (IKE endpoint).
	ipsecDev := w.getIPSecOutDevice()
	if ipsecDev == "" {
		logger.Warning("Cannot determine IPSec out device for table 100 routes")
		return
	}

	for _, subnet := range ipsecSubnets {
		if coveredSubnets[subnet] {
			continue // already handled by interface-based phase
		}

		// Detect IPv4 vs IPv6 subnet to use correct ip command
		isV6 := strings.Contains(subnet, ":")
		ipCmd := "ip"
		ipFlag := []string{}
		if isV6 {
			ipFlag = []string{"-6"}
		}

		// Check if route already exists
		checkArgs := append([]string{}, ipFlag...)
		checkArgs = append(checkArgs, "route", "show", "table", "100", subnet)
		checkCmd := execCommand(ipCmd, checkArgs...)
		if checkOutput, err := checkCmd.Output(); err == nil && strings.TrimSpace(string(checkOutput)) != "" {
			continue
		}

		addArgs := append([]string{}, ipFlag...)
		addArgs = append(addArgs, "route", "add", subnet, "dev", ipsecDev, "table", "100")
		addCmd := execCommand(ipCmd, addArgs...)
		if addOutput, err := addCmd.CombinedOutput(); err != nil {
			if !strings.Contains(string(addOutput), "File exists") {
				logger.Warning("Failed to add table 100 route for IPSec %s dev %s: %v (%s)",
					subnet, ipsecDev, err, strings.TrimSpace(string(addOutput)))
			}
		} else {
			logger.Info("Added table 100 route: %s dev %s (IPSec DNS response routing fix)", subnet, ipsecDev)
		}
	}
}

// getIPSecOutDevice determines the network device used for IPSec IKE traffic.
// This is the device where xfrm OUT policies intercept packets destined for
// IPSec clients. Typically eth0 (the public-facing interface).
func (w *WebSocketAgent) getIPSecOutDevice() string {
	// Method 1: Check xfrm state for the local IKE address and find its device
	stateCmd := execCommand("ip", "xfrm", "state", "list")
	if output, err := stateCmd.Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "src ") {
				fields := strings.Fields(line)
				if len(fields) >= 2 {
					localIP := fields[1]
					// Find which device has this IP
					devCmd := execCommand("ip", "-o", "addr", "show", "to", localIP)
					if devOut, err := devCmd.Output(); err == nil {
						devFields := strings.Fields(strings.TrimSpace(string(devOut)))
						if len(devFields) >= 2 {
							return strings.TrimRight(devFields[1], ":")
						}
					}
				}
			}
		}
	}

	// Method 2: Fallback - find the device with the default route
	routeCmd := execCommand("ip", "route", "get", "8.8.8.8")
	if output, err := routeCmd.Output(); err == nil {
		for _, field := range strings.Fields(string(output)) {
			if field == "dev" {
				continue
			}
			// The field after "dev" is the device name
			parts := strings.Fields(string(output))
			for i, p := range parts {
				if p == "dev" && i+1 < len(parts) {
					return parts[i+1]
				}
			}
		}
	}

	return ""
}

// ensureDNSFirewallProtection blocks external DNS queries to dnsmasq on port 53
// via iptables INPUT chain rules.
//
// IMPORTANT: We cannot use dnsmasq except-interface for the public interface because
// IPSec xfrm-decapsulated packets arrive on the public interface (e.g. eth0). dnsmasq
// silently drops queries from excluded interfaces, breaking DNS for all IPSec clients.
// iptables INPUT is the only safe protection layer.
//
// Rules:
//   - ACCEPT port 53 from 127.0.0.0/8 (localhost/dnsmasq internal)
//   - ACCEPT port 53 from 10.0.0.0/8 (all VPN client subnets)
//   - DROP port 53 from everything else (block external abuse)
func (w *WebSocketAgent) ensureDNSFirewallProtection() {
	// Ensure EVERY rule individually via the per-rule -C checks below. Do NOT early-return
	// when one rule (e.g. the UDP DROP) already exists: an agent left in a PARTIAL state --
	// UDP DROP present but the TCP DROP missing -- would otherwise keep TCP/53 reachable on
	// the public IP forever (the exact gap found on a production agent). Each add is guarded
	// by -C, so re-running every reconnect is cheap and adds only what is missing.
	logger.Debug("Ensuring DNS firewall iptables rules (block external DNS on :53 and the CoreDNS port, IPv4+IPv6)")

	// dnsmasq on :53: IPv6 from localhost, the ULA VPN range and link-local.
	// All IPv6 DNS is DNAT'd to dnsmasq (ensureDNSInterceptionDNAT), including
	// queries from overlay namespaces, which come from the veth's link-local
	// address; without fe80::/10 they were dropped. Link-local sources are
	// on-link only, so this opens nothing to the internet.
	ensureDNSPortFirewall("53", []string{"fd00::/8", "::1/128", "fe80::/10"})

	// CoreDNS forwards everything to dnsmasq, so on a public IP it is an open
	// resolver too (found 2026-12-19: three sites answered recursive queries
	// from the internet on :5353 with bind mode "all"). Overlay namespaces
	// reach it through the PREROUTING REDIRECT from their veth: IPv4 from
	// 10.200/10.201, IPv6 from link-local or provider ULA (fc00::/7), so the
	// IPv6 allow list is wider than for :53.
	if port := currentCoreDNSPort(); port != 53 {
		ensureDNSPortFirewall(strconv.Itoa(port), []string{"fc00::/7", "fe80::/10", "::1/128"})
	}

	logger.Info("DNS firewall protection active - external DNS queries blocked")
}

// ensureDNSPortFirewall makes INPUT accept DNS on port only from 127.0.0.0/8
// and 10.0.0.0/8 (IPv4) and from the given IPv6 sources, and drop the rest.
// Rules are inserted at the top in reverse order, so the result is the
// ACCEPTs followed by the DROP.
func ensureDNSPortFirewall(port string, ipv6Allow []string) {
	type rule struct {
		proto  string
		source string
		action string
	}
	build := func(allow []string) []rule {
		rules := []rule{{"tcp", "", "DROP"}, {"udp", "", "DROP"}}
		for _, src := range allow {
			rules = append(rules, rule{"tcp", src, "ACCEPT"}, rule{"udp", src, "ACCEPT"})
		}
		return rules
	}
	apply := func(ipt string, rules []rule, logFailures bool) {
		for _, r := range rules {
			args := []string{ipt, "-I", "INPUT", "-p", r.proto, "--dport", port}
			if r.source != "" {
				args = append(args, "-s", r.source)
			}
			args = append(args, "-j", r.action)
			checkArgs := make([]string, len(args))
			copy(checkArgs, args)
			checkArgs[1] = "-C"
			// #nosec G204 -- fixed rule spec; port is numeric
			if execCommand(checkArgs[0], checkArgs[1:]...).Run() == nil {
				continue
			}
			// #nosec G204 -- fixed rule spec; port is numeric
			output, err := execCommand(args[0], args[1:]...).CombinedOutput()
			if err != nil && logFailures {
				logger.Warning("Failed to add DNS firewall rule %v: %v (%s)", args, err, strings.TrimSpace(string(output)))
			}
		}
	}
	// IPv6 errors are ignored (IPv6 may not be configured).
	apply("ip6tables", build(ipv6Allow), false)
	apply("iptables", build([]string{"10.0.0.0/8", "127.0.0.0/8"}), true)
}

// ensureDNSResolverDiscoveryBlocked prevents iOS/macOS Encrypted DNS Auto-Upgrade.
//
// iOS queries _dns.resolver.arpa SVCB (RFC 9462) to discover if the DNS server
// supports DoH/DoQ. If the upstream DNS (e.g. AdGuard) advertises DoH/DoQ via
// SVCB records, iOS switches ALL DNS to that upstream directly, bypassing VPN DNS.
// Internal domains then get NXDOMAIN because the upstream doesn't know them.
//
// Fix: dnsmasq returns NXDOMAIN for _dns.resolver.arpa instead of forwarding
// to upstream, preventing iOS from auto-upgrading to encrypted DNS.
func (w *WebSocketAgent) ensureDNSResolverDiscoveryBlocked() {
	confPath := "/etc/dnsmasq.d/01-block-resolver-arpa.conf"
	content := `# Block DNS resolver discovery (RFC 9462) - auto-generated by Privycs Agent
# Prevents iOS/macOS from auto-upgrading to DoH/DoQ on upstream DNS,
# which bypasses VPN DNS and breaks internal domain resolution.
local=/_dns.resolver.arpa/
`

	currentContent, err := os.ReadFile(confPath)
	if err == nil && string(currentContent) == content {
		logger.Debug("dnsmasq resolver discovery block already in place")
		return
	}

	if err := writeFileWithSudo(confPath, []byte(content), 0644); err != nil {
		logger.Warning("Failed to write resolver discovery block: %v", err)
		return
	}

	logger.Info("Blocked _dns.resolver.arpa (preventing iOS encrypted DNS auto-upgrade)")

	if output, err := dnsmasqService("restart"); err != nil {
		logger.Warning("Failed to restart dnsmasq after resolver block: %v (%s)", err, strings.TrimSpace(string(output)))
	}
}

// ensureDnsmasqFDLimit creates a systemd override for dnsmasq to increase the file descriptor limit.
// With bind-dynamic and many overlay namespaces (124+ VETH interfaces), dnsmasq opens 294+ sockets.
// The default LimitNOFILE=1024 causes DNS query failures under load when FDs are exhausted.
// This is idempotent -- only writes the override if it doesn't already exist or has wrong value.
func ensureDnsmasqFDLimit() {
	overrideDir := "/etc/systemd/system/dnsmasq.service.d"
	overridePath := overrideDir + "/fd-limit.conf"
	desiredContent := "[Service]\nLimitNOFILE=65535\n"

	// Check if override already exists with correct content
	existing, err := readFileWithSudo(overridePath)
	if err == nil && strings.TrimSpace(string(existing)) == strings.TrimSpace(desiredContent) {
		return // Already configured
	}

	logger.Info("Setting dnsmasq LimitNOFILE=65535 (preventing FD exhaustion with many VETH interfaces)")

	// Create override directory
	_ = mkdirWithSudo(overrideDir, 0755)

	// Write override file
	if err := writeFileWithSudo(overridePath, []byte(desiredContent), 0644); err != nil {
		logger.Warning("Failed to write dnsmasq FD limit override: %v", err)
		return
	}

	// Reload systemd and restart dnsmasq
	cmd := execCommand("systemctl", "daemon-reload")
	if output, err := cmd.CombinedOutput(); err != nil {
		logger.Warning("Failed to reload systemd after dnsmasq override: %v (%s)", err, strings.TrimSpace(string(output)))
		return
	}

	if output, err := dnsmasqService("restart"); err != nil {
		logger.Warning("Failed to restart dnsmasq after FD limit change: %v (%s)", err, strings.TrimSpace(string(output)))
	} else {
		logger.Info("dnsmasq restarted with LimitNOFILE=65535")
	}
}

// cleanupLegacyDNSInterceptionRules removes old DNS interception rules from previous approaches:
//   - Old REDIRECT rules (subnet-based, port 53) from the WG/OVPN approach
//   - Old ip rules (from <subnet> ipproto <proto> dport 53 lookup dns_intercept)
//     from the IPSec approach that used "local default dev lo" routing
func (w *WebSocketAgent) cleanupLegacyDNSInterceptionRules(subnet string) {
	// Remove old subnet-based REDIRECT to port 53
	for _, proto := range []string{"udp", "tcp"} {
		for attempts := 0; attempts < 5; attempts++ {
			checkCmd := execCommand("iptables", "-t", "nat", "-C", "PREROUTING",
				"-s", subnet, "-p", proto, "--dport", "53",
				"-j", "REDIRECT", "--to-port", "53")
			if checkCmd.Run() != nil {
				break
			}
			delCmd := execCommand("iptables", "-t", "nat", "-D", "PREROUTING",
				"-s", subnet, "-p", proto, "--dport", "53",
				"-j", "REDIRECT", "--to-port", "53")
			if out, err := delCmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to remove legacy DNS REDIRECT for %s/%s: %v (%s)",
					subnet, proto, err, strings.TrimSpace(string(out)))
				break
			}
			logger.Info("Removed legacy DNS REDIRECT: %s %s/53", subnet, proto)
		}
	}

	// Remove old ip-rule based DNS interception (IPSec legacy)
	tableStr := strconv.Itoa(dnsInterceptTable)
	for _, proto := range []string{"udp", "tcp"} {
		for attempts := 0; attempts < 5; attempts++ {
			checkCmd := execCommand("ip", "rule", "show", "from", subnet, "ipproto", proto, "dport", "53")
			output, _ := checkCmd.Output()
			if !strings.Contains(string(output), dnsInterceptTableName) && !strings.Contains(string(output), tableStr) {
				break
			}
			delCmd := execCommand("ip", "rule", "del",
				"from", subnet,
				"ipproto", proto,
				"dport", "53",
				"lookup", tableStr)
			if out, err := delCmd.CombinedOutput(); err != nil {
				logger.Warning("Failed to remove legacy DNS ip rule for %s/%s: %v (%s)",
					subnet, proto, err, strings.TrimSpace(string(out)))
				break
			}
			logger.Info("Removed legacy DNS ip rule: from %s ipproto %s dport 53 lookup %s",
				subnet, proto, dnsInterceptTableName)
		}
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// getLocalDNSTargetIP returns a local IP where dnsmasq can receive DNS queries
// getLocalDNSTargetIP returns the local IP the per-subnet DNS DNAT points at
// (the dnsmasq listener). It MUST be a PRIVATE (RFC1918) address: the
// open-resolver firewall DROPs :53 on the agent's public IP, and a reply sourced
// from a public IP does not route back to a shielded client — so a public target
// silently black-holes DNS for shielded clients. The gateway host has an internal
// IP on its management NIC (e.g. eth1 = 10.100.10.150); a LEAF agent only has a
// public eth0, so we must scan its VPN/overlay interfaces for a private IP and
// NEVER fall back to the public one. (Regression: the old code returned the first
// IP on eth1/ens1/enp1s0/eth0 — on leaf agents that is eth0's public IP, which
// the firewall drops, breaking shielded-client DNS.)
func (w *WebSocketAgent) getLocalDNSTargetIP() string {
	// Prefer the conventional management interfaces (stable, internal).
	for _, iface := range []string{"eth1", "ens1", "enp1s0", "eth0"} {
		if ip := w.firstPrivateInetOnIface(iface); ip != "" {
			return ip
		}
	}
	// Leaf agents (public eth0 only): pick the first private IPv4 on ANY
	// interface — the VPN/overlay interfaces carry RFC1918 addresses.
	out, err := execCommand("ip", "-4", "-o", "addr", "show").Output()
	if err == nil {
		for _, line := range strings.Split(string(out), "\n") {
			fields := strings.Fields(line)
			for i, f := range fields {
				if f == "inet" && i+1 < len(fields) {
					ip := strings.Split(fields[i+1], "/")[0]
					if isPrivateIP(ip) {
						return ip
					}
				}
			}
		}
	}
	return ""
}

// firstPrivateInetOnIface returns the first RFC1918 IPv4 on iface (or "").
// Public addresses are skipped so the DNS DNAT never targets the public IP.
func (w *WebSocketAgent) firstPrivateInetOnIface(iface string) string {
	out, err := execCommand("ip", "-4", "-o", "addr", "show", iface).Output()
	if err != nil || len(out) == 0 {
		return ""
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	for i, f := range fields {
		if f == "inet" && i+1 < len(fields) {
			ip := strings.Split(fields[i+1], "/")[0]
			if isPrivateIP(ip) {
				return ip
			}
		}
	}
	return ""
}

// removeStalePublicDNSDNAT deletes any leftover per-subnet DNS DNAT pointing at
// the agent's PUBLIC eth0 IP — a regression target the open-resolver firewall
// DROPs on :53, which silently black-holed shielded-client DNS. keepDest is the
// current (correct, private) destination and is never touched.
func (w *WebSocketAgent) removeStalePublicDNSDNAT(subnet, keepDest string) {
	out, err := execCommand("ip", "-4", "-o", "addr", "show", "eth0").Output()
	if err != nil {
		return
	}
	fields := strings.Fields(strings.TrimSpace(string(out)))
	for i, f := range fields {
		if f != "inet" || i+1 >= len(fields) {
			continue
		}
		pub := strings.Split(fields[i+1], "/")[0]
		if pub == "" || isPrivateIP(pub) || pub == keepDest {
			return
		}
		for _, proto := range []string{"udp", "tcp"} {
			for k := 0; k < 5; k++ {
				if execCommand("iptables", "-t", "nat", "-D", "PREROUTING",
					"-s", subnet, "-p", proto, "--dport", "53",
					"-j", "DNAT", "--to-destination", pub+":53").Run() != nil {
					break
				}
				logger.Info("Removed stale public-IP DNS DNAT: %s %s/53 -> %s:53", subnet, proto, pub)
			}
		}
		return
	}
}

// discoverInternalDNSServers finds internal DNS servers for dnsmasq forwarding
func (w *WebSocketAgent) discoverInternalDNSServers() []string {
	var servers []string
	seen := make(map[string]bool)

	ssCmd := execCommand("ss", "-tulnp", "sport", "=", ":53")
	if output, err := ssCmd.Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			for _, f := range fields {
				if strings.HasSuffix(f, ":53") || strings.HasSuffix(f, ":5353") {
					ip := f[:strings.LastIndex(f, ":")]
					if strings.HasPrefix(ip, "10.") || strings.HasPrefix(ip, "172.") || strings.HasPrefix(ip, "192.168.") {
						if !seen[ip] {
							seen[ip] = true
							servers = append(servers, ip)
						}
					}
				}
			}
		}
	}

	if len(servers) > 0 {
		return servers
	}

	readCmd := execCommand("cat", "/etc/resolv.conf")
	if output, err := readCmd.Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "nameserver ") {
				ns := strings.TrimSpace(strings.TrimPrefix(line, "nameserver "))
				if ns == "127.0.0.1" || ns == "::1" {
					continue
				}
				if strings.HasPrefix(ns, "10.") || strings.HasPrefix(ns, "172.") || strings.HasPrefix(ns, "192.168.") {
					if !seen[ns] {
						seen[ns] = true
						servers = append(servers, ns)
					}
				}
			}
		}
	}

	return servers
}

// detectIPSecPoolSubnets returns IPSec pool subnets (both IPv4 and IPv6).
// Parses swanctl --list-pools output to find all pool base addresses and
// derives the subnet CIDR from the pool size.
func (w *WebSocketAgent) detectIPSecPoolSubnets() []string {
	var subnets []string
	poolCmd := execCommand("swanctl", "--list-pools")
	if output, err := poolCmd.Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			candidate := fields[1]
			ip := net.ParseIP(candidate)
			if ip == nil {
				continue
			}

			// Parse pool size from "0 / 0 / 253" format
			poolSize := 0
			for i := len(fields) - 1; i >= 0; i-- {
				if n, pErr := fmt.Sscanf(fields[i], "%d", &poolSize); n == 1 && pErr == nil && poolSize > 0 {
					break
				}
			}

			if ip.To4() != nil {
				// IPv4
				prefix := 24
				switch {
				case poolSize > 0 && poolSize <= 14:
					prefix = 28
				case poolSize <= 30:
					prefix = 27
				case poolSize <= 62:
					prefix = 26
				}
				masked := ip.Mask(net.CIDRMask(prefix, 32))
				subnets = append(subnets, fmt.Sprintf("%s/%d", masked.String(), prefix))
			} else {
				// IPv6 - determine prefix from pool size
				prefix := 112
				if poolSize > 65534 {
					prefix = 64
				}
				masked := ip.Mask(net.CIDRMask(prefix, 128))
				subnets = append(subnets, fmt.Sprintf("%s/%d", masked.String(), prefix))
			}
		}
	}
	return subnets
}

// ensureIPSecPoolDNSConfig updates strongSwan pool DNS to point to local dnsmasq
func (w *WebSocketAgent) ensureIPSecPoolDNSConfig(serverIP string) {
	findCmd := execCommand("grep", "-rl", "dns =", "/etc/swanctl/conf.d/")
	output, err := findCmd.Output()
	if err != nil {
		return
	}

	files := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, confFile := range files {
		confFile = strings.TrimSpace(confFile)
		if confFile == "" {
			continue
		}

		readCmd := execCommand("cat", confFile)
		content, err := readCmd.Output()
		if err != nil {
			continue
		}

		configStr := string(content)
		if strings.Contains(configStr, "dns = "+serverIP) {
			continue
		}

		var updated strings.Builder
		modified := false
		for _, line := range strings.Split(configStr, "\n") {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "dns = ") && !strings.Contains(trimmed, serverIP) {
				existingDNS := strings.TrimPrefix(trimmed, "dns = ")
				indent := line[:len(line)-len(strings.TrimLeft(line, " \t"))]
				updated.WriteString(fmt.Sprintf("%sdns = %s, %s\n", indent, serverIP, existingDNS))
				modified = true
			} else {
				updated.WriteString(line + "\n")
			}
		}

		if !modified {
			continue
		}

		newContent := strings.TrimRight(updated.String(), "\n") + "\n"
		if err := writeFileWithSudo(confFile, []byte(newContent), 0644); err != nil {
			logger.Error("Failed to update IPSec pool DNS in %s: %v", confFile, err)
			continue
		}

		logger.Info("Updated IPSec pool DNS in %s: added %s as primary DNS", confFile, serverIP)

		reloadCmd := execCommand("swanctl", "--load-pools")
		if out, err := reloadCmd.CombinedOutput(); err != nil {
			logger.Warning("swanctl --load-pools failed: %v (%s)", err, strings.TrimSpace(string(out)))
		}
	}
}

// detectVPNSubnets discovers active VPN subnets from network interfaces and IPSec pools
func (w *WebSocketAgent) detectVPNSubnets() []string {
	seen := make(map[string]bool)
	var subnets []string

	addrCmd := execCommand("ip", "-4", "-o", "addr", "show")
	if output, err := addrCmd.Output(); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			ifName := strings.TrimRight(fields[1], ":")
			if !strings.HasPrefix(ifName, "wg") && !strings.HasPrefix(ifName, "tun") {
				continue
			}

			cidr := fields[3]
			parts := strings.Split(cidr, "/")
			if len(parts) != 2 {
				continue
			}

			subnet := w.ipToSubnet(parts[0], parts[1])
			if subnet != "" && !seen[subnet] {
				seen[subnet] = true
				subnets = append(subnets, subnet)
			}
		}
	}

	poolCmd := execCommand("swanctl", "--list-pools")
	if output, err := poolCmd.Output(); err == nil {
		for _, line := range strings.Split(string(output), "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			fields := strings.Fields(line)
			if len(fields) < 2 {
				continue
			}
			candidate := fields[1]
			if strings.Count(candidate, ".") == 3 && !strings.Contains(candidate, ":") {
				octets := strings.Split(candidate, ".")
				if len(octets) == 4 {
					subnet := fmt.Sprintf("%s.%s.%s.0/24", octets[0], octets[1], octets[2])
					if !seen[subnet] {
						seen[subnet] = true
						subnets = append(subnets, subnet)
					}
				}
			}
		}
	}

	logger.Info("Detected %d VPN subnets for DNS interception: %v", len(subnets), subnets)
	return subnets
}

// ipToSubnet converts an interface IP and prefix length to network CIDR
func (w *WebSocketAgent) ipToSubnet(ip, prefixLen string) string {
	octets := strings.Split(ip, ".")
	if len(octets) != 4 {
		return ""
	}

	prefix, err := strconv.Atoi(prefixLen)
	if err != nil || prefix < 8 || prefix > 32 {
		return ""
	}

	// A /32 interface address denotes a host route (e.g. a WG interface owning a
	// single IP from a larger VPN pool); widen it to the surrounding /24 so the
	// pool is covered in table 100 (historical, intentional behaviour).
	if prefix == 32 {
		return fmt.Sprintf("%s.%s.%s.0/24", octets[0], octets[1], octets[2])
	}

	// For every other prefix, compute the REAL network address by masking. The
	// previous code zeroed whole octets by /8,/16,/24 boundaries, which produced
	// the WRONG network for any non-octet-aligned prefix -- critically the /31
	// site-to-site transits: 10.100.255.4/31 collapsed to 10.100.255.0/31, which
	// collides with another link's real .0/31 so the table-100 return route was
	// silently skipped. That is why "every new agent" past the first could not
	// reach the gateway DNS IP (10.100.10.150). Proper masking fixes all prefixes.
	_, ipNet, err := net.ParseCIDR(fmt.Sprintf("%s/%d", ip, prefix))
	if err != nil {
		return ""
	}
	return ipNet.String()
}

// sendDomainRoutingAck sends acknowledgment back to gateway
func (w *WebSocketAgent) sendDomainRoutingAck(success bool, errMsg string, results []map[string]interface{}) {
	data := map[string]interface{}{
		"success": success,
	}
	if errMsg != "" {
		data["error"] = errMsg
	}
	if results != nil {
		data["results"] = results
	}

	msg := GatewayMessage{
		Type:      "domain_routing_ack",
		Timestamp: time.Now(),
		Data:      data,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send domain routing ack: %v", err)
	}
}

// ============================================================================
// DOMAIN ROUTING TEST HANDLER
// ============================================================================
//
// Runs live system checks to verify that a domain routing group is actually
// working on the kernel level: routing table present, ip rules installed,
// DNS resolves, exit gateway reachable, dnsmasq ipset populated.

// handleDomainRoutingTest runs diagnostic checks for a domain routing group.
// Sends incremental progress messages after each check completes so the
// frontend can display results in real-time, then a final summary response.
func (w *WebSocketAgent) handleDomainRoutingTest(msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	groupIDFloat, _ := msg.Data["group_id"].(float64)
	groupID := int(groupIDFloat)

	logger.Info("Domain routing test requested for group %d (request_id: %s)", groupID, requestID)

	table := domainRoutingTableBase + groupID
	tableName := fmt.Sprintf("domain_route_%d", groupID)

	// Collect sample domains and CIDRs from the request
	var sampleDomains []string
	if domainsRaw, ok := msg.Data["domains"].([]interface{}); ok {
		for _, d := range domainsRaw {
			if s, ok := d.(string); ok {
				sampleDomains = append(sampleDomains, s)
			}
		}
	}
	var sampleCIDRs []string
	if cidrsRaw, ok := msg.Data["cidrs"].([]interface{}); ok {
		for _, c := range cidrsRaw {
			if s, ok := c.(string); ok {
				sampleCIDRs = append(sampleCIDRs, s)
			}
		}
	}

	// Build the plan of all checks that will be executed
	plan := []map[string]interface{}{}
	plan = append(plan, map[string]interface{}{"label": fmt.Sprintf("Routing table %d (%s)", table, tableName)})

	sampleCount := 3
	if len(sampleCIDRs) < sampleCount {
		sampleCount = len(sampleCIDRs)
	}
	for i := 0; i < sampleCount; i++ {
		plan = append(plan, map[string]interface{}{"label": fmt.Sprintf("IP rule for %s -> %s", sampleCIDRs[i], tableName)})
	}

	dnsCount := 3
	if len(sampleDomains) < dnsCount {
		dnsCount = len(sampleDomains)
	}
	for i := 0; i < dnsCount; i++ {
		plan = append(plan, map[string]interface{}{"label": fmt.Sprintf("DNS resolve %s", sampleDomains[i])})
	}

	plan = append(plan, map[string]interface{}{"label": fmt.Sprintf("Exit gateway reachable via table %d", table)})
	plan = append(plan, map[string]interface{}{"label": fmt.Sprintf("dnsmasq ipset domain_route_%d", groupID)})
	plan = append(plan, map[string]interface{}{"label": "Traceroute verification"})

	// Send plan to frontend so it can render all checks upfront
	planMsg := GatewayMessage{
		Type:      "domain_routing_test_plan",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"request_id": requestID,
			"group_id":   groupID,
			"checks":     plan,
		},
	}
	if err := w.sendMessage(planMsg); err != nil {
		logger.Error("Failed to send test plan: %v", err)
	}

	// Helper: run a check and immediately send progress to gateway
	checks := make([]map[string]interface{}, 0, 10)
	checkIndex := 0
	emitCheck := func(result map[string]interface{}) {
		checks = append(checks, result)
		progress := GatewayMessage{
			Type:      "domain_routing_test_progress",
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"request_id": requestID,
				"group_id":   groupID,
				"index":      checkIndex,
				"check":      result,
			},
		}
		if err := w.sendMessage(progress); err != nil {
			logger.Error("Failed to send test progress: %v", err)
		}
		checkIndex++
	}

	// Check 1: Routing table exists
	emitCheck(w.testRoutingTableExists(table, tableName))

	// Check 2: IP rules exist
	for i := 0; i < sampleCount; i++ {
		emitCheck(w.testIPRuleExists(sampleCIDRs[i], tableName))
	}

	// Check 3: DNS resolution
	var resolvedIP string
	for i := 0; i < dnsCount; i++ {
		dnsResult := w.testDNSResolution(sampleDomains[i])
		emitCheck(dnsResult)
		if resolvedIP == "" {
			if ip, ok := dnsResult["resolved_ip"].(string); ok && ip != "" {
				resolvedIP = ip
			}
		}
	}

	// Check 4: Exit gateway reachable
	emitCheck(w.testExitReachable(table))

	// Check 5: dnsmasq ipset populated
	emitCheck(w.testDnsmasqIpset(groupID))

	// Check 6: Traceroute verification
	if resolvedIP != "" {
		emitCheck(w.testTraceroute(resolvedIP, table))
	}

	// Determine overall success (warnings don't count as failures)
	allPassed := true
	for _, c := range checks {
		status, _ := c["status"].(string)
		if status == "warning" {
			continue
		}
		if passed, ok := c["passed"].(bool); ok && !passed {
			allPassed = false
			break
		}
	}

	logger.Info("Domain routing test for group %d: %d checks, all_passed=%v", groupID, len(checks), allPassed)

	// Final summary response (routed via pendingCommands to the HTTP handler)
	response := GatewayMessage{
		Type:      "domain_routing_test_response",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"request_id": requestID,
			"success":    true,
			"group_id":   groupID,
			"checks":     checks,
			"all_passed": allPassed,
		},
	}

	if err := w.sendMessage(response); err != nil {
		logger.Error("Failed to send domain routing test response: %v", err)
	}
}

// testRoutingTableExists checks if the routing table has entries
func (w *WebSocketAgent) testRoutingTableExists(table int, tableName string) map[string]interface{} {
	result := map[string]interface{}{
		"name":  "routing_table",
		"label": fmt.Sprintf("Routing table %d (%s)", table, tableName),
	}

	cmd := execCommand("ip", "route", "show", "table", strconv.Itoa(table))
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		result["passed"] = false
		result["detail"] = "Routing table is empty or does not exist"
		return result
	}

	// Show first line as detail (usually the default route)
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	result["passed"] = true
	result["detail"] = lines[0]
	return result
}

// testIPRuleExists checks if an ip rule for a CIDR points to the correct table
func (w *WebSocketAgent) testIPRuleExists(cidr string, tableName string) map[string]interface{} {
	result := map[string]interface{}{
		"name":  "ip_rule",
		"label": fmt.Sprintf("IP rule for %s -> %s", cidr, tableName),
	}

	cmd := execCommand("ip", "rule", "list")
	out, err := cmd.Output()
	if err != nil {
		result["passed"] = false
		result["detail"] = fmt.Sprintf("Failed to list ip rules: %v", err)
		return result
	}

	// Look for a rule containing both the CIDR (or bare IP) and the table name
	// IP rules may store as bare IP (146.216.3.74) while CIDRs are /32
	bareIP := strings.TrimSuffix(cidr, "/32")
	for _, line := range strings.Split(string(out), "\n") {
		if (strings.Contains(line, cidr) || strings.Contains(line, bareIP)) && strings.Contains(line, tableName) {
			result["passed"] = true
			result["detail"] = "Rule found"
			return result
		}
	}

	result["passed"] = false
	result["detail"] = fmt.Sprintf("No ip rule found for %s -> %s", cidr, tableName)
	return result
}

// testDNSResolution resolves a domain and reports the IPs.
// CDN alias domains (e.g., aiv-cdn.net) that fail bare resolution are
// reported as warnings since dnsmasq catches them via wildcard matching.
func (w *WebSocketAgent) testDNSResolution(domain string) map[string]interface{} {
	result := map[string]interface{}{
		"name":  "dns_resolve",
		"label": fmt.Sprintf("DNS resolve %s", domain),
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Use local dnsmasq (127.0.0.1:53) for DNS resolution to match
	// the resolver that populates ipsets. Using system DNS may return
	// different CDN endpoints than dnsmasq, causing route mismatches.
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 5 * time.Second}
			return d.DialContext(ctx, "udp", "127.0.0.1:53")
		},
	}
	addrs, err := resolver.LookupHost(ctx, domain)
	if err != nil {
		// Bare domain failed - this is common for CDN aliases (aiv-cdn.net, nflxvideo.net)
		// that only resolve as subdomains. dnsmasq catches them via wildcard ipset matching.
		result["passed"] = true
		result["status"] = "warning"
		result["detail"] = "Bare domain not resolvable (OK - dnsmasq catches subdomains via wildcard)"
		return result
	}

	if len(addrs) == 0 {
		result["passed"] = true
		result["status"] = "warning"
		result["detail"] = "Resolved to 0 addresses (dnsmasq wildcard covers subdomains)"
		return result
	}

	// Find the first IPv4 address for traceroute
	var firstIPv4 string
	for _, addr := range addrs {
		if net.ParseIP(addr) != nil && !strings.Contains(addr, ":") {
			firstIPv4 = addr
			break
		}
	}
	if firstIPv4 != "" {
		result["resolved_ip"] = firstIPv4
	}

	// Show up to 4 IPs
	show := addrs
	if len(show) > 4 {
		show = show[:4]
	}
	result["passed"] = true
	result["detail"] = fmt.Sprintf("Resolved to %s", strings.Join(show, ", "))
	return result
}

// testExitReachable extracts the gateway from the routing table and pings it
func (w *WebSocketAgent) testExitReachable(table int) map[string]interface{} {
	result := map[string]interface{}{
		"name":  "exit_reachable",
		"label": fmt.Sprintf("Exit gateway reachable via table %d", table),
	}

	// Get default route from the table
	cmd := execCommand("ip", "route", "show", "table", strconv.Itoa(table))
	out, err := cmd.Output()
	if err != nil {
		result["passed"] = false
		result["detail"] = "Cannot read routing table"
		return result
	}

	// Parse "default via X.X.X.X" from the output
	var gateway string
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "default via ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				gateway = parts[2]
			}
			break
		}
	}

	if gateway == "" {
		result["passed"] = false
		result["detail"] = "No default gateway found in routing table"
		return result
	}

	// Ping the gateway (1 packet, 3 second timeout)
	pingCmd := execCommand("ping", "-c", "1", "-W", "3", gateway)
	if pingErr := pingCmd.Run(); pingErr != nil {
		result["passed"] = false
		result["detail"] = fmt.Sprintf("Gateway %s unreachable", gateway)
		return result
	}

	result["passed"] = true
	result["detail"] = fmt.Sprintf("Gateway %s reachable", gateway)
	return result
}

// testDnsmasqIpset checks if the dnsmasq ipset for a group has members
func (w *WebSocketAgent) testDnsmasqIpset(groupID int) map[string]interface{} {
	setName := fmt.Sprintf("dr-%d", groupID)
	result := map[string]interface{}{
		"name":  "dnsmasq_ipset",
		"label": fmt.Sprintf("dnsmasq ipset %s", setName),
	}

	cmd := execCommand("ipset", "list", setName)
	out, err := cmd.Output()
	if err != nil {
		result["passed"] = false
		result["detail"] = fmt.Sprintf("ipset %s not found or empty", setName)
		return result
	}

	// Count member lines (lines after "Members:" header)
	lines := strings.Split(string(out), "\n")
	memberCount := 0
	inMembers := false
	for _, line := range lines {
		if strings.HasPrefix(line, "Members:") {
			inMembers = true
			continue
		}
		if inMembers && strings.TrimSpace(line) != "" {
			memberCount++
		}
	}

	if memberCount == 0 {
		result["passed"] = false
		result["detail"] = fmt.Sprintf("ipset %s exists but has 0 members", setName)
		return result
	}

	result["passed"] = true
	result["detail"] = fmt.Sprintf("%d IPs in ipset", memberCount)
	return result
}

// testTraceroute runs a traceroute to a resolved IP and verifies
// the first hop matches the VPN exit gateway from the routing table.
func (w *WebSocketAgent) testTraceroute(targetIP string, table int) map[string]interface{} {
	result := map[string]interface{}{
		"name":  "traceroute",
		"label": fmt.Sprintf("Traceroute %s via table %d", targetIP, table),
	}

	// First, get the expected gateway from the routing table
	routeCmd := execCommand("ip", "route", "show", "table", strconv.Itoa(table))
	routeOut, err := routeCmd.Output()
	if err != nil {
		result["passed"] = false
		result["detail"] = "Cannot read routing table for gateway comparison"
		return result
	}

	var expectedGW string
	for _, line := range strings.Split(string(routeOut), "\n") {
		if strings.HasPrefix(line, "default via ") {
			parts := strings.Fields(line)
			if len(parts) >= 3 {
				expectedGW = parts[2]
			}
			break
		}
	}

	// Run traceroute: 3 hops max, 2 sec wait, numeric only
	trCmd := execCommand("traceroute", "-n", "-m", "3", "-w", "2", "-q", "1", targetIP)
	trOut, trErr := trCmd.Output()
	if trErr != nil {
		// traceroute may exit non-zero even with partial output, so check output first
		if len(trOut) == 0 {
			result["passed"] = false
			result["detail"] = fmt.Sprintf("Traceroute failed: %v", trErr)
			return result
		}
	}

	// Parse traceroute output - look for first hop IP
	// Format: " 1  10.200.32.98  0.456 ms"  or  " 1  * * *"
	lines := strings.Split(strings.TrimSpace(string(trOut)), "\n")
	var firstHop string
	var hops []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "traceroute") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			hop := fields[1]
			if hop != "*" {
				hops = append(hops, hop)
				if firstHop == "" {
					firstHop = hop
				}
			} else {
				hops = append(hops, "*")
			}
		}
	}

	if firstHop == "" {
		result["passed"] = false
		result["detail"] = "No hops responded"
		return result
	}

	// Build hop summary (e.g., "10.200.32.98 -> 185.1.2.3 -> 45.57.1.1")
	hopSummary := strings.Join(hops, " -> ")

	switch {
	case expectedGW != "" && firstHop == expectedGW:
		result["passed"] = true
		result["detail"] = fmt.Sprintf("First hop %s matches VPN gateway. Path: %s", firstHop, hopSummary)
	case expectedGW != "":
		result["passed"] = false
		result["detail"] = fmt.Sprintf("First hop %s does NOT match expected VPN gateway %s. Path: %s", firstHop, expectedGW, hopSummary)
	default:
		result["passed"] = true
		result["status"] = "warning"
		result["detail"] = fmt.Sprintf("Path: %s (no gateway to compare)", hopSummary)
	}

	return result
}
