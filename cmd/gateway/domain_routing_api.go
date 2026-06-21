package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
	"github.com/hoep/privycs/internal/gateway/repository"
	"github.com/hoep/privycs/internal/gateway/services"
	"github.com/hoep/privycs/pkg/logger"
)

// ============================================================================
// DOMAIN ROUTING API HANDLERS
// ============================================================================
//
// REST API for managing domain-based VPN routing groups and rules.
// Enables routing traffic for specific domains (e.g., Netflix, Disney+)
// through designated VPN exit points.
//
// Endpoints:
//   GET    /api/v1/domain-routing/agents/{agentId}/groups    - list groups
//   POST   /api/v1/domain-routing/agents/{agentId}/groups    - create group
//   GET    /api/v1/domain-routing/groups/{id}                - get group
//   PUT    /api/v1/domain-routing/groups/{id}                - update group
//   DELETE /api/v1/domain-routing/groups/{id}                - delete group
//   POST   /api/v1/domain-routing/groups/{id}/rules          - add rule
//   DELETE /api/v1/domain-routing/rules/{id}                 - remove rule
//   POST   /api/v1/domain-routing/groups/{id}/sync           - force sync
//   GET    /api/v1/domain-routing/presets                    - list presets
//   POST   /api/v1/domain-routing/agents/{agentId}/from-preset - create from preset

// DomainRoutingGroupRequest represents a create/update request
type DomainRoutingGroupRequest struct {
	GroupName                 string `json:"group_name"`
	Description               string `json:"description"`
	ExitProtocol              string `json:"exit_protocol"`
	ExitID                    int    `json:"exit_id"`
	Enabled                   *bool  `json:"enabled,omitempty"`
	DnsInterceptEnabled       *bool  `json:"dns_intercept_enabled,omitempty"`
	AutoResolveEnabled        *bool  `json:"auto_resolve_enabled,omitempty"`
	ConntrackDiscoveryEnabled *bool  `json:"conntrack_discovery_enabled,omitempty"`
}

// DomainRoutingRuleRequest represents a domain rule add request
type DomainRoutingRuleRequest struct {
	DomainPattern string `json:"domain_pattern"`
	RuleType      string `json:"rule_type,omitempty"`
}

// DomainRoutingPresetRequest represents a create-from-preset request
type DomainRoutingPresetRequest struct {
	Preset       string `json:"preset"`
	TemplateID   int    `json:"template_id,omitempty"`
	ExitProtocol string `json:"exit_protocol"`
	ExitID       int    `json:"exit_id"`
}

// DomainServiceTemplateRequest represents a template create/update request
type DomainServiceTemplateRequest struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	Category    string `json:"category"`
}

// DomainServiceTemplateDomainRequest represents an add-domain request
type DomainServiceTemplateDomainRequest struct {
	DomainPattern string `json:"domain_pattern"`
}

// HandleListAllDomainRoutingGroups lists all groups across all agents
func (g *Gateway) HandleListAllDomainRoutingGroups(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	groups, err := repo.ListAllGroups(ctx)
	if err != nil {
		logger.Error("Failed to list all domain routing groups: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list groups", nil)
		return
	}

	if groups == nil {
		groups = []repository.DomainRoutingGroup{}
	}

	g.respondJSON(w, map[string]interface{}{
		"groups": groups,
		"total":  len(groups),
	})
}

// HandleListDomainRoutingGroups lists all groups for an agent
func (g *Gateway) HandleListDomainRoutingGroups(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	groups, err := repo.ListGroups(ctx, agentID)
	if err != nil {
		logger.Error("Failed to list domain routing groups: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list groups", nil)
		return
	}

	if groups == nil {
		groups = []repository.DomainRoutingGroup{}
	}

	g.respondJSON(w, map[string]interface{}{
		"groups": groups,
		"total":  len(groups),
	})
}

// HandleCreateDomainRoutingGroup creates a new group
func (g *Gateway) HandleCreateDomainRoutingGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	var req DomainRoutingGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	svc := services.NewDomainRoutingService(repository.NewDomainRoutingRepository(g.dbManager.GetDB()))
	group, err := svc.CreateGroup(ctx, services.CreateGroupInput{
		AgentID:                   agentID,
		GroupName:                 req.GroupName,
		Description:               req.Description,
		ExitProtocol:              req.ExitProtocol,
		ExitID:                    req.ExitID,
		Enabled:                   req.Enabled,
		DnsInterceptEnabled:       req.DnsInterceptEnabled,
		AutoResolveEnabled:        req.AutoResolveEnabled,
		ConntrackDiscoveryEnabled: req.ConntrackDiscoveryEnabled,
	})
	if err != nil {
		var ve *services.ValidationError
		var ce *services.ConflictError
		switch {
		case errors.As(err, &ve):
			respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
		case errors.As(err, &ce):
			respondWithError(w, http.StatusConflict, ce.Msg, nil)
		default:
			logger.Error("Failed to create domain routing group: %v", err)
			respondWithError(w, http.StatusInternalServerError, "Failed to create group", nil)
		}
		return
	}

	logger.Info("Created domain routing group '%s' for agent %s", group.GroupName, agentID)

	// Trigger sync to agent
	go g.syncDomainRoutingToAgent(agentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"group":   group,
	})
}

// DomainRoutingCopyRequest represents a copy-group-to-another-agent request.
// The exit is remapped onto an exit that exists on the TARGET agent; passing
// exit_protocol "default" (exit_id 0) copies the group as a default-gateway
// group regardless of the source group's exit.
type DomainRoutingCopyRequest struct {
	TargetAgentID string `json:"target_agent_id"`
	ExitProtocol  string `json:"exit_protocol"`
	ExitID        int    `json:"exit_id"`
	// KeepSynced, when true, links the new copy's source_group_id back to the
	// source group so the learned-rules sync worker keeps the copy's learned_ips
	// up to date with the source. Default false = today's one-shot copy.
	KeepSynced bool `json:"keep_synced,omitempty"`
}

// HandleCopyDomainRoutingGroupToAgent copies an existing domain routing group
// (with all of its domain/CIDR rules) onto another agent, remapping the exit
// point to one that is valid on the target agent. This is a pure Gateway/DB
// duplication; the normal domain-routing sync then applies the copied rules on
// the target agent. The copy is idempotent: if the target agent already has a
// group with the same name it is treated as a conflict rather than creating a
// duplicate.
func (g *Gateway) HandleCopyDomainRoutingGroupToAgent(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	sourceGroupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	var req DomainRoutingCopyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	req.TargetAgentID = strings.TrimSpace(req.TargetAgentID)
	if req.TargetAgentID == "" {
		respondWithError(w, http.StatusBadRequest, "target_agent_id is required", nil)
		return
	}

	exitProtocol := strings.ToLower(strings.TrimSpace(req.ExitProtocol))
	if exitProtocol == "" {
		respondWithError(w, http.StatusBadRequest, "exit_protocol is required", nil)
		return
	}
	if exitProtocol != "default" && req.ExitID == 0 {
		respondWithError(w, http.StatusBadRequest, "exit_id is required for VPN protocols", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Load source group (need its name to detect an existing copy on the target).
	source, err := repo.GetGroup(ctx, sourceGroupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Source group not found", nil)
			return
		}
		logger.Error("Failed to load source group for copy: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to load source group", nil)
		return
	}

	// Validate the chosen exit actually belongs to the target agent (unless it
	// is the system default gateway, which needs no exit).
	if exitProtocol != "default" {
		engine := NewUnifiedRoutingEngine(g.dbManager.GetDB)
		exits, err := engine.GetAllExitsForUI(ctx, req.TargetAgentID)
		if err != nil {
			logger.Error("Failed to list exits for target agent %s: %v", req.TargetAgentID, err)
			respondWithError(w, http.StatusInternalServerError, "Failed to list exits for target agent", nil)
			return
		}
		valid := false
		for _, ex := range exits {
			if ex != nil && ex.ExitID == req.ExitID && string(ex.Protocol) == exitProtocol {
				valid = true
				break
			}
		}
		if !valid {
			respondWithError(w, http.StatusBadRequest, "Selected exit does not exist on the target agent", nil)
			return
		}
	}

	// Idempotency: do not create a duplicate group on the target agent.
	existing, err := repo.FindGroupByNameForAgent(ctx, req.TargetAgentID, source.GroupName)
	if err != nil {
		logger.Error("Failed to check for existing group on target agent: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to check target agent", nil)
		return
	}
	if existing != nil {
		respondWithError(w, http.StatusConflict, fmt.Sprintf("Target agent already has a routing rule named '%s'", source.GroupName), nil)
		return
	}

	group, err := repo.CopyGroupToAgent(ctx, sourceGroupID, req.TargetAgentID, exitProtocol, req.ExitID, req.KeepSynced)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, fmt.Sprintf("Target agent already has a routing rule named '%s'", source.GroupName), nil)
			return
		}
		logger.Error("Failed to copy domain routing group %d to agent %s: %v", sourceGroupID, req.TargetAgentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to copy group", nil)
		return
	}

	logger.Info("Copied domain routing group '%s' (id %d) to agent %s with exit %s:%d",
		group.GroupName, sourceGroupID, req.TargetAgentID, exitProtocol, req.ExitID)

	// Apply the copied rules on the target agent the same way create does.
	go g.syncDomainRoutingToAgent(req.TargetAgentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"group":   group,
	})
}

// HandleGetDomainRoutingGroup returns a single group with rules
func (g *Gateway) HandleGetDomainRoutingGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	group, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to get domain routing group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get group", nil)
		return
	}

	g.respondJSON(w, group)
}

// HandleUpdateDomainRoutingGroup updates a group
func (g *Gateway) HandleUpdateDomainRoutingGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	var req DomainRoutingGroupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Get existing group to fill in defaults for unset fields
	existing, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to get group for update: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get group", nil)
		return
	}

	svc := services.NewDomainRoutingService(repo)
	if err := svc.MergeAndUpdateGroup(ctx, groupID, existing, services.UpdateGroupInput{
		GroupName:                 req.GroupName,
		Description:               req.Description,
		ExitProtocol:              req.ExitProtocol,
		ExitID:                    req.ExitID,
		Enabled:                   req.Enabled,
		DnsInterceptEnabled:       req.DnsInterceptEnabled,
		AutoResolveEnabled:        req.AutoResolveEnabled,
		ConntrackDiscoveryEnabled: req.ConntrackDiscoveryEnabled,
	}); err != nil {
		var nfe *services.NotFoundError
		if errors.As(err, &nfe) {
			respondWithError(w, http.StatusNotFound, nfe.Msg, nil)
			return
		}
		logger.Error("Failed to update domain routing group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update group", nil)
		return
	}

	logger.Info("Updated domain routing group %d", groupID)

	// Trigger sync to agent
	go g.syncDomainRoutingToAgent(existing.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Group updated successfully",
	})
}

// HandleDeleteDomainRoutingGroup deletes a group
func (g *Gateway) HandleDeleteDomainRoutingGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Get group first (need agentID for sync after delete)
	existing, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to get group for delete: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get group", nil)
		return
	}

	agentID := existing.AgentID

	if err := repo.DeleteGroup(ctx, groupID); err != nil {
		logger.Error("Failed to delete domain routing group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete group", nil)
		return
	}

	logger.Info("Deleted domain routing group %d from agent %s", groupID, agentID)

	// Trigger sync to agent (will remove the deleted group's routing)
	go g.syncDomainRoutingToAgent(agentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Group deleted successfully",
	})
}

// HandleAddDomainRoutingRule adds a domain rule to a group
func (g *Gateway) HandleAddDomainRoutingRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	var req DomainRoutingRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	normalizedPattern, err := services.NormalizeRulePattern(req.DomainPattern)
	if err != nil {
		var ve *services.ValidationError
		if errors.As(err, &ve) {
			respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to validate rule", nil)
		return
	}
	req.DomainPattern = normalizedPattern

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Verify group exists and get agentID
	group, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to verify group: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to verify group", nil)
		return
	}

	rule, err := repo.AddRule(ctx, groupID, req.DomainPattern, req.RuleType)
	if err != nil {
		logger.Error("Failed to add domain routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to add rule", nil)
		return
	}

	logger.Info("Added domain rule '%s' to group %d", req.DomainPattern, groupID)

	// Trigger sync
	go g.syncDomainRoutingToAgent(group.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"rule":    rule,
	})
}

// HandleRemoveDomainRoutingRule removes a domain rule
func (g *Gateway) HandleRemoveDomainRoutingRule(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	ruleID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid rule ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Get rule's group to find agentID for sync
	var groupID int
	err = repository.NewDomainRoutingSyncSQL(g.dbManager.GetDB()).
		GetGroupIDByRuleRow(ctx, ruleID).Scan(&groupID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Rule not found", nil)
		return
	}

	group, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to find parent group", nil)
		return
	}

	if err := repo.RemoveRule(ctx, ruleID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Rule not found", nil)
			return
		}
		logger.Error("Failed to remove domain routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to remove rule", nil)
		return
	}

	logger.Info("Removed domain routing rule %d from group %d", ruleID, groupID)

	go g.syncDomainRoutingToAgent(group.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Rule removed successfully",
	})
}

// HandleForceSyncDomainRouting forces a sync to the agent
func (g *Gateway) HandleForceSyncDomainRouting(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	group, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get group", nil)
		return
	}

	g.syncDomainRoutingToAgent(group.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Sync triggered",
	})
}

// HandleListDomainRoutingPresets returns available presets (DB-backed templates first, fallback to hardcoded)
func (g *Gateway) HandleListDomainRoutingPresets(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	templates, err := repo.ListTemplates(ctx)
	if err == nil && len(templates) > 0 {
		// Convert DB templates to preset format for backwards compatibility
		presets := make([]repository.DomainRoutingPreset, 0, len(templates))
		for _, t := range templates {
			domains := make([]string, 0, len(t.Domains))
			for _, d := range t.Domains {
				domains = append(domains, d.DomainPattern)
			}
			presets = append(presets, repository.DomainRoutingPreset{
				Name:        t.Name,
				DisplayName: t.DisplayName,
				Description: t.Description,
				Icon:        t.Icon,
				Domains:     domains,
			})
		}
		g.respondJSON(w, map[string]interface{}{
			"presets": presets,
			"total":   len(presets),
		})
		return
	}

	// Fallback to hardcoded presets
	presets := repository.GetPresetServiceGroups()
	g.respondJSON(w, map[string]interface{}{
		"presets": presets,
		"total":   len(presets),
	})
}

// HandleCreateDomainRoutingFromPreset creates a group from a preset template
func (g *Gateway) HandleCreateDomainRoutingFromPreset(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	agentID := vars["agentId"]
	if agentID == "" {
		respondWithError(w, http.StatusBadRequest, "agent_id is required", nil)
		return
	}

	var req DomainRoutingPresetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Preset == "" && req.TemplateID == 0 {
		respondWithError(w, http.StatusBadRequest, "preset or template_id is required", nil)
		return
	}
	if req.ExitProtocol == "" {
		respondWithError(w, http.StatusBadRequest, "exit_protocol is required", nil)
		return
	}
	if req.ExitID == 0 && strings.ToLower(req.ExitProtocol) != "default" {
		respondWithError(w, http.StatusBadRequest, "exit_id is required for VPN protocols", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	var group *repository.DomainRoutingGroup
	var err error

	if req.TemplateID > 0 {
		group, err = repo.CreateGroupFromTemplate(ctx, agentID, req.TemplateID, strings.ToLower(req.ExitProtocol), req.ExitID)
	} else {
		group, err = repo.CreateGroupFromPreset(ctx, agentID, req.Preset, strings.ToLower(req.ExitProtocol), req.ExitID)
	}
	if err != nil {
		if strings.Contains(err.Error(), "unknown preset") {
			respondWithError(w, http.StatusBadRequest, err.Error(), err)
			return
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, "A group with this preset name already exists for this agent", nil)
			return
		}
		logger.Error("Failed to create group from preset: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create group from preset", nil)
		return
	}

	presetLabel := req.Preset
	if req.TemplateID > 0 {
		presetLabel = fmt.Sprintf("template:%d", req.TemplateID)
	}
	logger.Info("Created domain routing group from %s for agent %s", presetLabel, agentID)

	go g.syncDomainRoutingToAgent(agentID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"group":   group,
	})
}

// ============================================================================
// TEMPLATE API HANDLERS
// ============================================================================

// HandleTestDomainRoutingGroup runs live diagnostic checks on the agent
func (g *Gateway) HandleTestDomainRoutingGroup(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	groupID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid group ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	group, err := repo.GetGroup(ctx, groupID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Group not found", nil)
			return
		}
		logger.Error("Failed to get group for test: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get group", nil)
		return
	}

	// Find connected agent
	g.agentsMutex.RLock()
	agent, exists := g.agents[group.AgentID]
	g.agentsMutex.RUnlock()

	if !exists {
		respondWithError(w, http.StatusServiceUnavailable, "Agent not connected", nil)
		return
	}

	// Separate domains from CIDRs to send as sample data
	domains := make([]string, 0)
	cidrs := make([]string, 0)
	for _, rule := range group.Rules {
		if rule.RuleType == "ip_range" {
			cidrs = append(cidrs, rule.DomainPattern)
		} else {
			domains = append(domains, rule.DomainPattern)
		}
	}

	data := map[string]interface{}{
		"group_id": groupID,
		"domains":  domains,
		"cidrs":    cidrs,
	}

	responseChan, requestID, err := g.sendAgentCommand(agent, "domain_routing_test", data)
	if err != nil {
		logger.Error("Failed to send domain_routing_test to agent %s: %v", group.AgentID, err)
		respondWithError(w, http.StatusInternalServerError, "Failed to communicate with agent", nil)
		return
	}
	defer g.cleanupPendingCommand(requestID, responseChan)

	select {
	case response := <-responseChan:
		w.Header().Set("Content-Type", "application/json")
		g.respondJSON(w, response.Data)
	case <-time.After(30 * time.Second):
		respondWithError(w, http.StatusGatewayTimeout, "Timeout waiting for agent test results", nil)
	}
}

// handleDomainRoutingTestPlan forwards the check plan to browser clients
func (g *Gateway) handleDomainRoutingTestPlan(agent *AgentConnection, msg GatewayMessage) {
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "domain_routing_test_plan",
		"data": msg.Data,
	})
}

// handleDomainRoutingTestProgress forwards incremental check results to browser clients
func (g *Gateway) handleDomainRoutingTestProgress(agent *AgentConnection, msg GatewayMessage) {
	g.BroadcastToFrontendClients(map[string]interface{}{
		"type": "domain_routing_test_progress",
		"data": msg.Data,
	})
}

// handleDomainRoutingTestResponse routes the agent's test response to the waiting HTTP handler
func (g *Gateway) handleDomainRoutingTestResponse(agent *AgentConnection, msg GatewayMessage) {
	requestID, _ := msg.Data["request_id"].(string)
	if requestID == "" {
		logger.Error("domain_routing_test_response missing request_id from agent %s", agent.ID)
		return
	}

	g.pendingCommandsMutex.RLock()
	responseChan, exists := g.pendingCommands[requestID]
	g.pendingCommandsMutex.RUnlock()

	if !exists {
		logger.Warning("No pending command found for domain_routing_test request_id %s from agent %s", requestID, agent.ID)
		return
	}

	select {
	case responseChan <- &msg:
		logger.Info("Domain routing test response delivered for request_id %s", requestID)
	default:
		logger.Warning("Domain routing test response channel full for request_id %s", requestID)
	}
}

// HandleListDomainServiceTemplates lists all service templates
func (g *Gateway) HandleListDomainServiceTemplates(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	templates, err := repo.ListTemplates(ctx)
	if err != nil {
		logger.Error("Failed to list templates: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to list templates", nil)
		return
	}

	if templates == nil {
		templates = []repository.DomainServiceTemplate{}
	}

	g.respondJSON(w, map[string]interface{}{
		"templates": templates,
		"total":     len(templates),
	})
}

// HandleGetDomainServiceTemplate returns a single template with domains
func (g *Gateway) HandleGetDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	tmpl, err := repo.GetTemplate(ctx, templateID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		logger.Error("Failed to get template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to get template", nil)
		return
	}

	g.respondJSON(w, tmpl)
}

// HandleCreateDomainServiceTemplate creates a custom template
func (g *Gateway) HandleCreateDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	var req DomainServiceTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.Name == "" {
		respondWithError(w, http.StatusBadRequest, "name is required", nil)
		return
	}
	if req.DisplayName == "" {
		req.DisplayName = req.Name
	}
	if req.Icon == "" {
		req.Icon = "globe"
	}
	if req.Category == "" {
		req.Category = "custom"
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	tmpl := &repository.DomainServiceTemplate{
		Name:        strings.ToLower(strings.ReplaceAll(req.Name, " ", "_")),
		DisplayName: req.DisplayName,
		Description: req.Description,
		Icon:        req.Icon,
		Category:    req.Category,
	}

	if err := repo.CreateTemplate(ctx, tmpl); err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, fmt.Sprintf("Template '%s' already exists", req.Name), nil)
			return
		}
		logger.Error("Failed to create template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to create template", nil)
		return
	}

	logger.Info("Created domain service template '%s'", tmpl.DisplayName)

	g.respondJSON(w, map[string]interface{}{
		"success":  true,
		"template": tmpl,
	})
}

// HandleUpdateDomainServiceTemplate updates a template
func (g *Gateway) HandleUpdateDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	var req DomainServiceTemplateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	existing, err := repo.GetTemplate(ctx, templateID)
	if err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to get template", nil)
		return
	}

	displayName := req.DisplayName
	if displayName == "" {
		displayName = existing.DisplayName
	}
	description := req.Description
	icon := req.Icon
	if icon == "" {
		icon = existing.Icon
	}
	category := req.Category
	if category == "" {
		category = existing.Category
	}

	if err := repo.UpdateTemplate(ctx, templateID, displayName, description, icon, category); err != nil {
		logger.Error("Failed to update template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to update template", nil)
		return
	}

	logger.Info("Updated domain service template %d", templateID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Template updated successfully",
	})
}

// HandleDeleteDomainServiceTemplate deletes a non-builtin template
func (g *Gateway) HandleDeleteDomainServiceTemplate(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	if err := repo.DeleteTemplate(ctx, templateID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		if strings.Contains(err.Error(), "cannot delete built-in") {
			respondWithError(w, http.StatusForbidden, err.Error(), err)
			return
		}
		logger.Error("Failed to delete template: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to delete template", nil)
		return
	}

	logger.Info("Deleted domain service template %d", templateID)

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Template deleted successfully",
	})
}

// HandleAddDomainServiceTemplateDomain adds a domain to a template
func (g *Gateway) HandleAddDomainServiceTemplateDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	templateID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid template ID", nil)
		return
	}

	var req DomainServiceTemplateDomainRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request body", nil)
		return
	}

	if req.DomainPattern == "" {
		respondWithError(w, http.StatusBadRequest, "domain_pattern is required", nil)
		return
	}

	req.DomainPattern = strings.TrimSpace(strings.ToLower(req.DomainPattern))

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	// Verify template exists
	if _, err := repo.GetTemplate(ctx, templateID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "Failed to verify template", nil)
		return
	}

	domain, err := repo.AddTemplateDomain(ctx, templateID, req.DomainPattern)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, "Domain already exists in template", nil)
			return
		}
		logger.Error("Failed to add template domain: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to add domain", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"domain":  domain,
	})
}

// HandleRemoveDomainServiceTemplateDomain removes a domain from a template
func (g *Gateway) HandleRemoveDomainServiceTemplateDomain(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	domainID, err := strconv.Atoi(vars["id"])
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid domain ID", nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())
	if err := repo.RemoveTemplateDomain(ctx, domainID); err != nil {
		if err.Error() == "not found" {
			respondWithError(w, http.StatusNotFound, "Domain not found", nil)
			return
		}
		logger.Error("Failed to remove template domain: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to remove domain", nil)
		return
	}

	g.respondJSON(w, map[string]interface{}{
		"success": true,
		"message": "Domain removed successfully",
	})
}

// handleDomainRoutingLearnedIPs stores IPs learned by the agent's ipset bridge
// so they can be sent back on the next sync for instant ip rule creation.
func (g *Gateway) handleDomainRoutingLearnedIPs(agent *AgentConnection, msg GatewayMessage) {
	groups, ok := msg.Data["groups"].(map[string]interface{})
	if !ok || len(groups) == 0 {
		return
	}

	db := g.dbManager.GetDB()
	for groupIDStr, ipsRaw := range groups {
		var groupID int
		if _, err := fmt.Sscanf(groupIDStr, "%d", &groupID); err != nil {
			continue
		}

		ipsArr, ok := ipsRaw.([]interface{})
		if !ok {
			continue
		}

		ips := make([]string, 0, len(ipsArr))
		for _, ip := range ipsArr {
			if s, ok := ip.(string); ok && s != "" {
				ips = append(ips, s)
			}
		}

		if len(ips) == 0 {
			continue
		}

		// Merge with existing learned_ips to avoid losing IPs that aren't
		// currently in the ipset (e.g. after restart when ipsets are still filling up).
		// Uses jsonb set-union: existing IPs + new IPs, deduplicated.
		ipsJSON, _ := json.Marshal(ips)
		err := repository.NewDomainRoutingSyncSQL(db).
			UpdateLearnedIPsUnion(context.Background(), string(ipsJSON), groupID, agent.ID)
		if err != nil {
			logger.Warning("Failed to store learned IPs for group %d: %v", groupID, err)
		}
	}
}
