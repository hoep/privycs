package entities

// VersionID represents a unique identifier for a version
type VersionID string

// VersionStatus represents the status of a version
type VersionStatus string

const (
	VersionStatusDevelopment VersionStatus = "development"
	VersionStatusTesting     VersionStatus = "testing"
	VersionStatusStable      VersionStatus = "stable"
	VersionStatusDeprecated  VersionStatus = "deprecated"
	VersionStatusUnsupported VersionStatus = "unsupported"
	VersionStatusRetracted   VersionStatus = "retracted"
)

// VersionType represents the type of version update
type VersionType string

const (
	VersionTypeMajor  VersionType = "major"
	VersionTypeMinor  VersionType = "minor"
	VersionTypePatch  VersionType = "patch"
	VersionTypeHotfix VersionType = "hotfix"
	VersionTypeBeta   VersionType = "beta"
	VersionTypeAlpha  VersionType = "alpha"
	VersionTypeRC     VersionType = "rc"
)

// RolloutStrategy represents different rollout strategies for version deployment
type RolloutStrategy string

const (
	RolloutStrategyCanary    RolloutStrategy = "canary"
	RolloutStrategyBlueGreen RolloutStrategy = "blue_green"
	RolloutStrategyRolling   RolloutStrategy = "rolling"
	RolloutStrategyInstant   RolloutStrategy = "instant"
	RolloutStrategyScheduled RolloutStrategy = "scheduled"
)

// RolloutPhase represents the current phase of a rollout
type RolloutPhase string

const (
	RolloutPhasePlanning    RolloutPhase = "planning"
	RolloutPhaseInitiation  RolloutPhase = "initiation"
	RolloutPhaseCanary      RolloutPhase = "canary"
	RolloutPhaseProgressive RolloutPhase = "progressive"
	RolloutPhaseCompletion  RolloutPhase = "completion"
	RolloutPhaseRollback    RolloutPhase = "rollback"
)

// DeploymentTarget represents a target for version deployment
type DeploymentTarget string

const (
	DeploymentTargetDevelopment DeploymentTarget = "development"
	DeploymentTargetStaging     DeploymentTarget = "staging"
	DeploymentTargetProduction  DeploymentTarget = "production"
	DeploymentTargetCanary      DeploymentTarget = "canary"
)

// ApprovalStatus represents the approval status of a version
type ApprovalStatus string

const (
	ApprovalStatusPending   ApprovalStatus = "pending"
	ApprovalStatusApproved  ApprovalStatus = "approved"
	ApprovalStatusRejected  ApprovalStatus = "rejected"
	ApprovalStatusWithdrawn ApprovalStatus = "withdrawn"
)

// UpdatePriority represents the priority level for version updates
type UpdatePriority string

const (
	UpdatePriorityLow       UpdatePriority = "low"
	UpdatePriorityMedium    UpdatePriority = "medium"
	UpdatePriorityHigh      UpdatePriority = "high"
	UpdatePriorityCritical  UpdatePriority = "critical"
	UpdatePriorityMandatory UpdatePriority = "mandatory"
)

// SemanticVersion represents a semantic version structure
type SemanticVersion struct {
	Major      int    `json:"major"`
	Minor      int    `json:"minor"`
	Patch      int    `json:"patch"`
	PreRelease string `json:"pre_release,omitempty"`
	Build      string `json:"build,omitempty"`
}
