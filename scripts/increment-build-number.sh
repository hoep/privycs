#!/bin/bash
# increment-build-number.sh - Increment build number for gateway or agent
# Usage: ./increment-build-number.sh [gateway|agent]

set -e

if [ $# -ne 1 ]; then
    echo "Usage: $0 [gateway|agent]"
    exit 1
fi

COMPONENT="$1"
BUILD_FILE=".build-number-${COMPONENT}"
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BUILD_PATH="${PROJECT_ROOT}/${BUILD_FILE}"

if [ ! -f "$BUILD_PATH" ]; then
    echo "Error: Build number file not found: $BUILD_PATH"
    exit 1
fi

# Read current build number
CURRENT_BUILD=$(cat "$BUILD_PATH")

# Validate it's a number
if ! [[ "$CURRENT_BUILD" =~ ^[0-9]+$ ]]; then
    echo "Error: Invalid build number in $BUILD_PATH: $CURRENT_BUILD"
    exit 1
fi

# Increment build number
NEW_BUILD=$((CURRENT_BUILD + 1))

# Write new build number
echo "$NEW_BUILD" > "$BUILD_PATH"

# Output for Makefile consumption
echo "$NEW_BUILD"
