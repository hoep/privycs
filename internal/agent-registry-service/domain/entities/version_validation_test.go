package entities

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test validateVersionCreation function
func TestValidateVersionCreation(t *testing.T) {
	tests := []struct {
		name        string
		version     string
		versionType VersionType
		wantError   bool
		errorSubstr string
	}{
		{
			name:        "Valid semantic version with major type",
			version:     "1.0.0",
			versionType: VersionTypeMajor,
			wantError:   false,
		},
		{
			name:        "Valid semantic version with patch type",
			version:     "1.0.1",
			versionType: VersionTypePatch,
			wantError:   false,
		},
		{
			name:        "Valid pre-release version",
			version:     "1.0.0-beta.1",
			versionType: VersionTypeBeta,
			wantError:   false,
		},
		{
			name:        "Valid pre-release with build metadata",
			version:     "1.0.0-alpha.1+build.20240101",
			versionType: VersionTypeAlpha,
			wantError:   false,
		},
		{
			name:        "Valid RC version",
			version:     "2.0.0-rc.1",
			versionType: VersionTypeRC,
			wantError:   false,
		},
		{
			name:        "Empty version string",
			version:     "",
			versionType: VersionTypeMajor,
			wantError:   true,
			errorSubstr: "version cannot be empty",
		},
		{
			name:        "Invalid version format - no patch",
			version:     "1.0",
			versionType: VersionTypeMajor,
			wantError:   true,
			errorSubstr: "invalid version format",
		},
		{
			name:        "Invalid version format - non-numeric",
			version:     "v1.0.0",
			versionType: VersionTypeMajor,
			wantError:   true,
			errorSubstr: "invalid version format",
		},
		{
			name:        "Invalid version format - leading zeros",
			version:     "01.00.00",
			versionType: VersionTypeMajor,
			wantError:   true,
			errorSubstr: "invalid version format",
		},
		{
			name:        "Invalid version type",
			version:     "1.0.0",
			versionType: VersionType("invalid"),
			wantError:   true,
			errorSubstr: "invalid version type",
		},
		{
			name:        "Complex pre-release version",
			version:     "1.0.0-beta.1.2.3",
			versionType: VersionTypeBeta,
			wantError:   false,
		},
		{
			name:        "Version with multiple hyphens and dots in pre-release",
			version:     "1.0.0-beta-test.1",
			versionType: VersionTypeBeta,
			wantError:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateVersionCreation(tt.version, tt.versionType)

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorSubstr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test generateVersionID function
func TestGenerateVersionID(t *testing.T) {
	tests := []struct {
		name    string
		version string
	}{
		{
			name:    "Simple version",
			version: "1.0.0",
		},
		{
			name:    "Pre-release version",
			version: "1.0.0-beta.1",
		},
		{
			name:    "Complex version with build metadata",
			version: "1.0.0-alpha.1+build.20240101",
		},
		{
			name:    "Version with many dots",
			version: "1.0.0-beta.1.2.3",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			id1 := generateVersionID(tt.version)
			id2 := generateVersionID(tt.version)

			// IDs should be unique (different timestamps)
			assert.NotEqual(t, string(id1), string(id2))

			// IDs should start with "ver-" and contain version info
			assert.Contains(t, string(id1), "ver-")
			assert.Contains(t, string(id1), "1-0-0") // dots replaced with hyphens
			assert.True(t, len(string(id1)) > 10)    // Should have reasonable length
		})
	}

	t.Run("Generated IDs are unique", func(t *testing.T) {
		ids := make(map[string]bool)
		version := "1.0.0"

		for i := 0; i < 100; i++ {
			id := generateVersionID(version)
			idStr := string(id)
			assert.False(t, ids[idStr], "Duplicate ID generated: %s", id)
			ids[idStr] = true
		}
	})
}

// Test isValidVersionFormat function
func TestIsValidVersionFormat(t *testing.T) {
	tests := []struct {
		name      string
		version   string
		wantValid bool
	}{
		// Valid semantic versions
		{
			name:      "Basic semantic version",
			version:   "1.0.0",
			wantValid: true,
		},
		{
			name:      "Version with patch",
			version:   "1.2.3",
			wantValid: true,
		},
		{
			name:      "Zero version",
			version:   "0.0.0",
			wantValid: true,
		},
		{
			name:      "Large numbers",
			version:   "999.999.999",
			wantValid: true,
		},
		{
			name:      "Pre-release with alpha",
			version:   "1.0.0-alpha",
			wantValid: true,
		},
		{
			name:      "Pre-release with numeric",
			version:   "1.0.0-alpha.1",
			wantValid: true,
		},
		{
			name:      "Pre-release with mixed",
			version:   "1.0.0-alpha.beta",
			wantValid: true,
		},
		{
			name:      "Pre-release with hyphens",
			version:   "1.0.0-alpha-beta",
			wantValid: true,
		},
		{
			name:      "Build metadata only",
			version:   "1.0.0+build.1",
			wantValid: true,
		},
		{
			name:      "Pre-release and build metadata",
			version:   "1.0.0-alpha.1+build.20240101",
			wantValid: true,
		},
		{
			name:      "Complex pre-release",
			version:   "1.0.0-beta.1.2.3.abc",
			wantValid: true,
		},
		{
			name:      "Complex build metadata",
			version:   "1.0.0+build.abc.123.def",
			wantValid: true,
		},

		// Invalid semantic versions
		{
			name:      "Empty version",
			version:   "",
			wantValid: false,
		},
		{
			name:      "Missing patch version",
			version:   "1.0",
			wantValid: false,
		},
		{
			name:      "Missing minor and patch",
			version:   "1",
			wantValid: false,
		},
		{
			name:      "Leading v",
			version:   "v1.0.0",
			wantValid: false,
		},
		{
			name:      "Leading zeros in major",
			version:   "01.0.0",
			wantValid: false,
		},
		{
			name:      "Leading zeros in minor",
			version:   "1.01.0",
			wantValid: false,
		},
		{
			name:      "Leading zeros in patch",
			version:   "1.0.01",
			wantValid: false,
		},
		{
			name:      "Non-numeric major",
			version:   "a.0.0",
			wantValid: false,
		},
		{
			name:      "Non-numeric minor",
			version:   "1.a.0",
			wantValid: false,
		},
		{
			name:      "Non-numeric patch",
			version:   "1.0.a",
			wantValid: false,
		},
		{
			name:      "Extra dots",
			version:   "1.0.0.0",
			wantValid: false,
		},
		{
			name:      "Missing components",
			version:   "1..0",
			wantValid: false,
		},
		{
			name:      "Invalid characters",
			version:   "1.0.0@",
			wantValid: false,
		},
		{
			name:      "Spaces",
			version:   "1.0.0 beta",
			wantValid: false,
		},
		{
			name:      "Invalid pre-release format",
			version:   "1.0.0-",
			wantValid: false,
		},
		{
			name:      "Invalid build metadata format",
			version:   "1.0.0+",
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidVersionFormat(tt.version)
			assert.Equal(t, tt.wantValid, result,
				"Version '%s' validity should be %t", tt.version, tt.wantValid)
		})
	}
}

// Test parseSemanticVersion function
func TestParseSemanticVersion(t *testing.T) {
	tests := []struct {
		name           string
		version        string
		expectedMajor  int
		expectedMinor  int
		expectedPatch  int
		expectedPreRel string
		expectedBuild  string
		wantError      bool
	}{
		{
			name:          "Basic semantic version",
			version:       "1.2.3",
			expectedMajor: 1,
			expectedMinor: 2,
			expectedPatch: 3,
			wantError:     false,
		},
		{
			name:          "Zero version",
			version:       "0.0.0",
			expectedMajor: 0,
			expectedMinor: 0,
			expectedPatch: 0,
			wantError:     false,
		},
		{
			name:          "Large version numbers",
			version:       "999.888.777",
			expectedMajor: 999,
			expectedMinor: 888,
			expectedPatch: 777,
			wantError:     false,
		},
		{
			name:           "Version with pre-release",
			version:        "1.0.0-alpha.1",
			expectedMajor:  1,
			expectedMinor:  0,
			expectedPatch:  0,
			expectedPreRel: "alpha.1",
			wantError:      false,
		},
		{
			name:          "Version with build metadata",
			version:       "1.0.0+build.123",
			expectedMajor: 1,
			expectedMinor: 0,
			expectedPatch: 0,
			expectedBuild: "build.123",
			wantError:     false,
		},
		{
			name:           "Version with pre-release and build",
			version:        "1.0.0-beta.1+build.20240101",
			expectedMajor:  1,
			expectedMinor:  0,
			expectedPatch:  0,
			expectedPreRel: "beta.1",
			expectedBuild:  "build.20240101",
			wantError:      false,
		},
		{
			name:           "Complex pre-release",
			version:        "2.1.0-rc.1.alpha.beta",
			expectedMajor:  2,
			expectedMinor:  1,
			expectedPatch:  0,
			expectedPreRel: "rc.1.alpha.beta",
			wantError:      false,
		},
		{
			name:      "Invalid format - no patch",
			version:   "1.0",
			wantError: true,
		},
		{
			name:      "Invalid format - leading v",
			version:   "v1.0.0",
			wantError: true,
		},
		{
			name:      "Invalid format - non-numeric",
			version:   "a.b.c",
			wantError: true,
		},
		{
			name:      "Empty version",
			version:   "",
			wantError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := parseSemanticVersion(tt.version)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tt.expectedMajor, result.Major)
				assert.Equal(t, tt.expectedMinor, result.Minor)
				assert.Equal(t, tt.expectedPatch, result.Patch)
				assert.Equal(t, tt.expectedPreRel, result.PreRelease)
				assert.Equal(t, tt.expectedBuild, result.Build)
			}
		})
	}
}

// Test isValidVersionType function
func TestIsValidVersionType(t *testing.T) {
	tests := []struct {
		name        string
		versionType VersionType
		wantValid   bool
	}{
		{
			name:        "Valid major type",
			versionType: VersionTypeMajor,
			wantValid:   true,
		},
		{
			name:        "Valid minor type",
			versionType: VersionTypeMinor,
			wantValid:   true,
		},
		{
			name:        "Valid patch type",
			versionType: VersionTypePatch,
			wantValid:   true,
		},
		{
			name:        "Valid hotfix type",
			versionType: VersionTypeHotfix,
			wantValid:   true,
		},
		{
			name:        "Valid beta type",
			versionType: VersionTypeBeta,
			wantValid:   true,
		},
		{
			name:        "Valid alpha type",
			versionType: VersionTypeAlpha,
			wantValid:   true,
		},
		{
			name:        "Valid RC type",
			versionType: VersionTypeRC,
			wantValid:   true,
		},
		{
			name:        "Invalid type",
			versionType: VersionType("invalid"),
			wantValid:   false,
		},
		{
			name:        "Empty type",
			versionType: VersionType(""),
			wantValid:   false,
		},
		{
			name:        "Case sensitive - uppercase",
			versionType: VersionType("MAJOR"),
			wantValid:   false,
		},
		{
			name:        "Similar but different type",
			versionType: VersionType("majors"),
			wantValid:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidVersionType(tt.versionType)
			assert.Equal(t, tt.wantValid, result,
				"Version type '%s' validity should be %t", tt.versionType, tt.wantValid)
		})
	}
}

// Test isValidVersionStatus function
func TestIsValidVersionStatus(t *testing.T) {
	tests := []struct {
		name      string
		status    VersionStatus
		wantValid bool
	}{
		{
			name:      "Valid development status",
			status:    VersionStatusDevelopment,
			wantValid: true,
		},
		{
			name:      "Valid testing status",
			status:    VersionStatusTesting,
			wantValid: true,
		},
		{
			name:      "Valid stable status",
			status:    VersionStatusStable,
			wantValid: true,
		},
		{
			name:      "Valid deprecated status",
			status:    VersionStatusDeprecated,
			wantValid: true,
		},
		{
			name:      "Valid unsupported status",
			status:    VersionStatusUnsupported,
			wantValid: true,
		},
		{
			name:      "Valid retracted status",
			status:    VersionStatusRetracted,
			wantValid: true,
		},
		{
			name:      "Invalid status",
			status:    VersionStatus("invalid"),
			wantValid: false,
		},
		{
			name:      "Empty status",
			status:    VersionStatus(""),
			wantValid: false,
		},
		{
			name:      "Case sensitive - uppercase",
			status:    VersionStatus("STABLE"),
			wantValid: false,
		},
		{
			name:      "Similar but different status",
			status:    VersionStatus("stables"),
			wantValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isValidVersionStatus(tt.status)
			assert.Equal(t, tt.wantValid, result,
				"Version status '%s' validity should be %t", tt.status, tt.wantValid)
		})
	}
}

// Test Version.Validate method comprehensive scenarios
func TestVersionValidateComprehensive(t *testing.T) {
	t.Run("Valid version passes all validation", func(t *testing.T) {
		version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
		require.NoError(t, err)

		// Set valid values for all fields
		version.SecurityScore = 85
		version.QualityScore = 90
		version.RolloutPercentage = 25

		err = version.Validate()
		assert.NoError(t, err)
	})

	t.Run("Boundary values for scores", func(t *testing.T) {
		version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
		require.NoError(t, err)

		// Test boundary values (0 and 100)
		version.SecurityScore = 0
		version.QualityScore = 100
		version.RolloutPercentage = 0

		err = version.Validate()
		assert.NoError(t, err)

		// Test other boundary
		version.SecurityScore = 100
		version.QualityScore = 0
		version.RolloutPercentage = 100

		err = version.Validate()
		assert.NoError(t, err)
	})

	t.Run("Multiple validation errors", func(t *testing.T) {
		version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
		require.NoError(t, err)

		// Set multiple invalid values
		version.ID = ""
		version.SecurityScore = -1
		version.QualityScore = 101

		err = version.Validate()
		assert.Error(t, err)
		// Should fail on the first validation error (ID)
		assert.Contains(t, err.Error(), "version ID cannot be empty")
	})
}

// Test Edge Cases and Error Conditions
func TestValidationEdgeCases(t *testing.T) {
	t.Run("Very long version strings", func(t *testing.T) {
		// Test extremely long but valid semantic version
		longPreRelease := ""
		for i := 0; i < 100; i++ {
			longPreRelease += "a"
		}
		longVersion := "1.0.0-" + longPreRelease

		err := validateVersionCreation(longVersion, VersionTypeBeta)
		// Should be valid if it matches semantic version pattern
		if isValidVersionFormat(longVersion) {
			assert.NoError(t, err)
		} else {
			assert.Error(t, err)
		}
	})

	t.Run("Semantic version parsing with edge cases", func(t *testing.T) {
		// Test version at integer limits
		maxIntVersion := "2147483647.2147483647.2147483647"
		semVer, err := parseSemanticVersion(maxIntVersion)
		assert.NoError(t, err)
		assert.Equal(t, 2147483647, semVer.Major)
		assert.Equal(t, 2147483647, semVer.Minor)
		assert.Equal(t, 2147483647, semVer.Patch)
	})

	t.Run("Version ID generation with special characters", func(t *testing.T) {
		// Test version with various special characters
		versions := []string{
			"1.0.0-alpha+beta",
			"1.0.0-alpha.beta.gamma",
			"1.0.0+build.2024.01.01.12.34.56",
		}

		for _, version := range versions {
			id := generateVersionID(version)
			assert.NotEmpty(t, string(id))
			assert.Contains(t, string(id), "ver-")
			// Verify dots are replaced with hyphens
			assert.NotContains(t, string(id), ".")
		}
	})

	t.Run("Concurrent version ID generation", func(t *testing.T) {
		// Test that concurrent generation produces unique IDs
		version := "1.0.0"
		results := make(chan string, 100)

		// Generate IDs concurrently
		for i := 0; i < 100; i++ {
			go func() {
				id := generateVersionID(version)
				results <- string(id)
			}()
		}

		// Collect results and verify uniqueness
		ids := make(map[string]bool)
		for i := 0; i < 100; i++ {
			id := <-results
			assert.False(t, ids[id], "Duplicate ID generated in concurrent test: %s", id)
			ids[id] = true
		}
	})
}

// Test Integration with Version Entity
func TestValidationIntegrationWithVersion(t *testing.T) {
	t.Run("NewVersion uses validation internally", func(t *testing.T) {
		// Test that NewVersion properly validates inputs
		_, err := NewVersion("", VersionTypeMajor, "build-001")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "version cannot be empty")

		_, err = NewVersion("invalid", VersionTypeMajor, "build-001")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid version format")

		_, err = NewVersion("1.0.0", VersionType("invalid"), "build-001")
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid version type")
	})

	t.Run("Version.Validate checks all validation functions", func(t *testing.T) {
		version := &Version{
			ID:                "ver-123",
			Version:           "1.0.0",
			Status:            VersionStatusStable,
			Type:              VersionTypeMajor,
			SecurityScore:     85,
			QualityScore:      90,
			RolloutPercentage: 50,
		}

		// Should pass validation
		err := version.Validate()
		assert.NoError(t, err)

		// Test each validation rule
		originalVersion := version.Version
		version.Version = "invalid"
		err = version.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid version format")
		version.Version = originalVersion

		version.Status = VersionStatus("invalid")
		err = version.Validate()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "invalid version status")
	})
}

// Benchmark tests for validation functions
func BenchmarkValidateVersionCreation(b *testing.B) {
	version := "1.0.0-beta.1+build.20240101"
	versionType := VersionTypeBeta

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := validateVersionCreation(version, versionType)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkIsValidVersionFormat(b *testing.B) {
	version := "1.0.0-beta.1+build.20240101"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = isValidVersionFormat(version)
	}
}

func BenchmarkParseSemanticVersion(b *testing.B) {
	version := "1.2.3-beta.1+build.20240101"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := parseSemanticVersion(version)
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVersionValidateDetailed(b *testing.B) {
	version := &Version{
		ID:                "ver-123",
		Version:           "1.0.0",
		Status:            VersionStatusStable,
		Type:              VersionTypeMajor,
		SecurityScore:     85,
		QualityScore:      90,
		RolloutPercentage: 50,
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := version.Validate()
		if err != nil {
			b.Fatal(err)
		}
	}
}
