package entities

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// validateVersionCreation validates version creation parameters
func validateVersionCreation(version string, versionType VersionType) error {
	if version == "" {
		return fmt.Errorf("version cannot be empty")
	}
	if !isValidVersionFormat(version) {
		return fmt.Errorf("invalid version format: %s", version)
	}
	if !isValidVersionType(versionType) {
		return fmt.Errorf("invalid version type: %s", versionType)
	}
	return nil
}

// generateVersionID generates a unique version ID
func generateVersionID(version string) VersionID {
	cleanVersion := strings.ReplaceAll(version, ".", "-")
	return VersionID(fmt.Sprintf("ver-%s-%d", cleanVersion, time.Now().UnixNano()))
}

// isValidVersionFormat validates version format using semantic versioning
func isValidVersionFormat(version string) bool {
	// Semantic version regex: major.minor.patch with optional pre-release and build
	regex := regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(?:-((?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*)(?:\.(?:0|[1-9]\d*|\d*[a-zA-Z-][0-9a-zA-Z-]*))*))?(?:\+([0-9a-zA-Z-]+(?:\.[0-9a-zA-Z-]+)*))?$`)
	return regex.MatchString(version)
}

// parseSemanticVersion parses a semantic version string
func parseSemanticVersion(version string) (*SemanticVersion, error) {
	regex := regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)(?:-([^+]+))?(?:\+(.+))?$`)
	matches := regex.FindStringSubmatch(version)

	if len(matches) == 0 {
		return nil, fmt.Errorf("invalid semantic version format")
	}

	major, _ := strconv.Atoi(matches[1])
	minor, _ := strconv.Atoi(matches[2])
	patch, _ := strconv.Atoi(matches[3])

	sv := &SemanticVersion{
		Major: major,
		Minor: minor,
		Patch: patch,
	}

	if len(matches) > 4 && matches[4] != "" {
		sv.PreRelease = matches[4]
	}

	if len(matches) > 5 && matches[5] != "" {
		sv.Build = matches[5]
	}

	return sv, nil
}

// isValidVersionType validates version type
func isValidVersionType(versionType VersionType) bool {
	validTypes := []VersionType{
		VersionTypeMajor,
		VersionTypeMinor,
		VersionTypePatch,
		VersionTypeHotfix,
		VersionTypeBeta,
		VersionTypeAlpha,
		VersionTypeRC,
	}
	for _, t := range validTypes {
		if t == versionType {
			return true
		}
	}
	return false
}

// isValidVersionStatus validates version status
func isValidVersionStatus(status VersionStatus) bool {
	validStatuses := []VersionStatus{
		VersionStatusDevelopment,
		VersionStatusTesting,
		VersionStatusStable,
		VersionStatusDeprecated,
		VersionStatusUnsupported,
		VersionStatusRetracted,
	}
	for _, s := range validStatuses {
		if s == status {
			return true
		}
	}
	return false
}

// Validate validates the version entity
func (v *Version) Validate() error {
	// ULTRATHINK: Comprehensive validation
	if v.ID == "" {
		return fmt.Errorf("version ID cannot be empty")
	}
	if v.Version == "" {
		return fmt.Errorf("version cannot be empty")
	}
	if !isValidVersionFormat(v.Version) {
		return fmt.Errorf("invalid version format: %s", v.Version)
	}
	if !isValidVersionStatus(v.Status) {
		return fmt.Errorf("invalid version status: %s", v.Status)
	}
	if !isValidVersionType(v.Type) {
		return fmt.Errorf("invalid version type: %s", v.Type)
	}
	if v.SecurityScore < 0 || v.SecurityScore > 100 {
		return fmt.Errorf("security score must be between 0 and 100")
	}
	if v.QualityScore < 0 || v.QualityScore > 100 {
		return fmt.Errorf("quality score must be between 0 and 100")
	}
	if v.RolloutPercentage < 0 || v.RolloutPercentage > 100 {
		return fmt.Errorf("rollout percentage must be between 0 and 100")
	}
	return nil
}

// determineUpdatePriority determines update priority based on version type
func determineUpdatePriority(versionType VersionType) UpdatePriority {
	switch versionType {
	case VersionTypeHotfix:
		return UpdatePriorityCritical
	case VersionTypeMajor:
		return UpdatePriorityHigh
	case VersionTypeMinor:
		return UpdatePriorityMedium
	case VersionTypePatch:
		return UpdatePriorityLow
	case VersionTypeBeta, VersionTypeAlpha, VersionTypeRC:
		return UpdatePriorityLow
	default:
		return UpdatePriorityMedium
	}
}
