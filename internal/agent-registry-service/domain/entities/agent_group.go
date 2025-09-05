package entities

import (
	"fmt"
	"strings"
	"time"
)

// GroupID represents a unique identifier for an agent group
type GroupID string

// AgentGroupID is an alias for GroupID for backward compatibility
type AgentGroupID = GroupID

// GroupType represents the type of agent group
type GroupType string

const (
	GroupTypeStatic    GroupType = "static"
	GroupTypeDynamic   GroupType = "dynamic"
	GroupTypeTemporary GroupType = "temporary"
	GroupTypePolicy    GroupType = "policy"
)

// GroupStatus represents the current status of an agent group
type GroupStatus string

const (
	GroupStatusActive    GroupStatus = "active"
	GroupStatusInactive  GroupStatus = "inactive"
	GroupStatusSuspended GroupStatus = "suspended"
	GroupStatusDeleted   GroupStatus = "deleted"
)

// AgentGroup represents a group of agents
type AgentGroup struct {
	ID          GroupID     `json:"id" validate:"required"`
	Name        string      `json:"name" validate:"required,min=3,max=100"`
	Type        GroupType   `json:"type" validate:"required"`
	Status      GroupStatus `json:"status" validate:"required"`
	Description string      `json:"description,omitempty"`

	// Membership
	AgentIDs    []AgentID `json:"agent_ids"`
	MemberCount int       `json:"member_count"`

	// Configuration
	Configuration GroupConfiguration `json:"configuration"`

	// Criteria for dynamic groups
	InclusionCriteria []GroupCriteria `json:"inclusion_criteria,omitempty"`
	ExclusionCriteria []GroupCriteria `json:"exclusion_criteria,omitempty"`

	// Health and monitoring
	HealthyAgents   int `json:"healthy_agents"`
	UnhealthyAgents int `json:"unhealthy_agents"`

	// Metadata and tagging
	Tags   map[string]string `json:"tags,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`

	// Audit trail
	CreatedAt time.Time  `json:"created_at"`
	CreatedBy string     `json:"created_by,omitempty"`
	UpdatedAt time.Time  `json:"updated_at"`
	UpdatedBy string     `json:"updated_by,omitempty"`
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
	DeletedBy string     `json:"deleted_by,omitempty"`
}

// GroupConfiguration contains configuration settings for the group
type GroupConfiguration struct {
	HeartbeatInterval      int                    `json:"heartbeat_interval,omitempty"`
	MaxFailedHeartbeats    int                    `json:"max_failed_heartbeats,omitempty"`
	AutoRecovery           bool                   `json:"auto_recovery"`
	ConfigurationOverrides map[string]interface{} `json:"configuration_overrides,omitempty"`
	MonitoringSettings     MonitoringSettings     `json:"monitoring_settings"`
	AlertingRules          []AlertingRule         `json:"alerting_rules,omitempty"`
	MaintenanceWindows     []MaintenanceWindow    `json:"maintenance_windows,omitempty"`
}

// MonitoringSettings represents monitoring configuration for the group
type MonitoringSettings struct {
	Enabled           bool     `json:"enabled"`
	MetricsCollection bool     `json:"metrics_collection"`
	LogCollection     bool     `json:"log_collection"`
	HealthChecks      bool     `json:"health_checks"`
	AlertsEnabled     bool     `json:"alerts_enabled"`
	RetentionDays     int      `json:"retention_days"`
	ExcludedMetrics   []string `json:"excluded_metrics,omitempty"`
}

// AlertingRule represents an alerting rule for the group
type AlertingRule struct {
	Name      string            `json:"name"`
	Condition string            `json:"condition"`
	Severity  string            `json:"severity"`
	Threshold float64           `json:"threshold"`
	Duration  int               `json:"duration_seconds"`
	Actions   []string          `json:"actions"`
	Metadata  map[string]string `json:"metadata,omitempty"`
	Enabled   bool              `json:"enabled"`
}

// MaintenanceWindow represents a maintenance window for the group
type MaintenanceWindow struct {
	Name           string    `json:"name"`
	Description    string    `json:"description,omitempty"`
	StartTime      time.Time `json:"start_time"`
	EndTime        time.Time `json:"end_time"`
	Recurring      bool      `json:"recurring"`
	RecurrenceRule string    `json:"recurrence_rule,omitempty"`
}

// GroupCriteria represents criteria for dynamic group membership
type GroupCriteria struct {
	Field    string      `json:"field"`
	Operator string      `json:"operator"`
	Value    interface{} `json:"value"`
	Weight   float64     `json:"weight,omitempty"`
}

// GroupPolicy represents a policy that can be applied to an agent group
type GroupPolicy struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Type        string            `json:"type"`
	Rules       []PolicyRule      `json:"rules"`
	Priority    int               `json:"priority"`
	Enabled     bool              `json:"enabled"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// PolicyRule represents a rule within a group policy
type PolicyRule struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Condition string      `json:"condition"`
	Action    string      `json:"action"`
	Value     interface{} `json:"value"`
	Enabled   bool        `json:"enabled"`
}

// AuditFinding represents a finding from a compliance or security audit
type AuditFinding struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"`
	Severity    string                 `json:"severity"`
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Remediation string                 `json:"remediation,omitempty"`
	Status      string                 `json:"status"`
	GroupID     GroupID                `json:"group_id"`
	AgentID     AgentID                `json:"agent_id,omitempty"`
	Evidence    map[string]interface{} `json:"evidence,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// AutomationRule represents an automation rule for agent groups
type AutomationRule struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description,omitempty"`
	Trigger     string            `json:"trigger"`
	Conditions  []string          `json:"conditions"`
	Actions     []string          `json:"actions"`
	Parameters  map[string]string `json:"parameters,omitempty"`
	Enabled     bool              `json:"enabled"`
	GroupID     GroupID           `json:"group_id"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// MembershipCriteria represents criteria for group membership
type MembershipCriteria = GroupCriteria

// NewAgentGroup creates a new agent group
func NewAgentGroup(name string, groupType GroupType, description string) (*AgentGroup, error) {
	if name == "" {
		return nil, fmt.Errorf("group name cannot be empty")
	}
	if len(name) < 3 || len(name) > 100 {
		return nil, fmt.Errorf("group name must be between 3 and 100 characters")
	}

	now := time.Now()
	group := &AgentGroup{
		ID:          GenerateGroupID(name),
		Name:        name,
		Type:        groupType,
		Status:      GroupStatusActive,
		Description: description,
		AgentIDs:    make([]AgentID, 0),
		MemberCount: 0,
		Configuration: GroupConfiguration{
			HeartbeatInterval:   60,
			MaxFailedHeartbeats: 3,
			AutoRecovery:        true,
			MonitoringSettings: MonitoringSettings{
				Enabled:           true,
				MetricsCollection: true,
				LogCollection:     true,
				HealthChecks:      true,
				AlertsEnabled:     true,
				RetentionDays:     30,
			},
		},
		Tags:      make(map[string]string),
		Labels:    make(map[string]string),
		CreatedAt: now,
		UpdatedAt: now,
	}

	return group, nil
}

// GenerateGroupID generates a unique group ID based on the group name
func GenerateGroupID(name string) GroupID {
	cleanName := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
	timestamp := time.Now().Format("20060102150405")
	return GroupID(fmt.Sprintf("group-%s-%s", cleanName, timestamp))
}

// AddAgent adds an agent to the group
func (g *AgentGroup) AddAgent(agentID AgentID) error {
	// Check if agent is already in the group
	for _, id := range g.AgentIDs {
		if id == agentID {
			return fmt.Errorf("agent %s is already in the group", agentID)
		}
	}

	g.AgentIDs = append(g.AgentIDs, agentID)
	g.MemberCount = len(g.AgentIDs)
	g.UpdatedAt = time.Now()
	return nil
}

// RemoveAgent removes an agent from the group
func (g *AgentGroup) RemoveAgent(agentID AgentID) error {
	for i, id := range g.AgentIDs {
		if id == agentID {
			g.AgentIDs = append(g.AgentIDs[:i], g.AgentIDs[i+1:]...)
			g.MemberCount = len(g.AgentIDs)
			g.UpdatedAt = time.Now()
			return nil
		}
	}
	return fmt.Errorf("agent %s not found in group", agentID)
}

// HasAgent checks if an agent is a member of the group
func (g *AgentGroup) HasAgent(agentID AgentID) bool {
	for _, id := range g.AgentIDs {
		if id == agentID {
			return true
		}
	}
	return false
}

// IsActive returns true if the group is active
func (g *AgentGroup) IsActive() bool {
	return g.Status == GroupStatusActive
}

// Activate activates the group
func (g *AgentGroup) Activate() {
	g.Status = GroupStatusActive
	g.UpdatedAt = time.Now()
}

// Suspend suspends the group
func (g *AgentGroup) Suspend() {
	g.Status = GroupStatusSuspended
	g.UpdatedAt = time.Now()
}

// Delete marks the group as deleted
func (g *AgentGroup) Delete(deletedBy string) {
	now := time.Now()
	g.Status = GroupStatusDeleted
	g.DeletedAt = &now
	g.DeletedBy = deletedBy
	g.UpdatedAt = now
}

// UpdateHealthStats updates the health statistics of the group
func (g *AgentGroup) UpdateHealthStats(healthy, unhealthy int) {
	g.HealthyAgents = healthy
	g.UnhealthyAgents = unhealthy
	g.UpdatedAt = time.Now()
}

// GetHealthPercentage returns the percentage of healthy agents
func (g *AgentGroup) GetHealthPercentage() float64 {
	if g.MemberCount == 0 {
		return 0.0
	}
	return float64(g.HealthyAgents) / float64(g.MemberCount) * 100.0
}

// AddTag adds a tag to the group
func (g *AgentGroup) AddTag(key, value string) {
	if g.Tags == nil {
		g.Tags = make(map[string]string)
	}
	g.Tags[key] = value
	g.UpdatedAt = time.Now()
}

// RemoveTag removes a tag from the group
func (g *AgentGroup) RemoveTag(key string) {
	if g.Tags != nil {
		delete(g.Tags, key)
		g.UpdatedAt = time.Now()
	}
}

// HasTag checks if the group has a specific tag
func (g *AgentGroup) HasTag(key, value string) bool {
	if g.Tags == nil {
		return false
	}
	tagValue, exists := g.Tags[key]
	return exists && tagValue == value
}

// Validate validates the agent group entity
func (g *AgentGroup) Validate() error {
	if g.ID == "" {
		return fmt.Errorf("group ID cannot be empty")
	}
	if g.Name == "" {
		return fmt.Errorf("group name cannot be empty")
	}
	if len(g.Name) < 3 || len(g.Name) > 100 {
		return fmt.Errorf("group name must be between 3 and 100 characters")
	}
	return nil
}
