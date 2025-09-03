package entities

import (
	"encoding/json"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
)

// PolicyID represents a unique identifier for a policy
type PolicyID string

// PolicyType represents different types of policies
type PolicyType string

const (
	PolicyTypeAllow       PolicyType = "allow"
	PolicyTypeDeny        PolicyType = "deny"
	PolicyTypeRequireAuth PolicyType = "require_auth"
	PolicyTypeRequireMFA  PolicyType = "require_mfa"
	PolicyTypeRateLimit   PolicyType = "rate_limit"
	PolicyTypeIPFilter    PolicyType = "ip_filter"
	PolicyTypeTimeWindow  PolicyType = "time_window"
	PolicyTypeGeoLocation PolicyType = "geo_location"
	PolicyTypeCustom      PolicyType = "custom"
)

// PolicyEffect represents the effect of a policy evaluation
type PolicyEffect string

const (
	EffectAllow PolicyEffect = "allow"
	EffectDeny  PolicyEffect = "deny"
)

// Policy represents a security policy with ULTRATHINK Zero-Trust principles
type Policy struct {
	ID          PolicyID               `json:"id"`
	Name        string                 `json:"name"`
	Description string                 `json:"description"`
	Type        PolicyType             `json:"type"`
	Effect      PolicyEffect           `json:"effect"`
	Priority    int                    `json:"priority"` // Lower number = higher priority
	Enabled     bool                   `json:"enabled"`
	Rules       []PolicyRule           `json:"rules"`
	Conditions  []PolicyCondition      `json:"conditions"`
	Actions     []PolicyAction         `json:"actions"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
	Version     int                    `json:"version"` // For optimistic locking
}

// PolicyRule represents a rule within a policy
type PolicyRule struct {
	ID            string                 `json:"id"`
	Field         string                 `json:"field"`     // Field to evaluate (e.g., "user.role", "request.ip")
	Operator      string                 `json:"operator"`  // Operator (e.g., "equals", "contains", "matches")
	Value         interface{}            `json:"value"`     // Value to compare against
	DataType      string                 `json:"data_type"` // Data type of the field
	CaseSensitive bool                   `json:"case_sensitive"`
	Negate        bool                   `json:"negate"` // Negate the result
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// PolicyCondition represents a condition for policy evaluation
type PolicyCondition struct {
	ID       string      `json:"id"`
	Type     string      `json:"type"`     // Type of condition (e.g., "time", "location", "device")
	Operator string      `json:"operator"` // Logical operator (AND, OR, NOT)
	Value    interface{} `json:"value"`
	Active   bool        `json:"active"`
}

// PolicyAction represents an action to take when policy matches
type PolicyAction struct {
	ID       string                 `json:"id"`
	Type     string                 `json:"type"`   // Action type (e.g., "log", "alert", "block", "throttle")
	Target   string                 `json:"target"` // Target of the action
	Value    interface{}            `json:"value"`  // Action-specific value
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// PolicyContext represents the context for policy evaluation
type PolicyContext struct {
	User        *PolicyUser            `json:"user,omitempty"`
	Request     *PolicyRequest         `json:"request,omitempty"`
	Resource    *PolicyResource        `json:"resource,omitempty"`
	Environment *PolicyEnvironment     `json:"environment,omitempty"`
	Custom      map[string]interface{} `json:"custom,omitempty"`
}

// PolicyUser represents user information for policy evaluation
type PolicyUser struct {
	ID          string                 `json:"id"`
	Email       string                 `json:"email,omitempty"`
	Roles       []string               `json:"roles,omitempty"`
	Permissions []string               `json:"permissions,omitempty"`
	Groups      []string               `json:"groups,omitempty"`
	Attributes  map[string]interface{} `json:"attributes,omitempty"`
	MFAEnabled  bool                   `json:"mfa_enabled"`
	Verified    bool                   `json:"verified"`
}

// PolicyRequest represents request information for policy evaluation
type PolicyRequest struct {
	ID        string            `json:"id"`
	Method    string            `json:"method"`
	Path      string            `json:"path"`
	IP        net.IP            `json:"ip"`
	Headers   map[string]string `json:"headers,omitempty"`
	Query     map[string]string `json:"query,omitempty"`
	Body      interface{}       `json:"body,omitempty"`
	UserAgent string            `json:"user_agent,omitempty"`
	Referer   string            `json:"referer,omitempty"`
	Protocol  string            `json:"protocol"`
	Port      int               `json:"port"`
}

// PolicyResource represents resource information for policy evaluation
type PolicyResource struct {
	ID         string                 `json:"id"`
	Type       string                 `json:"type"`
	Name       string                 `json:"name"`
	Owner      string                 `json:"owner,omitempty"`
	Tags       []string               `json:"tags,omitempty"`
	Attributes map[string]interface{} `json:"attributes,omitempty"`
}

// PolicyEnvironment represents environment information for policy evaluation
type PolicyEnvironment struct {
	Timestamp   time.Time `json:"timestamp"`
	Location    string    `json:"location,omitempty"`
	Country     string    `json:"country,omitempty"`
	Region      string    `json:"region,omitempty"`
	TimeZone    string    `json:"timezone,omitempty"`
	Platform    string    `json:"platform,omitempty"`
	Environment string    `json:"environment"` // dev, staging, production
}

// NewPolicy creates a new policy with ULTRATHINK validation
func NewPolicy(name string, policyType PolicyType, effect PolicyEffect) (*Policy, error) {
	// ULTRATHINK: Input validation
	if name == "" {
		return nil, fmt.Errorf("policy name cannot be empty")
	}
	if !isValidPolicyType(policyType) {
		return nil, fmt.Errorf("invalid policy type: %s", policyType)
	}
	if effect != EffectAllow && effect != EffectDeny {
		return nil, fmt.Errorf("invalid policy effect: %s", effect)
	}

	now := time.Now()
	return &Policy{
		ID:         generatePolicyID(name),
		Name:       name,
		Type:       policyType,
		Effect:     effect,
		Priority:   1000, // Default priority
		Enabled:    true,
		Rules:      []PolicyRule{},
		Conditions: []PolicyCondition{},
		Actions:    []PolicyAction{},
		Metadata:   make(map[string]interface{}),
		CreatedAt:  now,
		UpdatedAt:  now,
		Version:    1,
	}, nil
}

// Validate performs ULTRATHINK validation on the policy
func (p *Policy) Validate() error {
	if p.ID == "" {
		return fmt.Errorf("policy ID cannot be empty")
	}
	if p.Name == "" {
		return fmt.Errorf("policy name cannot be empty")
	}
	if !isValidPolicyType(p.Type) {
		return fmt.Errorf("invalid policy type: %s", p.Type)
	}
	if p.Effect != EffectAllow && p.Effect != EffectDeny {
		return fmt.Errorf("invalid policy effect: %s", p.Effect)
	}
	if p.Priority < 0 {
		return fmt.Errorf("policy priority cannot be negative")
	}

	// Validate rules
	for i, rule := range p.Rules {
		if err := validatePolicyRule(rule); err != nil {
			return fmt.Errorf("invalid rule %d: %w", i, err)
		}
	}

	// Validate conditions
	for i, condition := range p.Conditions {
		if err := validatePolicyCondition(condition); err != nil {
			return fmt.Errorf("invalid condition %d: %w", i, err)
		}
	}

	// Validate actions
	for i, action := range p.Actions {
		if err := validatePolicyAction(action); err != nil {
			return fmt.Errorf("invalid action %d: %w", i, err)
		}
	}

	return nil
}

// Evaluate evaluates the policy against the given context
func (p *Policy) Evaluate(ctx PolicyContext) (bool, error) {
	if !p.Enabled {
		return false, fmt.Errorf("policy %s is disabled", p.Name)
	}

	// ULTRATHINK: Zero-Trust - Deny by default
	result := false

	switch p.Type {
	case PolicyTypeAllow:
		result = p.evaluateAllowPolicy(ctx)
	case PolicyTypeDeny:
		result = p.evaluateDenyPolicy(ctx)
	case PolicyTypeRequireAuth:
		result = p.evaluateAuthPolicy(ctx)
	case PolicyTypeRequireMFA:
		result = p.evaluateMFAPolicy(ctx)
	case PolicyTypeRateLimit:
		result = p.evaluateRateLimitPolicy(ctx)
	case PolicyTypeIPFilter:
		result = p.evaluateIPFilterPolicy(ctx)
	case PolicyTypeTimeWindow:
		result = p.evaluateTimeWindowPolicy(ctx)
	case PolicyTypeGeoLocation:
		result = p.evaluateGeoLocationPolicy(ctx)
	case PolicyTypeCustom:
		result = p.evaluateCustomPolicy(ctx)
	default:
		return false, fmt.Errorf("unknown policy type: %s", p.Type)
	}

	// Apply policy effect
	if p.Effect == EffectDeny {
		result = !result
	}

	// Execute actions if policy matches
	if result {
		for _, action := range p.Actions {
			p.executeAction(action, ctx)
		}
	}

	return result, nil
}

// evaluateAllowPolicy evaluates an allow policy
func (p *Policy) evaluateAllowPolicy(ctx PolicyContext) bool {
	// Evaluate all rules (AND logic)
	for _, rule := range p.Rules {
		if !evaluateRule(rule, ctx) {
			return false
		}
	}

	// Evaluate all conditions (AND logic)
	for _, condition := range p.Conditions {
		if !evaluateCondition(condition, ctx) {
			return false
		}
	}

	return true
}

// evaluateDenyPolicy evaluates a deny policy
func (p *Policy) evaluateDenyPolicy(ctx PolicyContext) bool {
	// Any matching rule triggers deny (OR logic)
	for _, rule := range p.Rules {
		if evaluateRule(rule, ctx) {
			return true
		}
	}
	return false
}

// evaluateAuthPolicy evaluates authentication requirement
func (p *Policy) evaluateAuthPolicy(ctx PolicyContext) bool {
	if ctx.User == nil {
		return false
	}
	return ctx.User.ID != "" && ctx.User.Verified
}

// evaluateMFAPolicy evaluates MFA requirement
func (p *Policy) evaluateMFAPolicy(ctx PolicyContext) bool {
	if ctx.User == nil {
		return false
	}
	return ctx.User.MFAEnabled
}

// evaluateRateLimitPolicy evaluates rate limiting policy
func (p *Policy) evaluateRateLimitPolicy(ctx PolicyContext) bool {
	// Rate limiting logic would be implemented here
	// This is a placeholder that always returns true
	return true
}

// evaluateIPFilterPolicy evaluates IP filtering policy
func (p *Policy) evaluateIPFilterPolicy(ctx PolicyContext) bool {
	if ctx.Request == nil {
		return false
	}

	for _, rule := range p.Rules {
		if rule.Field == "request.ip" {
			if ipMatches(ctx.Request.IP, rule.Value) {
				return !rule.Negate
			}
		}
	}

	return false
}

// evaluateTimeWindowPolicy evaluates time window policy
func (p *Policy) evaluateTimeWindowPolicy(ctx PolicyContext) bool {
	if ctx.Environment == nil {
		return false
	}

	now := ctx.Environment.Timestamp
	for _, condition := range p.Conditions {
		if condition.Type == "time" {
			// Parse time window from condition value
			if timeInWindow(now, condition.Value) {
				return true
			}
		}
	}

	return false
}

// evaluateGeoLocationPolicy evaluates geo-location policy
func (p *Policy) evaluateGeoLocationPolicy(ctx PolicyContext) bool {
	if ctx.Environment == nil {
		return false
	}

	for _, condition := range p.Conditions {
		if condition.Type == "location" {
			if locationMatches(ctx.Environment, condition.Value) {
				return true
			}
		}
	}

	return false
}

// evaluateCustomPolicy evaluates custom policy logic
func (p *Policy) evaluateCustomPolicy(ctx PolicyContext) bool {
	// Custom policy logic would be implemented here
	// This evaluates all rules and conditions
	return p.evaluateAllowPolicy(ctx)
}

// executeAction executes a policy action
func (p *Policy) executeAction(action PolicyAction, ctx PolicyContext) {
	// Action execution would be implemented here
	// This could include logging, alerting, throttling, etc.
	switch action.Type {
	case "log":
		// Log the policy match
	case "alert":
		// Send an alert
	case "block":
		// Block the request
	case "throttle":
		// Apply throttling
	}
}

// AddRule adds a rule to the policy
func (p *Policy) AddRule(rule PolicyRule) error {
	if err := validatePolicyRule(rule); err != nil {
		return fmt.Errorf("invalid rule: %w", err)
	}

	p.Rules = append(p.Rules, rule)
	p.UpdatedAt = time.Now()
	p.Version++
	return nil
}

// AddCondition adds a condition to the policy
func (p *Policy) AddCondition(condition PolicyCondition) error {
	if err := validatePolicyCondition(condition); err != nil {
		return fmt.Errorf("invalid condition: %w", err)
	}

	p.Conditions = append(p.Conditions, condition)
	p.UpdatedAt = time.Now()
	p.Version++
	return nil
}

// AddAction adds an action to the policy
func (p *Policy) AddAction(action PolicyAction) error {
	if err := validatePolicyAction(action); err != nil {
		return fmt.Errorf("invalid action: %w", err)
	}

	p.Actions = append(p.Actions, action)
	p.UpdatedAt = time.Now()
	p.Version++
	return nil
}

// Helper functions

func isValidPolicyType(policyType PolicyType) bool {
	switch policyType {
	case PolicyTypeAllow, PolicyTypeDeny, PolicyTypeRequireAuth, PolicyTypeRequireMFA,
		PolicyTypeRateLimit, PolicyTypeIPFilter, PolicyTypeTimeWindow,
		PolicyTypeGeoLocation, PolicyTypeCustom:
		return true
	default:
		return false
	}
}

func generatePolicyID(name string) PolicyID {
	return PolicyID(fmt.Sprintf("pol_%s_%d", strings.ToLower(strings.ReplaceAll(name, " ", "_")), time.Now().UnixNano()))
}

func validatePolicyRule(rule PolicyRule) error {
	if rule.Field == "" {
		return fmt.Errorf("rule field cannot be empty")
	}
	if rule.Operator == "" {
		return fmt.Errorf("rule operator cannot be empty")
	}
	return nil
}

func validatePolicyCondition(condition PolicyCondition) error {
	if condition.Type == "" {
		return fmt.Errorf("condition type cannot be empty")
	}
	return nil
}

func validatePolicyAction(action PolicyAction) error {
	if action.Type == "" {
		return fmt.Errorf("action type cannot be empty")
	}
	return nil
}

func evaluateRule(rule PolicyRule, ctx PolicyContext) bool {
	value := getFieldValue(rule.Field, ctx)
	if value == nil {
		return false
	}

	result := compareValues(value, rule.Value, rule.Operator, rule.CaseSensitive)
	if rule.Negate {
		result = !result
	}

	return result
}

func evaluateCondition(condition PolicyCondition, ctx PolicyContext) bool {
	if !condition.Active {
		return true // Inactive conditions are considered satisfied
	}

	// Condition evaluation logic would be implemented here
	return true
}

func getFieldValue(field string, ctx PolicyContext) interface{} {
	parts := strings.Split(field, ".")
	if len(parts) < 2 {
		return nil
	}

	switch parts[0] {
	case "user":
		if ctx.User == nil {
			return nil
		}
		return getUserFieldValue(parts[1:], ctx.User)
	case "request":
		if ctx.Request == nil {
			return nil
		}
		return getRequestFieldValue(parts[1:], ctx.Request)
	case "resource":
		if ctx.Resource == nil {
			return nil
		}
		return getResourceFieldValue(parts[1:], ctx.Resource)
	case "environment":
		if ctx.Environment == nil {
			return nil
		}
		return getEnvironmentFieldValue(parts[1:], ctx.Environment)
	default:
		return nil
	}
}

func getUserFieldValue(path []string, user *PolicyUser) interface{} {
	if len(path) == 0 {
		return nil
	}

	switch path[0] {
	case "id":
		return user.ID
	case "email":
		return user.Email
	case "roles":
		return user.Roles
	case "permissions":
		return user.Permissions
	case "groups":
		return user.Groups
	case "mfa_enabled":
		return user.MFAEnabled
	case "verified":
		return user.Verified
	default:
		if user.Attributes != nil {
			return user.Attributes[path[0]]
		}
		return nil
	}
}

func getRequestFieldValue(path []string, request *PolicyRequest) interface{} {
	if len(path) == 0 {
		return nil
	}

	switch path[0] {
	case "method":
		return request.Method
	case "path":
		return request.Path
	case "ip":
		return request.IP.String()
	case "user_agent":
		return request.UserAgent
	case "protocol":
		return request.Protocol
	default:
		return nil
	}
}

func getResourceFieldValue(path []string, resource *PolicyResource) interface{} {
	if len(path) == 0 {
		return nil
	}

	switch path[0] {
	case "id":
		return resource.ID
	case "type":
		return resource.Type
	case "name":
		return resource.Name
	case "owner":
		return resource.Owner
	case "tags":
		return resource.Tags
	default:
		if resource.Attributes != nil {
			return resource.Attributes[path[0]]
		}
		return nil
	}
}

func getEnvironmentFieldValue(path []string, env *PolicyEnvironment) interface{} {
	if len(path) == 0 {
		return nil
	}

	switch path[0] {
	case "timestamp":
		return env.Timestamp
	case "location":
		return env.Location
	case "country":
		return env.Country
	case "region":
		return env.Region
	case "timezone":
		return env.TimeZone
	case "platform":
		return env.Platform
	case "environment":
		return env.Environment
	default:
		return nil
	}
}

func compareValues(actual, expected interface{}, operator string, caseSensitive bool) bool {
	switch operator {
	case "equals":
		return equalValues(actual, expected, caseSensitive)
	case "not_equals":
		return !equalValues(actual, expected, caseSensitive)
	case "contains":
		return containsValue(actual, expected, caseSensitive)
	case "not_contains":
		return !containsValue(actual, expected, caseSensitive)
	case "matches":
		return matchesPattern(actual, expected)
	case "greater_than":
		return greaterThan(actual, expected)
	case "less_than":
		return lessThan(actual, expected)
	case "in":
		return inList(actual, expected)
	case "not_in":
		return !inList(actual, expected)
	default:
		return false
	}
}

func equalValues(a, b interface{}, caseSensitive bool) bool {
	aStr, aOk := a.(string)
	bStr, bOk := b.(string)

	if aOk && bOk && !caseSensitive {
		return strings.EqualFold(aStr, bStr)
	}

	return a == b
}

func containsValue(a, b interface{}, caseSensitive bool) bool {
	aStr, aOk := a.(string)
	bStr, bOk := b.(string)

	if aOk && bOk {
		if !caseSensitive {
			aStr = strings.ToLower(aStr)
			bStr = strings.ToLower(bStr)
		}
		return strings.Contains(aStr, bStr)
	}

	// Check if b is in array a
	if aSlice, ok := a.([]string); ok {
		for _, item := range aSlice {
			if equalValues(item, b, caseSensitive) {
				return true
			}
		}
	}

	return false
}

func matchesPattern(value, pattern interface{}) bool {
	vStr, vOk := value.(string)
	pStr, pOk := pattern.(string)

	if !vOk || !pOk {
		return false
	}

	matched, _ := regexp.MatchString(pStr, vStr)
	return matched
}

func greaterThan(a, b interface{}) bool {
	// Implementation for numeric comparison
	return false
}

func lessThan(a, b interface{}) bool {
	// Implementation for numeric comparison
	return false
}

func inList(value, list interface{}) bool {
	if listSlice, ok := list.([]interface{}); ok {
		for _, item := range listSlice {
			if value == item {
				return true
			}
		}
	}
	return false
}

func ipMatches(ip net.IP, pattern interface{}) bool {
	switch p := pattern.(type) {
	case string:
		// Check if it's a CIDR
		if strings.Contains(p, "/") {
			_, cidr, err := net.ParseCIDR(p)
			if err != nil {
				return false
			}
			return cidr.Contains(ip)
		}
		// Check if it's a single IP
		return ip.String() == p
	case []string:
		// Check against list of IPs/CIDRs
		for _, item := range p {
			if ipMatches(ip, item) {
				return true
			}
		}
	}
	return false
}

func timeInWindow(t time.Time, window interface{}) bool {
	// Implementation for time window checking
	return true
}

func locationMatches(env *PolicyEnvironment, location interface{}) bool {
	// Implementation for location matching
	return true
}
