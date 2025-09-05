package entities

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test Version Entity Creation
func TestNewVersion(t *testing.T) {
	tests := []struct {
		name        string
		version     string
		versionType VersionType
		buildNumber string
		wantError   bool
		errorSubstr string
	}{
		{
			name:        "Valid major version creation",
			version:     "2.0.0",
			versionType: VersionTypeMajor,
			buildNumber: "build-001",
			wantError:   false,
		},
		{
			name:        "Valid minor version creation",
			version:     "1.5.0",
			versionType: VersionTypeMinor,
			buildNumber: "build-002",
			wantError:   false,
		},
		{
			name:        "Valid patch version creation",
			version:     "1.0.1",
			versionType: VersionTypePatch,
			buildNumber: "build-003",
			wantError:   false,
		},
		{
			name:        "Valid hotfix version creation",
			version:     "1.0.0-hotfix.1",
			versionType: VersionTypeHotfix,
			buildNumber: "build-004",
			wantError:   false,
		},
		{
			name:        "Valid beta version creation",
			version:     "2.0.0-beta.1",
			versionType: VersionTypeBeta,
			buildNumber: "build-005",
			wantError:   false,
		},
		{
			name:        "Valid alpha version creation",
			version:     "2.0.0-alpha.1",
			versionType: VersionTypeAlpha,
			buildNumber: "build-006",
			wantError:   false,
		},
		{
			name:        "Valid RC version creation",
			version:     "2.0.0-rc.1",
			versionType: VersionTypeRC,
			buildNumber: "build-007",
			wantError:   false,
		},
		{
			name:        "Empty version string",
			version:     "",
			versionType: VersionTypeMajor,
			buildNumber: "build-001",
			wantError:   true,
			errorSubstr: "version cannot be empty",
		},
		{
			name:        "Invalid version format",
			version:     "invalid-version",
			versionType: VersionTypeMajor,
			buildNumber: "build-001",
			wantError:   true,
			errorSubstr: "invalid version format",
		},
		{
			name:        "Invalid version type",
			version:     "1.0.0",
			versionType: VersionType("invalid"),
			buildNumber: "build-001",
			wantError:   true,
			errorSubstr: "invalid version type",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version, err := NewVersion(tt.version, tt.versionType, tt.buildNumber)

			if tt.wantError {
				assert.Error(t, err)
				assert.Nil(t, version)
				assert.Contains(t, err.Error(), tt.errorSubstr)
			} else {
				assert.NoError(t, err)
				require.NotNil(t, version)
				assert.Equal(t, tt.version, version.Version)
				assert.Equal(t, tt.versionType, version.Type)
				assert.Equal(t, tt.buildNumber, version.BuildNumber)
				assert.Equal(t, VersionStatusDevelopment, version.Status)
				assert.NotEmpty(t, version.ID)
				assert.NotZero(t, version.BuildDate)
				assert.NotZero(t, version.CreatedAt)
				assert.NotZero(t, version.UpdatedAt)

				// Check default values
				expectedPriority := determineUpdatePriority(tt.versionType)
				assert.Equal(t, expectedPriority, version.UpdatePriority)
				assert.Equal(t, 0, version.SecurityScore)
				assert.Equal(t, 0, version.QualityScore)
				assert.Equal(t, 0, version.RolloutPercentage)
				assert.False(t, version.TestingCompleted)

				// Check collections are initialized
				assert.NotNil(t, version.Tags)
				assert.NotNil(t, version.Labels)
				assert.Empty(t, version.Tags)
				assert.Empty(t, version.Labels)
			}
		})
	}
}

// Test Version Status Checks
func TestVersionStatusChecks(t *testing.T) {
	version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
	require.NoError(t, err)

	tests := []struct {
		name           string
		status         VersionStatus
		isStable       bool
		isDeprecated   bool
		isSupportEnded bool
	}{
		{
			name:           "Development status",
			status:         VersionStatusDevelopment,
			isStable:       false,
			isDeprecated:   false,
			isSupportEnded: false,
		},
		{
			name:           "Testing status",
			status:         VersionStatusTesting,
			isStable:       false,
			isDeprecated:   false,
			isSupportEnded: false,
		},
		{
			name:           "Stable status",
			status:         VersionStatusStable,
			isStable:       true,
			isDeprecated:   false,
			isSupportEnded: false,
		},
		{
			name:           "Deprecated status",
			status:         VersionStatusDeprecated,
			isStable:       false,
			isDeprecated:   true,
			isSupportEnded: false,
		},
		{
			name:           "Unsupported status",
			status:         VersionStatusUnsupported,
			isStable:       false,
			isDeprecated:   false,
			isSupportEnded: true,
		},
		{
			name:           "Retracted status",
			status:         VersionStatusRetracted,
			isStable:       false,
			isDeprecated:   false,
			isSupportEnded: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version.Status = tt.status

			assert.Equal(t, tt.isStable, version.IsStable())
			assert.Equal(t, tt.isDeprecated, version.IsDeprecated())
			assert.Equal(t, tt.isSupportEnded, version.IsSupportEnded())
		})
	}
}

// Test Mandatory Update Logic
func TestMandatoryUpdateLogic(t *testing.T) {
	tests := []struct {
		name         string
		setupVersion func() *Version
		isMandatory  bool
	}{
		{
			name: "Mandatory update flag set",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.MandatoryUpdate = true
				return version
			},
			isMandatory: true,
		},
		{
			name: "Critical priority",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeHotfix, "build-001")
				version.UpdatePriority = UpdatePriorityCritical
				return version
			},
			isMandatory: true,
		},
		{
			name: "Mandatory priority",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.UpdatePriority = UpdatePriorityMandatory
				return version
			},
			isMandatory: true,
		},
		{
			name: "High priority but not mandatory",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.UpdatePriority = UpdatePriorityHigh
				version.MandatoryUpdate = false
				return version
			},
			isMandatory: false,
		},
		{
			name: "Low priority",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypePatch, "build-001")
				version.UpdatePriority = UpdatePriorityLow
				version.MandatoryUpdate = false
				return version
			},
			isMandatory: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := tt.setupVersion()
			assert.Equal(t, tt.isMandatory, version.RequiresMandatoryUpdate())
		})
	}
}

// Test Version Display Methods
func TestVersionDisplayMethods(t *testing.T) {
	tests := []struct {
		name            string
		setupVersion    func() *Version
		expectedDisplay string
		expectedShort   string
	}{
		{
			name: "Version with name",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.Name = "Major Release 1.0"
				return version
			},
			expectedDisplay: "Major Release 1.0",
			expectedShort:   "1.0.0",
		},
		{
			name: "Version without name",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				return version
			},
			expectedDisplay: "1.0.0",
			expectedShort:   "1.0.0",
		},
		{
			name: "Long version string",
			setupVersion: func() *Version {
				longVersion := "1.0.0-beta.1+build.20240101.abcdef123456"
				version, _ := NewVersion(longVersion, VersionTypeBeta, "build-001")
				return version
			},
			expectedDisplay: "1.0.0-beta.1+build.20240101.abcdef123456",
			expectedShort:   "1.0.0-beta.1+build.2...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := tt.setupVersion()

			assert.Equal(t, tt.expectedDisplay, version.GetDisplayName())
			assert.Equal(t, tt.expectedShort, version.GetShortVersion())
		})
	}
}

// Test Version Tag Management
func TestVersionTagManagement(t *testing.T) {
	version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
	require.NoError(t, err)

	t.Run("Add tags", func(t *testing.T) {
		version.AddTag("environment", "production")
		version.AddTag("feature", "security-enhancement")
		version.AddTag("team", "core")

		assert.Equal(t, "production", version.Tags["environment"])
		assert.Equal(t, "security-enhancement", version.Tags["feature"])
		assert.Equal(t, "core", version.Tags["team"])
	})

	t.Run("Check if version has specific tags", func(t *testing.T) {
		assert.True(t, version.HasTag("environment", "production"))
		assert.True(t, version.HasTag("feature", "security-enhancement"))
		assert.False(t, version.HasTag("environment", "staging"))
		assert.False(t, version.HasTag("nonexistent", "value"))
	})

	t.Run("Remove tags", func(t *testing.T) {
		version.RemoveTag("feature")

		assert.NotContains(t, version.Tags, "feature")
		assert.Contains(t, version.Tags, "environment")
		assert.False(t, version.HasTag("feature", "security-enhancement"))
	})

	t.Run("Add tag to nil map", func(t *testing.T) {
		newVersion, err := NewVersion("2.0.0", VersionTypeMajor, "build-002")
		require.NoError(t, err)
		newVersion.Tags = nil

		newVersion.AddTag("test", "value")
		assert.NotNil(t, newVersion.Tags)
		assert.Equal(t, "value", newVersion.Tags["test"])
	})
}

// Test Version Validation
func TestVersionValidation(t *testing.T) {
	tests := []struct {
		name         string
		setupVersion func() *Version
		wantError    bool
		errorSubstr  string
	}{
		{
			name: "Valid version",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				return version
			},
			wantError: false,
		},
		{
			name: "Empty version ID",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.ID = ""
				return version
			},
			wantError:   true,
			errorSubstr: "version ID cannot be empty",
		},
		{
			name: "Empty version string",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.Version = ""
				return version
			},
			wantError:   true,
			errorSubstr: "version cannot be empty",
		},
		{
			name: "Invalid version format",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.Version = "invalid-format"
				return version
			},
			wantError:   true,
			errorSubstr: "invalid version format",
		},
		{
			name: "Invalid version status",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.Status = VersionStatus("invalid")
				return version
			},
			wantError:   true,
			errorSubstr: "invalid version status",
		},
		{
			name: "Invalid version type",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.Type = VersionType("invalid")
				return version
			},
			wantError:   true,
			errorSubstr: "invalid version type",
		},
		{
			name: "Invalid security score - negative",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.SecurityScore = -1
				return version
			},
			wantError:   true,
			errorSubstr: "security score must be between 0 and 100",
		},
		{
			name: "Invalid security score - too high",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.SecurityScore = 101
				return version
			},
			wantError:   true,
			errorSubstr: "security score must be between 0 and 100",
		},
		{
			name: "Invalid quality score - negative",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.QualityScore = -1
				return version
			},
			wantError:   true,
			errorSubstr: "quality score must be between 0 and 100",
		},
		{
			name: "Invalid quality score - too high",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.QualityScore = 101
				return version
			},
			wantError:   true,
			errorSubstr: "quality score must be between 0 and 100",
		},
		{
			name: "Invalid rollout percentage - negative",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.RolloutPercentage = -1
				return version
			},
			wantError:   true,
			errorSubstr: "rollout percentage must be between 0 and 100",
		},
		{
			name: "Invalid rollout percentage - too high",
			setupVersion: func() *Version {
				version, _ := NewVersion("1.0.0", VersionTypeMajor, "build-001")
				version.RolloutPercentage = 101
				return version
			},
			wantError:   true,
			errorSubstr: "rollout percentage must be between 0 and 100",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			version := tt.setupVersion()
			err := version.Validate()

			if tt.wantError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorSubstr)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Test Update Priority Determination
func TestUpdatePriorityDetermination(t *testing.T) {
	tests := []struct {
		name             string
		versionType      VersionType
		expectedPriority UpdatePriority
	}{
		{
			name:             "Hotfix version",
			versionType:      VersionTypeHotfix,
			expectedPriority: UpdatePriorityCritical,
		},
		{
			name:             "Major version",
			versionType:      VersionTypeMajor,
			expectedPriority: UpdatePriorityHigh,
		},
		{
			name:             "Minor version",
			versionType:      VersionTypeMinor,
			expectedPriority: UpdatePriorityMedium,
		},
		{
			name:             "Patch version",
			versionType:      VersionTypePatch,
			expectedPriority: UpdatePriorityLow,
		},
		{
			name:             "Beta version",
			versionType:      VersionTypeBeta,
			expectedPriority: UpdatePriorityLow,
		},
		{
			name:             "Alpha version",
			versionType:      VersionTypeAlpha,
			expectedPriority: UpdatePriorityLow,
		},
		{
			name:             "RC version",
			versionType:      VersionTypeRC,
			expectedPriority: UpdatePriorityLow,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			priority := determineUpdatePriority(tt.versionType)
			assert.Equal(t, tt.expectedPriority, priority)
		})
	}
}

// Test Complex Version Structures
func TestSupportedPlatform(t *testing.T) {
	t.Run("SupportedPlatform initialization", func(t *testing.T) {
		platform := SupportedPlatform{
			OS:             "Linux",
			Architecture:   "x86_64",
			MinimumVersion: "Ubuntu 20.04",
			Tested:         true,
		}

		assert.Equal(t, "Linux", platform.OS)
		assert.Equal(t, "x86_64", platform.Architecture)
		assert.Equal(t, "Ubuntu 20.04", platform.MinimumVersion)
		assert.True(t, platform.Tested)
	})
}

func TestDependency(t *testing.T) {
	t.Run("Dependency initialization", func(t *testing.T) {
		dependency := Dependency{
			Name:        "OpenSSL",
			Version:     "1.1.1",
			Required:    true,
			Description: "Cryptographic library",
			DownloadURL: "https://www.openssl.org/source/",
		}

		assert.Equal(t, "OpenSSL", dependency.Name)
		assert.Equal(t, "1.1.1", dependency.Version)
		assert.True(t, dependency.Required)
		assert.Equal(t, "Cryptographic library", dependency.Description)
		assert.Equal(t, "https://www.openssl.org/source/", dependency.DownloadURL)
	})
}

func TestSecurityVulnerability(t *testing.T) {
	t.Run("SecurityVulnerability initialization", func(t *testing.T) {
		reportedAt := time.Now()
		fixedAt := reportedAt.Add(48 * time.Hour)

		vulnerability := SecurityVulnerability{
			CVE:            "CVE-2024-12345",
			Severity:       "high",
			Description:    "Buffer overflow in authentication module",
			CVSS:           7.5,
			FixedInVersion: "1.0.1",
			ReportedAt:     reportedAt,
			FixedAt:        &fixedAt,
		}

		assert.Equal(t, "CVE-2024-12345", vulnerability.CVE)
		assert.Equal(t, "high", vulnerability.Severity)
		assert.Equal(t, "Buffer overflow in authentication module", vulnerability.Description)
		assert.Equal(t, 7.5, vulnerability.CVSS)
		assert.Equal(t, "1.0.1", vulnerability.FixedInVersion)
		assert.Equal(t, reportedAt, vulnerability.ReportedAt)
		assert.NotNil(t, vulnerability.FixedAt)
		assert.Equal(t, fixedAt, *vulnerability.FixedAt)
	})
}

func TestReleaseNote(t *testing.T) {
	t.Run("ReleaseNote initialization", func(t *testing.T) {
		releaseNote := ReleaseNote{
			Type:        "feature",
			Title:       "New Authentication System",
			Description: "Implemented multi-factor authentication support",
			IssueIDs:    []string{"AUTH-123", "SEC-456"},
			Impact:      "high",
		}

		assert.Equal(t, "feature", releaseNote.Type)
		assert.Equal(t, "New Authentication System", releaseNote.Title)
		assert.Equal(t, "Implemented multi-factor authentication support", releaseNote.Description)
		assert.Contains(t, releaseNote.IssueIDs, "AUTH-123")
		assert.Contains(t, releaseNote.IssueIDs, "SEC-456")
		assert.Equal(t, "high", releaseNote.Impact)
	})
}

func TestCompatibilityInfo(t *testing.T) {
	t.Run("CompatibilityInfo initialization", func(t *testing.T) {
		compatInfo := CompatibilityInfo{
			BackwardCompatible: true,
			ForwardCompatible:  false,
			BreakingChanges:    []string{"API endpoint removed", "Configuration format changed"},
			MigrationRequired:  true,
			MigrationSteps:     []string{"Update config", "Run migration script"},
			CompatibleVersions: []string{"1.0.0", "1.0.1", "1.0.2"},
		}

		assert.True(t, compatInfo.BackwardCompatible)
		assert.False(t, compatInfo.ForwardCompatible)
		assert.Contains(t, compatInfo.BreakingChanges, "API endpoint removed")
		assert.True(t, compatInfo.MigrationRequired)
		assert.Contains(t, compatInfo.MigrationSteps, "Update config")
		assert.Contains(t, compatInfo.CompatibleVersions, "1.0.0")
	})
}

func TestDownloadInfo(t *testing.T) {
	t.Run("DownloadInfo initialization", func(t *testing.T) {
		downloadInfo := DownloadInfo{
			URL:        "https://releases.example.com/v1.0.0/app.tar.gz",
			Size:       52428800, // 50MB
			Checksum:   "sha256:abcdef123456789...",
			Algorithm:  "sha256",
			MimeType:   "application/gzip",
			Compressed: true,
		}

		assert.Equal(t, "https://releases.example.com/v1.0.0/app.tar.gz", downloadInfo.URL)
		assert.Equal(t, int64(52428800), downloadInfo.Size)
		assert.Equal(t, "sha256:abcdef123456789...", downloadInfo.Checksum)
		assert.Equal(t, "sha256", downloadInfo.Algorithm)
		assert.Equal(t, "application/gzip", downloadInfo.MimeType)
		assert.True(t, downloadInfo.Compressed)
	})
}

func TestTestingInfo(t *testing.T) {
	t.Run("TestingInfo initialization", func(t *testing.T) {
		testingInfo := TestingInfo{
			TestSuite:        "comprehensive",
			TestResults:      map[string]string{"unit": "passed", "integration": "passed"},
			CodeCoverage:     95.5,
			PerformanceTests: map[string]string{"load": "passed", "stress": "passed"},
			SecurityTests:    map[string]string{"sast": "passed", "dast": "passed"},
			TestingPeriod:    "2 weeks",
			TestingNotes:     "All tests passed successfully",
		}

		assert.Equal(t, "comprehensive", testingInfo.TestSuite)
		assert.Equal(t, "passed", testingInfo.TestResults["unit"])
		assert.Equal(t, 95.5, testingInfo.CodeCoverage)
		assert.Equal(t, "passed", testingInfo.PerformanceTests["load"])
		assert.Equal(t, "passed", testingInfo.SecurityTests["sast"])
		assert.Equal(t, "2 weeks", testingInfo.TestingPeriod)
		assert.Equal(t, "All tests passed successfully", testingInfo.TestingNotes)
	})
}

// Benchmark tests for performance
func BenchmarkNewVersion(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVersionValidate(b *testing.B) {
	version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		err := version.Validate()
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkAddTag(b *testing.B) {
	version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
	if err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		version.AddTag("test", "value")
	}
}

func BenchmarkHasTag(b *testing.B) {
	version, err := NewVersion("1.0.0", VersionTypeMajor, "build-001")
	if err != nil {
		b.Fatal(err)
	}

	// Add 100 tags
	for i := 0; i < 100; i++ {
		version.AddTag("key", "value")
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = version.HasTag("key", "value")
	}
}
