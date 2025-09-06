package entities

import (
	"fmt"
	"time"
)

// RiskAssessmentID represents a unique identifier for risk assessments
type RiskAssessmentID string

// RiskLevel represents the level of risk
type RiskLevel string

const (
	RiskVeryLow  RiskLevel = "very_low"
	RiskLow      RiskLevel = "low"
	RiskMedium   RiskLevel = "medium"
	RiskHigh     RiskLevel = "high"
	RiskCritical RiskLevel = "critical"
)

// RiskCategory defines different categories of information security risks
type RiskCategory string

const (
	// Asset-related risks
	RiskDataLoss           RiskCategory = "data_loss"
	RiskDataBreach         RiskCategory = "data_breach"
	RiskUnauthorizedAccess RiskCategory = "unauthorized_access"
	RiskDataCorruption     RiskCategory = "data_corruption"

	// Operational risks
	RiskServiceDisruption RiskCategory = "service_disruption"
	RiskSystemFailure     RiskCategory = "system_failure"
	RiskHumanError        RiskCategory = "human_error"
	RiskSupplierFailure   RiskCategory = "supplier_failure"

	// Technical risks
	RiskCyberAttack    RiskCategory = "cyber_attack"
	RiskMalware        RiskCategory = "malware"
	RiskVulnerability  RiskCategory = "vulnerability"
	RiskNetworkFailure RiskCategory = "network_failure"

	// Compliance risks
	RiskRegulatoryNonCompliance RiskCategory = "regulatory_non_compliance"
	RiskContractualBreach       RiskCategory = "contractual_breach"
	RiskLegalIssues             RiskCategory = "legal_issues"

	// Physical risks
	RiskNaturalDisaster            RiskCategory = "natural_disaster"
	RiskTheft                      RiskCategory = "theft"
	RiskPhysicalDamage             RiskCategory = "physical_damage"
	RiskUnauthorizedPhysicalAccess RiskCategory = "unauthorized_physical_access"
)

// RiskStatus represents the current status of a risk
type RiskStatus string

const (
	RiskStatusIdentified RiskStatus = "identified"
	RiskStatusAssessed   RiskStatus = "assessed"
	RiskStatusTreated    RiskStatus = "treated"
	RiskStatusAccepted   RiskStatus = "accepted"
	RiskStatusClosed     RiskStatus = "closed"
)

// TreatmentStrategy represents different risk treatment approaches
type TreatmentStrategy string

const (
	TreatmentAvoid    TreatmentStrategy = "avoid"    // eliminate the risk
	TreatmentMitigate TreatmentStrategy = "mitigate" // reduce likelihood or impact
	TreatmentTransfer TreatmentStrategy = "transfer" // insurance, outsourcing
	TreatmentAccept   TreatmentStrategy = "accept"   // accept the risk as-is
)

// Asset represents an information asset that can be at risk
type Asset struct {
	ID              string                 `json:"id"`
	Name            string                 `json:"name"`
	Type            string                 `json:"type"` // hardware, software, data, people, services
	Description     string                 `json:"description"`
	Owner           string                 `json:"owner"`
	Classification  string                 `json:"classification"` // public, internal, confidential, restricted
	BusinessValue   int                    `json:"business_value"` // 1-5 scale
	Location        string                 `json:"location"`
	Dependencies    []string               `json:"dependencies,omitempty"`
	Vulnerabilities []string               `json:"vulnerabilities,omitempty"`
	Metadata        map[string]interface{} `json:"metadata,omitempty"`
}

// Threat represents a potential threat to assets
type Threat struct {
	ID            string                 `json:"id"`
	Name          string                 `json:"name"`
	Description   string                 `json:"description"`
	Source        string                 `json:"source"` // internal, external, natural
	Category      RiskCategory           `json:"category"`
	Likelihood    int                    `json:"likelihood"` // 1-5 scale
	ThreatAgents  []string               `json:"threat_agents,omitempty"`
	AttackVectors []string               `json:"attack_vectors,omitempty"`
	ThreatSources []string               `json:"threat_sources,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// Vulnerability represents a weakness that can be exploited
type Vulnerability struct {
	ID                string                 `json:"id"`
	Name              string                 `json:"name"`
	Description       string                 `json:"description"`
	Type              string                 `json:"type"`           // technical, procedural, physical, personnel
	Severity          string                 `json:"severity"`       // low, medium, high, critical
	CVSS              float64                `json:"cvss,omitempty"` // Common Vulnerability Scoring System
	AffectedAssets    []string               `json:"affected_assets"`
	ExploitComplexity string                 `json:"exploit_complexity"` // low, medium, high
	DetectedDate      time.Time              `json:"detected_date"`
	LastSeen          *time.Time             `json:"last_seen,omitempty"`
	References        []string               `json:"references,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
}

// RiskTreatment represents measures taken to address a risk
type RiskTreatment struct {
	ID                 string                 `json:"id"`
	Strategy           TreatmentStrategy      `json:"strategy"`
	Description        string                 `json:"description"`
	Implementation     string                 `json:"implementation"`
	Owner              string                 `json:"owner"`
	ResponsibleParty   string                 `json:"responsible_party"`
	TargetDate         *time.Time             `json:"target_date,omitempty"`
	CompletionDate     *time.Time             `json:"completion_date,omitempty"`
	Status             string                 `json:"status"`              // planned, in_progress, completed, deferred
	EffectivenessScore float64                `json:"effectiveness_score"` // 0.0 - 1.0
	Cost               float64                `json:"cost,omitempty"`
	Resources          []string               `json:"resources,omitempty"`
	Metrics            map[string]interface{} `json:"metrics,omitempty"`
	Metadata           map[string]interface{} `json:"metadata,omitempty"`
}

// RiskReview represents a review of risk assessments
type RiskReview struct {
	ID               string                 `json:"id"`
	ReviewDate       time.Time              `json:"review_date"`
	Reviewer         string                 `json:"reviewer"`
	ReviewType       string                 `json:"review_type"` // scheduled, triggered, ad_hoc
	Findings         []string               `json:"findings,omitempty"`
	Recommendations  []string               `json:"recommendations,omitempty"`
	RiskChanges      []string               `json:"risk_changes,omitempty"`
	ActionItems      []string               `json:"action_items,omitempty"`
	OverallRiskTrend string                 `json:"overall_risk_trend"` // increasing, stable, decreasing
	Approved         bool                   `json:"approved"`
	ApprovedBy       string                 `json:"approved_by,omitempty"`
	ApprovedAt       *time.Time             `json:"approved_at,omitempty"`
	Metadata         map[string]interface{} `json:"metadata,omitempty"`
}

// RiskAssessment represents a comprehensive ISO 27001 risk assessment
type RiskAssessment struct {
	ID          RiskAssessmentID `json:"id"`
	Name        string           `json:"name"`
	Description string           `json:"description"`
	Scope       string           `json:"scope"`
	Status      RiskStatus       `json:"status"`

	// Risk components
	Assets          []Asset         `json:"assets,omitempty"`
	Threats         []Threat        `json:"threats,omitempty"`
	Vulnerabilities []Vulnerability `json:"vulnerabilities,omitempty"`

	// Risk analysis
	RiskCategory      RiskCategory `json:"risk_category"`
	InherentRiskLevel RiskLevel    `json:"inherent_risk_level"` // risk before controls
	ResidualRiskLevel RiskLevel    `json:"residual_risk_level"` // risk after controls
	RiskAppetite      RiskLevel    `json:"risk_appetite"`       // acceptable level
	RiskTolerance     RiskLevel    `json:"risk_tolerance"`      // maximum acceptable

	// Risk calculation
	Likelihood      int     `json:"likelihood"`       // 1-5 scale
	Impact          int     `json:"impact"`           // 1-5 scale
	RiskScore       int     `json:"risk_score"`       // likelihood * impact
	ConfidenceLevel float64 `json:"confidence_level"` // 0.0 - 1.0

	// Treatment and controls
	Treatments      []RiskTreatment `json:"treatments,omitempty"`
	Controls        []string        `json:"controls,omitempty"`         // implemented controls
	PlannedControls []string        `json:"planned_controls,omitempty"` // future controls

	// Business context
	BusinessImpact    string   `json:"business_impact"`
	AffectedProcesses []string `json:"affected_processes,omitempty"`
	Stakeholders      []string `json:"stakeholders,omitempty"`

	// Regulatory and compliance
	RegulatoryRequirements []string `json:"regulatory_requirements,omitempty"`
	ISO27001Controls       []string `json:"iso27001_controls,omitempty"` // e.g., ["A.12.1.1", "A.16.1.2"]
	ComplianceImpact       string   `json:"compliance_impact"`

	// Monitoring and review
	MonitoringFrequency string       `json:"monitoring_frequency"` // daily, weekly, monthly, quarterly
	LastReviewed        *time.Time   `json:"last_reviewed,omitempty"`
	NextReview          *time.Time   `json:"next_review,omitempty"`
	Reviews             []RiskReview `json:"reviews,omitempty"`

	// Communication and reporting
	EscalationRequired bool     `json:"escalation_required"`
	EscalatedTo        []string `json:"escalated_to,omitempty"`
	CommunicationPlan  string   `json:"communication_plan,omitempty"`
	ReportingFrequency string   `json:"reporting_frequency"` // weekly, monthly, quarterly

	// Audit trail
	AuditEvents []AuditEvent `json:"audit_events,omitempty"`

	// Metadata
	Owner     string    `json:"owner"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	CreatedBy string    `json:"created_by"`
	UpdatedBy string    `json:"updated_by"`
}

// NewRiskAssessment creates a new risk assessment with dynamic ID generation
func NewRiskAssessment(name, description, scope string, riskCategory RiskCategory, owner string) (*RiskAssessment, error) {
	if name == "" {
		return nil, fmt.Errorf("risk assessment name cannot be empty")
	}
	if description == "" {
		return nil, fmt.Errorf("risk assessment description cannot be empty")
	}
	if owner == "" {
		return nil, fmt.Errorf("risk assessment owner cannot be empty")
	}

	// Generate dynamic ID using system hostname and timestamp (CLAUDE.md compliance)
	assessmentID, err := generateRiskAssessmentID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate assessment ID: %w", err)
	}

	now := time.Now()
	nextReview := now.AddDate(0, 3, 0) // quarterly review by default

	assessment := &RiskAssessment{
		ID:                     assessmentID,
		Name:                   name,
		Description:            description,
		Scope:                  scope,
		Status:                 RiskStatusIdentified,
		Assets:                 []Asset{},
		Threats:                []Threat{},
		Vulnerabilities:        []Vulnerability{},
		RiskCategory:           riskCategory,
		InherentRiskLevel:      RiskMedium,
		ResidualRiskLevel:      RiskMedium,
		RiskAppetite:           RiskLow,
		RiskTolerance:          RiskMedium,
		Likelihood:             3,
		Impact:                 3,
		RiskScore:              9, // likelihood * impact
		ConfidenceLevel:        0.7,
		Treatments:             []RiskTreatment{},
		Controls:               []string{},
		PlannedControls:        []string{},
		BusinessImpact:         "medium",
		AffectedProcesses:      []string{},
		Stakeholders:           []string{},
		RegulatoryRequirements: []string{},
		ISO27001Controls:       []string{},
		ComplianceImpact:       "medium",
		MonitoringFrequency:    "monthly",
		NextReview:             &nextReview,
		Reviews:                []RiskReview{},
		EscalationRequired:     false,
		EscalatedTo:            []string{},
		ReportingFrequency:     "monthly",
		AuditEvents:            []AuditEvent{},
		Owner:                  owner,
		Tags:                   []string{},
		CreatedAt:              now,
		UpdatedAt:              now,
		CreatedBy:              owner,
		UpdatedBy:              owner,
	}

	// Add initial audit event
	initialEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   now,
		EventType:   "risk_assessment_created",
		Description: fmt.Sprintf("Risk assessment %s created", name),
		ActorID:     owner,
		ActorName:   owner,
		ResourceID:  string(assessmentID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"risk_category": string(riskCategory),
			"scope":         scope,
		},
	}

	assessment.AuditEvents = append(assessment.AuditEvents, initialEvent)

	return assessment, nil
}

// AddAsset adds an asset to the risk assessment
func (r *RiskAssessment) AddAsset(name, assetType, description, owner, classification string, businessValue int, actorID string) error {
	if name == "" {
		return fmt.Errorf("asset name cannot be empty")
	}

	assetID, _ := generateDynamicID("asset")
	asset := Asset{
		ID:              assetID,
		Name:            name,
		Type:            assetType,
		Description:     description,
		Owner:           owner,
		Classification:  classification,
		BusinessValue:   businessValue,
		Dependencies:    []string{},
		Vulnerabilities: []string{},
		Metadata:        make(map[string]interface{}),
	}

	r.Assets = append(r.Assets, asset)
	r.UpdatedAt = time.Now()
	r.UpdatedBy = actorID

	// Add audit event
	auditEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   time.Now(),
		EventType:   "asset_added",
		Description: fmt.Sprintf("Asset %s added to risk assessment", name),
		ActorID:     actorID,
		ResourceID:  string(r.ID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"asset_name":     name,
			"asset_type":     assetType,
			"business_value": businessValue,
			"classification": classification,
		},
	}

	r.AuditEvents = append(r.AuditEvents, auditEvent)
	return nil
}

// AddThreat adds a threat to the risk assessment
func (r *RiskAssessment) AddThreat(name, description, source string, category RiskCategory, likelihood int, actorID string) error {
	if name == "" {
		return fmt.Errorf("threat name cannot be empty")
	}
	if likelihood < 1 || likelihood > 5 {
		return fmt.Errorf("likelihood must be between 1 and 5")
	}

	threatID, _ := generateDynamicID("threat")
	threat := Threat{
		ID:            threatID,
		Name:          name,
		Description:   description,
		Source:        source,
		Category:      category,
		Likelihood:    likelihood,
		ThreatAgents:  []string{},
		AttackVectors: []string{},
		ThreatSources: []string{},
		Metadata:      make(map[string]interface{}),
	}

	r.Threats = append(r.Threats, threat)
	r.UpdatedAt = time.Now()
	r.UpdatedBy = actorID

	// Recalculate risk level
	r.recalculateRisk()

	// Add audit event
	auditEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   time.Now(),
		EventType:   "threat_added",
		Description: fmt.Sprintf("Threat %s added to risk assessment", name),
		ActorID:     actorID,
		ResourceID:  string(r.ID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"threat_name": name,
			"source":      source,
			"likelihood":  likelihood,
		},
	}

	r.AuditEvents = append(r.AuditEvents, auditEvent)
	return nil
}

// AddTreatment adds a risk treatment measure
func (r *RiskAssessment) AddTreatment(strategy TreatmentStrategy, description, implementation, owner string, targetDate *time.Time, actorID string) error {
	if description == "" {
		return fmt.Errorf("treatment description cannot be empty")
	}

	treatmentID, _ := generateDynamicID("treatment")
	treatment := RiskTreatment{
		ID:                 treatmentID,
		Strategy:           strategy,
		Description:        description,
		Implementation:     implementation,
		Owner:              owner,
		ResponsibleParty:   owner,
		TargetDate:         targetDate,
		Status:             "planned",
		EffectivenessScore: 0.0,
		Resources:          []string{},
		Metrics:            make(map[string]interface{}),
		Metadata:           make(map[string]interface{}),
	}

	r.Treatments = append(r.Treatments, treatment)
	r.UpdatedAt = time.Now()
	r.UpdatedBy = actorID

	// Recalculate residual risk after treatment
	r.recalculateRisk()

	// Add audit event
	auditEvent := AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   time.Now(),
		EventType:   "treatment_added",
		Description: fmt.Sprintf("Risk treatment added: %s", description),
		ActorID:     actorID,
		ResourceID:  string(r.ID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"strategy":    string(strategy),
			"description": description,
			"owner":       owner,
		},
	}

	r.AuditEvents = append(r.AuditEvents, auditEvent)
	return nil
}

// IsAcceptableRisk checks if the risk level is within acceptable limits
func (r *RiskAssessment) IsAcceptableRisk() bool {
	return r.ResidualRiskLevel <= r.RiskTolerance
}

// RequiresEscalation determines if the risk requires escalation
func (r *RiskAssessment) RequiresEscalation() bool {
	return r.ResidualRiskLevel >= RiskHigh || !r.IsAcceptableRisk()
}

// GetRiskMaturityLevel returns the maturity level of risk management
func (r *RiskAssessment) GetRiskMaturityLevel() string {
	controlsCount := len(r.Controls)
	treatmentsCount := len(r.Treatments)
	reviewsCount := len(r.Reviews)

	if controlsCount >= 5 && treatmentsCount >= 3 && reviewsCount >= 2 {
		return "optimizing" // Level 5
	} else if controlsCount >= 3 && treatmentsCount >= 2 && reviewsCount >= 1 {
		return "managed" // Level 4
	} else if controlsCount >= 2 && treatmentsCount >= 1 {
		return "defined" // Level 3
	} else if controlsCount >= 1 {
		return "repeatable" // Level 2
	}
	return "initial" // Level 1
}

// recalculateRisk recalculates the risk scores based on current threats and treatments
func (r *RiskAssessment) recalculateRisk() {
	// Base calculation using likelihood and impact
	r.RiskScore = r.Likelihood * r.Impact

	// Determine inherent risk level (before controls)
	r.InherentRiskLevel = calculateRiskLevelFromScore(r.RiskScore)

	// Calculate residual risk (after treatments)
	treatmentEffectiveness := 0.0
	if len(r.Treatments) > 0 {
		totalEffectiveness := 0.0
		for _, treatment := range r.Treatments {
			if treatment.Status == "completed" {
				totalEffectiveness += treatment.EffectivenessScore
			} else if treatment.Status == "in_progress" {
				totalEffectiveness += treatment.EffectivenessScore * 0.5 // partial credit
			}
		}
		treatmentEffectiveness = totalEffectiveness / float64(len(r.Treatments))
	}

	// Reduce risk score based on treatment effectiveness
	residualScore := float64(r.RiskScore) * (1.0 - treatmentEffectiveness)
	r.ResidualRiskLevel = calculateRiskLevelFromScore(int(residualScore))

	// Set escalation requirement
	r.EscalationRequired = r.RequiresEscalation()
}

// calculateRiskLevelFromScore converts a numeric risk score to a risk level
func calculateRiskLevelFromScore(score int) RiskLevel {
	switch {
	case score >= 20:
		return RiskCritical
	case score >= 15:
		return RiskHigh
	case score >= 10:
		return RiskMedium
	case score >= 5:
		return RiskLow
	default:
		return RiskVeryLow
	}
}

// Dynamic ID generation function (CLAUDE.md compliance)
func generateRiskAssessmentID() (RiskAssessmentID, error) {
	id, err := generateDynamicID("risk")
	if err != nil {
		return "", err
	}
	return RiskAssessmentID(id), nil
}
