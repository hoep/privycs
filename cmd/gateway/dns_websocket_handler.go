package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// =============================================================================
// DNS WEBSOCKET HANDLER
// =============================================================================
//
// WebSocket handlers for DNS configuration management between Gateway and Agent.
// Gateway pushes DNS configuration to Agents, Agents acknowledge and report metrics.
//
// MESSAGE FLOW:
// 1. Gateway -> Agent: dns_config_sync (push configuration)
// 2. Agent -> Gateway: dns_config_ack (acknowledge sync result)
// 3. Agent -> Gateway: dns_metrics (periodic metrics report)
//
// TRIGGERS FOR CONFIG PUSH:
// - Agent connects/authenticates (initial sync)
// - Admin updates DNS config via API
// - Manual sync triggered via API
// - Config version mismatch detected

// =============================================================================
// DNS CONFIG PUSH (Gateway -> Agent)
// =============================================================================

// PushDNSConfigToAgent sends DNS configuration to a specific agent via WebSocket
func (g *Gateway) PushDNSConfigToAgent(agentID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get DNS configuration for this agent
	dnsRepo := NewDNSRepository(g.dbManager.GetDB())
	config, err := dnsRepo.GetDNSConfigByAgentID(ctx, agentID)
	if err != nil {
		return err
	}

	if config == nil {
		// Not Debug: an agent with no DNS config gets an EMPTY Corefile and its CoreDNS
		// will not start after the next reboot. A silent skip here is precisely why that
		// went unnoticed on agent-privycs-us. ensureDNSConfigForCapableAgent seeds a row
		// for CoreDNS-capable agents before this runs, so reaching this line means the
		// host genuinely does not run the resolver -- worth saying out loud, once.
		logger.Warning("No DNS configuration for agent %s — nothing pushed. If this host runs "+
			"CoreDNS its Corefile is empty and the resolver will not start", agentID)
		return nil
	}

	if !config.IsActive {
		logger.Debug("DNS configuration for agent %s is inactive, skipping push", agentID)
		return nil
	}

	// Find the agent connection
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		logger.Warning("Agent %s not connected, cannot push DNS config", agentID)
		return nil
	}

	// Include global DNS settings (domain suffixes + internal records) in the sync
	globalDNS, globalErr := GetGlobalDNSSettings(ctx, g.dbManager.GetDB())
	var globalDomainSuffix string
	var globalDomainSuffixes []string
	var globalInternalRecords []InternalDNSRecord
	if globalErr != nil {
		// Built-in defaults would replace the configured domain suffixes and
		// internal records on the site.
		return globalErr
	}
	if globalDNS != nil {
		globalDomainSuffix = globalDNS.DomainSuffix
		globalDomainSuffixes = globalDNS.DomainSuffixes
		globalInternalRecords = globalDNS.InternalDNSRecords
	} else {
		globalDomainSuffix = "privycs.internal"
		globalDomainSuffixes = []string{"privycs.internal"}
		globalInternalRecords = []InternalDNSRecord{}
	}
	if len(globalDomainSuffixes) == 0 {
		globalDomainSuffixes = []string{globalDomainSuffix}
	}

	// Merged, precedence-resolved custom DNS records pulled from this agent's
	// AdGuard Home / Pi-hole sync sources (see dns_sync_worker.go). The agent
	// writes these into its dnsmasq config. Domain-routing-covered domains are
	// already excluded by the repository (domain-routing wins).
	customDNSRecords, err := g.getCustomDNSRecordsForSync(ctx, agentID)
	if err != nil {
		return err
	}

	// Build the sync message as GatewayMessage
	syncMsg := GatewayMessage{
		Type:      MessageTypeDNSConfigSync,
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"config_id":               config.ID,
			"config_version":          config.ConfigVersion,
			"upstream_servers":        config.UpstreamServers,
			"cache_enabled":           config.CacheEnabled,
			"cache_ttl_seconds":       config.CacheTTLSeconds,
			"cache_max_size":          config.CacheMaxSize,
			"dnssec_enabled":          config.DNSSECEnabled,
			"logging_enabled":         config.LoggingEnabled,
			"log_queries":             config.LogQueries,
			"custom_zones":            config.CustomZones,
			"search_domains":          config.SearchDomains,
			"coredns_port":            config.CoreDNSPort,
			"coredns_prometheus_port": config.CoreDNSPrometheusPort,
			"coredns_health_port":     config.CoreDNSHealthPort,
			"bind_mode":               config.BindMode,
			"global_domain_suffix":    globalDomainSuffix,
			"global_domain_suffixes":  globalDomainSuffixes,
			"global_internal_records": globalInternalRecords,
			"custom_dns_records":      customDNSRecords,
		},
	}

	// Mark the sync as started BEFORE sending (an ack can arrive before a
	// later write) and only if the row is still the version this payload was
	// built from -- otherwise a newer configuration was saved meanwhile and
	// this payload is stale; the sync worker sends the newer one.
	started, err := dnsRepo.MarkSyncStartedAtVersion(ctx, agentID, config.ConfigVersion)
	if err != nil {
		logger.Error("Failed to mark DNS sync started for agent %s: %v", agentID, err)
		return err
	}
	if !started {
		logger.Info("DNS config for agent %s changed while the push was prepared (version %d) - the newer one is sent next",
			agentID, config.ConfigVersion)
		return nil
	}

	// Send via WebSocket
	if err := agent.SendMessage(syncMsg); err != nil {
		logger.Error("Failed to push DNS config to agent %s: %v", agentID, err)
		// Mark sync as failed in database
		if _, dbErr := dnsRepo.FinishSync(ctx, agentID, "failed", strPtrOrNil(err.Error())); dbErr != nil {
			logger.Error("Failed to mark DNS sync failed for agent %s: %v", agentID, dbErr)
		}
		return err
	}

	logger.Info("DNS config pushed to agent %s (version %d)", agentID, config.ConfigVersion)
	return nil
}

// PushDNSConfigToAllAgents pushes DNS configuration to all connected agents
func (g *Gateway) PushDNSConfigToAllAgents() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	dnsRepo := NewDNSRepository(g.dbManager.GetDB())
	configs, err := dnsRepo.ListPendingSyncDNSConfigs(ctx)
	if err != nil {
		logger.Error("Failed to get pending DNS configs: %v", err)
		return
	}

	for _, config := range configs {
		if err := g.PushDNSConfigToAgent(config.AgentID); err != nil {
			logger.Error("Failed to push DNS config to agent %s: %v", config.AgentID, err)
		}
	}
}

// SyncDNSConfigOnAgentConnect is called when an agent connects to sync DNS config.
//
// It first makes sure the agent HAS a dns_configurations row. Until now one was only
// ever created when an operator opened the DNS settings and hit save, so a freshly
// enrolled agent had none -- PushDNSConfigToAgent then found nil, logged at Debug and
// returned success. The agent's Corefile stayed empty, CoreDNS refused to start after
// the next reboot, and nothing anywhere said so. That is exactly what happened to
// agent-privycs-us; the other four agents worked only because somebody had once
// touched their DNS settings by hand.
//
// Scoped to agents that actually report a CoreDNS install: seeding a row for a host
// that cannot run the resolver would put a phantom "pending sync" in the UI forever.
func (g *Gateway) SyncDNSConfigOnAgentConnect(agentID string) {
	// Small delay to ensure agent is fully initialized
	time.Sleep(500 * time.Millisecond)

	g.ensureDNSConfigForCapableAgent(agentID)

	if err := g.PushDNSConfigToAgent(agentID); err != nil {
		logger.Error("Failed to sync DNS config on agent connect %s: %v", agentID, err)
	}

	// Also push service DNS entries so the agent has service records in its zone files
	g.syncServiceDNSToAgent(agentID)
}

// ensureDNSConfigForCapableAgent seeds a row for an agent that runs CoreDNS but has
// none. Idempotent; a no-op for every agent that already has one.
//
// Seeds the upstreams from global_dns_settings.upstream_forward_servers, NOT from the
// generic 8.8.8.8/1.1.1.1 fallback: the fleet already declares its resolvers there
// (10.100.10.8 / 10.100.11.8 here), and a new agent pointed at Google would silently
// lose every internal name -- split DNS dead, and the failure looks like "the VPN is
// slow" rather than "the resolver is wrong". Without a global setting the list stays
// empty, which since v0.9.6.1 means "automatic": the agent's dnsmasq uses the
// resolvers it discovers on the host.
func (g *Gateway) ensureDNSConfigForCapableAgent(agentID string) {
	db := g.dbManager.GetDB()
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var coreDNSInstalled bool
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(coredns_installed, false) FROM agent_configurations WHERE agent_id = $1`,
		agentID).Scan(&coreDNSInstalled); err != nil || !coreDNSInstalled {
		return
	}

	var exists bool
	if err := db.QueryRowContext(ctx,
		`SELECT EXISTS(SELECT 1 FROM dns_configurations WHERE agent_id = $1)`,
		agentID).Scan(&exists); err != nil || exists {
		return
	}

	// jsonb straight from the global row; NULL/absent means automatic (empty list).
	var upstreams []byte
	if err := db.QueryRowContext(ctx,
		`SELECT COALESCE(upstream_forward_servers, '[]'::jsonb)
		   FROM global_dns_settings ORDER BY id LIMIT 1`).Scan(&upstreams); err != nil {
		upstreams = []byte(`[]`)
	}

	if _, err := db.ExecContext(ctx,
		`INSERT INTO dns_configurations (agent_id, upstream_servers, bind_mode)
		 VALUES ($1, $2::jsonb, COALESCE((SELECT bind_mode FROM global_dns_settings WHERE id = 1), 'internal'))
		 ON CONFLICT (agent_id) DO NOTHING`, agentID, string(upstreams)); err != nil {
		logger.Warning("[DNS] Seeding a DNS configuration for %s failed: %v — its Corefile stays empty", agentID, err)
		return
	}
	logger.Info("[DNS] Seeded a DNS configuration for %s (upstreams %s) — it runs CoreDNS but had none, "+
		"which would have left its Corefile empty", agentID, string(upstreams))
}

// =============================================================================
// DNS CONFIG ACK HANDLER (Agent -> Gateway)
// =============================================================================

// handleDNSConfigAck processes DNS configuration acknowledgment from agent
func (g *Gateway) handleDNSConfigAck(agent *AgentConnection, msg GatewayMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Debug("Received dns_config_ack from agent %s", agent.ID)

	// Parse the acknowledgment
	data := msg.Data
	success, _ := data["success"].(bool)
	configVersion, _ := data["config_version"].(float64)
	errorMsg, _ := data["error"].(string)

	dnsRepo := NewDNSRepository(g.dbManager.GetDB())

	if success {
		// Mark sync as completed. A warning (applied, but the site could not
		// honour every setting, e.g. DNSSEC without DNSSEC support in its
		// dnsmasq) is kept in last_sync_error so the DNS page can show it; the
		// status stays "synced" -- "failed" would make the sync worker resend
		// the same config every 30s.
		if errorMsg != "" {
			logger.Warning("DNS config applied on agent %s with a warning: %s", agent.ID, errorMsg)
		}
		if current, err := dnsRepo.FinishSync(ctx, agent.ID, "synced", strPtrOrNil(errorMsg)); err != nil {
			logger.Error("Failed to mark DNS sync completed for agent %s: %v", agent.ID, err)
		} else if !current {
			logger.Info("DNS config ack from agent %s is for an older push (version %d) - a newer config is pending", agent.ID, int(configVersion))
		} else {
			logger.Info("DNS config sync completed for agent %s (version %d)", agent.ID, int(configVersion))
		}

		// Record audit
		configID := getConfigIDForAgent(ctx, dnsRepo, agent.ID)
		if err := dnsRepo.RecordDNSSyncAudit(ctx, agent.ID, configID, true, 0, nil, nil); err != nil {
			logger.Error("Failed to record DNS sync audit for agent %s: %v", agent.ID, err)
		}
	} else {
		// Mark sync as failed (only for the current push, see FinishSync)
		if _, err := dnsRepo.FinishSync(ctx, agent.ID, "failed", &errorMsg); err != nil {
			logger.Error("Failed to mark DNS sync failed for agent %s: %v", agent.ID, err)
		}
		// CoreDNS not installed is expected for some agents — log as info, not error
		if strings.Contains(errorMsg, "CoreDNS not installed") {
			logger.Info("DNS config sync skipped for agent %s: CoreDNS not installed", agent.ID)
		} else {
			logger.Error("DNS config sync failed for agent %s: %s", agent.ID, errorMsg)
		}

		// Record audit
		configID := getConfigIDForAgent(ctx, dnsRepo, agent.ID)
		if err := dnsRepo.RecordDNSSyncAudit(ctx, agent.ID, configID, false, 0, &errorMsg, nil); err != nil {
			logger.Error("Failed to record DNS sync audit for agent %s: %v", agent.ID, err)
		}
	}
}

// =============================================================================
// DNS METRICS HANDLER (Agent -> Gateway)
// =============================================================================

// handleDNSMetricsReport processes DNS metrics report from agent
func (g *Gateway) handleDNSMetricsReport(agent *AgentConnection, msg GatewayMessage) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	logger.Debug("Received dns_metrics from agent %s", agent.ID)

	// Parse the metrics from message data
	metricsData, err := json.Marshal(msg.Data)
	if err != nil {
		logger.Error("Failed to marshal DNS metrics data from agent %s: %v", agent.ID, err)
		return
	}

	var metrics DNSMetrics
	if err := json.Unmarshal(metricsData, &metrics); err != nil {
		logger.Error("Failed to unmarshal DNS metrics from agent %s: %v", agent.ID, err)
		return
	}

	// Ensure agent ID is set
	metrics.AgentID = agent.ID
	if metrics.RecordedAt.IsZero() {
		metrics.RecordedAt = time.Now()
	}

	// Save metrics to database
	dnsRepo := NewDNSRepository(g.dbManager.GetDB())
	if err := dnsRepo.SaveDNSMetrics(ctx, &metrics); err != nil {
		logger.Error("Failed to save DNS metrics for agent %s: %v", agent.ID, err)
		return
	}

	logger.Debug("DNS metrics saved for agent %s: queries=%d, cache_hit_ratio=%.2f%%",
		agent.ID, metrics.QueriesTotal, metrics.CacheHitRatio*100)

	// Broadcast to frontend for real-time dashboard updates
	g.broadcastDNSMetricsUpdate(agent.ID, &metrics)
}

// =============================================================================
// FRONTEND BROADCAST
// =============================================================================

// broadcastDNSMetricsUpdate broadcasts DNS metrics to frontend clients
func (g *Gateway) broadcastDNSMetricsUpdate(agentID string, metrics *DNSMetrics) {
	broadcastMsg := map[string]interface{}{
		"type":      "dns_metrics_update",
		"agent_id":  agentID,
		"metrics":   metrics,
		"timestamp": time.Now().Unix(),
	}

	// Use existing broadcast mechanism
	g.BroadcastToFrontendClients(broadcastMsg)
}

// =============================================================================
// HELPER FUNCTIONS
// =============================================================================

// getCustomDNSRecordsForSync returns the merged, precedence-resolved custom DNS
// record set for an agent, in the shared dns_config_sync contract shape
// ([{domain,type,value,is_wildcard}]). Always returns a non-nil slice so the
// JSON field serializes as [] rather than null. The site replaces its records
// with this set, so an incomplete read is an error and nothing is pushed.
func (g *Gateway) getCustomDNSRecordsForSync(ctx context.Context, agentID string) ([]map[string]interface{}, error) {
	out := make([]map[string]interface{}, 0)

	repo := repository.NewDNSSyncRepository(g.dbManager.GetDB())
	records, err := repo.ListMergedRecordsForAgent(ctx, agentID)
	if err != nil {
		return nil, fmt.Errorf("custom DNS records of agent %s: %w", agentID, err)
	}

	for _, rec := range records {
		out = append(out, map[string]interface{}{
			"domain":      rec.Domain,
			"type":        rec.RecordType,
			"value":       rec.Value,
			"is_wildcard": rec.IsWildcard,
		})
	}

	// Web Access reverse-proxy FQDNs: VPN clients must resolve them INTERNALLY to
	// the proxy agent (the one whose public_fqdn == the resource's base_domain), so
	// traffic reaches the reverse proxy over the tunnel instead of hair-pinning out
	// via the public Cloudflare records. Appended to every agent's config so any
	// VPN client, on any agent, resolves them the same way.
	webAccess, err := g.getWebAccessDNSRecordsForSync(ctx)
	if err != nil {
		return nil, err
	}
	return append(out, webAccess...), nil
}

// getWebAccessDNSRecordsForSync returns A records that map each active Web Access
// resource FQDN (subdomain.base_domain) to the internal service IP of the agent
// hosting its reverse proxy. The hosting agent is the one whose public_fqdn equals
// the resource's base_domain; its dns_ipv4_primary is the internal address VPN
// clients use to reach the proxy over the tunnel. Rows without a resolvable internal
// IP are skipped.
func (g *Gateway) getWebAccessDNSRecordsForSync(ctx context.Context) ([]map[string]interface{}, error) {
	out := make([]map[string]interface{}, 0)

	rows, err := g.dbManager.GetDB().QueryContext(ctx, `
		SELECT r.subdomain, d.base_domain, a.dns_ipv4_primary
		FROM web_access_resources r
		JOIN web_access_domains d ON r.domain_id = d.id
		JOIN agent_configurations a ON a.public_fqdn = d.base_domain
		WHERE r.is_active = true
		  AND d.is_active = true
		  AND COALESCE(a.dns_ipv4_primary, '') <> ''
		ORDER BY 2, 1, 3`)
	if err = readRows(rows, err, func() error {
		var subdomain, baseDomain, internalIP string
		if err := rows.Scan(&subdomain, &baseDomain, &internalIP); err != nil {
			return err
		}
		out = append(out, map[string]interface{}{
			"domain":      subdomain + "." + baseDomain,
			"type":        "A",
			"value":       internalIP,
			"is_wildcard": false,
		})
		return nil
	}); err != nil {
		return nil, fmt.Errorf("web access DNS records: %w", err)
	}
	return out, nil
}

// getConfigIDForAgent retrieves the config ID for an agent (for audit logging)
func getConfigIDForAgent(ctx context.Context, repo *DNSRepository, agentID string) *int {
	config, err := repo.GetDNSConfigByAgentID(ctx, agentID)
	if err != nil || config == nil {
		return nil
	}
	return &config.ID
}

// DNSConfigSyncWorker periodically checks for pending DNS config syncs
func (g *Gateway) StartDNSConfigSyncWorker() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	logger.Info("[DNS] DNS config sync worker started (30s interval)")

	for range ticker.C {
		g.PushDNSConfigToAllAgents()
	}
}

// =============================================================================
// DEBOUNCED DNS SYNC (for namespace/veth changes)
// =============================================================================
//
// When namespaces are created/destroyed, the CoreDNS Corefile needs to be
// regenerated to include new veth IPs in the bind directive.
// This debounce mechanism batches multiple changes into one sync to avoid
// excessive CoreDNS reloads during mass reconnects.

// debouncedDNSSyncRequest tracks pending DNS sync requests per agent
type debouncedDNSSyncRequest struct {
	timer   *time.Timer
	agentID string
	cancel  chan struct{}
}

// debouncedDNSSyncs tracks all pending debounced sync requests
var debouncedDNSSyncs = make(map[string]*debouncedDNSSyncRequest)
var debouncedDNSSyncsMutex = &sync.Mutex{}

// RequestDebouncedDNSSync requests a DNS config sync with debouncing
// Multiple requests within the debounce period are batched into one sync
// This is triggered after namespace creation to update CoreDNS bind IPs
func (g *Gateway) RequestDebouncedDNSSync(agentID string) {
	const debounceDelay = 5 * time.Second

	debouncedDNSSyncsMutex.Lock()
	defer debouncedDNSSyncsMutex.Unlock()

	// Cancel existing timer if present
	if existing, ok := debouncedDNSSyncs[agentID]; ok {
		existing.timer.Stop()
		close(existing.cancel)
	}

	// Create new debounced request
	cancel := make(chan struct{})
	timer := time.AfterFunc(debounceDelay, func() {
		debouncedDNSSyncsMutex.Lock()
		delete(debouncedDNSSyncs, agentID)
		debouncedDNSSyncsMutex.Unlock()

		select {
		case <-cancel:
			return
		default:
			logger.Info("Executing debounced DNS sync for agent %s (veth changes detected)", agentID)
			if err := g.PushDNSConfigToAgent(agentID); err != nil {
				logger.Error("Debounced DNS sync failed for agent %s: %v", agentID, err)
			}
		}
	})

	debouncedDNSSyncs[agentID] = &debouncedDNSSyncRequest{
		timer:   timer,
		agentID: agentID,
		cancel:  cancel,
	}

	logger.Debug("DNS sync requested for agent %s (debounced, will execute in %v)", agentID, debounceDelay)
}

// =============================================================================
// DNS TEST (Gateway -> Agent -> Gateway round-trip)
// =============================================================================

// DNSTestResult represents the result of a DNS resolution test
type DNSTestResult struct {
	Success   bool    `json:"success"`
	LatencyMS float64 `json:"latency_ms"`
	Result    string  `json:"result"`
	Error     string  `json:"error,omitempty"`
}

// pendingDNSTests stores channels waiting for DNS test results, keyed by request_id
var pendingDNSTests = make(map[string]chan DNSTestResult)
var pendingDNSTestsMutex = &sync.Mutex{}

// SendDNSTestToAgent sends a DNS test command to an agent and waits for result
func (g *Gateway) SendDNSTestToAgent(agentID string, dnsServer string, testDomain string) (*DNSTestResult, error) {
	g.agentsMutex.RLock()
	agent, exists := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !exists || agent == nil {
		return nil, fmt.Errorf("agent %s not connected", agentID)
	}

	requestID := fmt.Sprintf("dns-test-%s-%d", agentID, time.Now().UnixNano())

	// Register result channel before sending
	resultCh := make(chan DNSTestResult, 1)
	pendingDNSTestsMutex.Lock()
	pendingDNSTests[requestID] = resultCh
	pendingDNSTestsMutex.Unlock()

	// Clean up on exit
	defer func() {
		pendingDNSTestsMutex.Lock()
		delete(pendingDNSTests, requestID)
		pendingDNSTestsMutex.Unlock()
	}()

	// Send dns_test message to agent
	msg := GatewayMessage{
		Type:      MessageTypeDNSTest,
		AgentID:   agentID,
		Timestamp: time.Now(),
		RequestID: requestID,
		Data: map[string]interface{}{
			"dns_server":  dnsServer,
			"test_domain": testDomain,
			"request_id":  requestID,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		return nil, fmt.Errorf("failed to send DNS test to agent: %w", err)
	}

	// Wait for result with timeout
	select {
	case result := <-resultCh:
		return &result, nil
	case <-time.After(10 * time.Second):
		return nil, fmt.Errorf("DNS test timed out after 10s")
	}
}

// handleDNSTestResult processes dns_test_result messages from agent
func (g *Gateway) handleDNSTestResult(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		logger.Warning("Received dns_test_result without request_id from agent %s", agent.ID)
		return
	}

	pendingDNSTestsMutex.Lock()
	ch, exists := pendingDNSTests[requestID]
	pendingDNSTestsMutex.Unlock()

	if !exists {
		logger.Warning("Received dns_test_result for unknown request_id %s from agent %s", requestID, agent.ID)
		return
	}

	result := DNSTestResult{
		Success: false,
	}

	if success, ok := msg.Data["success"].(bool); ok {
		result.Success = success
	}
	if latency, ok := msg.Data["latency_ms"].(float64); ok {
		result.LatencyMS = latency
	}
	if res, ok := msg.Data["result"].(string); ok {
		result.Result = res
	}
	if errMsg, ok := msg.Data["error"].(string); ok {
		result.Error = errMsg
	}

	// Non-blocking send
	select {
	case ch <- result:
	default:
	}
}

// strPtrOrNil returns nil for an empty string (stored as NULL).
func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
