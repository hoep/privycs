#!/bin/bash
# get-build-number.sh - Get current build number for gateway or agent
# Usage: ./get-build-number.sh [gateway|agent]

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
    echo "1"
    exit 0
fi

cat "$BUILD_PATH"
