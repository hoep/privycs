package main

import (
	"context"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// knownSiteWindow: a site seen this shortly before the gateway started was up.
const knownSiteWindow = 30 * time.Minute

// loadKnownSites makes the monitor watch the sites that were connected before
// the gateway started. It only learned a site when it reported, so one that
// went down during a restart was never missed.
func (h *HealthMonitor) loadKnownSites() {
	db := h.getDB()
	if db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	rows, err := db.QueryContext(ctx, `
		SELECT agent_id, COALESCE(agent_hostname, '') FROM agent_configurations
		WHERE status <> 'decommissioned' AND agent_id <> 'privycs-system'
		  AND last_seen > NOW() - $1 * INTERVAL '1 second'`, knownSiteWindow.Seconds())
	err = readRows(rows, err, func() error {
		var agentID, hostname string
		if err := rows.Scan(&agentID, &hostname); err != nil {
			return err
		}
		h.mutex.Lock()
		defer h.mutex.Unlock()
		if _, reported := h.agentLastSeen[agentID]; !reported {
			h.agentLastSeen[agentID] = time.Now()
			h.agentHostnames[agentID] = hostname
		}
		return nil
	})
	if err != nil {
		logger.Error("Failed to load the known sites, one that is down now is not reported: %v", err)
	}
}

// ForgetAgent stops watching a site that was removed: its silence is no outage.
func (h *HealthMonitor) ForgetAgent(agentID string) {
	if h == nil {
		return
	}
	h.mutex.Lock()
	delete(h.agentLastSeen, agentID)
	delete(h.metricsLastSeen, agentID)
	delete(h.agentHostnames, agentID)
	delete(h.alertedAgents, agentID)
	delete(h.alertedMetrics, agentID)
	delete(h.staleChecks, agentID)
	h.mutex.Unlock()
	h.flaps.forget("agent:" + agentID)
}
