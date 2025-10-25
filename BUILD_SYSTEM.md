# Privycs Build Number System

## Overview

Privycs uses an automatic build numbering system that increments with each build of the Gateway and Agent binaries. This provides precise tracking of builds for debugging, deployment, and version management.

## Build Number Tracking

### Build Number Files

Build numbers are stored in plain text files in the repository root:

- `.build-number-gateway` - Gateway build number (current: 164)
- `.build-number-agent` - Agent build number (current: 163)

These files are **version controlled** and should be committed to the repository.

### How It Works

1. **Automatic Increment**: Each time `make gateway` or `make agent` is run, the corresponding build number is automatically incremented.

2. **Binary Embedding**: The build number is embedded into the compiled binary using Go's `-ldflags` during compilation.

3. **Version Display**: The build number is displayed in:
   - Version output (`./bin/gateway --version`)
   - Startup logs
   - API version endpoints
   - Health check responses

## Building Binaries

### Gateway

```bash
make gateway
```

Output:
```
Building gateway (HTTP + WebSocket hub) - Build #164...
```

### Agent

```bash
make agent
```

Output:
```
Building agent (WebSocket-only) - Build #163...
```

### Build All

```bash
make build-all
```

This builds both gateway and agent, incrementing both build numbers.

## Version Information

### Version Output Format

```bash
./bin/gateway --version
```

Output:
```
Privycs Gateway
Version:     0.6.2.1
Build:       164
Git Commit:  e0ab481d48f3d5d74c7f8d057f5856248c55d6ea
Build Time:  2025-10-25T21:22:46Z
Go Version:  go1.25.1
Platform:    linux/amd64
```

### Version Components

- **Version**: Semantic version (0.6.2.1)
- **Build**: Incremental build number (164)
- **Git Commit**: SHA of the current commit
- **Build Time**: UTC timestamp of build
- **Go Version**: Go compiler version
- **Platform**: OS/Architecture

## Implementation Details

### Scripts

#### `scripts/increment-build-number.sh`

Increments the build number for a given component (gateway or agent).

Usage:
```bash
./scripts/increment-build-number.sh gateway  # Returns new build number
./scripts/increment-build-number.sh agent    # Returns new build number
```

#### `scripts/get-build-number.sh`

Retrieves the current build number without incrementing.

Usage:
```bash
./scripts/get-build-number.sh gateway  # Returns current build number
./scripts/get-build-number.sh agent    # Returns current build number
```

### Makefile Integration

The Makefile uses `eval` to capture the incremented build number and passes it to the Go compiler via `-ldflags`:

```makefile
$(eval BUILD_NUMBER := $(shell ./scripts/increment-build-number.sh gateway))
$(eval GIT_COMMIT := $(shell git rev-parse HEAD 2>/dev/null || echo "unknown"))
$(eval BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ))

go build \
    -ldflags "-X github.com/hoep/privycs/internal/version.BuildNumber=$(BUILD_NUMBER) \
              -X github.com/hoep/privycs/internal/version.GitCommit=$(GIT_COMMIT) \
              -X github.com/hoep/privycs/internal/version.BuildTime=$(BUILD_TIME)" \
    -o $(BIN_DIR)/gateway cmd/gateway/*.go
```

### Go Version Package

The version information is centralized in `internal/version/version.go`:

```go
package version

var (
    Version     = "0.6.2.1"  // Semantic version
    BuildNumber = "dev"      // Set via ldflags during build
    GitCommit   = "unknown"  // Set via ldflags during build
    BuildTime   = "unknown"  // Set via ldflags during build
    GoVersion   = runtime.Version()
)

// GetVersionString returns a human-readable version string
func GetVersionString() string {
    return fmt.Sprintf("v%s build %s (commit: %s, built: %s, go: %s)",
        Version,
        BuildNumber,
        GitCommit[:7],
        BuildTime,
        GoVersion,
    )
}
```

## Build Number History

### Starting Points (2025-10-25)

- **Gateway**: Started at build 163, first build created 164
- **Agent**: Started at build 162, first build created 163

### Rationale

Build numbers started at these values to reflect the approximate number of builds that had been created during development prior to implementing the automated system.

## Best Practices

### When to Increment

Build numbers increment automatically on every `make gateway` or `make agent` call. No manual intervention is required.

### Version Control

- **Commit build number files**: Always commit `.build-number-*` files after builds
- **Git commit messages**: Reference build numbers in deployment commits
- **Release tags**: Use format `v0.6.2.1-build-164` for release tags

### Deployment Tracking

When deploying:

1. Note the build number from the binary version output
2. Record in deployment logs
3. Tag the git commit with the build number
4. Include in change logs and release notes

### Debugging

To identify which exact code was deployed:

1. Check build number: `./bin/gateway --version`
2. Note the Git commit SHA
3. Checkout that commit: `git checkout <commit-sha>`
4. Build number in file will match deployed version

## Direct Go Build Behavior

### Using `go build` Without Makefile

If you build directly with `go build` instead of using `make`:

```bash
go build -o bin/gateway cmd/gateway/*.go
./bin/gateway --version
```

Output:
```
Privycs Gateway
Version:     0.6.2.1
Build:       dev          ← Development build indicator
Git Commit:  unknown
Build Time:  unknown
Go Version:  go1.25.1
Platform:    linux/amd64
```

**Why This Happens:**

- The build number, git commit, and build time are set via `-ldflags` in the Makefile
- Direct `go build` commands don't include these flags
- Default values from `internal/version/version.go` are used

**When This Is Acceptable:**

- ✅ Local development and testing
- ✅ Quick iteration and debugging
- ✅ IDE-based builds (GoLand, VS Code)
- ✅ Git pre-commit hooks that run tests

**When You MUST Use Makefile:**

- ❌ Production deployments
- ❌ Release candidates
- ❌ CI/CD pipeline builds
- ❌ Docker image builds
- ❌ Package creation (.deb, .rpm, .snap)

**Best Practice:**

Always use `make gateway` or `make agent` for any build that will be deployed or distributed. The "dev" build indicator makes it easy to identify unofficial builds.

## Troubleshooting

### Build Number Shows "dev"

If build number shows "dev" after using `make`:

1. Check that scripts are executable:
   ```bash
   chmod +x scripts/increment-build-number.sh
   chmod +x scripts/get-build-number.sh
   ```

2. Verify build number files exist:
   ```bash
   ls -la .build-number-*
   ```

3. Check Makefile is using the scripts correctly

4. Verify you're using `make` and not `go build` directly

### Build Number Mismatch

If build number in binary doesn't match file:

1. Clean and rebuild:
   ```bash
   make clean
   make gateway  # or make agent
   ```

2. Verify ldflags are being applied:
   ```bash
   go version -m bin/gateway | grep BuildNumber
   ```

### Manual Build Number Reset

To manually set a build number:

```bash
echo "200" > .build-number-gateway
```

**Warning**: Only do this if absolutely necessary and document why in git commit message.

## Future Enhancements

Potential improvements to the build system:

1. **CI/CD Integration**: Automatically tag commits with build numbers
2. **Build Number API**: Expose build numbers via `/api/v1/version` endpoint
3. **Frontend Integration**: Display build numbers in UI footer
4. **Build Metrics**: Track build frequency and deployment correlation
5. **Release Automation**: Auto-generate release notes with build number ranges

## Related Documentation

- `SPECIFICATION.md` - Architecture and design specifications
- `CLAUDE.md` - Development guidelines and compliance requirements
- `Makefile` - Build system implementation
- `internal/version/version.go` - Version package source code
