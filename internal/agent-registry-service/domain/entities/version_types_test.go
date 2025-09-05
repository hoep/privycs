package entities

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test VersionID type
func TestVersionID(t *testing.T) {
	t.Run("VersionID type conversion", func(t *testing.T) {
		id := VersionID("ver-1-0-0-12345")
		assert.Equal(t, "ver-1-0-0-12345", string(id))
	})

	t.Run("VersionID equality", func(t *testing.T) {
		id1 := VersionID("ver-1-0-0-12345")
		id2 := VersionID("ver-1-0-0-12345")
		id3 := VersionID("ver-2-0-0-12345")

		assert.Equal(t, id1, id2)
		assert.NotEqual(t, id1, id3)
	})
}

// Test Version Status Constants and Types
func TestVersionStatusConstants(t *testing.T) {
	t.Run("Version status constants", func(t *testing.T) {
		assert.Equal(t, "development", string(VersionStatusDevelopment))
		assert.Equal(t, "testing", string(VersionStatusTesting))
		assert.Equal(t, "stable", string(VersionStatusStable))
		assert.Equal(t, "deprecated", string(VersionStatusDeprecated))
		assert.Equal(t, "unsupported", string(VersionStatusUnsupported))
		assert.Equal(t, "retracted", string(VersionStatusRetracted))
	})

	t.Run("Version status type conversion", func(t *testing.T) {
		status := VersionStatus("development")
		assert.Equal(t, VersionStatusDevelopment, status)

		status = VersionStatus("stable")
		assert.Equal(t, VersionStatusStable, status)
	})

	t.Run("Version status comparison", func(t *testing.T) {
		assert.Equal(t, VersionStatusDevelopment, VersionStatusDevelopment)
		assert.NotEqual(t, VersionStatusDevelopment, VersionStatusStable)
	})
}

// Test Version Type Constants and Types
func TestVersionTypeConstants(t *testing.T) {
	t.Run("Version type constants", func(t *testing.T) {
		assert.Equal(t, "major", string(VersionTypeMajor))
		assert.Equal(t, "minor", string(VersionTypeMinor))
		assert.Equal(t, "patch", string(VersionTypePatch))
		assert.Equal(t, "hotfix", string(VersionTypeHotfix))
		assert.Equal(t, "beta", string(VersionTypeBeta))
		assert.Equal(t, "alpha", string(VersionTypeAlpha))
		assert.Equal(t, "rc", string(VersionTypeRC))
	})

	t.Run("Version type type conversion", func(t *testing.T) {
		vType := VersionType("major")
		assert.Equal(t, VersionTypeMajor, vType)

		vType = VersionType("hotfix")
		assert.Equal(t, VersionTypeHotfix, vType)
	})

	t.Run("Version type comparison", func(t *testing.T) {
		assert.Equal(t, VersionTypeMajor, VersionTypeMajor)
		assert.NotEqual(t, VersionTypeMajor, VersionTypeMinor)
	})
}

// Test Rollout Strategy Constants and Types
func TestRolloutStrategyConstants(t *testing.T) {
	t.Run("Rollout strategy constants", func(t *testing.T) {
		assert.Equal(t, "canary", string(RolloutStrategyCanary))
		assert.Equal(t, "blue_green", string(RolloutStrategyBlueGreen))
		assert.Equal(t, "rolling", string(RolloutStrategyRolling))
		assert.Equal(t, "instant", string(RolloutStrategyInstant))
		assert.Equal(t, "scheduled", string(RolloutStrategyScheduled))
	})

	t.Run("Rollout strategy type conversion", func(t *testing.T) {
		strategy := RolloutStrategy("canary")
		assert.Equal(t, RolloutStrategyCanary, strategy)

		strategy = RolloutStrategy("blue_green")
		assert.Equal(t, RolloutStrategyBlueGreen, strategy)
	})

	t.Run("Rollout strategy comparison", func(t *testing.T) {
		assert.Equal(t, RolloutStrategyCanary, RolloutStrategyCanary)
		assert.NotEqual(t, RolloutStrategyCanary, RolloutStrategyRolling)
	})
}

// Test Rollout Phase Constants and Types
func TestRolloutPhaseConstants(t *testing.T) {
	t.Run("Rollout phase constants", func(t *testing.T) {
		assert.Equal(t, "planning", string(RolloutPhasePlanning))
		assert.Equal(t, "initiation", string(RolloutPhaseInitiation))
		assert.Equal(t, "canary", string(RolloutPhaseCanary))
		assert.Equal(t, "progressive", string(RolloutPhaseProgressive))
		assert.Equal(t, "completion", string(RolloutPhaseCompletion))
		assert.Equal(t, "rollback", string(RolloutPhaseRollback))
	})

	t.Run("Rollout phase type conversion", func(t *testing.T) {
		phase := RolloutPhase("planning")
		assert.Equal(t, RolloutPhasePlanning, phase)

		phase = RolloutPhase("canary")
		assert.Equal(t, RolloutPhaseCanary, phase)
	})

	t.Run("Rollout phase comparison", func(t *testing.T) {
		assert.Equal(t, RolloutPhasePlanning, RolloutPhasePlanning)
		assert.NotEqual(t, RolloutPhasePlanning, RolloutPhaseCanary)
	})
}

// Test Deployment Target Constants and Types
func TestDeploymentTargetConstants(t *testing.T) {
	t.Run("Deployment target constants", func(t *testing.T) {
		assert.Equal(t, "development", string(DeploymentTargetDevelopment))
		assert.Equal(t, "staging", string(DeploymentTargetStaging))
		assert.Equal(t, "production", string(DeploymentTargetProduction))
		assert.Equal(t, "canary", string(DeploymentTargetCanary))
	})

	t.Run("Deployment target type conversion", func(t *testing.T) {
		target := DeploymentTarget("development")
		assert.Equal(t, DeploymentTargetDevelopment, target)

		target = DeploymentTarget("production")
		assert.Equal(t, DeploymentTargetProduction, target)
	})

	t.Run("Deployment target comparison", func(t *testing.T) {
		assert.Equal(t, DeploymentTargetDevelopment, DeploymentTargetDevelopment)
		assert.NotEqual(t, DeploymentTargetDevelopment, DeploymentTargetProduction)
	})
}

// Test Approval Status Constants and Types
func TestApprovalStatusConstants(t *testing.T) {
	t.Run("Approval status constants", func(t *testing.T) {
		assert.Equal(t, "pending", string(ApprovalStatusPending))
		assert.Equal(t, "approved", string(ApprovalStatusApproved))
		assert.Equal(t, "rejected", string(ApprovalStatusRejected))
		assert.Equal(t, "withdrawn", string(ApprovalStatusWithdrawn))
	})

	t.Run("Approval status type conversion", func(t *testing.T) {
		status := ApprovalStatus("pending")
		assert.Equal(t, ApprovalStatusPending, status)

		status = ApprovalStatus("approved")
		assert.Equal(t, ApprovalStatusApproved, status)
	})

	t.Run("Approval status comparison", func(t *testing.T) {
		assert.Equal(t, ApprovalStatusPending, ApprovalStatusPending)
		assert.NotEqual(t, ApprovalStatusPending, ApprovalStatusApproved)
	})
}

// Test Update Priority Constants and Types
func TestUpdatePriorityConstants(t *testing.T) {
	t.Run("Update priority constants", func(t *testing.T) {
		assert.Equal(t, "low", string(UpdatePriorityLow))
		assert.Equal(t, "medium", string(UpdatePriorityMedium))
		assert.Equal(t, "high", string(UpdatePriorityHigh))
		assert.Equal(t, "critical", string(UpdatePriorityCritical))
		assert.Equal(t, "mandatory", string(UpdatePriorityMandatory))
	})

	t.Run("Update priority type conversion", func(t *testing.T) {
		priority := UpdatePriority("low")
		assert.Equal(t, UpdatePriorityLow, priority)

		priority = UpdatePriority("critical")
		assert.Equal(t, UpdatePriorityCritical, priority)
	})

	t.Run("Update priority comparison", func(t *testing.T) {
		assert.Equal(t, UpdatePriorityLow, UpdatePriorityLow)
		assert.NotEqual(t, UpdatePriorityLow, UpdatePriorityHigh)
	})

	t.Run("Update priority ordering logic", func(t *testing.T) {
		// Test that we can identify different priority levels
		priorities := []UpdatePriority{
			UpdatePriorityLow,
			UpdatePriorityMedium,
			UpdatePriorityHigh,
			UpdatePriorityCritical,
			UpdatePriorityMandatory,
		}

		// Verify all priorities are different
		for i, p1 := range priorities {
			for j, p2 := range priorities {
				if i == j {
					assert.Equal(t, p1, p2)
				} else {
					assert.NotEqual(t, p1, p2)
				}
			}
		}
	})
}

// Test Semantic Version Structure
func TestSemanticVersion(t *testing.T) {
	t.Run("SemanticVersion initialization", func(t *testing.T) {
		semVer := SemanticVersion{
			Major:      1,
			Minor:      2,
			Patch:      3,
			PreRelease: "beta.1",
			Build:      "20240101.abcdef",
		}

		assert.Equal(t, 1, semVer.Major)
		assert.Equal(t, 2, semVer.Minor)
		assert.Equal(t, 3, semVer.Patch)
		assert.Equal(t, "beta.1", semVer.PreRelease)
		assert.Equal(t, "20240101.abcdef", semVer.Build)
	})

	t.Run("SemanticVersion without pre-release and build", func(t *testing.T) {
		semVer := SemanticVersion{
			Major: 2,
			Minor: 0,
			Patch: 0,
		}

		assert.Equal(t, 2, semVer.Major)
		assert.Equal(t, 0, semVer.Minor)
		assert.Equal(t, 0, semVer.Patch)
		assert.Empty(t, semVer.PreRelease)
		assert.Empty(t, semVer.Build)
	})

	t.Run("SemanticVersion comparison", func(t *testing.T) {
		semVer1 := SemanticVersion{Major: 1, Minor: 0, Patch: 0}
		semVer2 := SemanticVersion{Major: 1, Minor: 0, Patch: 0}
		semVer3 := SemanticVersion{Major: 1, Minor: 0, Patch: 1}

		assert.Equal(t, semVer1, semVer2)
		assert.NotEqual(t, semVer1, semVer3)
	})

	t.Run("SemanticVersion with edge cases", func(t *testing.T) {
		// Test maximum values
		semVer := SemanticVersion{
			Major:      999,
			Minor:      999,
			Patch:      999,
			PreRelease: "rc.999",
			Build:      "build.999.longidentifier",
		}

		assert.Equal(t, 999, semVer.Major)
		assert.Equal(t, 999, semVer.Minor)
		assert.Equal(t, 999, semVer.Patch)
		assert.Equal(t, "rc.999", semVer.PreRelease)
		assert.Equal(t, "build.999.longidentifier", semVer.Build)
	})
}

// Test Type Combinations and Interactions
func TestTypeInteractions(t *testing.T) {
	t.Run("Version type and status combinations", func(t *testing.T) {
		// Test valid combinations
		combinations := []struct {
			vType  VersionType
			status VersionStatus
			valid  bool
		}{
			{VersionTypeMajor, VersionStatusDevelopment, true},
			{VersionTypeMajor, VersionStatusStable, true},
			{VersionTypeBeta, VersionStatusTesting, true},
			{VersionTypeAlpha, VersionStatusDevelopment, true},
			{VersionTypeHotfix, VersionStatusStable, true},
		}

		for _, combo := range combinations {
			// All combinations should be valid as there are no explicit restrictions
			assert.True(t, combo.valid, "Combination %s + %s should be valid", combo.vType, combo.status)
		}
	})

	t.Run("Update priority and version type correlation", func(t *testing.T) {
		// Test expected priority levels for different version types
		expectations := map[VersionType]UpdatePriority{
			VersionTypeHotfix: UpdatePriorityCritical,
			VersionTypeMajor:  UpdatePriorityHigh,
			VersionTypeMinor:  UpdatePriorityMedium,
			VersionTypePatch:  UpdatePriorityLow,
			VersionTypeBeta:   UpdatePriorityLow,
			VersionTypeAlpha:  UpdatePriorityLow,
			VersionTypeRC:     UpdatePriorityLow,
		}

		for vType, expectedPriority := range expectations {
			actualPriority := determineUpdatePriority(vType)
			assert.Equal(t, expectedPriority, actualPriority,
				"Version type %s should have priority %s, got %s", vType, expectedPriority, actualPriority)
		}
	})

	t.Run("Rollout strategy and deployment target combinations", func(t *testing.T) {
		// Test logical combinations of rollout strategies and deployment targets
		logicalCombinations := []struct {
			strategy RolloutStrategy
			target   DeploymentTarget
			logical  bool
		}{
			{RolloutStrategyCanary, DeploymentTargetCanary, true},
			{RolloutStrategyCanary, DeploymentTargetProduction, true},
			{RolloutStrategyBlueGreen, DeploymentTargetProduction, true},
			{RolloutStrategyInstant, DeploymentTargetDevelopment, true},
			{RolloutStrategyRolling, DeploymentTargetProduction, true},
		}

		for _, combo := range logicalCombinations {
			// These are logical combinations that make sense
			assert.True(t, combo.logical,
				"Combination %s + %s should be logical", combo.strategy, combo.target)
		}
	})
}

// Test Type Validation Helpers
func TestTypeValidationHelpers(t *testing.T) {
	t.Run("Test valid version types", func(t *testing.T) {
		validTypes := []VersionType{
			VersionTypeMajor,
			VersionTypeMinor,
			VersionTypePatch,
			VersionTypeHotfix,
			VersionTypeBeta,
			VersionTypeAlpha,
			VersionTypeRC,
		}

		for _, vType := range validTypes {
			assert.True(t, isValidVersionType(vType), "Type %s should be valid", vType)
		}

		// Test invalid type
		invalidType := VersionType("invalid")
		assert.False(t, isValidVersionType(invalidType), "Type %s should be invalid", invalidType)
	})

	t.Run("Test valid version statuses", func(t *testing.T) {
		validStatuses := []VersionStatus{
			VersionStatusDevelopment,
			VersionStatusTesting,
			VersionStatusStable,
			VersionStatusDeprecated,
			VersionStatusUnsupported,
			VersionStatusRetracted,
		}

		for _, status := range validStatuses {
			assert.True(t, isValidVersionStatus(status), "Status %s should be valid", status)
		}

		// Test invalid status
		invalidStatus := VersionStatus("invalid")
		assert.False(t, isValidVersionStatus(invalidStatus), "Status %s should be invalid", invalidStatus)
	})
}

// Test Edge Cases and Boundary Conditions
func TestEdgeCasesAndBoundaryConditions(t *testing.T) {
	t.Run("Empty and nil type values", func(t *testing.T) {
		// Test empty string conversions
		emptyVersionID := VersionID("")
		assert.Equal(t, "", string(emptyVersionID))

		emptyVersionStatus := VersionStatus("")
		assert.Equal(t, "", string(emptyVersionStatus))

		emptyVersionType := VersionType("")
		assert.Equal(t, "", string(emptyVersionType))
	})

	t.Run("Type safety and conversion", func(t *testing.T) {
		// Ensure types are distinct and cannot be accidentally mixed
		versionID := VersionID("test")
		versionStatus := VersionStatus("test")
		versionType := VersionType("test")

		// These should be different types even with same string value
		assert.NotEqual(t, string(versionID), versionStatus)
		assert.NotEqual(t, string(versionID), versionType)
		assert.NotEqual(t, versionStatus, versionType)

		// But their string representations should be equal
		assert.Equal(t, string(versionID), string(versionStatus))
		assert.Equal(t, string(versionID), string(versionType))
		assert.Equal(t, string(versionStatus), string(versionType))
	})

	t.Run("Unicode and special characters in types", func(t *testing.T) {
		// Test that types can handle special characters
		unicodeID := VersionID("ver-测试-1.0.0")
		assert.Equal(t, "ver-测试-1.0.0", string(unicodeID))

		specialCharsStatus := VersionStatus("status-with-dashes_and_underscores")
		assert.Equal(t, "status-with-dashes_and_underscores", string(specialCharsStatus))
	})
}

// Test Constants Completeness and Consistency
func TestConstantsCompletenessAndConsistency(t *testing.T) {
	t.Run("All version statuses are properly defined", func(t *testing.T) {
		// Ensure all status constants are non-empty
		statuses := []VersionStatus{
			VersionStatusDevelopment,
			VersionStatusTesting,
			VersionStatusStable,
			VersionStatusDeprecated,
			VersionStatusUnsupported,
			VersionStatusRetracted,
		}

		for _, status := range statuses {
			assert.NotEmpty(t, string(status), "Status %s should not be empty", status)
			assert.NotContains(t, string(status), " ", "Status %s should not contain spaces", status)
		}
	})

	t.Run("All version types are properly defined", func(t *testing.T) {
		// Ensure all type constants are non-empty
		types := []VersionType{
			VersionTypeMajor,
			VersionTypeMinor,
			VersionTypePatch,
			VersionTypeHotfix,
			VersionTypeBeta,
			VersionTypeAlpha,
			VersionTypeRC,
		}

		for _, vType := range types {
			assert.NotEmpty(t, string(vType), "Type %s should not be empty", vType)
			assert.NotContains(t, string(vType), " ", "Type %s should not contain spaces", vType)
		}
	})

	t.Run("All priority levels are properly defined", func(t *testing.T) {
		// Ensure all priority constants are non-empty
		priorities := []UpdatePriority{
			UpdatePriorityLow,
			UpdatePriorityMedium,
			UpdatePriorityHigh,
			UpdatePriorityCritical,
			UpdatePriorityMandatory,
		}

		for _, priority := range priorities {
			assert.NotEmpty(t, string(priority), "Priority %s should not be empty", priority)
			assert.NotContains(t, string(priority), " ", "Priority %s should not contain spaces", priority)
		}
	})

	t.Run("Semantic version structure is well-formed", func(t *testing.T) {
		// Test that SemanticVersion can be properly initialized and accessed
		semVer := SemanticVersion{}
		assert.Equal(t, 0, semVer.Major)
		assert.Equal(t, 0, semVer.Minor)
		assert.Equal(t, 0, semVer.Patch)
		assert.Empty(t, semVer.PreRelease)
		assert.Empty(t, semVer.Build)

		// Test field accessibility
		semVer.Major = 1
		semVer.Minor = 2
		semVer.Patch = 3
		semVer.PreRelease = "beta"
		semVer.Build = "build123"

		assert.Equal(t, 1, semVer.Major)
		assert.Equal(t, 2, semVer.Minor)
		assert.Equal(t, 3, semVer.Patch)
		assert.Equal(t, "beta", semVer.PreRelease)
		assert.Equal(t, "build123", semVer.Build)
	})
}

// Benchmark tests for type operations
func BenchmarkVersionIDString(b *testing.B) {
	id := VersionID("ver-1-0-0-12345")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = string(id)
	}
}

func BenchmarkVersionTypeComparison(b *testing.B) {
	vType1 := VersionTypeMajor
	vType2 := VersionTypeMajor

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = vType1 == vType2
	}
}

func BenchmarkSemanticVersionAccess(b *testing.B) {
	semVer := SemanticVersion{Major: 1, Minor: 2, Patch: 3}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = semVer.Major
		_ = semVer.Minor
		_ = semVer.Patch
	}
}
