package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// NETWORK ACCESS ENFORCEMENT (iptables FORWARD chain)
// ============================================================================
//
// Applies per-VPN-client network access rules received from the gateway.
// Uses a custom iptables chain PRIVYCS-ACCESS that is atomically rebuilt
// on every sync to ensure consistency.
//
// Chain design:
//   1. ESTABLISHED,RELATED -> ACCEPT (return traffic always works)
//   2. DNS to management IP -> ACCEPT (clients must resolve DNS)
//   3. Infrastructure peers (system user) -> unconditional ACCEPT
//   4. Per-client ACCEPT rules (from sync payload)
//   5. Per-client default DROP (only for clients with user assignment)
//   6. RETURN (unassigned peers pass through unrestricted)

const privycsAccessChain = "PRIVYCS-ACCESS"

// systemUserID owns the infrastructure peers: the site-to-site tunnels and the
// router peers. For those, the ROUTING is the access decision -- an s2s tunnel is
// deliberately configured to carry a remote LAN, and re-deciding that in the ACL
// produces nothing but silent holes: a subnet added to the tunnel's AllowedIPs but
// not to the grant list gets routed and then dropped, which presents as "the tunnel
// is up but half the LAN is unreachable". Peers owned by this user are therefore
// exempt from access control entirely (see buildAccessRuleLines).
//
// Until now this held only by accident: the gateway's sync query selects WireGuard
// peers whose allowed_ips contain a /32, and an s2s peer carries remote LAN CIDRs
// instead, so it was silently skipped and fell through to the chain's final RETURN.
// That breaks the moment such a peer gains a host address (e.g. the transit /32 out
// of 10.255.0.0/16): it would drop into the ACL and lose every subnet it was not
// explicitly granted. The exemption below makes the behaviour intentional and
// independent of the peer's address shape.
const systemUserID = "system"

// NetworkAccessSyncPayload represents the sync message from gateway
type NetworkAccessSyncPayload struct {
	Rules []NetworkAccessRuleAgent `json:"rules"`
}

// NetworkAccessRuleAgent represents a per-client enforcement rule
type NetworkAccessRuleAgent struct {
	SourceIP        string                    `json:"source_ip"`
	SourceIPv6      string                    `json:"source_ipv6,omitempty"`
	Protocol        string                    `json:"protocol"`
	UserID          string                    `json:"user_id"`
	UserName        string                    `json:"user_name"`
	AllowedNetworks []NetworkAccessEntryAgent `json:"allowed_networks"`
}

// NetworkAccessEntryAgent represents an allowed network destination
type NetworkAccessEntryAgent struct {
	NetworkCIDR      string   `json:"network_cidr"`
	NetworkName      string   `json:"network_name"`
	AccessType       string   `json:"access_type"`
	AllowedProtocols []string `json:"allowed_protocols,omitempty"`
	AllowedPorts     []int    `json:"allowed_ports,omitempty"`
	DeniedPorts      []int    `json:"denied_ports,omitempty"`
}

// handleNetworkAccessSync processes network access rules from gateway
// networkAccessApplyState serialises network access syncs. Every inbound
// message runs in its own goroutine, so two syncs sent in order could be
// applied in reverse and leave the older rule set in place. The gateway
// numbers its syncs; a sync not newer than the last applied one is skipped
// (the newer one acks). Older gateways send no number and are applied as
// they come, one at a time.
type networkAccessApplyState struct {
	mu           sync.Mutex
	lastSequence int64
}

var networkAccessApply networkAccessApplyState

// isStale reports whether a sync numbered seq is not newer than the last
// applied one. A sync without a number (older gateway) is never stale.
// The caller holds mu.
func (s *networkAccessApplyState) isStale(seq float64, hasSeq bool) bool {
	return hasSeq && int64(seq) <= s.lastSequence
}

func (w *WebSocketAgent) handleNetworkAccessSync(msg GatewayMessage) {
	startTime := time.Now()
	logger.Info("Received network access sync from gateway")

	// Parse rules from message
	rulesRaw, ok := msg.Data["rules"]
	if !ok {
		logger.Error("Invalid network access sync - missing rules field")
		w.sendNetworkAccessAck(false, "missing rules field")
		return
	}

	rulesJSON, err := json.Marshal(rulesRaw)
	if err != nil {
		logger.Error("Failed to marshal network access rules: %v", err)
		w.sendNetworkAccessAck(false, fmt.Sprintf("marshal error: %v", err))
		return
	}

	var rules []NetworkAccessRuleAgent
	if err := json.Unmarshal(rulesJSON, &rules); err != nil {
		logger.Error("Failed to unmarshal network access rules: %v", err)
		w.sendNetworkAccessAck(false, fmt.Sprintf("unmarshal error: %v", err))
		return
	}

	logger.Info("Processing network access rules for %d VPN clients", len(rules))

	// Client networks to close after the per-client rules. Absent from older
	// gateways: the chain then ends with RETURN only, as before.
	clientSubnets := parseClientSubnets(msg.Data["client_subnets"])

	// One sync at a time, newest wins (see networkAccessApplyState).
	networkAccessApply.mu.Lock()
	defer networkAccessApply.mu.Unlock()
	seq, hasSeq := msg.Data["sequence"].(float64)
	if networkAccessApply.isStale(seq, hasSeq) {
		logger.Info("Skipping network access sync %d: sync %d is newer and already applied",
			int64(seq), networkAccessApply.lastSequence)
		return
	}

	// Apply iptables rules
	if err := w.applyNetworkAccessRules(rules, clientSubnets); err != nil {
		logger.Error("Failed to apply network access rules: %v", err)
		w.sendNetworkAccessAck(false, fmt.Sprintf("apply error: %v", err))
		return
	}

	executionTime := time.Since(startTime).Milliseconds()
	logger.Info("Network access sync completed in %dms (%d client rules)", executionTime, len(rules))

	if hasSeq {
		networkAccessApply.lastSequence = int64(seq)
	}
	w.scheduleBootNetworkAccessReapply(rules, clientSubnets)
	w.sendNetworkAccessAck(true, "")
}

// bootNetworkAccessReapplyDelay: time for VPN interfaces that come up after
// the agent (OpenVPN tun, late WireGuard units) to get their addresses.
var bootNetworkAccessReapplyDelay = 90 * time.Second

var bootNetworkAccessReapplyOnce sync.Once

// lastNetworkAccess is the most recent sync; the delayed re-apply uses it so
// it never replaces a newer sync with an older one.
var lastNetworkAccess struct {
	sync.Mutex
	rules   []NetworkAccessRuleAgent
	subnets []string
}

// scheduleBootNetworkAccessReapply rebuilds the chain once more shortly after
// a boot. The VPN subnets are read from the live interfaces; the first sync
// after a reboot runs seconds after boot, before every interface has its
// address, and the rules of a subnet still missing then (seen on the demo
// after a reboot: 8 of 10 IPv6 rules) stayed missing until the next change.
func (w *WebSocketAgent) scheduleBootNetworkAccessReapply(rules []NetworkAccessRuleAgent, clientSubnets []string) {
	lastNetworkAccess.Lock()
	lastNetworkAccess.rules, lastNetworkAccess.subnets = rules, clientSubnets
	lastNetworkAccess.Unlock()
	uptime, err := uptimeAtAgentStart()
	if err != nil || uptime > bootRecoveryWindow {
		return
	}
	bootNetworkAccessReapplyOnce.Do(func() {
		time.AfterFunc(bootNetworkAccessReapplyDelay, func() {
			lastNetworkAccess.Lock()
			latestRules, latestSubnets := lastNetworkAccess.rules, lastNetworkAccess.subnets
			lastNetworkAccess.Unlock()
			logger.Info("Re-applying network access rules after boot (VPN interfaces that came up late)")
			if err := w.applyNetworkAccessRules(latestRules, latestSubnets); err != nil {
				logger.Warning("Network access re-apply after boot failed: %v", err)
			}
		})
	})
}

// applyNetworkAccessRules atomically rebuilds the PRIVYCS-ACCESS chain for
// both IPv4 (iptables) and IPv6 (ip6tables), then persists to rules.v4/v6.
func (w *WebSocketAgent) applyNetworkAccessRules(rules []NetworkAccessRuleAgent, clientSubnets []string) error {
	// Step 1: Ensure chain exists and is in FORWARD (both IPv4 and IPv6)
	w.ensureAccessChain()

	// Step 1b: Ensure FORWARD ACCEPT + MASQUERADE for all VPN subnets.
	// Non-overlay clients need explicit FORWARD rules before PRIVYCS-ACCESS
	// and MASQUERADE for internet access. Overlay clients get this through
	// the overlay routing system, but server/standard interfaces do not.
	w.ensureVPNSubnetForwarding()

	// Step 1c: Ensure routing table 100 has routes for all VPN subnets.
	// Table 100 is used for DNS response routing (dnsmasq at 10.100.10.150).
	// Without these routes, DNS responses to VPN clients go via eth0 instead
	// of the correct tunnel interface. This runs here because OpenVPN/IPSec
	// interfaces may not be up yet when the DNS/domain sync fires at startup.
	w.ensureVPNSubnetRoutesInTable100()

	// Step 1d: Refresh IPv4/IPv6 return routes in every overlay namespace so
	// that existing namespaces learn about newly-added VPN subnets. Without
	// this, reply packets destined for a new subnet (e.g. a freshly-created
	// wgShield2 client) fall back to the namespace default route and get
	// silently dropped. Runs asynchronously to avoid blocking the sync ack.
	if w.overlayStartup != nil {
		go w.overlayStartup.RefreshAllNamespaceReturnRoutes()
	}

	vpnSubnets4 := w.detectVPNSubnets()
	vpnSubnets6 := w.detectVPNSubnetsIPv6()
	mgmtIPs := w.detectManagementIPs()
	mgmtIPv6s := w.detectManagementIPv6s()

	// Step 2: Build IPv4 rules
	ruleLines4 := uniqueRules(withClientSubnetDrops(w.buildAccessRuleLines(rules, vpnSubnets4, mgmtIPs, false), clientSubnets, false))
	// Step 3: Build IPv6 rules (mirror with IPv6 source addresses)
	ruleLines6 := uniqueRules(withClientSubnetDrops(w.buildAccessRuleLines(rules, vpnSubnets6, mgmtIPv6s, true), clientSubnets, true))

	// Step 4: Apply IPv4
	if err := w.applyAccessRules("iptables", ruleLines4); err != nil {
		return fmt.Errorf("IPv4: %w", err)
	}

	// Step 5: Apply IPv6. A failure is reported once the IPv4 rules, which are
	// in place, have been saved and are enforced for open connections.
	var err6 error
	if len(ruleLines6) > 2 { // more than just ESTABLISHED + RETURN
		if err := w.applyAccessRules("ip6tables", ruleLines6); err != nil {
			err6 = fmt.Errorf("IPv6: %w", err)
		}
	}

	if err6 == nil {
		logger.Info("PRIVYCS-ACCESS chain rebuilt: IPv4=%d rules, IPv6=%d rules, %d client rules",
			len(ruleLines4), len(ruleLines6), len(rules))
	}

	// Step 6: Persist rules to disk for reboot survival
	go w.persistIPTablesRules()

	// Flush conntrack entries for all clients with deny rules
	go w.flushConntrackForDeniedClients(rules)

	return err6
}

// applyAccessRules replaces the rules of the PRIVYCS-ACCESS chain in one step:
// all at once, or in parts where they are too many for that. Only when the rules
// themselves are refused are they added one by one, so that a single bad rule
// does not keep out the others; the refused ones are then an error.
func (w *WebSocketAgent) applyAccessRules(iptablesCmd string, ruleLines []string) error {
	err := w.applyRestoreRules(iptablesCmd+"-restore", ruleLines)
	if errors.Is(err, errRestoreTooLong) {
		if err = applyAccessRulesInParts(iptablesCmd, ruleLines); err == nil {
			logger.Info("PRIVYCS-ACCESS chain loaded in parts (%s, %d rules)", iptablesCmd, len(ruleLines))
		}
	}
	if err == nil {
		return nil
	}
	logger.Error("%s-restore failed, adding the rules one by one: %v", iptablesCmd, err)
	return w.applyNetworkAccessRulesFallback(iptablesCmd, ruleLines)
}

// buildAccessRuleLines generates iptables-restore format rule lines for the
// PRIVYCS-ACCESS chain. When ipv6=true, uses SourceIPv6 and /128 suffix.
func (w *WebSocketAgent) buildAccessRuleLines(rules []NetworkAccessRuleAgent, vpnSubnets, mgmtIPs []string, ipv6 bool) []string {
	var ruleLines []string

	// ESTABLISHED,RELATED accept (return traffic always works)
	ruleLines = append(ruleLines, "-A "+privycsAccessChain+" -m state --state ESTABLISHED,RELATED -j ACCEPT")

	// Allow DNS to management IPs from all VPN subnets
	for _, subnet := range vpnSubnets {
		for _, mgmtIP := range mgmtIPs {
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -d %s -p udp --dport 53 -j ACCEPT", privycsAccessChain, subnet, mgmtIP),
				fmt.Sprintf("-A %s -s %s -d %s -p tcp --dport 53 -j ACCEPT", privycsAccessChain, subnet, mgmtIP),
			)
		}
	}

	// Allow overlay exit traffic: packets forwarded to veth pairs (v0-*) going into
	// overlay namespaces must pass through. Access control governs internal network
	// access, not internet exit routing through overlay providers.
	// Uses iptables "+" wildcard to match all v0-* interfaces in a single rule.
	if w.hasOverlayVethInterfaces() {
		ruleLines = append(ruleLines,
			fmt.Sprintf("-A %s -o v0-+ -j ACCEPT", privycsAccessChain))
	}

	// Internet exit for non-shielded clients: packets to the external
	// interface go through PRIVYCS-INET, which accepts public destinations
	// and returns private ones (LAN, CGNAT, ULA, the uplink's own IPv6
	// prefixes) to the per-client rules below, so an internal network on the
	// uplink needs a grant like any other. This used to be a plain ACCEPT:
	// on a server with one network card every VPN client reached the whole
	// LAN without a grant.
	extIface := detectExternalInterface()
	if extIface != "" {
		ruleLines = append(ruleLines,
			fmt.Sprintf("-A %s -o %s -j %s", privycsAccessChain, extIface, privycsInetChain))
	}

	// Per-client rules
	hostSuffix := "/32"
	if ipv6 {
		hostSuffix = "/128"
	}

	for _, rule := range rules {
		sourceIP := rule.SourceIP
		if ipv6 {
			sourceIP = rule.SourceIPv6
		}
		if sourceIP == "" {
			continue
		}

		// Normalize source IP to host CIDR if not already
		if !strings.Contains(sourceIP, "/") {
			sourceIP += hostSuffix
		}

		// Infrastructure peer: one unconditional ACCEPT, and no default DROP.
		// Its routing already decides what it may reach; see systemUserID.
		if rule.UserID == systemUserID {
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -j ACCEPT", privycsAccessChain, sourceIP))
			continue
		}

		// Explicit DENY rules FIRST (highest priority)
		deniedCIDRs := make(map[string]bool)
		for _, network := range rule.AllowedNetworks {
			if network.NetworkCIDR == "" || network.AccessType != "deny" {
				continue
			}
			// Only apply IPv4 CIDRs to IPv4 chain and IPv6 to IPv6 chain
			if ipv6 != strings.Contains(network.NetworkCIDR, ":") {
				continue
			}
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -d %s -j DROP", privycsAccessChain, sourceIP, network.NetworkCIDR))
			deniedCIDRs[network.NetworkCIDR] = true
		}

		// Allow traffic to VPN subnets (inter-client and management)
		for _, subnet := range vpnSubnets {
			if deniedCIDRs[subnet] {
				continue
			}
			ruleLines = append(ruleLines,
				fmt.Sprintf("-A %s -s %s -d %s -j ACCEPT", privycsAccessChain, sourceIP, subnet))
		}

		// ACCEPT rules for each allowed network
		for _, network := range rule.AllowedNetworks {
			if network.NetworkCIDR == "" || network.AccessType == "deny" {
				continue
			}
			// Only apply matching address family
			if ipv6 != strings.Contains(network.NetworkCIDR, ":") {
				continue
			}

			w.appendNetworkRules(&ruleLines, sourceIP, network)
		}

		// Default DENY: drop all other traffic from this client
		ruleLines = append(ruleLines,
			fmt.Sprintf("-A %s -s %s -j DROP", privycsAccessChain, sourceIP))
	}

	// Default RETURN (non-VPN traffic passes through)
	ruleLines = append(ruleLines, fmt.Sprintf("-A %s -j RETURN", privycsAccessChain))

	return ruleLines
}

// appendNetworkRules adds ACCEPT rules for a single network entry based on access type.
// Anything not accepted here falls through to the client's final DROP.
func (w *WebSocketAgent) appendNetworkRules(ruleLines *[]string, sourceIP string, network NetworkAccessEntryAgent) {
	accept := func(match string) {
		*ruleLines = append(*ruleLines,
			fmt.Sprintf("-A %s -s %s -d %s%s -j ACCEPT", privycsAccessChain, sourceIP, network.NetworkCIDR, match))
	}
	switch network.AccessType {
	case "full":
		accept("")
	case "ssh_only":
		accept(" -p tcp --dport 22")
	case "web_only":
		accept(" -p tcp --dport 80")
		accept(" -p tcp --dport 443")
	case "rdp_only":
		accept(" -p tcp --dport 3389")
	case "custom":
		// Custom without a port or protocol list means the whole network.
		if !appendListedAccess(accept, network) {
			accept("")
		}
	case "restricted":
		// Only the listed ports/protocols. It used to fall to the default
		// below and open the whole network: a grant restricted to SSH gave
		// full access. Without a list nothing is opened.
		if !appendListedAccess(accept, network) {
			logger.Warning("[NetworkAccess] %s -> %s: restricted grant without ports or protocols, nothing allowed", sourceIP, network.NetworkCIDR)
		}
	default:
		// An access type this agent does not know opens nothing (it used to
		// open the whole network).
		logger.Warning("[NetworkAccess] %s -> %s: unknown access type %q, nothing allowed", sourceIP, network.NetworkCIDR, network.AccessType)
	}
}

// appendListedAccess accepts the network's listed ports (per listed protocol,
// TCP when none is listed) or, without ports, its listed protocols. It
// reports whether the network had any such list.
func appendListedAccess(accept func(match string), network NetworkAccessEntryAgent) bool {
	switch {
	case len(network.AllowedPorts) > 0:
		protocols := network.AllowedProtocols
		if len(protocols) == 0 {
			protocols = []string{"tcp"}
		}
		for _, port := range network.AllowedPorts {
			for _, proto := range protocols {
				accept(fmt.Sprintf(" -p %s --dport %d", proto, port))
			}
		}
		return true
	case len(network.AllowedProtocols) > 0:
		for _, proto := range network.AllowedProtocols {
			accept(" -p " + proto)
		}
		return true
	}
	return false
}

// applyRestoreRules applies rules atomically via iptables-restore or ip6tables-restore
func (w *WebSocketAgent) applyRestoreRules(restoreCmd string, ruleLines []string) error {
	return runRestore(restoreCmd, append([]string{":" + privycsAccessChain + " - [0:0]"}, ruleLines...))
}

// iptablesPersistDir holds rules.v4/rules.v6 (a variable for tests).
var iptablesPersistDir = "/etc/iptables"

// persistIPTablesRules saves current iptables and ip6tables to /etc/iptables/rules.v4 and rules.v6
// for reboot persistence. Best-effort, non-blocking.
func (w *WebSocketAgent) persistIPTablesRules() {
	// The files are only read by a boot restore unit that some hosts have
	// (netfilter-persistent or a hand-made iptables-restore.service). Where
	// /etc/iptables does not exist there is none; every sync used to log
	// three errors there. The gateway sends the rules again on connect.
	if _, err := os.Stat(iptablesPersistDir); err != nil {
		logger.Debug("No /etc/iptables (no boot restore on this host); rules not saved")
		return
	}
	for command, file := range map[string]string{"iptables": "rules.v4", "ip6tables": "rules.v6"} {
		path := filepath.Join(iptablesPersistDir, file)
		out, err := execCommand(command + "-save").Output()
		if err != nil || len(out) == 0 {
			logger.Error("Failed to read the %s rules for %s: %v", command, path, err)
			continue
		}
		// Written next to it and renamed: a crash must not leave half a file for
		// the next boot.
		if err := writeFileAsRoot(path+".tmp", withoutRepeatedRules(string(out), interfaceHookRules(command))); err != nil {
			logger.Error("Failed to persist %s rules to %s: %v", command, path, err)
			continue
		}
		if out, err := execCommand("mv", "-f", path+".tmp", path).CombinedOutput(); err != nil {
			logger.Error("Failed to persist %s rules to %s: %v (%s)", command, path, err, strings.TrimSpace(string(out)))
		}
	}

	// The rules match on ipsets; without them the boot restore fails.
	persistIPSets()
}

// detectVPNSubnetsIPv6 returns IPv6 VPN subnets from local interfaces
func (w *WebSocketAgent) detectVPNSubnetsIPv6() []string {
	seen := make(map[string]bool)
	var subnets []string

	addrCmd := execCommand("ip", "-6", "-o", "addr", "show")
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
			// Skip link-local
			if strings.HasPrefix(cidr, "fe80:") {
				continue
			}
			parts := strings.Split(cidr, "/")
			if len(parts) != 2 {
				continue
			}
			// Build subnet CIDR from prefix length
			subnet := cidr // Use the full CIDR as-is for matching
			if !seen[subnet] {
				subnets = append(subnets, subnet)
				seen[subnet] = true
			}
		}
	}

	return subnets
}

// detectManagementIPv6s returns the agent's IPv6 management addresses
func (w *WebSocketAgent) detectManagementIPv6s() []string {
	var ips []string

	cmd := execCommand("ip", "-6", "-o", "addr", "show", "scope", "global")
	output, err := cmd.Output()
	if err != nil {
		return nil // No IPv6 management IPs = no IPv6 DNS rules needed
	}

	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		ifName := strings.TrimRight(fields[1], ":")
		// Skip VPN interfaces -- only want management IPs
		if strings.HasPrefix(ifName, "wg") || strings.HasPrefix(ifName, "tun") {
			continue
		}
		addr := strings.Split(fields[3], "/")[0]
		ips = append(ips, addr)
	}

	return ips
}

// ensureVPNSubnetForwarding adds FORWARD ACCEPT and MASQUERADE rules for all
// VPN subnets (wg*, tun*, xfrm*) that don't already have them. This ensures
// non-overlay VPN clients can reach the internet. Overlay clients get these
// rules from the overlay routing system; non-overlay interfaces need them here.
// Rules are idempotent: -C checks existence before -I inserts.
func (w *WebSocketAgent) ensureVPNSubnetForwarding() {
	extIface := detectExternalInterface()
	if extIface == "" {
		extIface = "eth0"
	}
	// The chain the FORWARD rules below and PRIVYCS-ACCESS jump to.
	ensureInternetChain(extIface)

	// Get all VPN interface addresses (IPv4)
	addrCmd := execCommand("ip", "-4", "-o", "addr", "show")
	output, err := addrCmd.Output()
	if err != nil {
		return
	}

	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 4 {
			continue
		}
		ifName := strings.TrimRight(fields[1], ":")
		// Only VPN interfaces (wg*, tun*) -- skip eth*, lo, veth*, v0-*, v1-*
		if !strings.HasPrefix(ifName, "wg") && !strings.HasPrefix(ifName, "tun") {
			continue
		}
		// Skip overlay provider veth interfaces
		if strings.HasPrefix(ifName, "v0-") || strings.HasPrefix(ifName, "v1-") {
			continue
		}

		cidr := fields[3] // e.g., 10.100.110.254/24
		parts := strings.Split(cidr, "/")
		if len(parts) != 2 {
			continue
		}

		// Normalize host address to network address (10.100.110.254/24 -> 10.100.110.0/24)
		_, ipNet, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		subnet := ipNet.String() // Proper network CIDR

		// Internet exit for this VPN subnet (before PRIVYCS-ACCESS); private
		// destinations fall through to the access rules.
		ensureInternetForward("iptables", subnet, extIface)

		// Ensure MASQUERADE for this VPN subnet
		checkNat := execCommand("iptables", "-t", "nat", "-C", "POSTROUTING", "-s", subnet, "-o", extIface, "-j", "MASQUERADE")
		if checkNat.Run() != nil {
			insertNat := execAppendOnce("iptables", "-t", "nat", "-A", "POSTROUTING", "-s", subnet, "-o", extIface, "-j", "MASQUERADE")
			if out, err := insertNat.CombinedOutput(); err != nil {
				logger.Error("Failed to add MASQUERADE for %s: %v (%s)", subnet, err, strings.TrimSpace(string(out)))
			} else {
				logger.Info("Added MASQUERADE for VPN subnet %s -> %s", subnet, extIface)
			}
		}
	}

	// Same for IPv6
	addr6Cmd := execCommand("ip", "-6", "-o", "addr", "show", "scope", "global")
	output6, err := addr6Cmd.Output()
	if err != nil {
		return
	}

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
			continue // skip link-local
		}

		// Normalize to network CIDR
		_, ipNet6, err := net.ParseCIDR(cidr)
		if err != nil {
			continue
		}
		cidr = ipNet6.String()

		// IPv6 internet exit, private destinations to the access rules
		ensureInternetForward("ip6tables", cidr, extIface)

		// IPv6 MASQUERADE
		checkNat := execCommand("ip6tables", "-t", "nat", "-C", "POSTROUTING", "-s", cidr, "-o", extIface, "-j", "MASQUERADE")
		if checkNat.Run() != nil {
			insertNat := execAppendOnce("ip6tables", "-t", "nat", "-A", "POSTROUTING", "-s", cidr, "-o", extIface, "-j", "MASQUERADE")
			_ = insertNat.Run()
		}
	}

	// IPSec pools: strongSwan uses xfrm (no tun/wg interface), so we must
	// detect pools from swanctl --list-pools and add FORWARD + MASQUERADE
	w.ensureIPSecPoolForwarding(extIface)
}

// ensureIPSecPoolForwarding adds FORWARD and MASQUERADE for strongSwan IP pools.
// IPSec uses xfrm (kernel-level) with no visible tun/wg interface.
func (w *WebSocketAgent) ensureIPSecPoolForwarding(extIface string) {
	cmd := execCommand("swanctl", "--list-pools")
	output, err := cmd.Output()
	if err != nil {
		return // strongSwan not installed or no pools
	}

	// Parse pool output: "ipsMobile1-pool 10.100.125.1 0 / 0 / 253"
	for _, line := range strings.Split(strings.TrimSpace(string(output)), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		poolIP := fields[1] // e.g., "10.100.125.1"
		ip := net.ParseIP(poolIP)
		if ip == nil {
			continue
		}

		// Determine subnet from pool size
		var subnet string
		poolSize := 0
		if len(fields) >= 5 {
			// Parse "0 / 0 / 253" -> last number is size
			for i := len(fields) - 1; i >= 0; i-- {
				if n, err := fmt.Sscanf(fields[i], "%d", &poolSize); n == 1 && err == nil && poolSize > 0 {
					break
				}
			}
		}

		if ip.To4() != nil {
			// IPv4: determine prefix from pool size (253=/24, 14=/28, etc.)
			prefix := 24 // default
			switch {
			case poolSize > 0 && poolSize <= 14:
				prefix = 28
			case poolSize <= 30:
				prefix = 27
			case poolSize <= 62:
				prefix = 26
			}
			masked := ip.Mask(net.CIDRMask(prefix, 32))
			subnet = fmt.Sprintf("%s/%d", masked.String(), prefix)
		} else {
			// IPv6: determine prefix from pool size
			prefix := 112 // common for IPv6 VPN pools
			if poolSize > 65534 {
				prefix = 64
			}
			masked := ip.Mask(net.CIDRMask(prefix, 128))
			subnet = fmt.Sprintf("%s/%d", masked.String(), prefix)
		}

		iptablesCmd := "iptables"
		if ip.To4() == nil {
			iptablesCmd = "ip6tables"
		}

		// Internet exit, private destinations to the access rules
		ensureInternetForward(iptablesCmd, subnet, extIface)

		// MASQUERADE with -o extIface. With xfrmi (route-based IPSec), decapsulated
		// packets arrive on xfrm-N and are forwarded to extIface, so -o eth0 works
		// reliably for both IPv4 and IPv6.
		checkNat := execCommand(iptablesCmd, "-t", "nat", "-C", "POSTROUTING", "-s", subnet, "-o", extIface, "-j", "MASQUERADE")
		if checkNat.Run() != nil {
			insertNat := execAppendOnce(iptablesCmd, "-t", "nat", "-A", "POSTROUTING", "-s", subnet, "-o", extIface, "-j", "MASQUERADE")
			if out, err := insertNat.CombinedOutput(); err != nil {
				logger.Error("Failed to add MASQUERADE for IPSec pool %s: %v (%s)", subnet, err, strings.TrimSpace(string(out)))
			} else {
				logger.Info("Added MASQUERADE for IPSec pool %s -> %s", subnet, extIface)
			}
		}
	}
}

// hasOverlayVethInterfaces returns true if any v0-* veth interfaces exist,
// indicating overlay namespace routing is active on this agent.
func (w *WebSocketAgent) hasOverlayVethInterfaces() bool {
	cmd := execCommand("ip", "-o", "link", "show", "type", "veth")
	output, err := cmd.Output()
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 {
			ifName := strings.TrimRight(fields[1], ":")
			if strings.HasPrefix(ifName, "v0-") {
				return true
			}
		}
	}
	return false
}

// flushConntrackForDeniedClients removes conntrack entries for VPN clients
// that have deny rules, ensuring existing connections are immediately terminated.
func (w *WebSocketAgent) flushConntrackForDeniedClients(rules []NetworkAccessRuleAgent) {
	for _, rule := range rules {
		hasDeny := false
		for _, network := range rule.AllowedNetworks {
			if network.AccessType == "deny" {
				hasDeny = true
				break
			}
		}
		if !hasDeny {
			continue
		}

		sourceIP := rule.SourceIP
		if strings.Contains(sourceIP, "/") {
			sourceIP = strings.Split(sourceIP, "/")[0]
		}
		if sourceIP == "" {
			continue
		}

		cmd := execCommand("conntrack", "-D", "-s", sourceIP)
		if out, err := cmd.CombinedOutput(); err != nil {
			// conntrack -D returns error if no entries found -- that's fine
			logger.Debug("conntrack flush for %s: %v (%s)", sourceIP, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Flushed conntrack entries for denied client %s (user: %s)", sourceIP, rule.UserName)
		}
	}
}

// applyNetworkAccessRulesFallback adds the rules one by one. It returns an error
// if any of them was refused.
func (w *WebSocketAgent) applyNetworkAccessRulesFallback(iptablesCmd string, ruleLines []string) error {
	// Flush chain first
	flushCmd := execCommand(iptablesCmd, "-F", privycsAccessChain)
	if out, err := flushCmd.CombinedOutput(); err != nil {
		logger.Error("Failed to flush %s chain: %v (%s)", privycsAccessChain, err, strings.TrimSpace(string(out)))
		return fmt.Errorf("flush chain failed: %w", err)
	}

	refused, first := 0, ""
	for _, line := range ruleLines {
		// Convert "-A PRIVYCS-ACCESS ..." to iptables args
		args := strings.Fields(line)
		cmd := execCommand(iptablesCmd, args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			if refused++; refused == 1 {
				first = fmt.Sprintf("%s: %v (%s)", line, err, strings.TrimSpace(string(out)))
			}
		}
	}
	if refused > 0 {
		return fmt.Errorf("%d of %d access rules refused by %s, first: %s", refused, len(ruleLines), iptablesCmd, first)
	}

	logger.Info("PRIVYCS-ACCESS chain rebuilt via fallback: %d rules", len(ruleLines))
	return nil
}

// ensureAccessChain creates the PRIVYCS-ACCESS chain and inserts it into FORWARD.
// Creates both iptables (IPv4) and ip6tables (IPv6) chains so access rules
// apply to all traffic regardless of IP version — required for IPv6-only interfaces.
func (w *WebSocketAgent) ensureAccessChain() {
	// IPv4: Create chain and insert into FORWARD
	createCmd := execCommand("iptables", "-N", privycsAccessChain)
	_ = createCmd.Run() // ignore "Chain already exists" error

	checkCmd := execCommand("iptables", "-C", "FORWARD", "-j", privycsAccessChain)
	if checkCmd.Run() != nil {
		insertCmd := execCommand("iptables", "-I", "FORWARD", "1", "-j", privycsAccessChain)
		if out, err := insertCmd.CombinedOutput(); err != nil {
			logger.Error("Failed to insert %s into FORWARD (IPv4): %v (%s)",
				privycsAccessChain, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Inserted %s chain into FORWARD (IPv4)", privycsAccessChain)
		}
	}

	// IPv6: Create chain and insert into FORWARD (mirrors IPv4 for dual-stack)
	createCmd6 := execCommand("ip6tables", "-N", privycsAccessChain)
	_ = createCmd6.Run() // ignore "Chain already exists" error

	checkCmd6 := execCommand("ip6tables", "-C", "FORWARD", "-j", privycsAccessChain)
	if checkCmd6.Run() != nil {
		insertCmd6 := execCommand("ip6tables", "-I", "FORWARD", "1", "-j", privycsAccessChain)
		if out, err := insertCmd6.CombinedOutput(); err != nil {
			logger.Error("Failed to insert %s into FORWARD (IPv6): %v (%s)",
				privycsAccessChain, err, strings.TrimSpace(string(out)))
		} else {
			logger.Info("Inserted %s chain into FORWARD (IPv6)", privycsAccessChain)
		}
	}
}

// detectManagementIPs returns the agent's management IP addresses
// (used for DNS access rules so VPN clients can always resolve DNS)
func (w *WebSocketAgent) detectManagementIPs() []string {
	var ips []string

	// Get the primary interface IP
	cmd := execCommand("hostname", "-I")
	output, err := cmd.Output()
	if err != nil {
		logger.Debug("Failed to detect management IPs: %v", err)
		return []string{"0.0.0.0/0"} // fallback: allow DNS everywhere
	}

	for _, ip := range strings.Fields(strings.TrimSpace(string(output))) {
		// Only IPv4
		if strings.Contains(ip, ":") {
			continue
		}
		ips = append(ips, ip)
	}

	if len(ips) == 0 {
		return []string{"0.0.0.0/0"}
	}

	return ips
}

// sendNetworkAccessAck sends acknowledgment back to gateway
func (w *WebSocketAgent) sendNetworkAccessAck(success bool, errMsg string) {
	ack := GatewayMessage{
		Type:      "network_access_ack",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"success": success,
		},
	}

	if errMsg != "" {
		ack.Data["error"] = errMsg
	}

	if err := w.sendMessage(ack); err != nil {
		logger.Error("Failed to send network access ack: %v", err)
	}
}

// privycsInetChain accepts forwarded traffic to public destinations and
// returns traffic to private ones to the caller, so that internal networks
// reachable through the uplink stay subject to the access rules.
const privycsInetChain = "PRIVYCS-INET"

// privateDestinations are never "internet": private and shared address
// space that an operator's LAN or provider network uses.
var privateDestinations4 = []string{
	"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", // RFC 1918
	"100.64.0.0/10",  // shared address space (CGNAT)
	"169.254.0.0/16", // link-local
}

var privateDestinations6 = []string{
	"fc00::/7",  // unique local
	"fe80::/10", // link-local
}

// internetChainRules returns the PRIVYCS-INET rules for one address family:
// RETURN for each private range and for extra (the uplink's own on-link
// IPv6 prefixes, which a LAN uses with global addresses), then ACCEPT.
func internetChainRules(ipv6 bool, extra []string) [][]string {
	ranges := privateDestinations4
	if ipv6 {
		ranges = append(append([]string{}, privateDestinations6...), extra...)
	}
	rules := make([][]string, 0, len(ranges)+1)
	for _, r := range ranges {
		rules = append(rules, []string{"-A", privycsInetChain, "-d", r, "-j", "RETURN"})
	}
	return append(rules, []string{"-A", privycsInetChain, "-j", "ACCEPT"})
}

// uplinkOnLinkPrefixes6 returns the global IPv6 prefixes configured on the
// uplink interface (e.g. the LAN's 2001:db8:1::/64).
func uplinkOnLinkPrefixes6(extIface string) []string {
	out, err := execCommand("ip", "-6", "-o", "addr", "show", "dev", extIface, "scope", "global").Output()
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var prefixes []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		fields := strings.Fields(line)
		for i := 0; i+1 < len(fields); i++ {
			if fields[i] != "inet6" {
				continue
			}
			_, ipNet, err := net.ParseCIDR(fields[i+1])
			if err != nil || ipNet.IP.To4() != nil {
				continue
			}
			if p := ipNet.String(); !seen[p] {
				seen[p] = true
				prefixes = append(prefixes, p)
			}
		}
	}
	return prefixes
}

// ensureInternetChain (re)builds PRIVYCS-INET for IPv4 and IPv6.
func ensureInternetChain(extIface string) {
	for _, family := range []struct {
		bin  string
		ipv6 bool
	}{{"iptables", false}, {"ip6tables", true}} {
		_ = execCommand(family.bin, "-N", privycsInetChain).Run() // exists: fine
		var extra []string
		if family.ipv6 {
			extra = uplinkOnLinkPrefixes6(extIface)
		}
		rules := internetChainRules(family.ipv6, extra)
		// Rebuild only on change: a flush leaves the chain empty for a moment,
		// and an empty chain returns everything to the per-client DROPs.
		if current, err := execCommand(family.bin, "-S", privycsInetChain).Output(); err == nil &&
			internetChainMatches(string(current), rules) {
			continue
		}
		if out, err := execCommand(family.bin, "-F", privycsInetChain).CombinedOutput(); err != nil {
			logger.Error("Failed to flush %s (%s): %v (%s)", privycsInetChain, family.bin, err, strings.TrimSpace(string(out)))
			continue
		}
		for _, rule := range rules {
			if out, err := execCommand(family.bin, rule...).CombinedOutput(); err != nil {
				logger.Error("Failed to add %s rule (%s %s): %v (%s)", privycsInetChain, family.bin,
					strings.Join(rule, " "), err, strings.TrimSpace(string(out)))
			}
		}
	}
}

// ensureInternetForward puts "-s subnet -o extIface -j PRIVYCS-INET" at the
// top of FORWARD and removes the plain ACCEPT earlier versions inserted
// there, which let VPN clients reach internal networks on the uplink
// without a grant.
func ensureInternetForward(bin, subnet, extIface string) {
	legacy := []string{"FORWARD", "-s", subnet, "-o", extIface, "-j", "ACCEPT"}
	for i := 0; i < 8 && execCommand(bin, append([]string{"-C"}, legacy...)...).Run() == nil; i++ {
		if out, err := execCommand(bin, append([]string{"-D"}, legacy...)...).CombinedOutput(); err != nil {
			logger.Error("Failed to remove legacy FORWARD ACCEPT for %s: %v (%s)", subnet, err, strings.TrimSpace(string(out)))
			break
		}
		logger.Info("Removed FORWARD ACCEPT for %s -> %s: internal networks now need a grant", subnet, extIface)
	}
	rule := []string{"FORWARD", "-s", subnet, "-o", extIface, "-j", privycsInetChain}
	if execCommand(bin, append([]string{"-C"}, rule...)...).Run() == nil {
		return
	}
	if out, err := execCommand(bin, append([]string{"-I", "FORWARD", "1"}, rule[1:]...)...).CombinedOutput(); err != nil {
		logger.Error("Failed to add FORWARD internet exit for %s: %v (%s)", subnet, err, strings.TrimSpace(string(out)))
	} else {
		logger.Info("Added FORWARD internet exit for VPN subnet %s -> %s", subnet, extIface)
	}
}

// internetChainMatches reports whether "iptables -S PRIVYCS-INET" output
// already holds exactly rules, in order.
func internetChainMatches(listing string, rules [][]string) bool {
	var got []string
	for _, line := range strings.Split(strings.TrimSpace(listing), "\n") {
		if strings.HasPrefix(line, "-A ") {
			got = append(got, strings.Join(strings.Fields(line), " "))
		}
	}
	if len(got) != len(rules) {
		return false
	}
	for i, r := range rules {
		if got[i] != strings.Join(r, " ") {
			return false
		}
	}
	return true
}

// parseClientSubnets reads the gateway's client_subnets list. Anything that is
// not a list of CIDR strings is ignored.
func parseClientSubnets(raw interface{}) []string {
	list, ok := raw.([]interface{})
	if !ok {
		return nil
	}
	var out []string
	for _, v := range list {
		s, ok := v.(string)
		if !ok {
			continue
		}
		if _, ipNet, err := net.ParseCIDR(s); err == nil {
			out = append(out, ipNet.String())
		}
	}
	return out
}

// withClientSubnetDrops inserts one DROP per client network of the matching
// address family before the chain's final RETURN. Per-client rules come first
// and keep their meaning; these lines only catch traffic from a client network
// that no per-client rule matched, which used to fall through to RETURN and the
// FORWARD policy (ACCEPT). Traffic to the internet is decided before this chain
// (PRIVYCS-INET), and established flows are accepted at its top.
func withClientSubnetDrops(lines, clientSubnets []string, ipv6 bool) []string {
	if len(clientSubnets) == 0 || len(lines) == 0 {
		return lines
	}
	var drops []string
	for _, subnet := range clientSubnets {
		if ipv6 != strings.Contains(subnet, ":") {
			continue
		}
		drops = append(drops, fmt.Sprintf("-A %s -s %s -j DROP", privycsAccessChain, subnet))
	}
	if len(drops) == 0 {
		return lines
	}
	last := len(lines) - 1
	out := make([]string, 0, len(lines)+len(drops))
	out = append(out, lines[:last]...)
	out = append(out, drops...)
	return append(out, lines[last])
}
