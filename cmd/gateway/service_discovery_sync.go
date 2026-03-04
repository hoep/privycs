package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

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

// syncServiceDNSToAgent sends all active service DNS entries to a specific agent
func (g *Gateway) syncServiceDNSToAgent(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	services, err := repo.GetAllActiveServicesForDNS(ctx)
	if err != nil {
		log.Printf("ERROR: Failed to get services for DNS sync: %v", err)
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
	agent, connected := g.agents[agentID]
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

	msg := GatewayMessage{
		Type:      "service_dns_sync",
		AgentID:   agentID,
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"dns_entries":            entries,
			"domain_suffix":          domainSuffix,
			"domain_suffixes":        domainSuffixes,
			"global_internal_records": globalRecords,
		},
	}

	if err := agent.SendMessage(msg); err != nil {
		log.Printf("ERROR: Failed to send service DNS sync to agent %s: %v", agentID, err)
		return
	}

	logger.Info("Sent service DNS sync to agent %s: %d entries (suffix: %s)", agentID, len(entries), domainSuffix)
}

// triggerHealthChecksForAgent sends health check requests to a specific agent
func (g *Gateway) triggerHealthChecksForAgent(agentID string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	repo := NewServiceDiscoveryRepository(g.dbManager.GetDB())
	services, err := repo.GetServicesForHealthCheck(ctx)
	if err != nil {
		log.Printf("ERROR: Failed to get services for health check: %v", err)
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
		log.Printf("ERROR: Failed to send health check request to agent %s: %v", agentID, err)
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
			log.Printf("ERROR: Failed to send health check to agent %s: %v", agent.ID, err)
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
	for _, result := range results {
		if err := repo.RecordHealthResult(ctx, result.ServiceID, agent.ID, result.Status, result.ResponseTimeMs, result.Error); err != nil {
			logger.Error("Failed to record health result for service %d: %v", result.ServiceID, err)
		}
	}

	logger.Debug("Processed %d health check results from agent %s", len(results), agent.ID)
}
