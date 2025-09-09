#!/bin/bash

# Privycs 2.0 - Build All Binaries Script
# Efficient binary compilation

set -euo pipefail

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
BLUE='\033[0;34m'
NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BIN_DIR="$SCRIPT_DIR/bin"

# Create bin directory
mkdir -p "$BIN_DIR"

echo -e "${BLUE}🔨 Building All Privycs Binaries${NC}"
echo "================================="
echo "Target directory: $BIN_DIR"
echo ""

# Function to build a binary
build_binary() {
    local name="$1"
    local cmd_path="$2"
    local extra_files="${3:-}"
    
    echo -e "${YELLOW}Building $name...${NC}"
    if [ -n "$extra_files" ]; then
        if go build -o "$BIN_DIR/$name" "$cmd_path" $extra_files; then
            echo -e "${GREEN}✅ $name built successfully${NC}"
        else
            echo -e "${RED}❌ Failed to build $name${NC}"
            return 1
        fi
    else
        if go build -o "$BIN_DIR/$name" "$cmd_path"; then
            echo -e "${GREEN}✅ $name built successfully${NC}"
        else
            echo -e "${RED}❌ Failed to build $name${NC}"
            return 1
        fi
    fi
}

# Change to project directory
cd "$SCRIPT_DIR"

# Ensure dependencies are up to date
echo -e "${YELLOW}🔄 Updating dependencies...${NC}"
go mod tidy

# Build all binaries
echo -e "${YELLOW}📦 Building binaries...${NC}"

# Core services
build_binary "agent" "cmd/agent/main.go" "cmd/agent/config.go"
build_binary "latency-monitor" "cmd/latency-monitor/main.go"

# Check if other services exist
for service in api-gateway user-service vpn-service security-service monitoring-service analytics-service; do
    if [ -f "cmd/$service/main.go" ]; then
        build_binary "$service" "cmd/$service/main.go"
    fi
done

echo ""
echo -e "${GREEN}🎉 Build completed successfully!${NC}"
echo ""
echo -e "${BLUE}📋 Built binaries:${NC}"
ls -la "$BIN_DIR/"
echo ""
echo -e "${BLUE}🚀 Ready to start with: ./privycs-start.sh${NC}"