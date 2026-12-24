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
	GroupName                 string  `json:"group_name"`
	Description               *string `json:"description"`
	ExitProtocol              string  `json:"exit_protocol"`
	ExitID                    int     `json:"exit_id"`
	Enabled                   *bool   `json:"enabled,omitempty"`
	DnsInterceptEnabled       *bool   `json:"dns_intercept_enabled,omitempty"`
	AutoResolveEnabled        *bool   `json:"auto_resolve_enabled,omitempty"`
	ConntrackDiscoveryEnabled *bool   `json:"conntrack_discovery_enabled,omitempty"`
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
	// What is left out comes from the template.
	GroupName                 string  `json:"group_name,omitempty"`
	Description               *string `json:"description,omitempty"`
	DnsInterceptEnabled       *bool   `json:"dns_intercept_enabled,omitempty"`
	AutoResolveEnabled        *bool   `json:"auto_resolve_enabled,omitempty"`
	ConntrackDiscoveryEnabled *bool   `json:"conntrack_discovery_enabled,omitempty"`
}

// domainRoutingService returns the service with the check of the exit wired up.
func (g *Gateway) domainRoutingService(repo *repository.DomainRoutingRepository) *services.DomainRoutingService {
	svc := services.NewDomainRoutingService(repo)
	svc.ExitExists = func(ctx context.Context, agentID, exitProtocol string, exitID int) (bool, error) {
		exits, err := NewUnifiedRoutingEngine(g.dbManager.GetDB).GetAllExitsForUI(ctx, agentID)
		if err != nil {
			return false, err
		}
		for _, exit := range exits {
			if exit != nil && exit.ExitID == exitID && string(exit.Protocol) == exitProtocol {
				return true, nil
			}
		}
		return false, nil
	}
	return svc
}

// respondDomainRoutingError answers with the reason a rule was refused, or with
// failed if that is not up to the user.
func respondDomainRoutingError(w http.ResponseWriter, err error, failed string) {
	var ve *services.ValidationError
	var ce *services.ConflictError
	var nfe *services.NotFoundError
	switch {
	case errors.As(err, &ve):
		respondWithError(w, http.StatusBadRequest, ve.Msg, nil)
	case errors.As(err, &ce):
		respondWithError(w, http.StatusConflict, ce.Msg, nil)
	case errors.As(err, &nfe):
		respondWithError(w, http.StatusNotFound, nfe.Msg, nil)
	default:
		logger.Error("%s: %v", failed, err)
		respondWithError(w, http.StatusInternalServerError, failed, nil)
	}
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

	g.respondJSON(w, map[string]interface{}{
		"groups": g.domainRoutingGroupViews(groups),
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

	g.respondJSON(w, map[string]interface{}{
		"groups": g.domainRoutingGroupViews(groups),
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

	description := ""
	if req.Description != nil {
		description = *req.Description
	}
	svc := g.domainRoutingService(repository.NewDomainRoutingRepository(g.dbManager.GetDB()))
	group, err := svc.CreateGroup(ctx, services.CreateGroupInput{
		AgentID:                   agentID,
		GroupName:                 req.GroupName,
		Description:               description,
		ExitProtocol:              req.ExitProtocol,
		ExitID:                    req.ExitID,
		Enabled:                   req.Enabled,
		DnsInterceptEnabled:       req.DnsInterceptEnabled,
		AutoResolveEnabled:        req.AutoResolveEnabled,
		ConntrackDiscoveryEnabled: req.ConntrackDiscoveryEnabled,
	})
	if err != nil {
		respondDomainRoutingError(w, err, "Failed to create group")
		return
	}

	logger.Info("Created domain routing group '%s' for agent %s", group.GroupName, agentID)

	// Trigger sync to agent
	connected := g.pushDomainRouting(agentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"group":        group,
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

	// What can be said without the database is said first.
	if _, _, err := services.NewDomainRoutingService(nil).CheckExit(r.Context(), req.TargetAgentID, req.ExitProtocol, req.ExitID); err != nil {
		respondDomainRoutingError(w, err, "Failed to check the exit")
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
	exitProtocol, exitID, err := g.domainRoutingService(repo).CheckExit(ctx, req.TargetAgentID, req.ExitProtocol, req.ExitID)
	if err != nil {
		respondDomainRoutingError(w, err, "Failed to list exits for target agent")
		return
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

	group, err := repo.CopyGroupToAgent(ctx, sourceGroupID, req.TargetAgentID, exitProtocol, exitID, req.KeepSynced)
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
		group.GroupName, sourceGroupID, req.TargetAgentID, exitProtocol, exitID)

	// Apply the copied rules on the target agent the same way create does.
	connected := g.pushDomainRouting(req.TargetAgentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"group":        group,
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

	g.respondJSON(w, g.domainRoutingGroupViews([]repository.DomainRoutingGroup{*group})[0])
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

	svc := g.domainRoutingService(repo)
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
		respondDomainRoutingError(w, err, "Failed to update group")
		return
	}

	logger.Info("Updated domain routing group %d", groupID)

	// Trigger sync to agent
	connected := g.pushDomainRouting(existing.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"message":      "Group updated successfully",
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
	connected := g.pushDomainRouting(agentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"message":      "Group deleted successfully",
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

	pattern, ruleType, err := services.NormalizeRulePattern(req.DomainPattern)
	if err != nil {
		respondDomainRoutingError(w, err, "Failed to validate rule")
		return
	}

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

	rule, err := repo.AddRule(ctx, groupID, pattern, ruleType)
	if errors.Is(err, repository.ErrDomainRuleExists) {
		respondWithError(w, http.StatusConflict, fmt.Sprintf("'%s' is already in this rule", pattern), nil)
		return
	}
	if err != nil {
		logger.Error("Failed to add domain routing rule: %v", err)
		respondWithError(w, http.StatusInternalServerError, "Failed to add rule", nil)
		return
	}

	logger.Info("Added domain rule '%s' to group %d", pattern, groupID)

	// Trigger sync
	connected := g.pushDomainRouting(group.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"rule":         rule,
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

	connected := g.pushDomainRouting(group.AgentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"message":      "Rule removed successfully",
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

	if err := g.syncDomainRoutingToAgent(group.AgentID); err != nil {
		if err.Error() == siteOfflineMessage || isAgentOffline(err) {
			respondSiteOffline(w)
			return
		}
		respondWithError(w, http.StatusInternalServerError, "The rules could not be sent to the site", nil)
		return
	}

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
	if _, _, err := services.NewDomainRoutingService(nil).CheckExit(r.Context(), agentID, req.ExitProtocol, req.ExitID); err != nil {
		respondDomainRoutingError(w, err, "Failed to check the exit")
		return
	}
	if req.GroupName != "" {
		name, err := services.DomainRoutingGroupName(req.GroupName)
		if err != nil {
			respondDomainRoutingError(w, err, "Failed to check the name")
			return
		}
		req.GroupName = name
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	repo := repository.NewDomainRoutingRepository(g.dbManager.GetDB())

	exitProtocol, exitID, err := g.domainRoutingService(repo).CheckExit(ctx, agentID, req.ExitProtocol, req.ExitID)
	if err != nil {
		respondDomainRoutingError(w, err, "Failed to list the exits of the site")
		return
	}
	options := repository.NewGroupOptions{
		GroupName:                 req.GroupName,
		Description:               req.Description,
		DnsInterceptEnabled:       req.DnsInterceptEnabled,
		AutoResolveEnabled:        req.AutoResolveEnabled,
		ConntrackDiscoveryEnabled: req.ConntrackDiscoveryEnabled,
	}

	var group *repository.DomainRoutingGroup
	if req.TemplateID > 0 {
		group, err = repo.CreateGroupFromTemplate(ctx, agentID, req.TemplateID, exitProtocol, exitID, options)
	} else {
		group, err = repo.CreateGroupFromPreset(ctx, agentID, req.Preset, exitProtocol, exitID, options)
	}
	if err != nil {
		if strings.Contains(err.Error(), "template not found") {
			respondWithError(w, http.StatusNotFound, "Template not found", nil)
			return
		}
		if strings.Contains(err.Error(), "unknown preset") {
			respondWithError(w, http.StatusBadRequest, err.Error(), err)
			return
		}
		if strings.Contains(err.Error(), "duplicate key") || strings.Contains(err.Error(), "unique") {
			respondWithError(w, http.StatusConflict, "A rule with this name already exists on this site", nil)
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

	connected := g.pushDomainRouting(agentID)

	g.respondJSON(w, map[string]interface{}{
		"success":      true,
		"site_offline": !connected,
		"group":        group,
	})
}
