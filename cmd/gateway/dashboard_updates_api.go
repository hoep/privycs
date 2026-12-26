package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
	"sync"
	"time"

	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/pkg/logger"

	"os"
	"path/filepath"
)

// DashboardUpdatesSummary holds update counts for one system (gateway or agent)
type DashboardUpdatesSummary struct {
	AgentID              string `json:"agent_id"`
	AgentName            string `json:"agent_name"`
	SystemUpdates        int    `json:"system_updates"`
	PackageManager       string `json:"package_manager,omitempty"`
	CrowdSecUpdate       bool   `json:"crowdsec_update"`
	CrowdSecVersion      string `json:"crowdsec_version,omitempty"`
	SuricataUpdate       bool   `json:"suricata_update"`
	SuricataVersion      string `json:"suricata_version,omitempty"`
	RulesetStale         bool   `json:"ruleset_stale"`
	LastChecked          string `json:"last_checked"`
	Online               bool   `json:"online"`
	AgentUpdateAvailable bool   `json:"agent_update_available"`
	AgentVersion         string `json:"agent_version,omitempty"`
	LatestAgentVersion   string `json:"latest_agent_version,omitempty"`
}

// dashboardUpdatesStore stores per-agent update summaries
var dashboardUpdatesStore struct {
	sync.RWMutex
	agents map[string]*DashboardUpdatesSummary
	// Gateway's own summary
	gateway     *DashboardUpdatesSummary
	lastGateway time.Time
}

func init() {
	dashboardUpdatesStore.agents = make(map[string]*DashboardUpdatesSummary)
}

// handleUpdatesSummary processes updates_summary messages from agents
func (g *Gateway) handleUpdatesSummary(agent *AgentConnection, msg GatewayMessage) {
	summaryRaw, ok := msg.Data["summary"]
	if !ok {
		return
	}

	// Re-marshal and unmarshal to proper struct
	summaryBytes, err := json.Marshal(summaryRaw)
	if err != nil {
		logger.Info("[DASHBOARD-UPDATES] Failed to marshal updates_summary from %s: %v", agent.ID, err)
		return
	}

	var summary DashboardUpdatesSummary
	if err := json.Unmarshal(summaryBytes, &summary); err != nil {
		logger.Info("[DASHBOARD-UPDATES] Failed to unmarshal updates_summary from %s: %v", agent.ID, err)
		return
	}

	summary.AgentID = agent.ID
	summary.AgentName = g.resolveAgentDisplayName(agent.ID)
	summary.Online = true

	dashboardUpdatesStore.Lock()
	dashboardUpdatesStore.agents[agent.ID] = &summary
	dashboardUpdatesStore.Unlock()

	logger.Info("[DASHBOARD-UPDATES] Stored summary for %s: %d system, crowdsec=%v, suricata=%v",
		agent.ID, summary.SystemUpdates, summary.CrowdSecUpdate, summary.SuricataUpdate)
}

// HandleDashboardUpdates returns update summaries for all agents + gateway
// GET /api/v1/dashboard/updates
func (g *Gateway) HandleDashboardUpdates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	// Force refresh if ?refresh=true query param, otherwise check hourly cache
	forceRefresh := r.URL.Query().Get("refresh") == "true"

	dashboardUpdatesStore.RLock()
	needsRefresh := dashboardUpdatesStore.gateway == nil ||
		time.Since(dashboardUpdatesStore.lastGateway) > 1*time.Hour ||
		forceRefresh
	dashboardUpdatesStore.RUnlock()

	if needsRefresh {
		g.refreshGatewayUpdatesSummary()
	}

	// On force refresh, also trigger all connected agents to re-check
	if forceRefresh {
		g.triggerAgentUpdatesRefresh()
	}

	// Build response - include ALL known agents, not just those that reported
	dashboardUpdatesStore.RLock()
	agentSummaries := make(map[string]*DashboardUpdatesSummary)
	for k, v := range dashboardUpdatesStore.agents {
		copy := *v
		agentSummaries[k] = &copy
	}
	dashboardUpdatesStore.RUnlock()

	var result []DashboardUpdatesSummary

	// Gateway first
	dashboardUpdatesStore.RLock()
	if dashboardUpdatesStore.gateway != nil {
		gw := *dashboardUpdatesStore.gateway
		gw.Online = true
		result = append(result, gw)
	}
	dashboardUpdatesStore.RUnlock()

	// All known agents from DB (including offline ones)
	latestAgentVersion := getLatestAgentVersion()
	rows, err := repository.NewDashboardSQL(g.dbManager.GetDB()).ListAgentVersionsRows(ctx)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var agentID, displayName, agentVer string
			if err := rows.Scan(&agentID, &displayName, &agentVer); err != nil {
				continue
			}
			agentOutdated := agentVer != "" && latestAgentVersion != "" && agentVer != latestAgentVersion
			if s, ok := agentSummaries[agentID]; ok {
				// Has reported data
				s.AgentName = displayName
				s.AgentVersion = agentVer
				s.LatestAgentVersion = latestAgentVersion
				s.AgentUpdateAvailable = agentOutdated
				if agent := g.GetAgentByID(agentID); agent != nil {
					s.Online = true
				} else {
					s.Online = false
				}
				result = append(result, *s)
				delete(agentSummaries, agentID)
			} else {
				// No data yet - show as placeholder
				online := g.GetAgentByID(agentID) != nil
				result = append(result, DashboardUpdatesSummary{
					AgentID:              agentID,
					AgentName:            displayName,
					Online:               online,
					AgentVersion:         agentVer,
					LatestAgentVersion:   latestAgentVersion,
					AgentUpdateAvailable: agentOutdated,
				})
			}
		}
	}
	logIncompleteRead("the site versions", rows, err)

	// Any remaining agents not in DB
	for _, s := range agentSummaries {
		if agent := g.GetAgentByID(s.AgentID); agent != nil {
			s.Online = true
		} else {
			s.Online = false
		}
		result = append(result, *s)
	}

	// Calculate totals
	totalSystem := 0
	totalSecurity := 0
	for _, s := range result {
		totalSystem += s.SystemUpdates
		if s.CrowdSecUpdate {
			totalSecurity++
		}
		if s.SuricataUpdate {
			totalSecurity++
		}
		if s.RulesetStale {
			totalSecurity++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":        true,
		"systems":        result,
		"total_system":   totalSystem,
		"total_security": totalSecurity,
		"total_systems":  len(result),
	})
}

// triggerAgentUpdatesRefresh sends refresh_updates_summary command to all connected agents
func (g *Gateway) triggerAgentUpdatesRefresh() {
	g.agentsMutex.RLock()
	agentIDs := make([]string, 0, len(g.agents))
	for id := range g.agents {
		agentIDs = append(agentIDs, id)
	}
	g.agentsMutex.RUnlock()

	for _, agentID := range agentIDs {
		go func(id string) {
			_, err := g.SendCommandAndWait(id, "refresh_updates_summary", nil, 60*time.Second)
			if err != nil {
				logger.Info("[DASHBOARD-UPDATES] Failed to trigger refresh on %s: %v", id, err)
			}
		}(agentID)
	}
	logger.Info("[DASHBOARD-UPDATES] Triggered refresh on %d connected agents", len(agentIDs))
}

// getLatestAgentVersion returns the version of the published agent binary, or the
// one in the .version-agent file where no published version is recorded.
func getLatestAgentVersion() string {
	if v, _ := publishedAgentVersion(); v != "" {
		return v
	}
	// Look for .version-agent relative to the binary location
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	baseDir := filepath.Dir(filepath.Dir(exe)) // bin/ -> project root
	// #nosec G304 -- gateway-internal file path, not unsanitized external input
	data, err := os.ReadFile(filepath.Join(baseDir, ".version-agent"))
	if err != nil {
		// Fallback: try current working directory
		data, err = os.ReadFile(".version-agent")
		if err != nil {
			return ""
		}
	}
	return strings.TrimSpace(string(data))
}

// gatewayAptVersions returns installed and candidate versions from apt-cache policy for a package
func gatewayAptVersions(pkg string) (installed, candidate string) {
	// #nosec G204 -- command name is a constant; arguments are validated or internally-derived identifiers (interface/namespace/path/service/table), not unsanitized end-user input
	cmd := exec.Command("apt-cache", "policy", pkg)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", ""
	}
	for _, line := range strings.Split(string(output), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Installed:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "Installed:"))
			if v != "(none)" {
				installed = v
			}
		}
		if strings.HasPrefix(line, "Candidate:") {
			candidate = strings.TrimSpace(strings.TrimPrefix(line, "Candidate:"))
		}
	}
	return
}

// resolveAgentDisplayName looks up the agent hostname from the database
func (g *Gateway) resolveAgentDisplayName(agentID string) string {
	var name string
	err := repository.NewDashboardSQL(g.dbManager.GetDB()).
		GetAgentDisplayNameRow(context.Background(), agentID).Scan(&name)
	if err != nil {
		return agentID
	}
	return name
}

// refreshGatewayUpdatesSummary checks the gateway server's own updates
func (g *Gateway) refreshGatewayUpdatesSummary() {
	logger.Info("[DASHBOARD-UPDATES] Refreshing gateway update summary")

	summary := &DashboardUpdatesSummary{
		AgentID:     "gateway",
		AgentName:   "Gateway Server",
		LastChecked: time.Now().Format(time.RFC3339),
		Online:      true,
	}

	// System updates
	if _, err := exec.LookPath("apt"); err == nil {
		summary.PackageManager = "apt"
		cmd := exec.Command("apt", "list", "--upgradable")
		output, err := cmd.CombinedOutput()
		if err == nil {
			count := 0
			for _, line := range strings.Split(string(output), "\n") {
				if strings.Contains(line, "upgradable") {
					count++
				}
			}
			summary.SystemUpdates = count
		}
	}

	// CrowdSec (use apt-cache for consistent installed vs candidate comparison)
	if _, err := exec.LookPath("cscli"); err == nil {
		installed, candidate := gatewayAptVersions("crowdsec")
		if installed != "" {
			summary.CrowdSecVersion = installed
			if candidate != "" && candidate != installed {
				summary.CrowdSecUpdate = true
			}
		}
	}

	// Suricata (use apt-cache for consistent installed vs candidate comparison)
	if _, err := exec.LookPath("suricata"); err == nil {
		installed, candidate := gatewayAptVersions("suricata")
		if installed != "" {
			summary.SuricataVersion = installed
			if candidate != "" && candidate != installed {
				summary.SuricataUpdate = true
			}
		}
		// Check ruleset age
		info, err := exec.Command("stat", "-c", "%Y", "/var/lib/suricata/rules/suricata.rules").Output()
		if err == nil {
			modTimeStr := strings.TrimSpace(string(info))
			var modTime int64
			_, _ = fmt.Sscan(modTimeStr, &modTime)
			if modTime > 0 && time.Since(time.Unix(modTime, 0)) > 24*time.Hour {
				summary.RulesetStale = true
			}
		}
	}

	dashboardUpdatesStore.Lock()
	dashboardUpdatesStore.gateway = summary
	dashboardUpdatesStore.lastGateway = time.Now()
	dashboardUpdatesStore.Unlock()

	logger.Info("[DASHBOARD-UPDATES] Gateway summary: %d system, crowdsec=%v, suricata=%v",
		summary.SystemUpdates, summary.CrowdSecUpdate, summary.SuricataUpdate)
}
