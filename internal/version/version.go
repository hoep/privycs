package version

import (
	"fmt"
	"runtime"
)

var (
	// Version is the semantic version of the application
	// This will be set via ldflags during build: -ldflags "-X github.com/hoep/privycs/internal/version.Version=x.x.x"
	Version = "0.6.12.32"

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

// GetInfo returns the version information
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

// GetVersionString returns a human-readable version string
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

// GetShortVersion returns just the version number
func GetShortVersion() string {
	return Version
}

// PrintVersion prints version information to stdout
func PrintVersion(component string) {
	fmt.Printf("Privycs %s\n", component)
	fmt.Printf("Version:     %s\n", Version)
	fmt.Printf("Build:       %s\n", BuildNumber)
	fmt.Printf("Git Commit:  %s\n", GitCommit)
	fmt.Printf("Build Time:  %s\n", BuildTime)
	fmt.Printf("Go Version:  %s\n", GoVersion)
	fmt.Printf("Platform:    %s/%s\n", runtime.GOOS, runtime.GOARCH)
}
