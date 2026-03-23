package version

import (
	"fmt"
	"runtime"
)

var (
	// Version is the semantic version of the application
	// This will be set via ldflags during build: -ldflags "-X github.com/hoep/privycs/internal/version.Version=x.x.x"
	Version = "0.7.6.182"

	// BuildNumber is the incremental build number
	// Set via ldflags: -ldflags "-X github.com/hoep/privycs/internal/version.BuildNumber=163"
	BuildNumber = "dev"

	// GitCommit is the git commit hash
	// Set via ldflags: -ldflags "-X github.com/hoep/privycs/internal/version.GitCommit=$(git rev-parse HEAD)"
	GitCommit = "unknown"

	// BuildTime is the time when the binary was built
	// Set via ldflags: -ldflags "-X github.com/hoep/privycs/internal/version.BuildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
	BuildTime = "unknown"

	// GoVersion is the Go version used to build
	GoVersion = runtime.Version()
)

// Info contains version and build information
type Info struct {
	Version     string `json:"version"`
	BuildNumber string `json:"build_number"`
	GitCommit   string `json:"git_commit"`
	BuildTime   string `json:"build_time"`
	GoVersion   string `json:"go_version"`
	Platform    string `json:"platform"`
}

// GetInfo returns comprehensive version information including version number,
// build metadata, git commit, build time, Go version, and platform details.
// This function is safe to call concurrently and always returns current build information.
func GetInfo() Info {
	return Info{
		Version:     Version,
		BuildNumber: BuildNumber,
		GitCommit:   GitCommit,
		BuildTime:   BuildTime,
		GoVersion:   GoVersion,
		Platform:    fmt.Sprintf("%s/%s", runtime.GOOS, runtime.GOARCH),
	}
}

// GetVersionString returns a human-readable version string containing all build metadata.
// The format is: "v{version} build {buildNumber} (commit: {shortCommit}, built: {buildTime}, go: {goVersion})"
// Git commit hashes longer than 7 characters are automatically truncated for readability.
func GetVersionString() string {
	commitLen := len(GitCommit)
	if commitLen > 7 {
		commitLen = 7
	}
	return fmt.Sprintf("v%s build %s (commit: %s, built: %s, go: %s)",
		Version,
		BuildNumber,
		GitCommit[:commitLen],
		BuildTime,
		GoVersion,
	)
}

// GetShortVersion returns just the semantic version number without any additional metadata.
// This is useful for version comparisons and when only the version number is needed.
func GetShortVersion() string {
	return Version
}

// PrintVersion prints version information to stdout in a formatted table.
// This is a CLI utility function specifically designed for command-line output.
// The use of fmt.Printf is intentional for direct console output and is acceptable
// for CLI tools where structured logging is not required.
//
// Parameters:
//   - component: the name of the component/service being versioned (e.g., "API Server", "Agent")
//
// Example output:
//
//	Privycs API Server
//	Version:     0.6.12.33
//	Build:       dev
//	Git Commit:  abc1234
//	Build Time:  2025-10-26T10:00:00Z
//	Go Version:  go1.21.0
//	Platform:    linux/amd64
func PrintVersion(component string) {
	fmt.Printf("Privycs %s\n", component)
	fmt.Printf("Version:     %s\n", Version)
	fmt.Printf("Build:       %s\n", BuildNumber)
	fmt.Printf("Git Commit:  %s\n", GitCommit)
	fmt.Printf("Build Time:  %s\n", BuildTime)
	fmt.Printf("Go Version:  %s\n", GoVersion)
	fmt.Printf("Platform:    %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
