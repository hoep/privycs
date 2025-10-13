package entities

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"strings"
	"time"
)

// RoleID represents a unique identifier for a role
type RoleID string

// Permission represents a specific permission
type Permission string

// Common permissions
const (
	PermissionUserRead   Permission = "user:read"
	PermissionUserWrite  Permission = "user:write"
	PermissionUserDelete Permission = "user:delete"
	PermissionRoleRead   Permission = "role:read"
	PermissionRoleWrite  Permission = "role:write"
	PermissionRoleDelete Permission = "role:delete"
	PermissionVPNRead    Permission = "vpn:read"
	PermissionVPNWrite   Permission = "vpn:write"
	PermissionVPNDelete  Permission = "vpn:delete"
	PermissionAdminAll   Permission = "admin:*"
)

// Role represents a role entity with RBAC support
type Role struct {
	ID          RoleID                 `json:"id"`
	Name        string                 `json:"name"`
	DisplayName string                 `json:"display_name"`
	Description string                 `json:"description"`
	Permissions []Permission           `json:"permissions"`
	Priority    int                    `json:"priority"`            // Higher priority overrides lower
	IsSystem    bool                   `json:"is_system"`           // System roles cannot be deleted
	IsDefault   bool                   `json:"is_default"`          // Assigned to new users
	MaxUsers    int                    `json:"max_users,omitempty"` // 0 = unlimited
	Conditions  []RoleCondition        `json:"conditions,omitempty"`
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
	CreatedAt   time.Time              `json:"created_at"`
	UpdatedAt   time.Time              `json:"updated_at"`
}

// RoleCondition represents a condition for role application
type RoleCondition struct {
	Type     string                 `json:"type"`     // time, ip, attribute
	Operator string                 `json:"operator"` // equals, contains, between
	Value    interface{}            `json:"value"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// RoleHierarchy manages role inheritance
type RoleHierarchy struct {
	RoleID     RoleID    `json:"role_id"`
	ParentID   RoleID    `json:"parent_id"`
	InheritAll bool      `json:"inherit_all"`
	Overrides  []string  `json:"overrides,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// NewRole creates a new role with comprehensive validation
func NewRole(name, displayName, description string) (*Role, error) {
	// Input validation
	if name == "" {
		return nil, fmt.Errorf("role name cannot be empty")
	}
	if !isValidRoleName(name) {
		return nil, fmt.Errorf("invalid role name format")
	}
	if displayName == "" {
		displayName = name
	}

	now := time.Now()
	roleID := generateRoleID(name)

	return &Role{
		ID:          roleID,
		Name:        strings.ToLower(name),
		DisplayName: displayName,
		Description: description,
		Permissions: []Permission{},
		Priority:    1000, // Default priority
		IsSystem:    false,
		IsDefault:   false,
		MaxUsers:    0, // Unlimited by default
		Conditions:  []RoleCondition{},
		Metadata:    make(map[string]interface{}),
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

// Validate validates the role entity
func (r *Role) Validate() error {
	// Comprehensive validation
	if r.ID == "" {
		return fmt.Errorf("role ID cannot be empty")
	}
	if r.Name == "" {
		return fmt.Errorf("role name cannot be empty")
	}
	if !isValidRoleName(r.Name) {
		return fmt.Errorf("invalid role name format")
	}
	if r.Priority < 0 {
		return fmt.Errorf("role priority cannot be negative")
	}
	if r.MaxUsers < 0 {
		return fmt.Errorf("max users cannot be negative")
	}

	// Validate permissions
	for _, perm := range r.Permissions {
		if !isValidPermission(perm) {
			return fmt.Errorf("invalid permission: %s", perm)
		}
	}

	// Validate conditions
	for _, cond := range r.Conditions {
		if err := validateRoleCondition(cond); err != nil {
			return fmt.Errorf("invalid condition: %w", err)
		}
	}

	return nil
}

// HasPermission checks if role has a specific permission
func (r *Role) HasPermission(permission Permission) bool {
	// Check for wildcard admin permission
	for _, p := range r.Permissions {
		if p == PermissionAdminAll {
			return true
		}
		if p == permission {
			return true
		}
		// Check for wildcard permissions (e.g., "user:*")
		if strings.HasSuffix(string(p), ":*") {
			prefix := strings.TrimSuffix(string(p), "*")
			if strings.HasPrefix(string(permission), prefix) {
				return true
			}
		}
	}
	return false
}

// AddPermission adds a permission to the role
func (r *Role) AddPermission(permission Permission) error {
	if !isValidPermission(permission) {
		return fmt.Errorf("invalid permission: %s", permission)
	}

	if !r.HasPermission(permission) {
		r.Permissions = append(r.Permissions, permission)
		r.UpdatedAt = time.Now()
	}

	return nil
}

// RemovePermission removes a permission from the role
func (r *Role) RemovePermission(permission Permission) {
	permissions := []Permission{}
	for _, p := range r.Permissions {
		if p != permission {
			permissions = append(permissions, p)
		}
	}
	r.Permissions = permissions
	r.UpdatedAt = time.Now()
}

// AddCondition adds a condition to the role
func (r *Role) AddCondition(condition RoleCondition) error {
	if err := validateRoleCondition(condition); err != nil {
		return fmt.Errorf("invalid condition: %w", err)
	}

	r.Conditions = append(r.Conditions, condition)
	r.UpdatedAt = time.Now()

	return nil
}

// EvaluateConditions evaluates role conditions against context
func (r *Role) EvaluateConditions(context map[string]interface{}) bool {
	if len(r.Conditions) == 0 {
		return true // No conditions means always applicable
	}

	for _, condition := range r.Conditions {
		if !evaluateCondition(condition, context) {
			return false
		}
	}

	return true
}

// Clone creates a copy of the role
func (r *Role) Clone(newName string) (*Role, error) {
	clone, err := NewRole(newName, r.DisplayName, r.Description)
	if err != nil {
		return nil, err
	}

	clone.Permissions = append([]Permission{}, r.Permissions...)
	clone.Priority = r.Priority
	clone.MaxUsers = r.MaxUsers
	clone.Conditions = append([]RoleCondition{}, r.Conditions...)

	// Copy metadata
	for k, v := range r.Metadata {
		clone.Metadata[k] = v
	}

	return clone, nil
}

// IsHigherPriority checks if this role has higher priority than another
func (r *Role) IsHigherPriority(other *Role) bool {
	return r.Priority > other.Priority
}

// CanAssignRole checks if this role can assign another role
func (r *Role) CanAssignRole(targetRole *Role) bool {
	// System roles can assign any role
	if r.IsSystem {
		return true
	}

	// Check if has role management permission
	if !r.HasPermission(PermissionRoleWrite) {
		return false
	}

	// Can only assign roles with equal or lower priority
	return r.Priority >= targetRole.Priority
}

// Helper functions

func generateRoleID(name string) RoleID {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		// Crypto random failure is critical - panic is appropriate for security operations
		panic(fmt.Sprintf("CRITICAL: Failed to generate secure RoleID: %v", err))
	}
	return RoleID(fmt.Sprintf("role_%s_%s",
		strings.ReplaceAll(strings.ToLower(name), " ", "_"),
		base64.RawURLEncoding.EncodeToString(b)[:8]))
}

func isValidRoleName(name string) bool {
	// Allow alphanumeric, underscore, hyphen, and space
	for _, char := range name {
		if !((char >= 'a' && char <= 'z') ||
			(char >= 'A' && char <= 'Z') ||
			(char >= '0' && char <= '9') ||
			char == '_' || char == '-' || char == ' ') {
			return false
		}
	}
	return len(name) >= 2 && len(name) <= 64
}

func isValidPermission(permission Permission) bool {
	// Simple validation: must have resource:action format
	parts := strings.Split(string(permission), ":")
	if len(parts) != 2 {
		return false
	}

	// Resource and action must not be empty
	return parts[0] != "" && parts[1] != ""
}

func validateRoleCondition(condition RoleCondition) error {
	// Validate condition type
	switch condition.Type {
	case "time", "ip", "attribute", "location", "device":
		// Valid types
	default:
		return fmt.Errorf("invalid condition type: %s", condition.Type)
	}

	// Validate operator
	switch condition.Operator {
	case "equals", "not_equals", "contains", "not_contains", "between", "greater_than", "less_than":
		// Valid operators
	default:
		return fmt.Errorf("invalid condition operator: %s", condition.Operator)
	}

	// Validate value is not nil
	if condition.Value == nil {
		return fmt.Errorf("condition value cannot be nil")
	}

	return nil
}

func evaluateCondition(condition RoleCondition, context map[string]interface{}) bool {
	contextValue, exists := context[condition.Type]
	if !exists {
		return false // Condition cannot be evaluated without context
	}

	switch condition.Operator {
	case "equals":
		return fmt.Sprintf("%v", contextValue) == fmt.Sprintf("%v", condition.Value)
	case "not_equals":
		return fmt.Sprintf("%v", contextValue) != fmt.Sprintf("%v", condition.Value)
	case "contains":
		return strings.Contains(fmt.Sprintf("%v", contextValue), fmt.Sprintf("%v", condition.Value))
	case "not_contains":
		return !strings.Contains(fmt.Sprintf("%v", contextValue), fmt.Sprintf("%v", condition.Value))
	// Additional operators can be implemented as needed
	default:
		return false
	}
}

// PredefinedRoles returns system predefined roles
func PredefinedRoles() []*Role {
	now := time.Now()

	// Super Admin role
	superAdmin := &Role{
		ID:          "role_super_admin",
		Name:        "super_admin",
		DisplayName: "Super Administrator",
		Description: "Full system access with all permissions",
		Permissions: []Permission{PermissionAdminAll},
		Priority:    10000,
		IsSystem:    true,
		IsDefault:   false,
		MaxUsers:    0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	// Admin role
	admin := &Role{
		ID:          "role_admin",
		Name:        "admin",
		DisplayName: "Administrator",
		Description: "Administrative access with most permissions",
		Permissions: []Permission{
			PermissionUserRead, PermissionUserWrite, PermissionUserDelete,
			PermissionRoleRead, PermissionRoleWrite,
			PermissionVPNRead, PermissionVPNWrite, PermissionVPNDelete,
		},
		Priority:  5000,
		IsSystem:  true,
		IsDefault: false,
		MaxUsers:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// User role
	user := &Role{
		ID:          "role_user",
		Name:        "user",
		DisplayName: "User",
		Description: "Standard user with basic permissions",
		Permissions: []Permission{
			PermissionUserRead,
			PermissionVPNRead,
		},
		Priority:  1000,
		IsSystem:  true,
		IsDefault: true, // Default role for new users
		MaxUsers:  0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	// Guest role
	guest := &Role{
		ID:          "role_guest",
		Name:        "guest",
		DisplayName: "Guest",
		Description: "Limited guest access",
		Permissions: []Permission{},
		Priority:    100,
		IsSystem:    true,
		IsDefault:   false,
		MaxUsers:    0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return []*Role{superAdmin, admin, user, guest}
}
