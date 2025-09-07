#!/bin/bash

set -e

THRESHOLD=80
SKIP_INTEGRATION=false

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -threshold=*)
            THRESHOLD="${1#*=}"
            shift
            ;;
        -skip-integration)
            SKIP_INTEGRATION=true
            shift
            ;;
        *)
            echo "Unknown option $1"
            exit 1
            ;;
    esac
done

echo "Running coverage check with threshold: ${THRESHOLD}%"

# Create temp directory for coverage
TEMP_DIR=$(mktemp -d)
trap "rm -rf $TEMP_DIR" EXIT

COVERAGE_FILE="$TEMP_DIR/coverage.out"
COVERAGE_HTML="$TEMP_DIR/coverage.html"

# Build test tags
TEST_TAGS=""
if [ "$SKIP_INTEGRATION" = true ]; then
    TEST_TAGS="-tags=unit"
    echo "Skipping integration tests (unit tests only)"
fi

# Check if required system tools are available
check_system_deps() {
    local missing_tools=()
    
    if ! command -v iptables >/dev/null 2>&1; then
        missing_tools+=("iptables")
    fi
    
    if ! command -v wg >/dev/null 2>&1; then
        missing_tools+=("wireguard-tools")
    fi
    
    if [ ${#missing_tools[@]} -gt 0 ]; then
        echo "Warning: Missing system dependencies: ${missing_tools[*]}"
        echo "Some integration tests may be skipped"
        export SKIP_SYSTEM_TESTS=1
    fi
}

check_system_deps

# Run tests with coverage
echo "Running go test with coverage..."
if ! go test $TEST_TAGS -coverprofile="$COVERAGE_FILE" -covermode=atomic ./...; then
    echo "❌ Tests failed"
    exit 1
fi

# Check if coverage file was generated
if [ ! -f "$COVERAGE_FILE" ]; then
    echo "❌ Coverage file not generated"
    exit 1
fi

# Calculate coverage percentage
COVERAGE=$(go tool cover -func="$COVERAGE_FILE" | grep total | awk '{print $3}' | sed 's/%//')

if [ -z "$COVERAGE" ]; then
    echo "❌ Unable to calculate coverage"
    exit 1
fi

# Convert to integer for comparison
COVERAGE_INT=$(echo "$COVERAGE" | cut -d. -f1)

echo "Current coverage: ${COVERAGE}%"
echo "Required threshold: ${THRESHOLD}%"

if [ "$COVERAGE_INT" -lt "$THRESHOLD" ]; then
    echo ""
    echo "❌ Coverage check failed!"
    echo "Current: ${COVERAGE}%, Required: ${THRESHOLD}%"
    echo ""
    
    # Generate HTML report for debugging
    go tool cover -html="$COVERAGE_FILE" -o "$COVERAGE_HTML"
    echo "Coverage report generated: $COVERAGE_HTML"
    echo ""
    
    # Show uncovered areas
    echo "=== Uncovered Functions ==="
    go tool cover -func="$COVERAGE_FILE" | grep -E '0\.0%|[0-4][0-9]\.[0-9]%' | head -10
    echo ""
    
    exit 1
else
    echo "✅ Coverage check passed: ${COVERAGE}%"
fi

# Clean up
rm -f "$COVERAGE_FILE"
echo "Coverage check completed successfully"