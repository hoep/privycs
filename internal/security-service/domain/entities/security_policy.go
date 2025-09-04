package entities

import (
	"encoding/json"
	"fmt"
	"time"
)

// PolicyID represents a unique identifier for security policies
type PolicyID string

// PolicyStatus represents the status of a security policy
type PolicyStatus string

const (
	PolicyStatusActive   PolicyStatus = "active"
	PolicyStatusInactive PolicyStatus = "inactive"
	PolicyStatusPending  PolicyStatus = "pending"
	PolicyStatusArchived PolicyStatus = "archived"
)

// PolicyType represents the type of security policy
type PolicyType string

const (
	PolicyTypeAccess     PolicyType = "access"
	PolicyTypeFirewall   PolicyType = "firewall"
	PolicyTypeNetwork    PolicyType = "network"
	PolicyTypeData       PolicyType = "data"
	PolicyTypeCompliance PolicyType = "compliance"
)

// PolicyAction represents the action to take when policy is triggered
type PolicyAction string

const (
	PolicyActionAllow PolicyAction = "allow"
	PolicyActionDeny  PolicyAction = "deny"
	PolicyActionLog   PolicyAction = "log"
	PolicyActionAlert PolicyAction = "alert"
	PolicyActionBlock PolicyAction = "block"
)

// PolicyCondition represents a condition in a security policy
type PolicyCondition struct {
	Field    string      `json:"field" validate:"required"`
	Operator string      `json:"operator" validate:"required,oneof=eq ne gt lt ge le in nin contains"`
	Value    interface{} `json:"value" validate:"required"`
}

// PolicyRule represents a rule within a security policy
type PolicyRule struct {
	ID          string            `json:"id" validate:"required"`
	Name        string            `json:"name" validate:"required,min=3,max=100"`
	Description string            `json:"description,omitempty"`
	Conditions  []PolicyCondition `json:"conditions" validate:"required,min=1"`
	Action      PolicyAction      `json:"action" validate:"required"`
	Priority    int               `json:"priority" validate:"min=1,max=1000"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// SecurityPolicy represents a comprehensive security policy with rules and conditions
type SecurityPolicy struct {
	ID          PolicyID     `json:"id" validate:"required"`
	Name        string       `json:"name" validate:"required,min=3,max=100"`
	Description string       `json:"description,omitempty"`
	Type        PolicyType   `json:"type" validate:"required"`
	Status      PolicyStatus `json:"status" validate:"required"`
	Rules       []PolicyRule `json:"rules" validate:"required,min=1"`
	Version     int          `json:"version" validate:"min=1"`

	// Metadata
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" validate:"required"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" validate:"required"`

	// Policy evaluation settings
	EvaluationMode string `json:"evaluation_mode" validate:"oneof=strict permissive"`
	TimeoutMs      int    `json:"timeout_ms" validate:"min=1,max=30000"`

	// Compliance and audit
	Tags           []string          `json:"tags,omitempty"`
	ComplianceData map[string]string `json:"compliance_data,omitempty"`
}

// NewSecurityPolicy creates a new security policy with validation
func NewSecurityPolicy(name, description string, policyType PolicyType, createdBy string) (*SecurityPolicy, error) {
	if err := validatePolicyName(name); err != nil {
		return nil, fmt.Errorf("invalid policy name: %w", err)
	}

	if policyType == "" {
		return nil, fmt.Errorf("policy type is required")
	}

	if createdBy == "" {
		return nil, fmt.Errorf("created by is required")
	}

	return &SecurityPolicy{
		ID:             PolicyID(generatePolicyID()),
		Name:           name,
		Description:    description,
		Type:           policyType,
		Status:         PolicyStatusPending,
		Rules:          []PolicyRule{},
		Version:        1,
		CreatedAt:      time.Now().UTC(),
		CreatedBy:      createdBy,
		UpdatedAt:      time.Now().UTC(),
		UpdatedBy:      createdBy,
		EvaluationMode: "strict",
		TimeoutMs:      5000, // 5 second default timeout
		Tags:           []string{},
		ComplianceData: make(map[string]string),
	}, nil
}

// AddRule adds a new rule to the security policy
func (sp *SecurityPolicy) AddRule(rule PolicyRule) error {
	if err := validatePolicyRule(&rule); err != nil {
		return fmt.Errorf("invalid rule: %w", err)
	}

	// Check for duplicate rule IDs
	for _, existingRule := range sp.Rules {
		if existingRule.ID == rule.ID {
			return fmt.Errorf("rule with ID %s already exists", rule.ID)
		}
	}

	sp.Rules = append(sp.Rules, rule)
	sp.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveRule removes a rule from the security policy
func (sp *SecurityPolicy) RemoveRule(ruleID string) error {
	for i, rule := range sp.Rules {
		if rule.ID == ruleID {
			sp.Rules = append(sp.Rules[:i], sp.Rules[i+1:]...)
			sp.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("rule with ID %s not found", ruleID)
}

// UpdateRule updates an existing rule in the security policy
func (sp *SecurityPolicy) UpdateRule(ruleID string, updatedRule PolicyRule) error {
	if err := validatePolicyRule(&updatedRule); err != nil {
		return fmt.Errorf("invalid rule: %w", err)
	}

	for i, rule := range sp.Rules {
		if rule.ID == ruleID {
			updatedRule.ID = ruleID // Ensure ID consistency
			sp.Rules[i] = updatedRule
			sp.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("rule with ID %s not found", ruleID)
}

// Activate activates the security policy
func (sp *SecurityPolicy) Activate(updatedBy string) error {
	if sp.Status == PolicyStatusArchived {
		return fmt.Errorf("cannot activate archived policy")
	}

	if len(sp.Rules) == 0 {
		return fmt.Errorf("cannot activate policy without rules")
	}

	sp.Status = PolicyStatusActive
	sp.UpdatedAt = time.Now().UTC()
	sp.UpdatedBy = updatedBy
	return nil
}

// Deactivate deactivates the security policy
func (sp *SecurityPolicy) Deactivate(updatedBy string) {
	sp.Status = PolicyStatusInactive
	sp.UpdatedAt = time.Now().UTC()
	sp.UpdatedBy = updatedBy
}

// Archive archives the security policy
func (sp *SecurityPolicy) Archive(updatedBy string) {
	sp.Status = PolicyStatusArchived
	sp.UpdatedAt = time.Now().UTC()
	sp.UpdatedBy = updatedBy
}

// IncrementVersion increments the policy version
func (sp *SecurityPolicy) IncrementVersion() {
	sp.Version++
	sp.UpdatedAt = time.Now().UTC()
}

// AddTag adds a tag to the policy
func (sp *SecurityPolicy) AddTag(tag string) {
	for _, existingTag := range sp.Tags {
		if existingTag == tag {
			return // Tag already exists
		}
	}
	sp.Tags = append(sp.Tags, tag)
	sp.UpdatedAt = time.Now().UTC()
}

// RemoveTag removes a tag from the policy
func (sp *SecurityPolicy) RemoveTag(tag string) {
	for i, existingTag := range sp.Tags {
		if existingTag == tag {
			sp.Tags = append(sp.Tags[:i], sp.Tags[i+1:]...)
			sp.UpdatedAt = time.Now().UTC()
			return
		}
	}
}

// SetComplianceData sets compliance metadata
func (sp *SecurityPolicy) SetComplianceData(key, value string) {
	if sp.ComplianceData == nil {
		sp.ComplianceData = make(map[string]string)
	}
	sp.ComplianceData[key] = value
	sp.UpdatedAt = time.Now().UTC()
}

// IsActive returns true if the policy is active
func (sp *SecurityPolicy) IsActive() bool {
	return sp.Status == PolicyStatusActive
}

// ToJSON converts the policy to JSON string
func (sp *SecurityPolicy) ToJSON() (string, error) {
	data, err := json.Marshal(sp)
	if err != nil {
		return "", fmt.Errorf("failed to marshal policy to JSON: %w", err)
	}
	return string(data), nil
}

// Validate validates the security policy
func (sp *SecurityPolicy) Validate() error {
	if sp.ID == "" {
		return fmt.Errorf("policy ID is required")
	}

	if err := validatePolicyName(sp.Name); err != nil {
		return fmt.Errorf("invalid policy name: %w", err)
	}

	if sp.Type == "" {
		return fmt.Errorf("policy type is required")
	}

	if sp.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	if sp.UpdatedBy == "" {
		return fmt.Errorf("updated by is required")
	}

	if sp.TimeoutMs < 1 || sp.TimeoutMs > 30000 {
		return fmt.Errorf("timeout must be between 1 and 30000 milliseconds")
	}

	for _, rule := range sp.Rules {
		if err := validatePolicyRule(&rule); err != nil {
			return fmt.Errorf("invalid rule %s: %w", rule.ID, err)
		}
	}

	return nil
}

// Helper functions

func validatePolicyName(name string) error {
	if len(name) < 3 || len(name) > 100 {
		return fmt.Errorf("name must be between 3 and 100 characters")
	}
	return nil
}

func validatePolicyRule(rule *PolicyRule) error {
	if rule.ID == "" {
		return fmt.Errorf("rule ID is required")
	}

	if len(rule.Name) < 3 || len(rule.Name) > 100 {
		return fmt.Errorf("rule name must be between 3 and 100 characters")
	}

	if len(rule.Conditions) == 0 {
		return fmt.Errorf("rule must have at least one condition")
	}

	if rule.Action == "" {
		return fmt.Errorf("rule action is required")
	}

	if rule.Priority < 1 || rule.Priority > 1000 {
		return fmt.Errorf("rule priority must be between 1 and 1000")
	}

	for i, condition := range rule.Conditions {
		if condition.Field == "" {
			return fmt.Errorf("condition %d: field is required", i)
		}
		if condition.Operator == "" {
			return fmt.Errorf("condition %d: operator is required", i)
		}
		if condition.Value == nil {
			return fmt.Errorf("condition %d: value is required", i)
		}
	}

	return nil
}

func generatePolicyID() string {
	return fmt.Sprintf("pol_%d_%s", time.Now().Unix(), generateRandomString(8))
}

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	result := make([]byte, length)
	for i := range result {
		result[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(result)
}
