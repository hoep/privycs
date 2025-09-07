package entities

import (
	"time"
)

// Version represents a software version for agent updates
type Version struct {
	ID      VersionID     `json:"id" validate:"required"`
	Version string        `json:"version" validate:"required"`
	Status  VersionStatus `json:"status" validate:"required"`
	Type    VersionType   `json:"type" validate:"required"`

	// Version metadata
	Name        string `json:"name,omitempty"`
	Codename    string `json:"codename,omitempty"`
	Description string `json:"description"`

	// Build information
	BuildNumber   string    `json:"build_number"`
	BuildDate     time.Time `json:"build_date"`
	BuildCommit   string    `json:"build_commit"`
	BuildBranch   string    `json:"build_branch"`
	BuildPipeline string    `json:"build_pipeline,omitempty"`

	// Release information
	ReleasedAt *time.Time `json:"released_at,omitempty"`
	ReleasedBy string     `json:"released_by,omitempty"`

	// Update management
	UpdatePriority  UpdatePriority `json:"update_priority"`
	MandatoryUpdate bool           `json:"mandatory_update"`
	AutoUpdate      bool           `json:"auto_update_allowed"`
	UpdateDeadline  *time.Time     `json:"update_deadline,omitempty"`

	// Security information
	SecurityScore int `json:"security_score" validate:"min=0,max=100"`

	// Quality and testing
	QualityScore      int  `json:"quality_score" validate:"min=0,max=100"`
	TestingCompleted  bool `json:"testing_completed"`
	RolloutPercentage int  `json:"rollout_percentage" validate:"min=0,max=100"`

	// Audit trail
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   string     `json:"created_by"`
	UpdatedAt   time.Time  `json:"updated_at"`
	UpdatedBy   string     `json:"updated_by,omitempty"`
	PublishedAt *time.Time `json:"published_at,omitempty"`

	// Tagging and metadata
	Tags   map[string]string `json:"tags,omitempty"`
	Labels map[string]string `json:"labels,omitempty"`
}

// SupportedPlatform represents a platform that supports this version
type SupportedPlatform struct {
	OS             string `json:"os"`
	Architecture   string `json:"architecture"`
	MinimumVersion string `json:"minimum_version,omitempty"`
	Tested         bool   `json:"tested"`
}

// Dependency represents a software dependency
type Dependency struct {
	Name        string `json:"name"`
	Version     string `json:"version"`
	Required    bool   `json:"required"`
	Description string `json:"description,omitempty"`
	DownloadURL string `json:"download_url,omitempty"`
}

// SecurityVulnerability represents a security vulnerability
type SecurityVulnerability struct {
	CVE            string     `json:"cve"`
	Severity       string     `json:"severity"`
	Description    string     `json:"description"`
	CVSS           float64    `json:"cvss_score"`
	FixedInVersion string     `json:"fixed_in_version,omitempty"`
	ReportedAt     time.Time  `json:"reported_at"`
	FixedAt        *time.Time `json:"fixed_at,omitempty"`
}

// ReleaseNote represents release notes for the version
type ReleaseNote struct {
	Type        string   `json:"type"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	IssueIDs    []string `json:"issue_ids,omitempty"`
	Impact      string   `json:"impact,omitempty"`
}

// CompatibilityInfo represents compatibility information
type CompatibilityInfo struct {
	BackwardCompatible bool     `json:"backward_compatible"`
	ForwardCompatible  bool     `json:"forward_compatible"`
	BreakingChanges    []string `json:"breaking_changes,omitempty"`
	MigrationRequired  bool     `json:"migration_required"`
	MigrationSteps     []string `json:"migration_steps,omitempty"`
	CompatibleVersions []string `json:"compatible_versions,omitempty"`
}

// DownloadInfo represents download information for the version
type DownloadInfo struct {
	URL        string `json:"url"`
	Size       int64  `json:"size_bytes"`
	Checksum   string `json:"checksum"`
	Algorithm  string `json:"checksum_algorithm"`
	MimeType   string `json:"mime_type,omitempty"`
	Compressed bool   `json:"compressed"`
}

// TestingInfo represents testing information for the version
type TestingInfo struct {
	TestSuite        string            `json:"test_suite,omitempty"`
	TestResults      map[string]string `json:"test_results,omitempty"`
	CodeCoverage     float64           `json:"code_coverage,omitempty"`
	PerformanceTests map[string]string `json:"performance_tests,omitempty"`
	SecurityTests    map[string]string `json:"security_tests,omitempty"`
	TestingPeriod    string            `json:"testing_period,omitempty"`
	TestingNotes     string            `json:"testing_notes,omitempty"`
}

// NewVersion creates a new version entity
func NewVersion(version string, versionType VersionType, buildNumber string) (*Version, error) {
	if err := validateVersionCreation(version, versionType); err != nil {
		return nil, err
	}

	now := time.Now()
	v := &Version{
		ID:          generateVersionID(version),
		Version:     version,
		Type:        versionType,
		Status:      VersionStatusDevelopment,
		BuildNumber: buildNumber,
		BuildDate:   now,
		CreatedAt:   now,
		UpdatedAt:   now,

		UpdatePriority:    determineUpdatePriority(versionType),
		SecurityScore:     0,
		QualityScore:      0,
		RolloutPercentage: 0,
		TestingCompleted:  false,

		Tags:   make(map[string]string),
		Labels: make(map[string]string),
	}

	return v, nil
}

// IsStable returns true if the version is stable
func (v *Version) IsStable() bool {
	return v.Status == VersionStatusStable
}

// IsDeprecated returns true if the version is deprecated
func (v *Version) IsDeprecated() bool {
	return v.Status == VersionStatusDeprecated
}

// IsSupportEnded returns true if support has ended
func (v *Version) IsSupportEnded() bool {
	return v.Status == VersionStatusUnsupported
}

// RequiresMandatoryUpdate returns true if this is a mandatory update
func (v *Version) RequiresMandatoryUpdate() bool {
	return v.MandatoryUpdate || v.UpdatePriority == UpdatePriorityCritical || v.UpdatePriority == UpdatePriorityMandatory
}

// GetDisplayName returns the display name for the version
func (v *Version) GetDisplayName() string {
	if v.Name != "" {
		return v.Name
	}
	return v.Version
}

// GetShortVersion returns a shortened version of the version string
func (v *Version) GetShortVersion() string {
	if len(v.Version) > 20 {
		return v.Version[:20] + "..."
	}
	return v.Version
}

// AddTag adds a tag to the version
func (v *Version) AddTag(key, value string) {
	if v.Tags == nil {
		v.Tags = make(map[string]string)
	}
	v.Tags[key] = value
}

// RemoveTag removes a tag from the version
func (v *Version) RemoveTag(key string) {
	if v.Tags != nil {
		delete(v.Tags, key)
	}
}

// HasTag checks if the version has a specific tag
func (v *Version) HasTag(key, value string) bool {
	if v.Tags == nil {
		return false
	}
	tagValue, exists := v.Tags[key]
	return exists && tagValue == value
}
