package repositories

import (
	"context"
	"time"

	"github.com/hoep/privycs/internal/agent-registry-service/domain/entities"
)

// CertificateRepository defines the contract for certificate data persistence
// ULTRATHINK: Enterprise PKI repository with comprehensive certificate management
type CertificateRepository interface {
	// Basic CRUD operations
	Create(ctx context.Context, certificate *entities.Certificate) error
	GetByID(ctx context.Context, id entities.CertificateID) (*entities.Certificate, error)
	Update(ctx context.Context, certificate *entities.Certificate) error
	Delete(ctx context.Context, id entities.CertificateID) error

	// Batch operations
	CreateBatch(ctx context.Context, certificates []*entities.Certificate) error
	GetByIDs(ctx context.Context, ids []entities.CertificateID) ([]*entities.Certificate, error)
	UpdateBatch(ctx context.Context, certificates []*entities.Certificate) error
	DeleteBatch(ctx context.Context, ids []entities.CertificateID) error

	// Query operations
	List(ctx context.Context, opts CertificateListOptions) (*CertificateListResult, error)
	Search(ctx context.Context, query string, opts CertificateSearchOptions) ([]*entities.Certificate, error)
	Count(ctx context.Context, opts CertificateCountOptions) (int64, error)

	// Certificate identification and lookup
	GetBySerialNumber(ctx context.Context, serialNumber string) (*entities.Certificate, error)
	GetByFingerprint(ctx context.Context, fingerprint string) (*entities.Certificate, error)
	GetByFingerprintSHA256(ctx context.Context, fingerprint string) (*entities.Certificate, error)
	GetBySubjectCommonName(ctx context.Context, commonName string) ([]*entities.Certificate, error)
	GetByIssuerCommonName(ctx context.Context, commonName string) ([]*entities.Certificate, error)

	// Certificate type and status management
	GetByType(ctx context.Context, certType entities.CertificateType, opts CertificateListOptions) ([]*entities.Certificate, error)
	GetByStatus(ctx context.Context, status entities.CertificateStatus, opts CertificateListOptions) ([]*entities.Certificate, error)
	UpdateStatus(ctx context.Context, id entities.CertificateID, status entities.CertificateStatus) error
	GetActiveCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)
	GetRevokedCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)
	GetExpiredCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)

	// Agent association
	GetByAgentID(ctx context.Context, agentID string) ([]*entities.Certificate, error)
	GetByAgentType(ctx context.Context, agentType string) ([]*entities.Certificate, error)
	AssignToAgent(ctx context.Context, id entities.CertificateID, agentID string) error
	UnassignFromAgent(ctx context.Context, id entities.CertificateID, agentID string) error
	GetUnassignedCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)

	// Certificate hierarchy and chain management
	GetByParentCertID(ctx context.Context, parentID string) ([]*entities.Certificate, error)
	GetByRootCertID(ctx context.Context, rootID string) ([]*entities.Certificate, error)
	GetCertificateChain(ctx context.Context, id entities.CertificateID) ([]*entities.Certificate, error)
	GetRootCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)
	GetIntermediateCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)
	GetLeafCertificates(ctx context.Context, opts CertificateListOptions) ([]*entities.Certificate, error)

	// Expiry and renewal management
	GetExpiringCertificates(ctx context.Context, within time.Duration) ([]*entities.Certificate, error)
	GetCertificatesRequiringRenewal(ctx context.Context) ([]*entities.Certificate, error)
	MarkForRenewal(ctx context.Context, id entities.CertificateID, renewalDate time.Time) error
	RecordRenewal(ctx context.Context, id entities.CertificateID, newCertificateID entities.CertificateID) error
	GetRenewalHistory(ctx context.Context, id entities.CertificateID) ([]*CertificateRenewal, error)

	// Revocation management
	RevokeCertificate(ctx context.Context, id entities.CertificateID, revocationInfo *entities.RevocationInfo) error
	GetRevocationList(ctx context.Context, issuerID string) ([]*entities.Certificate, error)
	IsRevoked(ctx context.Context, serialNumber string) (bool, *entities.RevocationInfo, error)
	GenerateCRL(ctx context.Context, issuerID string) (*CertificateRevocationList, error)

	// Validity and validation
	GetValidCertificates(ctx context.Context, at time.Time, opts CertificateListOptions) ([]*entities.Certificate, error)
	ValidateCertificate(ctx context.Context, id entities.CertificateID) (*ValidationResult, error)
	ValidateCertificateChain(ctx context.Context, id entities.CertificateID) (*ChainValidationResult, error)

	// Algorithm and security
	GetByAlgorithm(ctx context.Context, algorithm entities.CertificateAlgorithm) ([]*entities.Certificate, error)
	GetByKeySize(ctx context.Context, minKeySize int) ([]*entities.Certificate, error)
	GetWeakCertificates(ctx context.Context) ([]*entities.Certificate, error)
	GetCertificatesBySecurityLevel(ctx context.Context, minLevel int) ([]*entities.Certificate, error)

	// Tag and metadata management
	GetByTag(ctx context.Context, key, value string, opts CertificateListOptions) ([]*entities.Certificate, error)
	GetByTags(ctx context.Context, tags map[string]string, opts CertificateListOptions) ([]*entities.Certificate, error)
	UpdateTags(ctx context.Context, id entities.CertificateID, tags map[string]string) error
	UpdateMetadata(ctx context.Context, id entities.CertificateID, metadata map[string]interface{}) error

	// Statistics and analytics
	GetCertificateStats(ctx context.Context) (*CertificateStats, error)
	GetExpiryStats(ctx context.Context) (*ExpiryStats, error)
	GetUsageStats(ctx context.Context) (*CertificateUsageStats, error)
	GetSecurityStats(ctx context.Context) (*SecurityStats, error)
	GetComplianceStats(ctx context.Context) (*ComplianceStats, error)

	// Distribution and deployment tracking
	GetDistributedCertificates(ctx context.Context, location string) ([]*entities.Certificate, error)
	TrackDeployment(ctx context.Context, id entities.CertificateID, location string, deployedAt time.Time) error
	GetDeploymentHistory(ctx context.Context, id entities.CertificateID) ([]*DeploymentRecord, error)

	// Cleanup and maintenance
	CleanupExpiredCertificates(ctx context.Context, olderThan time.Time) (int64, error)
	CleanupRevokedCertificates(ctx context.Context, olderThan time.Time) (int64, error)
	ArchiveCertificates(ctx context.Context, ids []entities.CertificateID) error
	PurgeCertificates(ctx context.Context, ids []entities.CertificateID) error

	// GDPR and compliance
	ExportCertificateData(ctx context.Context, id entities.CertificateID) (*CertificateDataExport, error)
	AnonymizeCertificate(ctx context.Context, id entities.CertificateID) error
	GetDataRetentionCandidates(ctx context.Context, policy CertificateRetentionPolicy) ([]*entities.Certificate, error)
	ApplyRetentionPolicy(ctx context.Context, policy CertificateRetentionPolicy) (int64, error)

	// Audit and logging
	GetAuditLog(ctx context.Context, id entities.CertificateID) ([]*CertificateAuditEntry, error)
	LogCertificateEvent(ctx context.Context, id entities.CertificateID, event CertificateEvent) error
	GetSecurityEvents(ctx context.Context, id entities.CertificateID) ([]*CertificateSecurityEvent, error)

	// Performance and optimization
	GetMostUsedCertificates(ctx context.Context, limit int) ([]*entities.Certificate, error)
	GetLeastUsedCertificates(ctx context.Context, limit int) ([]*entities.Certificate, error)
	GetCertificateUsageMetrics(ctx context.Context, id entities.CertificateID, period Period) (*UsageMetrics, error)
}

// CertificateListOptions defines options for listing certificates
type CertificateListOptions struct {
	Limit            int                            `json:"limit"`
	Offset           int                            `json:"offset"`
	SortBy           string                         `json:"sort_by"`
	SortOrder        string                         `json:"sort_order"`
	Type             *entities.CertificateType      `json:"type,omitempty"`
	Status           *entities.CertificateStatus    `json:"status,omitempty"`
	Algorithm        *entities.CertificateAlgorithm `json:"algorithm,omitempty"`
	AgentID          *string                        `json:"agent_id,omitempty"`
	IssuerCommonName *string                        `json:"issuer_common_name,omitempty"`
	Tags             map[string]string              `json:"tags,omitempty"`
	ExpiresWithin    *time.Duration                 `json:"expires_within,omitempty"`
	CreatedFrom      *time.Time                     `json:"created_from,omitempty"`
	CreatedTo        *time.Time                     `json:"created_to,omitempty"`
	ValidAt          *time.Time                     `json:"valid_at,omitempty"`
	IncludeRevoked   bool                           `json:"include_revoked"`
	IncludeExpired   bool                           `json:"include_expired"`
	Filters          map[string]interface{}         `json:"filters,omitempty"`
}

// CertificateSearchOptions defines options for certificate search
type CertificateSearchOptions struct {
	Limit          int      `json:"limit"`
	Offset         int      `json:"offset"`
	Fields         []string `json:"fields,omitempty"` // Fields to search in
	Exact          bool     `json:"exact"`            // Exact match vs fuzzy search
	CaseSensitive  bool     `json:"case_sensitive"`   // Case sensitive search
	IncludeContent bool     `json:"include_content"`  // Include PEM content in search
}

// CertificateCountOptions defines options for counting certificates
type CertificateCountOptions struct {
	Type             *entities.CertificateType      `json:"type,omitempty"`
	Status           *entities.CertificateStatus    `json:"status,omitempty"`
	Algorithm        *entities.CertificateAlgorithm `json:"algorithm,omitempty"`
	AgentID          *string                        `json:"agent_id,omitempty"`
	IssuerCommonName *string                        `json:"issuer_common_name,omitempty"`
	Tags             map[string]string              `json:"tags,omitempty"`
	ExpiresWithin    *time.Duration                 `json:"expires_within,omitempty"`
	CreatedFrom      *time.Time                     `json:"created_from,omitempty"`
	CreatedTo        *time.Time                     `json:"created_to,omitempty"`
	ValidAt          *time.Time                     `json:"valid_at,omitempty"`
	IncludeRevoked   bool                           `json:"include_revoked"`
	IncludeExpired   bool                           `json:"include_expired"`
}

// CertificateListResult contains paginated certificate results
type CertificateListResult struct {
	Certificates []*entities.Certificate `json:"certificates"`
	Total        int64                   `json:"total"`
	Limit        int                     `json:"limit"`
	Offset       int                     `json:"offset"`
	HasMore      bool                    `json:"has_more"`
	NextCursor   string                  `json:"next_cursor,omitempty"`
}

// CertificateRenewal represents a certificate renewal record
type CertificateRenewal struct {
	ID               string                 `json:"id"`
	OldCertificateID entities.CertificateID `json:"old_certificate_id"`
	NewCertificateID entities.CertificateID `json:"new_certificate_id"`
	RenewalReason    string                 `json:"renewal_reason"`
	RenewedAt        time.Time              `json:"renewed_at"`
	RenewedBy        string                 `json:"renewed_by"`
	AutomaticRenewal bool                   `json:"automatic_renewal"`
	RenewalDuration  time.Duration          `json:"renewal_duration"`
}

// CertificateRevocationList represents a Certificate Revocation List
type CertificateRevocationList struct {
	IssuerCommonName string               `json:"issuer_common_name"`
	GeneratedAt      time.Time            `json:"generated_at"`
	NextUpdate       time.Time            `json:"next_update"`
	RevokedCerts     []RevokedCertificate `json:"revoked_certificates"`
	CRLData          []byte               `json:"crl_data"`
	Signature        []byte               `json:"signature"`
}

// RevokedCertificate represents a revoked certificate in CRL
type RevokedCertificate struct {
	SerialNumber   string    `json:"serial_number"`
	RevocationDate time.Time `json:"revocation_date"`
	ReasonCode     int       `json:"reason_code"`
}

// ValidationResult represents certificate validation result
type ValidationResult struct {
	Valid           bool                `json:"valid"`
	Errors          []string            `json:"errors,omitempty"`
	Warnings        []string            `json:"warnings,omitempty"`
	ValidityPeriod  ValidityPeriodCheck `json:"validity_period"`
	SignatureCheck  SignatureCheck      `json:"signature_check"`
	RevocationCheck RevocationCheck     `json:"revocation_check"`
	UsageCheck      UsageCheck          `json:"usage_check"`
	ValidatedAt     time.Time           `json:"validated_at"`
}

// ValidityPeriodCheck represents validity period validation
type ValidityPeriodCheck struct {
	Valid        bool      `json:"valid"`
	NotBefore    time.Time `json:"not_before"`
	NotAfter     time.Time `json:"not_after"`
	IsExpired    bool      `json:"is_expired"`
	DaysToExpiry int       `json:"days_to_expiry"`
}

// SignatureCheck represents signature validation
type SignatureCheck struct {
	Valid          bool   `json:"valid"`
	Algorithm      string `json:"algorithm"`
	IssuerVerified bool   `json:"issuer_verified"`
	SelfSigned     bool   `json:"self_signed"`
}

// RevocationCheck represents revocation status check
type RevocationCheck struct {
	Checked   bool       `json:"checked"`
	Revoked   bool       `json:"revoked"`
	Reason    string     `json:"reason,omitempty"`
	RevokedAt *time.Time `json:"revoked_at,omitempty"`
	Method    string     `json:"method,omitempty"` // CRL, OCSP
}

// UsageCheck represents certificate usage validation
type UsageCheck struct {
	Valid             bool     `json:"valid"`
	KeyUsageValid     bool     `json:"key_usage_valid"`
	ExtKeyUsageValid  bool     `json:"ext_key_usage_valid"`
	NameConstraintsOK bool     `json:"name_constraints_ok"`
	PurposeMatch      bool     `json:"purpose_match"`
	AllowedUsages     []string `json:"allowed_usages"`
}

// ChainValidationResult represents certificate chain validation result
type ChainValidationResult struct {
	Valid       bool                     `json:"valid"`
	ChainLength int                      `json:"chain_length"`
	RootCertID  entities.CertificateID   `json:"root_cert_id"`
	Errors      []string                 `json:"errors,omitempty"`
	Warnings    []string                 `json:"warnings,omitempty"`
	ChainCerts  []entities.CertificateID `json:"chain_certificates"`
	TrustedRoot bool                     `json:"trusted_root"`
	ValidatedAt time.Time                `json:"validated_at"`
}

// CertificateStats contains certificate statistics
type CertificateStats struct {
	TotalCertificates       int64                                   `json:"total_certificates"`
	ActiveCertificates      int64                                   `json:"active_certificates"`
	ExpiredCertificates     int64                                   `json:"expired_certificates"`
	RevokedCertificates     int64                                   `json:"revoked_certificates"`
	ExpiringCertificates    int64                                   `json:"expiring_certificates"`
	CertsByType             map[entities.CertificateType]int64      `json:"certificates_by_type"`
	CertsByStatus           map[entities.CertificateStatus]int64    `json:"certificates_by_status"`
	CertsByAlgorithm        map[entities.CertificateAlgorithm]int64 `json:"certificates_by_algorithm"`
	CertsByKeySize          map[int]int64                           `json:"certificates_by_key_size"`
	AverageValidityDays     float64                                 `json:"average_validity_days"`
	CertificatesIssuedToday int64                                   `json:"certificates_issued_today"`
	LastCalculated          time.Time                               `json:"last_calculated"`
}

// ExpiryStats contains certificate expiry statistics
type ExpiryStats struct {
	ExpiringIn30Days   int64            `json:"expiring_in_30_days"`
	ExpiringIn60Days   int64            `json:"expiring_in_60_days"`
	ExpiringIn90Days   int64            `json:"expiring_in_90_days"`
	ExpiredLast30Days  int64            `json:"expired_last_30_days"`
	ExpiryByMonth      map[string]int64 `json:"expiry_by_month"`
	RenewalRequired    int64            `json:"renewal_required"`
	AutoRenewalEnabled int64            `json:"auto_renewal_enabled"`
	LastCalculated     time.Time        `json:"last_calculated"`
}

// CertificateUsageStats contains certificate usage statistics
type CertificateUsageStats struct {
	TotalUsage           int64            `json:"total_usage"`
	UsageByAgent         map[string]int64 `json:"usage_by_agent"`
	UsageByPurpose       map[string]int64 `json:"usage_by_purpose"`
	MostUsedCertificates []string         `json:"most_used_certificates"`
	UnusedCertificates   int64            `json:"unused_certificates"`
	AverageUsagePerCert  float64          `json:"average_usage_per_certificate"`
	LastCalculated       time.Time        `json:"last_calculated"`
}

// SecurityStats contains certificate security statistics
type SecurityStats struct {
	WeakCertificates          int64            `json:"weak_certificates"`
	StrongCertificates        int64            `json:"strong_certificates"`
	SecurityIssues            int64            `json:"security_issues"`
	ComplianceViolations      int64            `json:"compliance_violations"`
	SecurityScoreDistribution map[string]int64 `json:"security_score_distribution"`
	VulnerabilitiesFound      int64            `json:"vulnerabilities_found"`
	SecurityEventsCount       int64            `json:"security_events_count"`
	LastCalculated            time.Time        `json:"last_calculated"`
}

// ComplianceStats contains certificate compliance statistics
type ComplianceStats struct {
	CompliantCertificates    int64            `json:"compliant_certificates"`
	NonCompliantCertificates int64            `json:"non_compliant_certificates"`
	ComplianceByStandard     map[string]int64 `json:"compliance_by_standard"`
	AuditFindings            int64            `json:"audit_findings"`
	RemediationRequired      int64            `json:"remediation_required"`
	ComplianceScore          float64          `json:"compliance_score"`
	LastCalculated           time.Time        `json:"last_calculated"`
}

// DeploymentRecord represents a certificate deployment record
type DeploymentRecord struct {
	ID             string                 `json:"id"`
	CertificateID  entities.CertificateID `json:"certificate_id"`
	Location       string                 `json:"location"`
	DeployedAt     time.Time              `json:"deployed_at"`
	DeployedBy     string                 `json:"deployed_by"`
	DeploymentType string                 `json:"deployment_type"` // manual, automatic
	Status         string                 `json:"status"`          // success, failed, pending
	ErrorMessage   string                 `json:"error_message,omitempty"`
	Version        string                 `json:"version,omitempty"`
	Environment    string                 `json:"environment,omitempty"`
}

// CertificateDataExport contains all certificate data for GDPR export
type CertificateDataExport struct {
	Certificate       *entities.Certificate      `json:"certificate"`
	RenewalHistory    []CertificateRenewal       `json:"renewal_history"`
	DeploymentHistory []DeploymentRecord         `json:"deployment_history"`
	AuditLog          []CertificateAuditEntry    `json:"audit_log"`
	SecurityEvents    []CertificateSecurityEvent `json:"security_events"`
	UsageMetrics      []UsageMetrics             `json:"usage_metrics"`
	ValidationHistory []ValidationResult         `json:"validation_history"`
	ExportedAt        time.Time                  `json:"exported_at"`
	RequestedBy       string                     `json:"requested_by"`
}

// CertificateRetentionPolicy defines retention rules for certificates
type CertificateRetentionPolicy struct {
	ExpiredCertRetention       time.Duration `json:"expired_certificate_retention"`
	RevokedCertRetention       time.Duration `json:"revoked_certificate_retention"`
	AuditLogRetention          time.Duration `json:"audit_log_retention"`
	RenewalHistoryRetention    time.Duration `json:"renewal_history_retention"`
	DeploymentHistoryRetention time.Duration `json:"deployment_history_retention"`
	UsageMetricsRetention      time.Duration `json:"usage_metrics_retention"`
	AnonymizeAfter             time.Duration `json:"anonymize_after"`
	HardDeleteAfter            time.Duration `json:"hard_delete_after"`
}

// CertificateAuditEntry represents an audit log entry for a certificate
type CertificateAuditEntry struct {
	ID            string                 `json:"id"`
	CertificateID entities.CertificateID `json:"certificate_id"`
	Action        string                 `json:"action"`
	Description   string                 `json:"description"`
	ActorID       string                 `json:"actor_id"`
	ActorType     string                 `json:"actor_type"` // user, system, service
	IPAddress     string                 `json:"ip_address,omitempty"`
	UserAgent     string                 `json:"user_agent,omitempty"`
	Timestamp     time.Time              `json:"timestamp"`
	Details       map[string]interface{} `json:"details,omitempty"`
	Impact        string                 `json:"impact,omitempty"` // low, medium, high, critical
}

// CertificateEvent represents a certificate event for logging
type CertificateEvent struct {
	EventType   string                 `json:"event_type"`
	Description string                 `json:"description"`
	ActorID     string                 `json:"actor_id"`
	ActorType   string                 `json:"actor_type"`
	IPAddress   string                 `json:"ip_address,omitempty"`
	UserAgent   string                 `json:"user_agent,omitempty"`
	Details     map[string]interface{} `json:"details,omitempty"`
	Impact      string                 `json:"impact,omitempty"`
}

// CertificateSecurityEvent represents a security event related to a certificate
type CertificateSecurityEvent struct {
	ID            string                 `json:"id"`
	CertificateID entities.CertificateID `json:"certificate_id"`
	EventType     string                 `json:"event_type"`
	Severity      string                 `json:"severity"`
	Description   string                 `json:"description"`
	Source        string                 `json:"source"`
	DetectedAt    time.Time              `json:"detected_at"`
	Resolved      bool                   `json:"resolved"`
	ResolvedAt    *time.Time             `json:"resolved_at,omitempty"`
	ResolvedBy    string                 `json:"resolved_by,omitempty"`
	Impact        string                 `json:"impact,omitempty"`
	Remediation   string                 `json:"remediation,omitempty"`
	Details       map[string]interface{} `json:"details,omitempty"`
}

// UsageMetrics represents usage metrics for a certificate
type UsageMetrics struct {
	CertificateID       entities.CertificateID `json:"certificate_id"`
	Period              Period                 `json:"period"`
	UsageCount          int64                  `json:"usage_count"`
	UniqueAgents        int64                  `json:"unique_agents"`
	TotalRequests       int64                  `json:"total_requests"`
	SuccessRate         float64                `json:"success_rate"`
	ErrorCount          int64                  `json:"error_count"`
	AverageResponseTime float64                `json:"average_response_time_ms"`
	Timestamps          []time.Time            `json:"timestamps"`
	Metrics             map[string]float64     `json:"metrics"`
}
