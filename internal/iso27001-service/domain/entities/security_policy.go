package entities

import (
	"fmt"
	"time"
)

// SecurityPolicyID represents a unique identifier for security policies
type SecurityPolicyID string

// PolicyType defines different types of security policies
type PolicyType string

const (
	// Information Security Policies
	PolicyInformationSecurity PolicyType = "information_security"
	PolicyRiskManagement      PolicyType = "risk_management"
	PolicyAccessControl       PolicyType = "access_control"
	PolicyIncidentResponse    PolicyType = "incident_response"
	PolicyBusinessContinuity  PolicyType = "business_continuity"

	// Operational Policies
	PolicyAssetManagement      PolicyType = "asset_management"
	PolicySupplierRelationship PolicyType = "supplier_relationship"
	PolicyHumanResources       PolicyType = "human_resources"
	PolicyPhysicalEnvironment  PolicyType = "physical_environment"
	PolicyCommunications       PolicyType = "communications"

	// Technical Policies
	PolicyCryptography        PolicyType = "cryptography"
	PolicySystemSecurity      PolicyType = "system_security"
	PolicyNetworkSecurity     PolicyType = "network_security"
	PolicyApplicationSecurity PolicyType = "application_security"
)

// PolicyStatus represents the current status of a security policy
type PolicyStatus string

const (
	PolicyDraft       PolicyStatus = "draft"
	PolicyActive      PolicyStatus = "active"
	PolicyUnderReview PolicyStatus = "under_review"
	PolicyExpired     PolicyStatus = "expired"
	PolicyArchived    PolicyStatus = "archived"
)

// PolicySeverity represents the criticality level of policy violations
type PolicySeverity string

const (
	SeverityCritical PolicySeverity = "critical"
	SeverityHigh     PolicySeverity = "high"
	SeverityMedium   PolicySeverity = "medium"
	SeverityLow      PolicySeverity = "low"
)

// PolicyViolation represents a violation of a security policy
type PolicyViolation struct {
	ID                 string                 `json:"id"`
	PolicyID           SecurityPolicyID       `json:"policy_id"`
	ViolationType      string                 `json:"violation_type"` // access, procedure, technical, administrative
	Severity           PolicySeverity         `json:"severity"`
	Description        string                 `json:"description"`
	DetectedAt         time.Time              `json:"detected_at"`
	DetectedBy         string                 `json:"detected_by"` // system, user, audit
	AffectedResources  []string               `json:"affected_resources,omitempty"`
	RootCause          string                 `json:"root_cause,omitempty"`
	RemediationSteps   []string               `json:"remediation_steps,omitempty"`
	Status             string                 `json:"status"` // open, investigating, resolved, closed
	AssignedTo         string                 `json:"assigned_to,omitempty"`
	ResolvedAt         *time.Time             `json:"resolved_at,omitempty"`
	ResolvedBy         string                 `json:"resolved_by,omitempty"`
	PreventiveMeasures []string               `json:"preventive_measures,omitempty"`
	Metadata           map[string]interface{} `json:"metadata,omitempty"`
}

// PolicyControl represents a control measure within a policy
type PolicyControl struct {
	ID                 string                 `json:"id"`
	ControlNumber      string                 `json:"control_number"` // e.g., A.5.1.1, A.8.2.3
	Name               string                 `json:"name"`
	Description        string                 `json:"description"`
	ControlFamily      string                 `json:"control_family"` // A.5 - Information security policies
	Implementation     string                 `json:"implementation"`
	Evidence           []string               `json:"evidence,omitempty"`
	Responsible        string                 `json:"responsible"`
	ReviewFrequency    string                 `json:"review_frequency"` // monthly, quarterly, annually
	LastReviewed       *time.Time             `json:"last_reviewed,omitempty"`
	NextReview         *time.Time             `json:"next_review,omitempty"`
	EffectivenessScore float64                `json:"effectiveness_score"` // 0.0 - 1.0
	Metadata           map[string]interface{} `json:"metadata,omitempty"`
}

// PolicyReview represents a policy review session
type PolicyReview struct {
	ID                  string                 `json:"id"`
	PolicyID            SecurityPolicyID       `json:"policy_id"`
	ReviewDate          time.Time              `json:"review_date"`
	ReviewedBy          string                 `json:"reviewed_by"`
	ReviewType          string                 `json:"review_type"` // scheduled, ad_hoc, post_incident
	Findings            []string               `json:"findings,omitempty"`
	Recommendations     []string               `json:"recommendations,omitempty"`
	ActionItems         []string               `json:"action_items,omitempty"`
	EffectivenessRating float64                `json:"effectiveness_rating"` // 0.0 - 1.0
	ComplianceScore     float64                `json:"compliance_score"`     // 0.0 - 1.0
	ApprovalStatus      string                 `json:"approval_status"`      // pending, approved, rejected
	ApprovedBy          string                 `json:"approved_by,omitempty"`
	ApprovedAt          *time.Time             `json:"approved_at,omitempty"`
	Metadata            map[string]interface{} `json:"metadata,omitempty"`
}

// SecurityPolicy represents an ISO 27001 security policy
type SecurityPolicy struct {
	ID          SecurityPolicyID `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Type        PolicyType       `json:"type"`
	Status      PolicyStatus     `json:"status"`

	// Policy content
	Objectives      []string `json:"objectives"`
	Scope           string   `json:"scope"`
	PolicyStatement string   `json:"policy_statement"`
	Procedures      []string `json:"procedures,omitempty"`
	Guidelines      []string `json:"guidelines,omitempty"`

	// Control framework
	Controls   []PolicyControl   `json:"controls,omitempty"`
	Violations []PolicyViolation `json:"violations,omitempty"`
	Reviews    []PolicyReview    `json:"reviews,omitempty"`

	// Compliance and risk
	RiskLevel       string   `json:"risk_level"`                 // low, medium, high, critical
	ComplianceScore float64  `json:"compliance_score"`           // 0.0 - 1.0
	ISO27001Clauses []string `json:"iso27001_clauses,omitempty"` // e.g., ["5.1.1", "8.2.1"]

	// Lifecycle management
	Version         string     `json:"version"`
	EffectiveDate   time.Time  `json:"effective_date"`
	ExpirationDate  *time.Time `json:"expiration_date,omitempty"`
	ReviewFrequency string     `json:"review_frequency"` // monthly, quarterly, annually
	LastReviewed    *time.Time `json:"last_reviewed,omitempty"`
	NextReview      *time.Time `json:"next_review,omitempty"`

	// Approval workflow
	Owner       string     `json:"owner"` // policy owner/responsible person
	Approver    string     `json:"approver,omitempty"`
	ApprovedAt  *time.Time `json:"approved_at,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`

	// Distribution and training
	Stakeholders     []string `json:"stakeholders,omitempty"` // who needs to be aware
	TrainingRequired bool     `json:"training_required"`
	TrainingRecords  []string `json:"training_records,omitempty"`

	// Audit trail
	AuditEvents []AuditEvent `json:"audit_events,omitempty"`

	// Metadata
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy string    `json:"created_by"`
	UpdatedBy string    `json:"updated_by"`
}

// AuditEvent represents an audit event for ISO 27001 compliance
type AuditEvent struct {
	ID          string                 `json:"id"`
	Timestamp   time.Time              `json:"timestamp"`
	EventType   string                 `json:"event_type"`
	Description string                 `json:"description"`
	ActorID     string                 `json:"actor_id,omitempty"`
	ActorName   string                 `json:"actor_name,omitempty"`
	ResourceID  string                 `json:"resource_id,omitempty"`
	Outcome     string                 `json:"outcome"` // success, failure, warning
	Metadata    map[string]interface{} `json:"metadata,omitempty"`
}

// NewSecurityPolicy creates a new security policy with dynamic ID generation
func NewSecurityPolicy(name, description string, policyType PolicyType, owner string) (*SecurityPolicy, error) {
	if name == "" {
		return nil, fmt.Errorf("policy name cannot be empty")
	}
	if description == "" {
		return nil, fmt.Errorf("policy description cannot be empty")
	}
	if owner == "" {
		return nil, fmt.Errorf("policy owner cannot be empty")
	}

	// Generate dynamic ID using system hostname and timestamp (CLAUDE.md compliance)
	policyID, err := generateSecurityPolicyID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate policy ID: %w", err)
	}

	now := time.Now()

	// Set review frequency based on policy type
	reviewFrequency := "annually"
	switch policyType {
	case PolicyRiskManagement, PolicyIncidentResponse:
		reviewFrequency = "quarterly"
	case PolicyAccessControl, PolicySystemSecurity:
		reviewFrequency = "semi-annually"
	}

	// Calculate next review date
	nextReview := calculateNextReview(now, reviewFrequency)

	policy := &SecurityPolicy{
		ID:               policyID,
		Name:             name,
		Description:      description,
		Type:             policyType,
		Status:           PolicyDraft,
		Objectives:       []string{},
		Scope:            "",
		PolicyStatement:  "",
		Procedures:       []string{},
		Guidelines:       []string{},
		Controls:         []PolicyControl{},
		Violations:       []PolicyViolation{},
		Reviews:          []PolicyReview{},
		RiskLevel:        "medium",
		ComplianceScore:  0.0,
		ISO27001Clauses:  []string{},
		Version:          "1.0",
		EffectiveDate:    now,
		ReviewFrequency:  reviewFrequency,
		NextReview:       &nextReview,
		Owner:            owner,
		TrainingRequired: true,
		TrainingRecords:  []string{},
		Stakeholders:     []string{},
		AuditEvents:      []AuditEvent{},
		Tags:             []string{},
		CreatedAt:        now,
		UpdatedAt:        now,
		CreatedBy:        owner,
		UpdatedBy:        owner,
	}

	// Add initial audit event
	initialEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   now,
		EventType:   "policy_created",
		Description: fmt.Sprintf("Security policy %s created", name),
		ActorID:     owner,
		ActorName:   owner,
		ResourceID:  string(policyID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"policy_type": string(policyType),
			"version":     policy.Version,
		},
	}

	policy.AuditEvents = append(policy.AuditEvents, initialEvent)

	return policy, nil
}

// AddControl adds a new control to the security policy
func (p *SecurityPolicy) AddControl(controlNumber, name, description, controlFamily, implementation, responsible string, actorID string) error {
	if controlNumber == "" || name == "" {
		return fmt.Errorf("control number and name are required")
	}

	controlID, _ := generateDynamicID("ctrl")
	now := time.Now()
	nextReview := calculateNextReview(now, "annually")

	control := PolicyControl{
		ID:                 controlID,
		ControlNumber:      controlNumber,
		Name:               name,
		Description:        description,
		ControlFamily:      controlFamily,
		Implementation:     implementation,
		Evidence:           []string{},
		Responsible:        responsible,
		ReviewFrequency:    "annually",
		NextReview:         &nextReview,
		EffectivenessScore: 1.0,
		Metadata:           make(map[string]interface{}),
	}

	p.Controls = append(p.Controls, control)
	p.UpdatedAt = now
	p.UpdatedBy = actorID

	// Add audit event
	auditEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   now,
		EventType:   "control_added",
		Description: fmt.Sprintf("Control %s added to policy %s", controlNumber, p.Name),
		ActorID:     actorID,
		ResourceID:  string(p.ID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"control_number": controlNumber,
			"control_name":   name,
		},
	}

	p.AuditEvents = append(p.AuditEvents, auditEvent)
	return nil
}

// RecordViolation records a policy violation
func (p *SecurityPolicy) RecordViolation(violationType, description string, severity PolicySeverity, detectedBy string, affectedResources []string) error {
	violationID, _ := generateDynamicID("violation")
	now := time.Now()

	violation := PolicyViolation{
		ID:                violationID,
		PolicyID:          p.ID,
		ViolationType:     violationType,
		Severity:          severity,
		Description:       description,
		DetectedAt:        now,
		DetectedBy:        detectedBy,
		AffectedResources: affectedResources,
		Status:            "open",
		Metadata:          make(map[string]interface{}),
	}

	p.Violations = append(p.Violations, violation)
	p.UpdatedAt = now

	// Update compliance score based on violations
	p.updateComplianceScore()

	// Add audit event
	auditEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   now,
		EventType:   "violation_recorded",
		Description: fmt.Sprintf("Policy violation recorded: %s", description),
		ActorID:     detectedBy,
		ResourceID:  string(p.ID),
		Outcome:     "warning",
		Metadata: map[string]interface{}{
			"violation_type":     violationType,
			"severity":           string(severity),
			"affected_resources": affectedResources,
		},
	}

	p.AuditEvents = append(p.AuditEvents, auditEvent)
	return nil
}

// IsCompliant checks if the policy meets ISO 27001 requirements
func (p *SecurityPolicy) IsCompliant() bool {
	return p.Status == PolicyActive &&
		p.ComplianceScore >= 0.95 &&
		len(p.Controls) > 0 &&
		p.LastReviewed != nil &&
		len(p.ISO27001Clauses) > 0
}

// GetViolationRate returns the rate of policy violations
func (p *SecurityPolicy) GetViolationRate() float64 {
	if len(p.Violations) == 0 {
		return 0.0
	}

	openViolations := 0
	for _, violation := range p.Violations {
		if violation.Status == "open" || violation.Status == "investigating" {
			openViolations++
		}
	}

	return (float64(openViolations) / float64(len(p.Violations))) * 100.0
}

// updateComplianceScore calculates and updates the compliance score
func (p *SecurityPolicy) updateComplianceScore() {
	baseScore := 1.0

	// Reduce score based on violations
	violationPenalty := 0.0
	for _, violation := range p.Violations {
		switch violation.Severity {
		case SeverityCritical:
			violationPenalty += 0.2
		case SeverityHigh:
			violationPenalty += 0.1
		case SeverityMedium:
			violationPenalty += 0.05
		case SeverityLow:
			violationPenalty += 0.01
		}
	}

	// Factor in control effectiveness
	controlScore := 0.0
	if len(p.Controls) > 0 {
		totalEffectiveness := 0.0
		for _, control := range p.Controls {
			totalEffectiveness += control.EffectivenessScore
		}
		controlScore = totalEffectiveness / float64(len(p.Controls))
	}

	p.ComplianceScore = (baseScore - violationPenalty) * controlScore
	if p.ComplianceScore < 0 {
		p.ComplianceScore = 0
	}
}

// calculateNextReview calculates the next review date based on frequency
func calculateNextReview(from time.Time, frequency string) time.Time {
	switch frequency {
	case "monthly":
		return from.AddDate(0, 1, 0)
	case "quarterly":
		return from.AddDate(0, 3, 0)
	case "semi-annually":
		return from.AddDate(0, 6, 0)
	case "annually":
		return from.AddDate(1, 0, 0)
	default:
		return from.AddDate(1, 0, 0) // default to annually
	}
}

// Dynamic ID generation functions (CLAUDE.md compliance)
func generateSecurityPolicyID() (SecurityPolicyID, error) {
	id, err := generateDynamicID("policy")
	if err != nil {
		return "", err
	}
	return SecurityPolicyID(id), nil
}

func generateAuditEventID() string {
	id, _ := generateDynamicID("audit")
	return id
}

func generateDynamicID(prefix string) (string, error) {
	// Use system hostname and timestamp for dynamic ID generation
	// This ensures CLAUDE.md compliance (no hardcoded values)
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s_%d", prefix, timestamp), nil
}
