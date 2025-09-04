package entities

import (
	"fmt"
	"strings"
	"time"
)

// ACLID represents a unique identifier for ACLs
type ACLID string

// ResourceType represents the type of resource being protected
type ResourceType string

const (
	ResourceTypeServer   ResourceType = "server"
	ResourceTypeDatabase ResourceType = "database"
	ResourceTypeAPI      ResourceType = "api"
	ResourceTypeFile     ResourceType = "file"
	ResourceTypeNetwork  ResourceType = "network"
	ResourceTypeService  ResourceType = "service"
)

// Permission represents a permission that can be granted
type Permission string

const (
	PermissionRead    Permission = "read"
	PermissionWrite   Permission = "write"
	PermissionExecute Permission = "execute"
	PermissionDelete  Permission = "delete"
	PermissionCreate  Permission = "create"
	PermissionUpdate  Permission = "update"
	PermissionAdmin   Permission = "admin"
	PermissionAll     Permission = "*"
)

// PrincipalType represents the type of principal (subject)
type PrincipalType string

const (
	PrincipalTypeUser  PrincipalType = "user"
	PrincipalTypeGroup PrincipalType = "group"
	PrincipalTypeRole  PrincipalType = "role"
	PrincipalTypeAPI   PrincipalType = "api_key"
)

// EffectType represents whether access is allowed or denied
type EffectType string

const (
	EffectAllow EffectType = "allow"
	EffectDeny  EffectType = "deny"
)

// ACLStatus represents the status of an ACL
type ACLStatus string

const (
	ACLStatusActive   ACLStatus = "active"
	ACLStatusInactive ACLStatus = "inactive"
	ACLStatusPending  ACLStatus = "pending"
)

// Principal represents an entity that can be granted permissions
type Principal struct {
	Type       PrincipalType     `json:"type" validate:"required"`
	Identifier string            `json:"identifier" validate:"required"`
	Name       string            `json:"name,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// Resource represents a resource that can be protected
type Resource struct {
	Type       ResourceType      `json:"type" validate:"required"`
	Identifier string            `json:"identifier" validate:"required"`
	Name       string            `json:"name,omitempty"`
	Path       string            `json:"path,omitempty"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// Condition represents a condition that must be met for the ACL to apply
type Condition struct {
	Field    string      `json:"field" validate:"required"`
	Operator string      `json:"operator" validate:"required,oneof=eq ne gt lt ge le in nin contains"`
	Value    interface{} `json:"value" validate:"required"`
}

// ACLEntry represents a single access control entry
type ACLEntry struct {
	ID          string       `json:"id" validate:"required"`
	Principal   Principal    `json:"principal" validate:"required"`
	Resource    Resource     `json:"resource" validate:"required"`
	Permissions []Permission `json:"permissions" validate:"required,min=1"`
	Effect      EffectType   `json:"effect" validate:"required"`
	Conditions  []Condition  `json:"conditions,omitempty"`
	Priority    int          `json:"priority" validate:"min=1,max=1000"`

	// Time-based access control
	ValidFrom time.Time `json:"valid_from,omitempty"`
	ValidTo   time.Time `json:"valid_to,omitempty"`

	// Metadata
	Description string            `json:"description,omitempty"`
	Tags        []string          `json:"tags,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

// ACL represents a complete Access Control List
type ACL struct {
	ID          ACLID      `json:"id" validate:"required"`
	Name        string     `json:"name" validate:"required,min=3,max=100"`
	Description string     `json:"description,omitempty"`
	Resource    Resource   `json:"resource" validate:"required"`
	Entries     []ACLEntry `json:"entries" validate:"required,min=1"`

	// Inheritance settings
	InheritFrom  []ACLID `json:"inherit_from,omitempty"`
	AllowInherit bool    `json:"allow_inherit"`
	InheritMode  string  `json:"inherit_mode" validate:"oneof=merge override"`

	// Evaluation settings
	DefaultEffect  EffectType `json:"default_effect" validate:"required"`
	EvaluationMode string     `json:"evaluation_mode" validate:"oneof=first_match all_match"`

	// Status and metadata
	Status    ACLStatus `json:"status" validate:"required"`
	Version   int       `json:"version" validate:"min=1"`
	CreatedAt time.Time `json:"created_at"`
	CreatedBy string    `json:"created_by" validate:"required"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by" validate:"required"`

	// Compliance and audit
	PolicyID       PolicyID          `json:"policy_id,omitempty"`
	Tags           []string          `json:"tags,omitempty"`
	ComplianceData map[string]string `json:"compliance_data,omitempty"`
}

// NewACL creates a new Access Control List
func NewACL(name, description string, resource Resource, defaultEffect EffectType, createdBy string) (*ACL, error) {
	if err := validateACLName(name); err != nil {
		return nil, fmt.Errorf("invalid ACL name: %w", err)
	}

	if err := validateResource(&resource); err != nil {
		return nil, fmt.Errorf("invalid resource: %w", err)
	}

	if defaultEffect != EffectAllow && defaultEffect != EffectDeny {
		return nil, fmt.Errorf("default effect must be allow or deny")
	}

	if createdBy == "" {
		return nil, fmt.Errorf("created by is required")
	}

	return &ACL{
		ID:             ACLID(generateACLID()),
		Name:           name,
		Description:    description,
		Resource:       resource,
		Entries:        []ACLEntry{},
		InheritFrom:    []ACLID{},
		AllowInherit:   true,
		InheritMode:    "merge",
		DefaultEffect:  defaultEffect,
		EvaluationMode: "first_match",
		Status:         ACLStatusPending,
		Version:        1,
		CreatedAt:      time.Now().UTC(),
		CreatedBy:      createdBy,
		UpdatedAt:      time.Now().UTC(),
		UpdatedBy:      createdBy,
		Tags:           []string{},
		ComplianceData: make(map[string]string),
	}, nil
}

// AddEntry adds a new ACL entry
func (acl *ACL) AddEntry(entry ACLEntry) error {
	if err := validateACLEntry(&entry); err != nil {
		return fmt.Errorf("invalid ACL entry: %w", err)
	}

	// Check for duplicate entry IDs
	for _, existingEntry := range acl.Entries {
		if existingEntry.ID == entry.ID {
			return fmt.Errorf("entry with ID %s already exists", entry.ID)
		}
	}

	// Set default metadata if not provided
	if entry.Metadata == nil {
		entry.Metadata = make(map[string]string)
	}
	if entry.Tags == nil {
		entry.Tags = []string{}
	}

	acl.Entries = append(acl.Entries, entry)
	acl.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveEntry removes an ACL entry by ID
func (acl *ACL) RemoveEntry(entryID string) error {
	for i, entry := range acl.Entries {
		if entry.ID == entryID {
			acl.Entries = append(acl.Entries[:i], acl.Entries[i+1:]...)
			acl.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("entry with ID %s not found", entryID)
}

// UpdateEntry updates an existing ACL entry
func (acl *ACL) UpdateEntry(entryID string, updatedEntry ACLEntry) error {
	if err := validateACLEntry(&updatedEntry); err != nil {
		return fmt.Errorf("invalid ACL entry: %w", err)
	}

	for i, entry := range acl.Entries {
		if entry.ID == entryID {
			updatedEntry.ID = entryID // Ensure ID consistency
			acl.Entries[i] = updatedEntry
			acl.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("entry with ID %s not found", entryID)
}

// AddInheritance adds an ACL to inherit from
func (acl *ACL) AddInheritance(parentACLID ACLID) error {
	if parentACLID == acl.ID {
		return fmt.Errorf("ACL cannot inherit from itself")
	}

	// Check for duplicate inheritance
	for _, existing := range acl.InheritFrom {
		if existing == parentACLID {
			return fmt.Errorf("ACL already inherits from %s", parentACLID)
		}
	}

	acl.InheritFrom = append(acl.InheritFrom, parentACLID)
	acl.UpdatedAt = time.Now().UTC()
	return nil
}

// RemoveInheritance removes an ACL from inheritance list
func (acl *ACL) RemoveInheritance(parentACLID ACLID) error {
	for i, existing := range acl.InheritFrom {
		if existing == parentACLID {
			acl.InheritFrom = append(acl.InheritFrom[:i], acl.InheritFrom[i+1:]...)
			acl.UpdatedAt = time.Now().UTC()
			return nil
		}
	}
	return fmt.Errorf("ACL does not inherit from %s", parentACLID)
}

// CheckPermission evaluates if a principal has a specific permission on the resource
func (acl *ACL) CheckPermission(principal Principal, permission Permission, context map[string]interface{}) (bool, error) {
	if !acl.IsActive() {
		return false, fmt.Errorf("ACL is not active")
	}

	var matchingEntries []ACLEntry

	// Find matching entries
	for _, entry := range acl.Entries {
		if acl.entryMatches(entry, principal, permission, context) {
			matchingEntries = append(matchingEntries, entry)
		}
	}

	// Sort by priority (higher priority first)
	for i := 0; i < len(matchingEntries)-1; i++ {
		for j := i + 1; j < len(matchingEntries); j++ {
			if matchingEntries[i].Priority < matchingEntries[j].Priority {
				matchingEntries[i], matchingEntries[j] = matchingEntries[j], matchingEntries[i]
			}
		}
	}

	// Evaluate based on evaluation mode
	switch acl.EvaluationMode {
	case "first_match":
		if len(matchingEntries) > 0 {
			return matchingEntries[0].Effect == EffectAllow, nil
		}
	case "all_match":
		allowCount := 0
		denyCount := 0
		for _, entry := range matchingEntries {
			if entry.Effect == EffectAllow {
				allowCount++
			} else {
				denyCount++
			}
		}
		if denyCount > 0 {
			return false, nil // Any deny overrides allow
		}
		if allowCount > 0 {
			return true, nil
		}
	}

	// Apply default effect
	return acl.DefaultEffect == EffectAllow, nil
}

// entryMatches checks if an ACL entry matches the given principal and permission
func (acl *ACL) entryMatches(entry ACLEntry, principal Principal, permission Permission, context map[string]interface{}) bool {
	// Check principal match
	if !acl.principalMatches(entry.Principal, principal) {
		return false
	}

	// Check permission match
	if !acl.permissionMatches(entry.Permissions, permission) {
		return false
	}

	// Check time validity
	now := time.Now().UTC()
	if !entry.ValidFrom.IsZero() && now.Before(entry.ValidFrom) {
		return false
	}
	if !entry.ValidTo.IsZero() && now.After(entry.ValidTo) {
		return false
	}

	// Check conditions
	for _, condition := range entry.Conditions {
		if !acl.conditionMatches(condition, context) {
			return false
		}
	}

	return true
}

// principalMatches checks if principals match
func (acl *ACL) principalMatches(entryPrincipal, requestPrincipal Principal) bool {
	return entryPrincipal.Type == requestPrincipal.Type &&
		entryPrincipal.Identifier == requestPrincipal.Identifier
}

// permissionMatches checks if the requested permission is granted
func (acl *ACL) permissionMatches(entryPermissions []Permission, requestedPermission Permission) bool {
	for _, perm := range entryPermissions {
		if perm == PermissionAll || perm == requestedPermission {
			return true
		}
	}
	return false
}

// conditionMatches evaluates a condition against context
func (acl *ACL) conditionMatches(condition Condition, context map[string]interface{}) bool {
	contextValue, exists := context[condition.Field]
	if !exists {
		return false
	}

	switch condition.Operator {
	case "eq":
		return contextValue == condition.Value
	case "ne":
		return contextValue != condition.Value
	case "in":
		if values, ok := condition.Value.([]interface{}); ok {
			for _, v := range values {
				if contextValue == v {
					return true
				}
			}
		}
		return false
	case "contains":
		if str, ok := contextValue.(string); ok {
			if searchStr, ok := condition.Value.(string); ok {
				return strings.Contains(str, searchStr)
			}
		}
		return false
	default:
		return false
	}
}

// Activate activates the ACL
func (acl *ACL) Activate(updatedBy string) error {
	if len(acl.Entries) == 0 {
		return fmt.Errorf("cannot activate ACL without entries")
	}

	if err := acl.Validate(); err != nil {
		return fmt.Errorf("cannot activate invalid ACL: %w", err)
	}

	acl.Status = ACLStatusActive
	acl.UpdatedAt = time.Now().UTC()
	acl.UpdatedBy = updatedBy
	return nil
}

// Deactivate deactivates the ACL
func (acl *ACL) Deactivate(updatedBy string) {
	acl.Status = ACLStatusInactive
	acl.UpdatedAt = time.Now().UTC()
	acl.UpdatedBy = updatedBy
}

// IsActive returns true if the ACL is active
func (acl *ACL) IsActive() bool {
	return acl.Status == ACLStatusActive
}

// IncrementVersion increments the ACL version
func (acl *ACL) IncrementVersion() {
	acl.Version++
	acl.UpdatedAt = time.Now().UTC()
}

// GetEntriesForPrincipal returns all entries that apply to a specific principal
func (acl *ACL) GetEntriesForPrincipal(principal Principal) []ACLEntry {
	var matchingEntries []ACLEntry
	for _, entry := range acl.Entries {
		if acl.principalMatches(entry.Principal, principal) {
			matchingEntries = append(matchingEntries, entry)
		}
	}
	return matchingEntries
}

// Validate validates the ACL
func (acl *ACL) Validate() error {
	if acl.ID == "" {
		return fmt.Errorf("ACL ID is required")
	}

	if err := validateACLName(acl.Name); err != nil {
		return fmt.Errorf("invalid ACL name: %w", err)
	}

	if err := validateResource(&acl.Resource); err != nil {
		return fmt.Errorf("invalid resource: %w", err)
	}

	if acl.DefaultEffect != EffectAllow && acl.DefaultEffect != EffectDeny {
		return fmt.Errorf("invalid default effect")
	}

	if acl.CreatedBy == "" {
		return fmt.Errorf("created by is required")
	}

	if acl.UpdatedBy == "" {
		return fmt.Errorf("updated by is required")
	}

	// Validate entries
	for i, entry := range acl.Entries {
		if err := validateACLEntry(&entry); err != nil {
			return fmt.Errorf("invalid entry %d: %w", i, err)
		}
	}

	// Check for circular inheritance
	if err := acl.checkCircularInheritance(); err != nil {
		return fmt.Errorf("circular inheritance detected: %w", err)
	}

	return nil
}

// checkCircularInheritance checks for circular inheritance dependencies
func (acl *ACL) checkCircularInheritance() error {
	visited := make(map[ACLID]bool)
	return acl.checkCircularInheritanceRecursive(acl.ID, visited)
}

func (acl *ACL) checkCircularInheritanceRecursive(currentID ACLID, visited map[ACLID]bool) error {
	if visited[currentID] {
		return fmt.Errorf("circular inheritance involving ACL %s", currentID)
	}
	visited[currentID] = true

	for _, parentID := range acl.InheritFrom {
		if parentID == currentID {
			return fmt.Errorf("ACL cannot inherit from itself")
		}
		// Note: In a real implementation, we would need to fetch parent ACLs
		// and check their inheritance chains
	}

	return nil
}

// Helper functions

func validateACLName(name string) error {
	if len(name) < 3 || len(name) > 100 {
		return fmt.Errorf("name must be between 3 and 100 characters")
	}
	return nil
}

func validateResource(resource *Resource) error {
	if resource.Type == "" {
		return fmt.Errorf("resource type is required")
	}

	if resource.Identifier == "" {
		return fmt.Errorf("resource identifier is required")
	}

	return nil
}

func validateACLEntry(entry *ACLEntry) error {
	if entry.ID == "" {
		return fmt.Errorf("entry ID is required")
	}

	if entry.Principal.Type == "" {
		return fmt.Errorf("principal type is required")
	}

	if entry.Principal.Identifier == "" {
		return fmt.Errorf("principal identifier is required")
	}

	if len(entry.Permissions) == 0 {
		return fmt.Errorf("at least one permission is required")
	}

	if entry.Effect != EffectAllow && entry.Effect != EffectDeny {
		return fmt.Errorf("effect must be allow or deny")
	}

	if entry.Priority < 1 || entry.Priority > 1000 {
		return fmt.Errorf("priority must be between 1 and 1000")
	}

	// Validate time range
	if !entry.ValidFrom.IsZero() && !entry.ValidTo.IsZero() && entry.ValidFrom.After(entry.ValidTo) {
		return fmt.Errorf("valid_from cannot be after valid_to")
	}

	return nil
}

func generateACLID() string {
	return fmt.Sprintf("acl_%d_%s", time.Now().Unix(), generateRandomString(8))
}
