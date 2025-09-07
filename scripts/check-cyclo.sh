#!/bin/bash

set -e

THRESHOLD=10

# Parse arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        -threshold=*)
            THRESHOLD="${1#*=}"
            shift
            ;;
        *)
            echo "Unknown option $1"
            exit 1
            ;;
    esac
done

echo "Running cyclomatic complexity check with threshold: $THRESHOLD"

# Check if gocyclo is installed
if ! command -v gocyclo >/dev/null 2>&1; then
    echo "Installing gocyclo..."
    go install github.com/fzipp/gocyclo/cmd/gocyclo@latest
fi

# Run cyclomatic complexity check
VIOLATIONS=$(gocyclo -over $THRESHOLD . | grep -v "_test.go" || true)

if [ -n "$VIOLATIONS" ]; then
    echo ""
    echo "❌ Cyclomatic complexity violations found:"
    echo "Functions with complexity > $THRESHOLD:"
    echo ""
    echo "$VIOLATIONS"
    echo ""
    echo "Please refactor these functions to reduce complexity."
    echo "Consider extracting helper methods or breaking down complex logic."
    exit 1
else
    echo "✅ Cyclomatic complexity check passed (threshold: $THRESHOLD)"
fi