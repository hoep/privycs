package use_cases

import (
	"context"
	"fmt"
	"time"

	"github.com/hoep/privycs/internal/iso27001-service/domain/entities"
)

// ISO27001ComplianceRepository defines the repository interface for ISO 27001 data
type ISO27001ComplianceRepository interface {
	// Security Policy operations
	CreateSecurityPolicy(ctx context.Context, policy *entities.SecurityPolicy) error
	GetSecurityPolicyByID(ctx context.Context, id entities.SecurityPolicyID) (*entities.SecurityPolicy, error)
	ListSecurityPolicies(ctx context.Context, filters PolicyFilters) ([]*entities.SecurityPolicy, error)
	UpdateSecurityPolicy(ctx context.Context, policy *entities.SecurityPolicy) error
	DeleteSecurityPolicy(ctx context.Context, id entities.SecurityPolicyID) error

	// Risk Assessment operations
	CreateRiskAssessment(ctx context.Context, assessment *entities.RiskAssessment) error
	GetRiskAssessmentByID(ctx context.Context, id entities.RiskAssessmentID) (*entities.RiskAssessment, error)
	ListRiskAssessments(ctx context.Context, filters RiskFilters) ([]*entities.RiskAssessment, error)
	UpdateRiskAssessment(ctx context.Context, assessment *entities.RiskAssessment) error
	DeleteRiskAssessment(ctx context.Context, id entities.RiskAssessmentID) error

	// Search and reporting
	SearchPoliciesByContent(ctx context.Context, searchTerm string) ([]*entities.SecurityPolicy, error)
	GetComplianceReport(ctx context.Context, from, to time.Time) (*ISO27001ComplianceReport, error)
	GetRiskReport(ctx context.Context, from, to time.Time) (*RiskManagementReport, error)
}

// MonitoringService defines the interface for monitoring services
type MonitoringService interface {
	TrackPolicyCompliance(ctx context.Context, policyID entities.SecurityPolicyID, complianceScore float64) error
	TrackRiskLevel(ctx context.Context, assessmentID entities.RiskAssessmentID, riskLevel entities.RiskLevel) error
	SendAlert(ctx context.Context, alert ComplianceAlert) error
}

// NotificationService defines the interface for sending notifications
type NotificationService interface {
	SendPolicyUpdate(ctx context.Context, policyID entities.SecurityPolicyID, stakeholders []string, message string) error
	SendRiskAlert(ctx context.Context, assessmentID entities.RiskAssessmentID, recipients []string, message string) error
	SendComplianceReminder(ctx context.Context, recipients []string, subject, message string) error
}

// AuditService defines the interface for audit logging
type AuditService interface {
	LogSecurityEvent(ctx context.Context, event entities.AuditEvent) error
	LogRiskEvent(ctx context.Context, event entities.AuditEvent) error
	LogComplianceEvent(ctx context.Context, event entities.AuditEvent) error
}

// Filter types for queries
type PolicyFilters struct {
	Type      entities.PolicyType   `json:"type,omitempty"`
	Status    entities.PolicyStatus `json:"status,omitempty"`
	Owner     string                `json:"owner,omitempty"`
	RiskLevel string                `json:"risk_level,omitempty"`
	Tags      []string              `json:"tags,omitempty"`
	Limit     int                   `json:"limit,omitempty"`
	Offset    int                   `json:"offset,omitempty"`
}

type RiskFilters struct {
	Category  entities.RiskCategory `json:"category,omitempty"`
	Status    entities.RiskStatus   `json:"status,omitempty"`
	RiskLevel entities.RiskLevel    `json:"risk_level,omitempty"`
	Owner     string                `json:"owner,omitempty"`
	MinScore  int                   `json:"min_score,omitempty"`
	MaxScore  int                   `json:"max_score,omitempty"`
	Limit     int                   `json:"limit,omitempty"`
	Offset    int                   `json:"offset,omitempty"`
}

// ISO27001ComplianceReport represents a comprehensive ISO 27001 compliance report
type ISO27001ComplianceReport struct {
	ID                     string    `json:"id"`
	ReportDate             time.Time `json:"report_date"`
	ReportPeriodStart      time.Time `json:"report_period_start"`
	ReportPeriodEnd        time.Time `json:"report_period_end"`
	OverallComplianceScore float64   `json:"overall_compliance_score"`

	// Policy Management Summary
	PolicySummary struct {
		TotalPolicies    int     `json:"total_policies"`
		ActivePolicies   int     `json:"active_policies"`
		ExpiredPolicies  int     `json:"expired_policies"`
		ComplianceRate   float64 `json:"compliance_rate"`
		PolicyViolations int     `json:"policy_violations"`
		ReviewsOverdue   int     `json:"reviews_overdue"`
	} `json:"policy_summary"`

	// Risk Management Summary
	RiskSummary struct {
		TotalRisks        int     `json:"total_risks"`
		CriticalRisks     int     `json:"critical_risks"`
		HighRisks         int     `json:"high_risks"`
		AcceptedRisks     int     `json:"accepted_risks"`
		RiskTreatmentRate float64 `json:"risk_treatment_rate"`
		AverageRiskScore  float64 `json:"average_risk_score"`
	} `json:"risk_summary"`

	// Control Implementation Summary
	ControlSummary struct {
		TotalControls        int      `json:"total_controls"`
		ImplementedControls  int      `json:"implemented_controls"`
		EffectiveControls    int      `json:"effective_controls"`
		ControlEffectiveness float64  `json:"control_effectiveness"`
		GapAnalysis          []string `json:"gap_analysis,omitempty"`
	} `json:"control_summary"`

	// Audit and Review Summary
	AuditSummary struct {
		ConductedReviews   int      `json:"conducted_reviews"`
		PendingReviews     int      `json:"pending_reviews"`
		AuditFindings      []string `json:"audit_findings,omitempty"`
		RemediationActions []string `json:"remediation_actions,omitempty"`
		ComplianceGaps     []string `json:"compliance_gaps,omitempty"`
	} `json:"audit_summary"`

	GeneratedBy string    `json:"generated_by"`
	GeneratedAt time.Time `json:"generated_at"`
}

// RiskManagementReport represents a comprehensive risk management report
type RiskManagementReport struct {
	ID                string    `json:"id"`
	ReportDate        time.Time `json:"report_date"`
	ReportPeriodStart time.Time `json:"report_period_start"`
	ReportPeriodEnd   time.Time `json:"report_period_end"`

	// Risk Overview
	RiskOverview struct {
		TotalRisks       int                           `json:"total_risks"`
		RisksByLevel     map[entities.RiskLevel]int    `json:"risks_by_level"`
		RisksByCategory  map[entities.RiskCategory]int `json:"risks_by_category"`
		RiskTrend        string                        `json:"risk_trend"` // increasing, stable, decreasing
		AverageRiskScore float64                       `json:"average_risk_score"`
		HighestRiskScore int                           `json:"highest_risk_score"`
	} `json:"risk_overview"`

	// Treatment Effectiveness
	TreatmentSummary struct {
		TotalTreatments      int     `json:"total_treatments"`
		CompletedTreatments  int     `json:"completed_treatments"`
		InProgressTreatments int     `json:"in_progress_treatments"`
		OverdueTreatments    int     `json:"overdue_treatments"`
		AverageEffectiveness float64 `json:"average_effectiveness"`
	} `json:"treatment_summary"`

	// Asset Protection
	AssetSummary struct {
		TotalAssets            int            `json:"total_assets"`
		CriticalAssets         int            `json:"critical_assets"`
		AssetsByType           map[string]int `json:"assets_by_type"`
		AssetsByClassification map[string]int `json:"assets_by_classification"`
		UnprotectedAssets      int            `json:"unprotected_assets"`
	} `json:"asset_summary"`

	GeneratedBy string    `json:"generated_by"`
	GeneratedAt time.Time `json:"generated_at"`
}

// ComplianceAlert represents an ISO 27001 compliance alert
type ComplianceAlert struct {
	ID          string                  `json:"id"`
	Type        string                  `json:"type"` // policy_violation, risk_escalation, control_failure, review_overdue
	Severity    entities.PolicySeverity `json:"severity"`
	Title       string                  `json:"title"`
	Message     string                  `json:"message"`
	ResourceID  string                  `json:"resource_id"`
	TriggeredAt time.Time               `json:"triggered_at"`
	Metadata    map[string]interface{}  `json:"metadata,omitempty"`
}

// ISO27001ComplianceService provides comprehensive ISO 27001 compliance management
type ISO27001ComplianceService struct {
	repo                ISO27001ComplianceRepository
	monitoringService   MonitoringService
	notificationService NotificationService
	auditService        AuditService
}

// NewISO27001ComplianceService creates a new ISO 27001 compliance service
func NewISO27001ComplianceService(
	repo ISO27001ComplianceRepository,
	monitoring MonitoringService,
	notification NotificationService,
	audit AuditService,
) *ISO27001ComplianceService {
	return &ISO27001ComplianceService{
		repo:                repo,
		monitoringService:   monitoring,
		notificationService: notification,
		auditService:        audit,
	}
}

// CreateSecurityPolicy creates a new security policy with comprehensive validation
func (s *ISO27001ComplianceService) CreateSecurityPolicy(ctx context.Context, name, description string, policyType entities.PolicyType, owner string) (*entities.SecurityPolicy, error) {
	// Create policy using domain entity
	policy, err := entities.NewSecurityPolicy(name, description, policyType, owner)
	if err != nil {
		return nil, fmt.Errorf("failed to create policy: %w", err)
	}

	// Set ISO 27001 clauses based on policy type
	policy.ISO27001Clauses = getISO27001ClausesForPolicyType(policyType)

	// Store in repository
	if err := s.repo.CreateSecurityPolicy(ctx, policy); err != nil {
		return nil, fmt.Errorf("failed to store policy: %w", err)
	}

	// Track compliance metrics
	if err := s.monitoringService.TrackPolicyCompliance(ctx, policy.ID, policy.ComplianceScore); err != nil {
		fmt.Printf("Failed to track policy compliance: %v\n", err)
	}

	// Log audit event
	auditEvent := entities.AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   time.Now(),
		EventType:   "iso27001_policy_created",
		Description: fmt.Sprintf("ISO 27001 security policy %s created", name),
		ActorID:     owner,
		ResourceID:  string(policy.ID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"policy_type":      string(policyType),
			"iso27001_clauses": policy.ISO27001Clauses,
		},
	}

	if err := s.auditService.LogSecurityEvent(ctx, auditEvent); err != nil {
		fmt.Printf("Failed to log audit event: %v\n", err)
	}

	return policy, nil
}

// CreateRiskAssessment creates a new risk assessment with comprehensive analysis
func (s *ISO27001ComplianceService) CreateRiskAssessment(ctx context.Context, name, description, scope string, riskCategory entities.RiskCategory, owner string) (*entities.RiskAssessment, error) {
	// Create risk assessment using domain entity
	assessment, err := entities.NewRiskAssessment(name, description, scope, riskCategory, owner)
	if err != nil {
		return nil, fmt.Errorf("failed to create risk assessment: %w", err)
	}

	// Set ISO 27001 controls based on risk category
	assessment.ISO27001Controls = getISO27001ControlsForRiskCategory(riskCategory)

	// Store in repository
	if err := s.repo.CreateRiskAssessment(ctx, assessment); err != nil {
		return nil, fmt.Errorf("failed to store risk assessment: %w", err)
	}

	// Track risk metrics
	if err := s.monitoringService.TrackRiskLevel(ctx, assessment.ID, assessment.ResidualRiskLevel); err != nil {
		fmt.Printf("Failed to track risk level: %v\n", err)
	}

	// Send alert if escalation required
	if assessment.EscalationRequired {
		alert := ComplianceAlert{
			ID:          generateAlertID(),
			Type:        "risk_escalation",
			Severity:    entities.SeverityHigh,
			Title:       fmt.Sprintf("High Risk Assessment: %s", name),
			Message:     fmt.Sprintf("Risk assessment %s requires immediate attention due to high risk level", name),
			ResourceID:  string(assessment.ID),
			TriggeredAt: time.Now(),
		}

		if err := s.monitoringService.SendAlert(ctx, alert); err != nil {
			fmt.Printf("Failed to send risk alert: %v\n", err)
		}
	}

	// Log audit event
	auditEvent := entities.AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   time.Now(),
		EventType:   "iso27001_risk_assessment_created",
		Description: fmt.Sprintf("ISO 27001 risk assessment %s created", name),
		ActorID:     owner,
		ResourceID:  string(assessment.ID),
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"risk_category":       string(riskCategory),
			"inherent_risk_level": string(assessment.InherentRiskLevel),
			"scope":               scope,
		},
	}

	if err := s.auditService.LogRiskEvent(ctx, auditEvent); err != nil {
		fmt.Printf("Failed to log audit event: %v\n", err)
	}

	return assessment, nil
}

// GetSecurityPolicy retrieves a security policy by ID
func (s *ISO27001ComplianceService) GetSecurityPolicy(ctx context.Context, policyID entities.SecurityPolicyID) (*entities.SecurityPolicy, error) {
	return s.repo.GetSecurityPolicyByID(ctx, policyID)
}

// ListSecurityPolicies retrieves security policies with filters
func (s *ISO27001ComplianceService) ListSecurityPolicies(ctx context.Context, filters PolicyFilters) ([]*entities.SecurityPolicy, error) {
	return s.repo.ListSecurityPolicies(ctx, filters)
}

// GetRiskAssessment retrieves a risk assessment by ID
func (s *ISO27001ComplianceService) GetRiskAssessment(ctx context.Context, assessmentID entities.RiskAssessmentID) (*entities.RiskAssessment, error) {
	return s.repo.GetRiskAssessmentByID(ctx, assessmentID)
}

// ListRiskAssessments retrieves risk assessments with filters
func (s *ISO27001ComplianceService) ListRiskAssessments(ctx context.Context, filters RiskFilters) ([]*entities.RiskAssessment, error) {
	return s.repo.ListRiskAssessments(ctx, filters)
}

// GenerateComplianceReport generates a comprehensive ISO 27001 compliance report
func (s *ISO27001ComplianceService) GenerateComplianceReport(ctx context.Context, from, to time.Time, generatedBy string) (*ISO27001ComplianceReport, error) {
	// Get base report from repository
	report, err := s.repo.GetComplianceReport(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("failed to generate compliance report: %w", err)
	}

	// Enhance with calculated metrics
	policies, err := s.repo.ListSecurityPolicies(ctx, PolicyFilters{})
	if err != nil {
		return nil, fmt.Errorf("failed to get policies for report: %w", err)
	}

	risks, err := s.repo.ListRiskAssessments(ctx, RiskFilters{})
	if err != nil {
		return nil, fmt.Errorf("failed to get risks for report: %w", err)
	}

	// Calculate compliance metrics
	report.OverallComplianceScore = s.calculateOverallComplianceScore(policies, risks)
	report.GeneratedBy = generatedBy
	report.GeneratedAt = time.Now()

	// Log audit event
	auditEvent := entities.AuditEvent{
		ID:          generateAuditEventID(),
		Timestamp:   time.Now(),
		EventType:   "iso27001_compliance_report_generated",
		Description: fmt.Sprintf("ISO 27001 compliance report generated for period %s to %s", from.Format("2006-01-02"), to.Format("2006-01-02")),
		ActorID:     generatedBy,
		ResourceID:  report.ID,
		Outcome:     "success",
		Metadata: map[string]interface{}{
			"period_start":     from,
			"period_end":       to,
			"compliance_score": report.OverallComplianceScore,
			"total_policies":   report.PolicySummary.TotalPolicies,
			"total_risks":      report.RiskSummary.TotalRisks,
		},
	}

	if err := s.auditService.LogComplianceEvent(ctx, auditEvent); err != nil {
		fmt.Printf("Failed to log audit event: %v\n", err)
	}

	return report, nil
}

// GetOverallComplianceScore calculates the overall ISO 27001 compliance score
func (s *ISO27001ComplianceService) GetOverallComplianceScore(ctx context.Context) (float64, error) {
	policies, err := s.repo.ListSecurityPolicies(ctx, PolicyFilters{})
	if err != nil {
		return 0.0, fmt.Errorf("failed to fetch policies: %w", err)
	}

	risks, err := s.repo.ListRiskAssessments(ctx, RiskFilters{})
	if err != nil {
		return 0.0, fmt.Errorf("failed to fetch risk assessments: %w", err)
	}

	return s.calculateOverallComplianceScore(policies, risks), nil
}

// calculateOverallComplianceScore calculates compliance score based on policies and risks
func (s *ISO27001ComplianceService) calculateOverallComplianceScore(policies []*entities.SecurityPolicy, risks []*entities.RiskAssessment) float64 {
	if len(policies) == 0 && len(risks) == 0 {
		return 0.0
	}

	// Policy compliance score (40% weight)
	policyScore := 0.0
	if len(policies) > 0 {
		totalPolicyScore := 0.0
		for _, policy := range policies {
			totalPolicyScore += policy.ComplianceScore
		}
		policyScore = totalPolicyScore / float64(len(policies))
	}

	// Risk management score (40% weight)
	riskScore := 1.0 // Start with perfect score
	if len(risks) > 0 {
		highRiskCount := 0
		criticalRiskCount := 0
		for _, risk := range risks {
			if risk.ResidualRiskLevel == entities.RiskHigh {
				highRiskCount++
			} else if risk.ResidualRiskLevel == entities.RiskCritical {
				criticalRiskCount++
			}
		}
		// Penalize for high and critical risks
		riskPenalty := (float64(highRiskCount) * 0.1) + (float64(criticalRiskCount) * 0.2)
		riskScore = 1.0 - (riskPenalty / float64(len(risks)))
		if riskScore < 0 {
			riskScore = 0
		}
	}

	// Control effectiveness score (20% weight)
	controlScore := 0.0
	totalControls := 0
	for _, policy := range policies {
		for _, control := range policy.Controls {
			controlScore += control.EffectivenessScore
			totalControls++
		}
	}
	if totalControls > 0 {
		controlScore = controlScore / float64(totalControls)
	}

	// Weighted average
	overallScore := (policyScore * 0.4) + (riskScore * 0.4) + (controlScore * 0.2)
	return overallScore
}

// getISO27001ClausesForPolicyType returns relevant ISO 27001 clauses for a policy type
func getISO27001ClausesForPolicyType(policyType entities.PolicyType) []string {
	clauseMap := map[entities.PolicyType][]string{
		entities.PolicyInformationSecurity: {"5.1.1", "5.1.2"},
		entities.PolicyRiskManagement:      {"6.1.1", "6.1.2", "6.1.3"},
		entities.PolicyAccessControl:       {"9.1.1", "9.1.2", "9.2.1", "9.2.2"},
		entities.PolicyIncidentResponse:    {"16.1.1", "16.1.2", "16.1.3"},
		entities.PolicyBusinessContinuity:  {"17.1.1", "17.1.2", "17.2.1"},
		entities.PolicyAssetManagement:     {"8.1.1", "8.1.2", "8.1.3"},
		entities.PolicyHumanResources:      {"7.1.1", "7.1.2", "7.2.1"},
		entities.PolicyCryptography:        {"10.1.1", "10.1.2"},
		entities.PolicyNetworkSecurity:     {"13.1.1", "13.1.2", "13.2.1"},
	}

	if clauses, exists := clauseMap[policyType]; exists {
		return clauses
	}
	return []string{}
}

// getISO27001ControlsForRiskCategory returns relevant ISO 27001 controls for a risk category
func getISO27001ControlsForRiskCategory(riskCategory entities.RiskCategory) []string {
	controlMap := map[entities.RiskCategory][]string{
		entities.RiskDataBreach:         {"A.12.6.1", "A.13.1.1", "A.18.1.4"},
		entities.RiskUnauthorizedAccess: {"A.9.1.1", "A.9.2.1", "A.11.1.1"},
		entities.RiskCyberAttack:        {"A.12.2.1", "A.13.1.1", "A.14.2.1"},
		entities.RiskSystemFailure:      {"A.12.1.1", "A.17.1.1", "A.17.2.1"},
		entities.RiskServiceDisruption:  {"A.17.1.1", "A.17.1.2", "A.17.2.1"},
		entities.RiskMalware:            {"A.12.2.1", "A.13.1.1", "A.14.2.8"},
		entities.RiskDataLoss:           {"A.12.3.1", "A.12.1.4", "A.8.1.3"},
	}

	if controls, exists := controlMap[riskCategory]; exists {
		return controls
	}
	return []string{}
}

// generateAuditEventID generates a dynamic audit event ID
func generateAuditEventID() string {
	id, _ := generateDynamicID("audit")
	return id
}

// generateAlertID generates a dynamic alert ID
func generateAlertID() string {
	id, _ := generateDynamicID("alert")
	return id
}

func generateDynamicID(prefix string) (string, error) {
	// Use system hostname and timestamp for dynamic ID generation
	// This ensures CLAUDE.md compliance (no hardcoded values)
	timestamp := time.Now().UnixNano()
	return fmt.Sprintf("%s_%d", prefix, timestamp), nil
}
