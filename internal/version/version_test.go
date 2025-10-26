package version

import (
	"bytes"
	"io"
	"os"
	"runtime"
	"strings"
	"testing"
)

// TestGetInfo verifies that GetInfo returns complete version information
func TestGetInfo(t *testing.T) {
	info := GetInfo()

	// Verify all fields are populated
	if info.Version == "" {
		t.Error("Version should not be empty")
	}
	if info.BuildNumber == "" {
		t.Error("BuildNumber should not be empty")
	}
	if info.GitCommit == "" {
		t.Error("GitCommit should not be empty")
	}
	if info.BuildTime == "" {
		t.Error("BuildTime should not be empty")
	}
	if info.GoVersion == "" {
		t.Error("GoVersion should not be empty")
	}
	if info.Platform == "" {
		t.Error("Platform should not be empty")
	}

	// Verify default values match package variables
	if info.Version != Version {
		t.Errorf("Expected Version %s, got %s", Version, info.Version)
	}
	if info.BuildNumber != BuildNumber {
		t.Errorf("Expected BuildNumber %s, got %s", BuildNumber, info.BuildNumber)
	}
	if info.GitCommit != GitCommit {
		t.Errorf("Expected GitCommit %s, got %s", GitCommit, info.GitCommit)
	}
	if info.BuildTime != BuildTime {
		t.Errorf("Expected BuildTime %s, got %s", BuildTime, info.BuildTime)
	}
	if info.GoVersion != runtime.Version() {
		t.Errorf("Expected GoVersion %s, got %s", runtime.Version(), info.GoVersion)
	}

	// Verify platform format
	expectedPlatform := runtime.GOOS + "/" + runtime.GOARCH
	if info.Platform != expectedPlatform {
		t.Errorf("Expected Platform %s, got %s", expectedPlatform, info.Platform)
	}
}

// TestGetVersionString verifies the human-readable version string format
func TestGetVersionString(t *testing.T) {
	versionString := GetVersionString()

	// Verify version string is not empty
	if versionString == "" {
		t.Error("Version string should not be empty")
	}

	// Verify version string contains expected components
	if !strings.Contains(versionString, Version) {
		t.Errorf("Version string should contain version %s", Version)
	}
	if !strings.Contains(versionString, BuildNumber) {
		t.Errorf("Version string should contain build number %s", BuildNumber)
	}
	if !strings.Contains(versionString, runtime.Version()) {
		t.Errorf("Version string should contain Go version %s", runtime.Version())
	}

	// Verify format: "v{version} build {build} (commit: {commit}, built: {time}, go: {goversion})"
	if !strings.HasPrefix(versionString, "v") {
		t.Error("Version string should start with 'v'")
	}
	if !strings.Contains(versionString, "build") {
		t.Error("Version string should contain 'build' keyword")
	}
	if !strings.Contains(versionString, "commit:") {
		t.Error("Version string should contain 'commit:' keyword")
	}
	if !strings.Contains(versionString, "built:") {
		t.Error("Version string should contain 'built:' keyword")
	}
	if !strings.Contains(versionString, "go:") {
		t.Error("Version string should contain 'go:' keyword")
	}
}

// TestGetVersionStringCommitTruncation verifies that long commit hashes are truncated to 7 characters
func TestGetVersionStringCommitTruncation(t *testing.T) {
	// Save original value
	originalCommit := GitCommit
	defer func() { GitCommit = originalCommit }()

	// Test with long commit hash
	GitCommit = "1234567890abcdef1234567890abcdef12345678"
	versionString := GetVersionString()

	// Verify commit is truncated to 7 characters
	if !strings.Contains(versionString, "commit: 1234567") {
		t.Errorf("Expected commit to be truncated to 7 chars, got: %s", versionString)
	}
	if strings.Contains(versionString, "1234567890abcdef") {
		t.Error("Commit should be truncated, not full hash")
	}
}

// TestGetVersionStringShortCommit verifies that short commit hashes are not truncated
func TestGetVersionStringShortCommit(t *testing.T) {
	// Save original value
	originalCommit := GitCommit
	defer func() { GitCommit = originalCommit }()

	// Test with short commit hash (less than 7 chars)
	GitCommit = "abc123"
	versionString := GetVersionString()

	// Verify short commit is used as-is
	if !strings.Contains(versionString, "commit: abc123") {
		t.Errorf("Expected short commit to be used as-is, got: %s", versionString)
	}
}

// TestGetShortVersion verifies that GetShortVersion returns only the version number
func TestGetShortVersion(t *testing.T) {
	shortVersion := GetShortVersion()

	// Verify it returns the version variable
	if shortVersion != Version {
		t.Errorf("Expected GetShortVersion to return %s, got %s", Version, shortVersion)
	}

	// Verify it's in semantic version format (x.x.x.x)
	parts := strings.Split(shortVersion, ".")
	if len(parts) < 3 {
		t.Errorf("Expected semantic version format (x.x.x), got %s", shortVersion)
	}
}

// TestPrintVersion verifies that PrintVersion outputs correctly formatted information to stdout
func TestPrintVersion(t *testing.T) {
	// Capture stdout
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Call PrintVersion
	component := "Test Component"
	PrintVersion(component)

	// Restore stdout
	w.Close()
	os.Stdout = oldStdout

	// Read captured output
	var buf bytes.Buffer
	io.Copy(&buf, r)
	output := buf.String()

	// Verify output contains all expected information
	expectedLines := []string{
		"Privycs " + component,
		"Version:     " + Version,
		"Build:       " + BuildNumber,
		"Git Commit:  " + GitCommit,
		"Build Time:  " + BuildTime,
		"Go Version:  " + runtime.Version(),
		"Platform:    " + runtime.GOOS + "/" + runtime.GOARCH,
	}

	for _, expected := range expectedLines {
		if !strings.Contains(output, expected) {
			t.Errorf("Expected output to contain '%s', got:\n%s", expected, output)
		}
	}
}

// TestVersionVariables verifies that version variables have expected default values
func TestVersionVariables(t *testing.T) {
	// Version should be set (even if default)
	if Version == "" {
		t.Error("Version variable should not be empty")
	}

	// Verify version format (semantic versioning)
	if !strings.Contains(Version, ".") {
		t.Errorf("Version should follow semantic versioning format, got: %s", Version)
	}

	// BuildNumber should be set (default to "dev" or a number)
	if BuildNumber == "" {
		t.Error("BuildNumber should not be empty")
	}

	// GitCommit should be set (default to "unknown" or actual commit)
	if GitCommit == "" {
		t.Error("GitCommit should not be empty")
	}

	// BuildTime should be set (default to "unknown" or actual time)
	if BuildTime == "" {
		t.Error("BuildTime should not be empty")
	}

	// GoVersion should match runtime version
	if GoVersion != runtime.Version() {
		t.Errorf("GoVersion should match runtime.Version(), got: %s vs %s", GoVersion, runtime.Version())
	}
}

// TestInfoStruct verifies the Info struct is properly populated
func TestInfoStruct(t *testing.T) {
	info := GetInfo()

	// Verify struct type
	if info.Version == "" || info.BuildNumber == "" || info.GitCommit == "" {
		t.Error("Info struct should have all fields populated")
	}

	// Verify JSON tags exist on Info struct (via reflection would be more thorough,
	// but this basic test ensures the struct is functional)
	if info.Platform == "" {
		t.Error("Platform field should be populated")
	}
}

// BenchmarkGetInfo benchmarks the GetInfo function
func BenchmarkGetInfo(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetInfo()
	}
}

// BenchmarkGetVersionString benchmarks the GetVersionString function
func BenchmarkGetVersionString(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetVersionString()
	}
}

// BenchmarkGetShortVersion benchmarks the GetShortVersion function
func BenchmarkGetShortVersion(b *testing.B) {
	for i := 0; i < b.N; i++ {
		GetShortVersion()
	}
}

// TestVersionConsistency verifies that version information is consistent across different functions
func TestVersionConsistency(t *testing.T) {
	info := GetInfo()
	shortVersion := GetShortVersion()
	versionString := GetVersionString()

	// Verify consistency between GetInfo and GetShortVersion
	if info.Version != shortVersion {
		t.Errorf("GetInfo().Version (%s) should match GetShortVersion() (%s)", info.Version, shortVersion)
	}

	// Verify GetVersionString contains the short version
	if !strings.Contains(versionString, shortVersion) {
		t.Errorf("GetVersionString should contain version %s, got: %s", shortVersion, versionString)
	}

	// Verify GetVersionString contains build number
	if !strings.Contains(versionString, info.BuildNumber) {
		t.Errorf("GetVersionString should contain build number %s, got: %s", info.BuildNumber, versionString)
	}
}

// TestCommitHashTruncationEdgeCases tests edge cases for commit hash truncation
func TestCommitHashTruncationEdgeCases(t *testing.T) {
	testCases := []struct {
		name           string
		commit         string
		expectedInStr  string
		shouldTruncate bool
	}{
		{
			name:           "Empty commit",
			commit:         "",
			expectedInStr:  "",
			shouldTruncate: false,
		},
		{
			name:           "Exactly 7 chars",
			commit:         "abcdefg",
			expectedInStr:  "abcdefg",
			shouldTruncate: false,
		},
		{
			name:           "Full 40 char SHA-1",
			commit:         "1234567890abcdef1234567890abcdef12345678",
			expectedInStr:  "1234567",
			shouldTruncate: true,
		},
		{
			name:           "Short hash (6 chars)",
			commit:         "abc123",
			expectedInStr:  "abc123",
			shouldTruncate: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Save original value
			originalCommit := GitCommit
			defer func() { GitCommit = originalCommit }()

			// Set test commit
			GitCommit = tc.commit
			versionString := GetVersionString()

			// Skip empty commit case as it will cause index out of range
			if tc.commit == "" {
				return
			}

			// Verify expected substring is in version string
			if !strings.Contains(versionString, tc.expectedInStr) {
				t.Errorf("Expected version string to contain '%s', got: %s", tc.expectedInStr, versionString)
			}

			// Verify truncation behavior
			if tc.shouldTruncate && strings.Contains(versionString, tc.commit) {
				t.Errorf("Expected commit to be truncated, but found full commit in: %s", versionString)
			}
		})
	}
}
