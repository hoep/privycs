package main

import (
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// AGENT DNS WEBSOCKET HANDLER
// ============================================================================
//
// Handles DNS-related WebSocket messages from Gateway:
// - dns_config_sync: Receive and apply DNS configuration
// - Send dns_config_ack: Acknowledge config application
// - Send dns_metrics: Report CoreDNS metrics
//
// Architecture:
// - Gateway pushes dns_config_sync to Agent
// - Agent applies config via CoreDNSManager
// - Agent sends dns_config_ack with result
// - Agent periodically sends dns_metrics
//
// CLAUDE.md Compliance:
// - NO hardcoded values
// - Comprehensive error handling
// - Structured logging
// - Input validation

// DNS message type constants (matching Gateway constants)
const (
	DNSMessageTypeConfigSync = "dns_config_sync"
	DNSMessageTypeConfigAck  = "dns_config_ack"
	DNSMessageTypeMetrics    = "dns_metrics"
)

// handleDNSConfigSyncMessage handles dns_config_sync message from Gateway (wrapper for GatewayMessage)
func (w *WebSocketAgent) handleDNSConfigSyncMessage(msg GatewayMessage) {
	w.handleDNSConfigSync(&msg)
}

// handleDNSConfigSync handles dns_config_sync message from Gateway
func (w *WebSocketAgent) handleDNSConfigSync(msg *GatewayMessage) {
	logger.Info("Received DNS config sync from Gateway")

	// Parse configuration from message data
	configData, err := json.Marshal(msg.Data)
	if err != nil {
		logger.Error("Failed to marshal DNS config data: %v", err)
		w.sendDNSConfigAck(false, 0, fmt.Sprintf("failed to marshal config: %v", err))
		return
	}

	var config CoreDNSConfig
	if err := json.Unmarshal(configData, &config); err != nil {
		logger.Error("Failed to unmarshal DNS config: %v", err)
		w.sendDNSConfigAck(false, 0, fmt.Sprintf("failed to unmarshal config: %v", err))
		return
	}

	// An empty upstream list is valid: dnsmasq then uses the discovered
	// resolvers (see resolveDnsmasqUpstreams).

	// Everything below changes the host (CoreDNS, dnsmasq, iptables, routes,
	// systemd). A unit test must never reach it: on 2026-12-18 a test of this
	// handler rewrote the live Corefile and dnsmasq config of the machine it
	// ran on and restarted both services.
	if !dnsSyncHostApplyEnabled {
		logger.Warning("DNS config sync not applied: host changes are disabled in tests")
		return
	}

	// Get or create CoreDNS manager
	w.ensureCoreDNSManager()

	// CoreDNS serves zone-specific (split) DNS on :5353 and is BEST-EFFORT. If it
	// is not installed (e.g. a leaf/ARM agent never provisioned with it) or its
	// config fails to apply, we MUST still apply the dnsmasq-side config below —
	// custom DNS records, the open-resolver firewall, table-100 routes and the
	// resolver-arpa block are independent of CoreDNS. Gating them behind CoreDNS
	// silently dropped custom DNS records (and skipped DNS hardening) on
	// dnsmasq-only agents.
	coreDNSApplied := false
	// An installed CoreDNS older than the pinned release is replaced first, so
	// the Corefile below can use what the new release supports.
	if err := ensureCoreDNSUpToDate(); err != nil {
		logger.Warning("CoreDNS upgrade: %v", err)
	}
	if err := w.coreDNSManager.EnsureInstalled(); err != nil {
		logger.Warning("CoreDNS not installed; applying dnsmasq-only DNS config: %v", err)
	} else if err := w.coreDNSManager.ApplyConfig(&config); err != nil {
		logger.Warning("CoreDNS config apply failed; applying dnsmasq-only DNS config: %v", err)
	} else {
		coreDNSApplied = true
		logger.Info("DNS config applied successfully (version %d)", config.ConfigVersion)
		// CoreDNS now listens on this port: overlay DNS redirects follow it.
		if port := effectiveCoreDNSPort(config.CoreDNSPort); activeCoreDNSPort.Swap(int64(port)) != int64(port) {
			logger.Info("CoreDNS port is now :%d -- moving overlay DNS redirects", port)
		}
		reconcileDNSRedirectPort()
	}

	// Ensure routing table 100 has routes for ALL VPN subnets (WireGuard, OpenVPN, IPSec).
	// Table 100 is used by source-based policy routing for dnsmasq (10.100.10.150).
	// Without these routes, DNS responses to VPN clients go via the default gateway
	// instead of the correct tunnel/xfrm path. IPSec is especially affected since
	// it has no physical interface (uses xfrm), so routes must be added explicitly.
	w.ensureVPNSubnetRoutesInTable100()

	// Ensure dnsmasq has sufficient file descriptors. With bind-dynamic and many
	// overlay namespaces (124+ VETH interfaces), dnsmasq opens 294+ sockets.
	// The default LimitNOFILE=1024 causes DNS failures under load.
	ensureDnsmasqFDLimit()

	// Block external DNS queries to dnsmasq on port 53. Without this, dnsmasq
	// is exposed as an open resolver on the public IP and gets abused for DNS
	// amplification attacks, overwhelming upstream DNS and causing VPN DNS failures.
	w.ensureDNSFirewallProtection()

	// Block _dns.resolver.arpa SVCB discovery. Without this, iOS auto-upgrades
	// to DoH/DoQ on the upstream DNS (e.g. AdGuard), bypassing VPN DNS entirely.
	w.ensureDNSResolverDiscoveryBlocked()

	// Apply the merged, precedence-resolved custom DNS records the Gateway sent
	// in this sync. Rendered into /etc/dnsmasq.d/03-custom-records.conf and
	// reloaded only when changed. Only meaningful when dnsmasq is present; an
	// absent/empty set clears the file idempotently.
	// Upstreams, cache and DNSSEC of the site's DNS page go into the dnsmasq
	// base config. Problems are reported back with the ack (the sync itself
	// still counts as applied) so the page can show them.
	settings, warning := dnsmasqSettingsFromConfig(&config, dnsmasqDNSSECSupport)
	if err := w.applyDnsmasqSiteSettings(settings); err != nil {
		logger.Warning("DNS site settings not applied: %v", err)
		warning = joinWarnings(warning, err.Error())
	}
	if warning != "" {
		logger.Warning("DNS config sync: %s", warning)
	}

	if isDnsmasqPresent() {
		if err := writeCustomDNSRecords(config.CustomDNSRecords); err != nil {
			logger.Warning("Failed to write custom DNS records: %v", err)
		}
	}

	// Write dnsmasq forwarding rules for internal domain suffixes -> CoreDNS
	suffixes := config.GlobalDomainSuffixes
	if len(suffixes) == 0 && config.GlobalDomainSuffix != "" {
		suffixes = []string{config.GlobalDomainSuffix}
	}
	if len(suffixes) > 0 && coreDNSApplied {
		// The port CoreDNS really uses (53 is forced away from dnsmasq; a
		// forwarding to :53 would loop dnsmasq into itself).
		coreDNSPort := effectiveCoreDNSPort(config.CoreDNSPort)
		if err := writeDnsmasqCoreDNSForwarding(suffixes, coreDNSPort); err != nil {
			logger.Warning("Failed to write dnsmasq CoreDNS forwarding rules: %v", err)
		}
	} else if len(suffixes) > 0 {
		logger.Info("Skipping dnsmasq->CoreDNS forwarding for %d suffix(es): CoreDNS not active", len(suffixes))
	}

	w.sendDNSConfigAck(true, config.ConfigVersion, warning)

	// Start metrics collection if not already running
	w.startDNSMetricsCollection()
}

// sendDNSConfigAck sends DNS configuration acknowledgment to Gateway
func (w *WebSocketAgent) sendDNSConfigAck(success bool, configVersion int, errorMsg string) {
	ackData := map[string]interface{}{
		"success":        success,
		"config_version": configVersion,
		"timestamp":      time.Now().Unix(),
	}

	if errorMsg != "" {
		ackData["error"] = errorMsg
	}

	msg := GatewayMessage{
		Type:      DNSMessageTypeConfigAck,
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      ackData,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send DNS config ack: %v", err)
	} else {
		logger.Debug("DNS config ack sent (success=%v, version=%d)", success, configVersion)
	}
}

// startDNSMetricsCollection starts periodic DNS metrics collection
func (w *WebSocketAgent) startDNSMetricsCollection() {
	w.dnsMetricsMutex.Lock()
	if w.dnsMetricsRunning {
		w.dnsMetricsMutex.Unlock()
		return
	}
	w.dnsMetricsRunning = true
	w.dnsMetricsMutex.Unlock()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()

		logger.Info("DNS metrics collection started (30s interval)")
		var watch corefileWatch

		for {
			select {
			case <-ticker.C:
				if m := w.ensureCoreDNSManager(); m != nil && dnsSyncHostApplyEnabled {
					m.superviseCoreDNS(&watch)
				}
				w.collectAndSendDNSMetrics()
			case <-w.stopChan:
				logger.Info("DNS metrics collection stopped")
				return
			}
		}
	}()
}

// collectAndSendDNSMetrics collects DNS metrics and sends to Gateway
func (w *WebSocketAgent) collectAndSendDNSMetrics() {
	if w.coreDNSManager == nil || !w.coreDNSManager.IsRunning() {
		return
	}

	metrics := w.collectDNSMetrics()
	if metrics == nil {
		return
	}

	msg := GatewayMessage{
		Type:      DNSMessageTypeMetrics,
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      metrics,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send DNS metrics: %v", err)
	} else {
		logger.Debug("DNS metrics sent")
	}
}

// collectDNSMetrics collects metrics from CoreDNS Prometheus endpoint
func (w *WebSocketAgent) collectDNSMetrics() map[string]interface{} {
	config := w.coreDNSManager.GetCurrentConfig()
	if config == nil {
		return nil
	}

	prometheusPort := config.PrometheusPort
	if prometheusPort == 0 {
		prometheusPort = 9153
	}

	// Fetch metrics from Prometheus endpoint
	metricsURL := "http://" + w.coreDNSManager.listenAddress("prometheus", prometheusPort) + "/metrics"
	cmd := execCommand("curl", "-s", metricsURL)
	output, err := cmd.Output()
	if err != nil {
		logger.Warning("Failed to fetch CoreDNS metrics: %v", err)
		return nil
	}

	// Parse Prometheus metrics
	metrics := w.parsePrometheusMetrics(string(output))
	metrics["agent_id"] = w.agentID
	metrics["recorded_at"] = time.Now().Format(time.RFC3339)
	metrics["coredns_healthy"] = w.coreDNSManager.IsHealthy()

	return metrics
}

// parsePrometheusMetrics parses CoreDNS Prometheus metrics output
func (w *WebSocketAgent) parsePrometheusMetrics(output string) map[string]interface{} {
	metrics := make(map[string]interface{})

	// Default values
	metrics["queries_total"] = int64(0)
	metrics["queries_per_second"] = float64(0)
	metrics["cache_hits"] = int64(0)
	metrics["cache_misses"] = int64(0)
	metrics["cache_hit_ratio"] = float64(0)
	metrics["response_noerror"] = int64(0)
	metrics["response_nxdomain"] = int64(0)
	metrics["response_servfail"] = int64(0)
	metrics["response_refused"] = int64(0)
	metrics["upstream_requests_total"] = int64(0)
	metrics["upstream_errors"] = int64(0)

	// Parse key metrics from Prometheus output
	lines := splitLines(output)
	for _, line := range lines {
		// Skip comments and empty lines
		if len(line) == 0 || line[0] == '#' {
			continue
		}

		// coredns_dns_requests_total
		if containsString(line, "coredns_dns_requests_total") {
			val := parseMetricValue(line)
			metrics["queries_total"] = int64(val)
		}

		// coredns_cache_hits_total
		if containsString(line, "coredns_cache_hits_total") {
			val := parseMetricValue(line)
			metrics["cache_hits"] = int64(val)
		}

		// coredns_cache_misses_total
		if containsString(line, "coredns_cache_misses_total") {
			val := parseMetricValue(line)
			metrics["cache_misses"] = int64(val)
		}

		// coredns_dns_responses_total with rcode
		if containsString(line, "coredns_dns_responses_total") {
			val := parseMetricValue(line)
			switch {
			case containsString(line, "rcode=\"NOERROR\""):
				metrics["response_noerror"] = int64(val)
			case containsString(line, "rcode=\"NXDOMAIN\""):
				metrics["response_nxdomain"] = int64(val)
			case containsString(line, "rcode=\"SERVFAIL\""):
				metrics["response_servfail"] = int64(val)
			case containsString(line, "rcode=\"REFUSED\""):
				metrics["response_refused"] = int64(val)
			}
		}

		// coredns_forward_requests_total
		if containsString(line, "coredns_forward_requests_total") {
			val := parseMetricValue(line)
			metrics["upstream_requests_total"] = int64(val)
		}

		// coredns_forward_healthcheck_failures_total
		if containsString(line, "coredns_forward_healthcheck_failures_total") {
			val := parseMetricValue(line)
			metrics["upstream_errors"] = int64(val)
		}

		// coredns_cache_entries
		if containsString(line, "coredns_cache_entries") {
			val := parseMetricValue(line)
			metrics["cache_size"] = int(val)
		}

		// process_resident_memory_bytes
		if containsString(line, "process_resident_memory_bytes") {
			val := parseMetricValue(line)
			metrics["coredns_memory_bytes"] = int64(val)
		}

		// go_goroutines
		if containsString(line, "go_goroutines") {
			val := parseMetricValue(line)
			metrics["coredns_goroutines"] = int(val)
		}
	}

	// Calculate cache hit ratio
	hits, _ := metrics["cache_hits"].(int64)
	misses, _ := metrics["cache_misses"].(int64)
	if hits+misses > 0 {
		metrics["cache_hit_ratio"] = float64(hits) / float64(hits+misses)
	}

	return metrics
}

// Helper functions for parsing
func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}

func containsString(s, substr string) bool {
	return len(s) >= len(substr) && findString(s, substr) >= 0
}

func findString(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func parseMetricValue(line string) float64 {
	// Find last space and parse the value after it
	lastSpace := -1
	for i := len(line) - 1; i >= 0; i-- {
		if line[i] == ' ' {
			lastSpace = i
			break
		}
	}
	if lastSpace < 0 {
		return 0
	}

	valueStr := line[lastSpace+1:]
	var val float64
	_, _ = fmt.Sscanf(valueStr, "%f", &val)
	return val
}

// handleDNSTest handles dns_test message from Gateway - runs a DNS resolution test
func (w *WebSocketAgent) handleDNSTest(msg GatewayMessage) {
	dnsServer, _ := msg.Data["dns_server"].(string)
	testDomain, _ := msg.Data["test_domain"].(string)
	requestID, _ := msg.Data["request_id"].(string)

	if dnsServer == "" || testDomain == "" || requestID == "" {
		w.sendDNSTestResult(requestID, false, 0, "", "missing required fields")
		return
	}

	// Pick the address to actually dig. When the target is one of THIS host's own
	// addresses, query the resolver over loopback instead of the given IP: the host
	// cannot round-trip a query to its own VPN-facing DNS IP -- dnsmasq answers, but
	// the reply is policy-routed (table 100) out toward the tunnel rather than back to
	// this local socket, so dialing it directly only times out (5s, exit 9) even
	// though the resolver is perfectly healthy. The same resolver answers instantly on
	// loopback, where the reply routes normally. Going straight there avoids both the
	// false failure and the wasted 5s timeout. A remote DNS server is dialled directly.
	queryServer := dnsServer
	if isLocalHostAddress(dnsServer) {
		queryServer = "127.0.0.1"
		logger.Info("DNS test target %s is a local address; querying the resolver via loopback (own VPN IP is not round-trippable from the host)", dnsServer)
	}

	logger.Info("Running DNS test: dig @%s %s (request_id=%s)", queryServer, testDomain, requestID)

	start := time.Now()
	result, err := w.runDNSDig(queryServer, testDomain)
	latencyMS := float64(time.Since(start).Microseconds()) / 1000.0

	if err != nil {
		w.sendDNSTestResult(requestID, false, latencyMS, "", fmt.Sprintf("dig failed: %v", err))
		return
	}
	if result == "" {
		w.sendDNSTestResult(requestID, false, latencyMS, "", "no result from DNS query")
		return
	}

	logger.Info("DNS test success: %s -> %s (%.1fms)", testDomain, result, latencyMS)
	w.sendDNSTestResult(requestID, true, latencyMS, result, "")
}

// runDNSDig runs a single dig against server for domain and returns the first
// non-empty answer line, or an error if dig failed or produced no answer.
func (w *WebSocketAgent) runDNSDig(server, domain string) (string, error) {
	output, err := execCommand("dig", "@"+server, domain, "+short", "+timeout=5", "+tries=1").CombinedOutput()
	if err != nil {
		logger.Warning("DNS test failed: dig @%s %s: %v (output: %s)", server, domain, err, string(output))
		return "", err
	}
	for _, line := range splitLines(string(output)) {
		if line = trimSpace(line); line != "" {
			return line, nil
		}
	}
	return "", nil
}

// isLocalHostAddress reports whether ip is bound on one of this host's interfaces,
// i.e. the DNS test is aimed at the host's own resolver rather than a remote server.
func isLocalHostAddress(ip string) bool {
	target := net.ParseIP(ip)
	if target == nil {
		return false
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return false
	}
	for _, a := range addrs {
		if ipnet, ok := a.(*net.IPNet); ok && ipnet.IP.Equal(target) {
			return true
		}
	}
	return false
}

// sendDNSTestResult sends DNS test result back to Gateway
func (w *WebSocketAgent) sendDNSTestResult(requestID string, success bool, latencyMS float64, result string, errorMsg string) {
	data := map[string]interface{}{
		"request_id": requestID,
		"success":    success,
		"latency_ms": latencyMS,
		"result":     result,
	}
	if errorMsg != "" {
		data["error"] = errorMsg
	}

	msg := GatewayMessage{
		Type:      "dns_test_result",
		AgentID:   w.config.AgentID,
		Timestamp: time.Now(),
		Data:      data,
	}

	if err := w.sendMessage(msg); err != nil {
		logger.Error("Failed to send DNS test result: %v", err)
	}
}

// trimSpace removes leading/trailing whitespace (avoids importing strings)
func trimSpace(s string) string {
	start := 0
	for start < len(s) && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r' || s[start] == '\n') {
		start++
	}
	end := len(s)
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r' || s[end-1] == '\n') {
		end--
	}
	return s[start:end]
}

// coreDNSManagerInitMu guards the lazy creation of w.coreDNSManager: the DNS
// config sync and the service DNS sync run concurrently at connect.
var coreDNSManagerInitMu sync.Mutex

// ensureCoreDNSManager creates the CoreDNS manager on first use. Both DNS
// handlers use it: the service DNS sync used to check for a manager only the
// DNS config sync created, so when it arrived first at connect it took the
// dnsmasq fallback on a CoreDNS host and its service records never reached
// the CoreDNS zones. Not under go test (host apply disabled): a test without
// its own manager keeps the fallback path it mocks.
func (w *WebSocketAgent) ensureCoreDNSManager() *CoreDNSManager {
	coreDNSManagerInitMu.Lock()
	defer coreDNSManagerInitMu.Unlock()
	if w.coreDNSManager == nil && dnsSyncHostApplyEnabled {
		w.coreDNSManager = NewCoreDNSManager()
	}
	return w.coreDNSManager
}

// GetDNSStatus returns current DNS status for status reporting
func (w *WebSocketAgent) GetDNSStatus() map[string]interface{} {
	if w.coreDNSManager == nil {
		return map[string]interface{}{
			"installed": false,
			"running":   false,
			"healthy":   false,
		}
	}
	return w.coreDNSManager.GetStatus()
}
