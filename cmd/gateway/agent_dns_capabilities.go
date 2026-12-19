package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"
)

// agentDNSCapsSeen holds, per agent, the DNS-stack capability values last
// written to agent_configurations, so heartbeats only write on a change.
var agentDNSCapsSeen sync.Map // agentID -> string fingerprint

// persistAgentDNSCapabilities stores the DNS-stack flags and the CoreDNS
// version an agent reported (registration or heartbeat). Heartbeats carried
// the flags since they were added but the gateway only read them at
// registration, so a CoreDNS installed or upgraded later stayed invisible
// until the next reconnect. The version is only written when the agent sent
// the field (older agents do not), and nothing is written when the values
// equal the last ones written for this agent.
func persistAgentDNSCapabilities(repo repository.WebsocketAuthRepository, agentID string, data map[string]interface{}) error {
	dnsRoutingCapable, _ := data["dns_routing_capable"].(bool)
	coreDNSInstalled, _ := data["coredns_installed"].(bool)
	version, hasVersion := data["coredns_version"].(string)
	if _, hasFlags := data["coredns_installed"]; !hasFlags {
		return nil
	}

	fp := fmt.Sprintf("%t|%t|%t|%s", dnsRoutingCapable, coreDNSInstalled, hasVersion, version)
	if prev, ok := agentDNSCapsSeen.Load(agentID); ok && prev.(string) == fp {
		return nil
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := repo.UpsertAgentDNSCapabilities(ctx, agentID, dnsRoutingCapable, coreDNSInstalled); err != nil {
		return err
	}
	if hasVersion {
		if err := repo.SetAgentCoreDNSVersion(ctx, agentID, version); err != nil {
			return err
		}
	}
	if prev, ok := agentDNSCapsSeen.Load(agentID); ok {
		logger.Info("Agent %s DNS stack changed: %s -> %s (routing|coredns|reports version|version)", agentID, prev, fp)
	}
	agentDNSCapsSeen.Store(agentID, fp)
	return nil
}
