package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// ServiceDNSEntry represents a single DNS entry sent to agents
type ServiceDNSEntry struct {
	ServiceID  int    `json:"service_id"`
	DNSName    string `json:"dns_name"`
	InternalIP string `json:"internal_ip"`
}

// ServiceHealthCheckEntry represents a single health check request sent to agents
type ServiceHealthCheckEntry struct {
	ServiceID      int    `json:"service_id"`
	InternalIP     string `json:"internal_ip"`
	Port           int    `json:"port"`
	CheckType      string `json:"check_type"`
	CheckPath      string `json:"check_path,omitempty"`
	TimeoutSeconds int    `json:"timeout_seconds"`
	Protocol       string `json:"protocol"`
	SkipTLS        bool   `json:"skip_tls,omitempty"`
}

// syncServiceDNSToAllAgents sends DNS entries to all connected agents
func (g *Gateway) syncServiceDNSToAllAgents() {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	for id := range g.agents {
		agentIDs = append(agentIDs, id)
	}
	g.agentsMutex.RUnlock()

	for _, agentID := range agentIDs {
		g.syncServiceDNSToAgent(agentID)
	}
}

// detectGatewayIP reads the internal IP of the gateway server from the database.
// It first looks for a "gateway" hostname in global_dns_settings.internal_dns_records,
// then falls back to agent_configurations.dns_ipv4_primary for the system agent.
// This is the IP where Nginx runs and where all service DNS names should resolve to.
func detectGatewayIP(ctx context.Context, db *sql.DB) string {
	// Strategy 1: Look for "gateway" record in global internal DNS records
	settings, err := GetGlobalDNSSettings(ctx, db)
	if err == nil {
		for _, rec := range settings.InternalDNSRecords {
			if rec.Hostname == "gateway" && rec.Type == "A" && rec.IP != "" {
				return rec.IP
			}
		}
	}

	// Strategy 2: Read dns_ipv4_primary from the system agent's configuration
	var ip string
	err = repository.NewServiceDiscoverySQL(db).GetSystemAgentDNSIPv4Row(ctx).Scan(&ip)
	if err == nil && ip != "" {
		return ip
	}

	return ""
}

// syncServiceDNSToAgent sends all active service DNS entries to a specific agent
func (g *Gateway) syncServiceDNSToAgent(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	services, err := repo.GetAllActiveServicesForDNS(ctx)
	if err != nil {
		logger.Error("Failed to get services for DNS sync: %v", err)
		return
	}

	// Build DNS entry list
	entries := make([]ServiceDNSEntry, 0, len(services))
	for _, svc := range services {
		entries = append(entries, ServiceDNSEntry{
			ServiceID:  svc.ID,
			DNSName:    svc.DNSName,
			InternalIP: svc.InternalIP,
		})
	}

	g.agentsMutex.RLock()
	_, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !connected {
		logger.Warning("Agent %s not connected, service DNS sync deferred", agentID)
		return
	}

	// Read domain suffixes from global DNS settings (configurable via /settings/dns)
	globalDNS, err := GetGlobalDNSSettings(ctx, g.dbManager.GetDB())
	domainSuffix := "privycs.internal" // fallback default
	domainSuffixes := []string{"privycs.internal"}
	var globalRecords []InternalDNSRecord
	if err == nil && globalDNS.DomainSuffix != "" {
		domainSuffix = globalDNS.DomainSuffix
		domainSuffixes = globalDNS.DomainSuffixes
		globalRecords = globalDNS.InternalDNSRecords
	} else if err != nil {
		logger.Warning("Failed to read global DNS settings, using default domain suffix: %v", err)
	}
	if len(domainSuffixes) == 0 {
		domainSuffixes = []string{domainSuffix}
	}

	// Read the gateway's internal IP from DB — this is where Nginx runs and terminates TLS.
	// All service DNS names must resolve to this IP so clients hit Nginx, which
	// then reverse-proxies to the actual service internal_ip:port.
	nginxIP := detectGatewayIP(ctx, g.dbManager.GetDB())
	if nginxIP == "" {
		logger.Warning("Could not detect gateway IP for Nginx proxy, service DNS entries will use service IPs directly")
	}

	// TRACKED dispatch. This was fire-and-forget: the frame went out and only a send
	// error was logged, so a push that never landed left split-DNS STALE on the
	// agent -- invisible until an internal name stopped resolving, or resolved to an
	// IP that had moved. The command is now persisted BEFORE it leaves the gateway
	// and its outcome recorded.
	//
	// It is TRACKED but never auto-replayed (dlqNeverRetryCommandTypes): the payload
	// is a derived aggregate over shared rows with no per-agent desired state and no
	// version stamp, so no honest fence exists for it yet. See the blacklist entry
	// for the full reasoning and what building one would take.
	//
	// RULE D: this function only READS -- it writes no expected state at all, before
	// or after -- so the inline completion hook has nothing to clobber.
	if _, err := g.DispatchTrackedCommand(ctx, TrackedDispatchRequest{
		CommandType: CommandTypeServiceDNSSync,
		Payload: serviceDNSCommandPayload(
			entries, domainSuffix, domainSuffixes, globalRecords, nginxIP),
		AgentID:  agentID,
		UserID:   trackedRouterPushInitiatorUserID,
		Username: trackedRouterPushInitiatorUsername,
	}); err != nil {
		logger.Error("Failed to send service DNS sync to agent %s: %v", agentID, err)
		return
	}

	logger.Info("Sent service DNS sync to agent %s: %d entries (suffix: %s)", agentID, len(entries), domainSuffix)
}

// rebuildWebPKINginx triggers Nginx reverse proxy rebuild with current services and certs.
// Called after service create/update/delete to keep Nginx config in sync.
func (g *Gateway) rebuildWebPKINginx() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := DeployWebPKINginx(ctx, g.dbManager.GetDB()); err != nil {
		logger.Error("Failed to rebuild Web PKI Nginx config: %v", err)
	}
}

// triggerHealthChecksForAgent sends health check requests to a specific agent
func (g *Gateway) triggerHealthChecksForAgent(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	services, err := repo.GetServicesForHealthCheck(ctx)
	if err != nil {
		logger.Error("Failed to get services for health check: %v", err)
		return
	}

	if len(services) == 0 {
		return
	}

	checks := make([]ServiceHealthCheckEntry, 0, len(services))
	for _, svc := range services {
		checks = append(checks, ServiceHealthCheckEntry{
			ServiceID:      svc.ID,
			InternalIP:     svc.InternalIP,
			Port:           svc.Port,
			CheckType:      svc.HealthCheckType,
			CheckPath:      svc.HealthCheckPath,
			TimeoutSeconds: svc.HealthCheckTimeoutSecs,
			Protocol:       svc.Protocol,
			SkipTLS:        svc.HealthCheckSkipTLS,
		})
	}

	g.agentsMutex.RLock()
	agent, connected := g.agents[agentID]
	g.agentsMutex.RUnlock()

	if !connected {
		return
	}

	msg := GatewayMessage{
		Type:      "service_health_check",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"checks": checks,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		if isClosedConnErr(err) {
			logger.Debug("Skipped health check request to reconnecting agent %s: %v", agentID, err)
		} else {
			logger.Error("Failed to send health check request to agent %s: %v", agentID, err)
		}
		return
	}

	logger.Debug("Sent health check request to agent %s: %d checks", agentID, len(checks))
}

// triggerHealthCheckForService triggers a health check for a specific service across all agents
func (g *Gateway) triggerHealthCheckForService(svc *Service) {
	check := ServiceHealthCheckEntry{
		ServiceID:      svc.ID,
		InternalIP:     svc.InternalIP,
		Port:           svc.Port,
		CheckType:      svc.HealthCheckType,
		CheckPath:      svc.HealthCheckPath,
		TimeoutSeconds: svc.HealthCheckTimeoutSecs,
		Protocol:       svc.Protocol,
		SkipTLS:        svc.HealthCheckSkipTLS,
	}

	g.agentsMutex.RLock()
	agents := make([]*AgentConnection, 0, len(g.agents))
	for _, agent := range g.agents {
		agents = append(agents, agent)
	}
	g.agentsMutex.RUnlock()

	for _, agent := range agents {
		msg := GatewayMessage{
			Type:      "service_health_check",
			AgentID:   agent.ID,
			Timestamp: time.Now(),
			Data: map[string]interface{}{
				"checks": []ServiceHealthCheckEntry{check},
			},
		}

		if err := agent.SendMessage(msg); err != nil {
			if isClosedConnErr(err) {
				logger.Debug("Skipped health check to reconnecting agent %s: %v", agent.ID, err)
			} else {
				logger.Error("Failed to send health check to agent %s: %v", agent.ID, err)
			}
		}
	}
}

// handleServiceHealthResult processes health check results from an agent
func (g *Gateway) handleServiceHealthResult(agent *AgentConnection, msg GatewayMessage) {
	resultsRaw, ok := msg.Data["results"]
	if !ok {
		logger.Error("Invalid service_health_result - missing results field")
		return
	}

	resultsJSON, err := json.Marshal(resultsRaw)
	if err != nil {
		logger.Error("Failed to marshal health results: %v", err)
		return
	}

	var results []struct {
		ServiceID      int    `json:"service_id"`
		Status         string `json:"status"`
		ResponseTimeMs *int   `json:"response_time_ms,omitempty"`
		Error          string `json:"error"`
	}

	if err := json.Unmarshal(resultsJSON, &results); err != nil {
		logger.Error("Failed to unmarshal health results: %v", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	broadcastResults := make([]map[string]interface{}, 0, len(results))
	for _, result := range results {
		if err := repo.RecordHealthResult(ctx, result.ServiceID, agent.ID, result.Status, result.ResponseTimeMs, result.Error); err != nil {
			logger.Error("Failed to record health result for service %d: %v", result.ServiceID, err)
			continue
		}
		entry := map[string]interface{}{
			"service_id": result.ServiceID,
			"status":     result.Status,
			"error":      result.Error,
			"checked_at": time.Now().UTC().Format(time.RFC3339),
		}
		if result.ResponseTimeMs != nil {
			entry["response_time_ms"] = *result.ResponseTimeMs
		}
		broadcastResults = append(broadcastResults, entry)
	}

	// Broadcast health results to all connected frontend clients
	if len(broadcastResults) > 0 {
		g.BroadcastToFrontendClients(map[string]interface{}{
			"type":    "service_health_update",
			"results": broadcastResults,
		})
	}

	logger.Debug("Processed %d health check results from agent %s", len(results), agent.ID)
}
