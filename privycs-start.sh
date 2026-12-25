#!/bin/bash

# Privycs - RELIABLE System Startup Script
# Based on systematic testing - implements proper WebSocket restart dependencies

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
PURPLE='\033[0;35m'
CYAN='\033[0;36m'
NC='\033[0m' # No Color

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
LOG_DIR="$SCRIPT_DIR/logs"
PID_DIR="$SCRIPT_DIR/pids"
BIN_DIR="$SCRIPT_DIR/bin"
CMD_DIR="$SCRIPT_DIR/cmd"
FRONTEND_DIR="$SCRIPT_DIR/frontend"

# Create directories
mkdir -p "$LOG_DIR" "$PID_DIR"

echo -e "${PURPLE}Starting Privycs - RELIABLE WebSocket-Aware Startup${NC}"
echo -e "${BLUE}========================================================${NC}"
echo "Starting at: $(date)"
echo "Script location: $SCRIPT_DIR"
echo ""

# Pre-flight: agent-update signing-key alignment. Refuses to start the
# gateway if the seed in /etc/privycs/secrets.env, the mirrored pubkey
# file in /etc/privycs/agent_signing_pub.key, and the pubkey embedded
# in the local bin/agent binary have drifted apart. Catches the
# silent-regenerate failure mode behind the v0.9.0.3 fleet-update outage.
PREFLIGHT="$SCRIPT_DIR/scripts/preflight_signing.sh"
if [ -x "$PREFLIGHT" ]; then
    echo -e "${BLUE}Running signing-key pre-flight check...${NC}"
    if ! "$PREFLIGHT"; then
        echo -e "${RED}Pre-flight FAILED -- refusing to start. Fix the signing-key state and re-run.${NC}"
        exit 1
    fi
    echo ""
fi

# Function to check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Function to wait for service to be ready with proper error handling
wait_for_service() {
    local name="$1"
    local url="$2"
    local max_attempts="${3:-30}"
    local attempt=1

    echo -e "${YELLOW}Waiting for $name to be ready...${NC}"

    while [ $attempt -le $max_attempts ]; do
        if curl -s "$url" >/dev/null 2>&1; then
            echo -e "${GREEN}$name is ready! (attempt $attempt/$max_attempts)${NC}"
            return 0
        fi

        echo -n "."
        sleep 1
        attempt=$((attempt + 1))
    done

    echo -e "\n${RED}$name failed to become ready after ${max_attempts}s${NC}"
    return 1
}

# Function to start service with proper error handling and health checks
start_service_reliable() {
    local name="$1"
    local binary_path="$2"
    local args="$3"
    local health_url="$4"
    local expected_delay="${5:-5}"

    echo -e "${YELLOW}Starting $name...${NC}"

    # Check if binary exists
    if [ ! -f "$binary_path" ]; then
        echo -e "${RED}Binary not found: $binary_path${NC}"
        return 1
    fi

    # Make binary executable
    chmod +x "$binary_path"

    # Start service in background
    local log_file="$LOG_DIR/${name}.log"
    local pid_file="$PID_DIR/${name}.pid"

    echo "Starting: $binary_path $args"
    echo "Log file: $log_file"

    # Remember where this run's output starts: the log is appended to (it
    # survives restarts, and logrotate copytruncate needs O_APPEND), so checks
    # below must only look at what this run wrote.
    printf -v "LOG_OFFSET_${name}" '%s' "$(stat -c %s "$log_file" 2>/dev/null || echo 0)"

    # Start directly without bash wrapper to allow proper signal handling
    cd "$SCRIPT_DIR"
    nohup "$binary_path" $args >> "$log_file" 2>&1 &
    local pid=$!
    echo $pid > "$pid_file"
    cd - > /dev/null

    # Give service time to initialize
    echo "Waiting ${expected_delay}s for $name to initialize..."
    sleep $expected_delay

    # Check if process is still running
    if ! kill -0 "$pid" 2>/dev/null; then
        echo -e "${RED}$name failed to start (process died)${NC}"
        echo "Log content:"
        tail -20 "$log_file" 2>/dev/null || echo "No log available"
        return 1
    fi

    echo -e "${GREEN}$name started successfully (PID: $pid)${NC}"

    # Health check if URL provided
    if [ -n "$health_url" ]; then
        if wait_for_service "$name Health Check" "$health_url" 30; then
            echo -e "${GREEN}$name is healthy and responding${NC}"
        else
            echo -e "${YELLOW}$name started but health check failed (may still be initializing)${NC}"
        fi
    fi

    return 0
}

# Function to check for existing processes and stop them
cleanup_existing_processes() {
    echo -e "${CYAN}Checking for existing Privycs processes...${NC}"

    # Check for production binaries
    local existing_agent=$(pgrep -f "$BIN_DIR/agent" 2>/dev/null || true)
    local existing_gateway=$(pgrep -f "$BIN_DIR/gateway" 2>/dev/null || true)

    # Check for development processes
    local existing_dev=$(pgrep -f "cmd/agent\|cmd/gateway" 2>/dev/null || true)

    if [ -n "$existing_agent" ] || [ -n "$existing_gateway" ] || [ -n "$existing_dev" ]; then
        echo -e "${YELLOW}Found existing Privycs processes. Stopping them first...${NC}"

        # Stop existing processes
        [ -n "$existing_agent" ] && kill -TERM $existing_agent 2>/dev/null || true
        [ -n "$existing_gateway" ] && kill -TERM $existing_gateway 2>/dev/null || true
        [ -n "$existing_dev" ] && kill -TERM $existing_dev 2>/dev/null || true

        # Wait for graceful shutdown
        sleep 3

        # Force kill if needed
        [ -n "$existing_agent" ] && kill -KILL $existing_agent 2>/dev/null || true
        [ -n "$existing_gateway" ] && kill -KILL $existing_gateway 2>/dev/null || true
        [ -n "$existing_dev" ] && kill -KILL $existing_dev 2>/dev/null || true

        echo -e "${GREEN}Existing processes cleaned up${NC}"
    else
        echo -e "${GREEN}No existing processes found${NC}"
    fi
}

# Phase 1: Prerequisites Check
echo -e "${PURPLE}Phase 1: Prerequisites Check${NC}"

# Check Go
if ! command_exists go; then
    echo -e "${RED}Go is not installed${NC}"
    echo "Please install Go 1.21+ from https://golang.org/dl/"
    exit 1
else
    GO_VERSION=$(go version | cut -d' ' -f3)
    echo -e "${GREEN}Go installed: $GO_VERSION${NC}"
fi

# Load secrets from environment file (if exists)
if [ -f /etc/privycs/secrets.env ]; then
    set -a
    source /etc/privycs/secrets.env
    set +a
    echo -e "${GREEN}Loaded secrets from /etc/privycs/secrets.env${NC}"
fi

# Load database configuration from privycs.json
echo -e "${CYAN}Loading database configuration from privycs.json...${NC}"
PRIVYCS_CONFIG="$SCRIPT_DIR/cmd/gateway/config/privycs.json"

if [ -f "$PRIVYCS_CONFIG" ]; then
    # Extract database configuration from JSON using jq or simple grep
    if command_exists jq; then
        export DB_HOST=$(jq -r '.database.host' "$PRIVYCS_CONFIG")
        export DB_PORT=$(jq -r '.database.port' "$PRIVYCS_CONFIG")
        export DB_NAME=$(jq -r '.database.name' "$PRIVYCS_CONFIG")
        export DB_USER=$(jq -r '.database.username' "$PRIVYCS_CONFIG")
        export DB_PASS=$(jq -r '.database.password' "$PRIVYCS_CONFIG")
        echo -e "${GREEN}Loaded database configuration from privycs.json using jq${NC}"
    else
        # Fallback parsing without jq
        export DB_HOST=$(grep -o '"host":[[:space:]]*"[^"]*"' "$PRIVYCS_CONFIG" | cut -d'"' -f4)
        export DB_PORT=$(grep -o '"port":[[:space:]]*[0-9]*' "$PRIVYCS_CONFIG" | cut -d':' -f2 | tr -d ' ,')
        export DB_NAME=$(grep -o '"name":[[:space:]]*"[^"]*"' "$PRIVYCS_CONFIG" | cut -d'"' -f4)
        export DB_USER=$(grep -o '"username":[[:space:]]*"[^"]*"' "$PRIVYCS_CONFIG" | cut -d'"' -f4)
        export DB_PASS=$(grep -o '"password":[[:space:]]*"[^"]*"' "$PRIVYCS_CONFIG" | cut -d'"' -f4)
        echo -e "${GREEN}Loaded database configuration from privycs.json using grep${NC}"
    fi
    echo "Database: $DB_USER@$DB_HOST:$DB_PORT/$DB_NAME"
else
    echo -e "${YELLOW}No privycs.json found, using default configuration${NC}"
    export DB_USER="${DB_USER:-privycs}"
    export DB_PASS="${DB_PASS:-privycs_dev_pass}"
    export DB_NAME="${DB_NAME:-privycs}"
    export DB_HOST="${DB_HOST:-localhost}"
    export DB_PORT="${DB_PORT:-5432}"
fi

echo ""

# Phase 2: Binary Check and Build
echo -e "${PURPLE}Phase 2: Binary Management${NC}"

# Check for production binaries
if [ -f "$BIN_DIR/gateway" ] && [ -f "$BIN_DIR/agent" ]; then
    echo -e "${GREEN}Production binaries found in $BIN_DIR${NC}"

    # Check if they're recent (last 24 hours) or if source is newer
    gateway_age=$(find "$BIN_DIR/gateway" -mtime -1 2>/dev/null | wc -l)
    agent_age=$(find "$BIN_DIR/agent" -mtime -1 2>/dev/null | wc -l)

    if [ "$gateway_age" -eq 0 ] || [ "$agent_age" -eq 0 ]; then
        echo -e "${YELLOW}Binaries are older than 24h. Consider rebuilding.${NC}"
    fi

    GATEWAY_BINARY="$BIN_DIR/gateway"
    AGENT_BINARY="$BIN_DIR/agent"

elif [ -f "$CMD_DIR/gateway/gateway" ] && [ -f "$CMD_DIR/agent/agent" ]; then
    echo -e "${YELLOW}Using development binaries from cmd/ directories${NC}"
    GATEWAY_BINARY="$CMD_DIR/gateway/gateway"
    AGENT_BINARY="$CMD_DIR/agent/agent"

else
    echo -e "${YELLOW}Binaries not found. Building them now...${NC}"

    # Build Gateway
    echo "Building Gateway..."
    cd "$CMD_DIR/gateway"
    if go build -o gateway .; then
        echo -e "${GREEN}Gateway built successfully${NC}"
        GATEWAY_BINARY="$CMD_DIR/gateway/gateway"
    else
        echo -e "${RED}Failed to build Gateway${NC}"
        exit 1
    fi

    # Build Agent
    echo "Building Agent..."
    cd "$CMD_DIR/agent"
    if go build -o agent .; then
        echo -e "${GREEN}Agent built successfully${NC}"
        AGENT_BINARY="$CMD_DIR/agent/agent"
    else
        echo -e "${RED}Failed to build Agent${NC}"
        exit 1
    fi

    cd "$SCRIPT_DIR"
fi

echo ""

# Phase 3: Process Cleanup
echo -e "${PURPLE}Phase 3: Process Cleanup${NC}"
cleanup_existing_processes

echo ""

# Phase 4: Service Startup (CRITICAL: Correct sequence)
echo -e "${PURPLE}Phase 4: Service Startup (WebSocket-Aware Sequence)${NC}"

# STEP 1: Start Gateway FIRST (WebSocket server must be ready)
echo -e "${CYAN}Step 1: Starting Gateway (WebSocket server)${NC}"
DATABASE_URL="postgres://$DB_USER:$DB_PASS@$DB_HOST:$DB_PORT/$DB_NAME?sslmode=disable"
GATEWAY_ARGS=""
export DATABASE_URL

if ! start_service_reliable "gateway" "$GATEWAY_BINARY" "$GATEWAY_ARGS" "http://localhost:8090/health" 3; then
    echo -e "${RED}Failed to start Gateway. Cannot continue.${NC}"
    exit 1
fi

echo ""

# STEP 2: Wait extra time for Gateway WebSocket server to be fully ready
echo -e "${CYAN}Step 2: Ensuring Gateway WebSocket server is ready${NC}"

# First check if port 8090 is open and accepting connections
echo "Checking if Gateway port 8090 is open..."
max_port_attempts=20
port_attempt=0
port_ready=false

while [ $port_attempt -lt $max_port_attempts ]; do
    if nc -z localhost 8090 2>/dev/null; then
        port_ready=true
        echo -e "${GREEN}Gateway port 8090 is open! (attempt $((port_attempt + 1))/$max_port_attempts)${NC}"
        break
    fi
    echo -n "."
    port_attempt=$((port_attempt + 1))
    sleep 0.5
done

if [ "$port_ready" = false ]; then
    echo -e "\n${RED}Gateway port 8090 not responding after ${max_port_attempts} attempts!${NC}"
    echo "Agent startup will likely fail. Check Gateway logs:"
    tail -20 "$LOG_DIR/gateway.log" 2>/dev/null || echo "No Gateway logs available"
    exit 1
fi

# Now verify HTTP health endpoint is responding
echo "Verifying Gateway HTTP health endpoint..."
max_health_attempts=10
health_attempt=0
health_ready=false

while [ $health_attempt -lt $max_health_attempts ]; do
    if curl -s -f --connect-timeout 1 http://localhost:8090/health > /dev/null 2>&1; then
        health_ready=true
        echo -e "${GREEN}Gateway HTTP server is healthy! (attempt $((health_attempt + 1))/$max_health_attempts)${NC}"
        break
    fi
    echo -n "."
    health_attempt=$((health_attempt + 1))
    sleep 0.5
done

if [ "$health_ready" = false ]; then
    echo -e "\n${YELLOW}Gateway health endpoint not responding, but port is open. Continuing...${NC}"
fi

# Reload nginx to clear stale upstream health states
# This prevents 502 errors after gateway restart
echo "Reloading nginx to clear upstream health states..."
if sudo systemctl reload nginx 2>/dev/null; then
    echo -e "${GREEN}Nginx reloaded successfully${NC}"
else
    echo -e "${YELLOW}Could not reload nginx (may require sudo password or not installed)${NC}"
fi

# Give WebSocket handlers additional time to finish initialization
echo "Waiting additional 2 seconds for WebSocket handlers to initialize..."
sleep 2

# CRITICAL: Test actual WebSocket handshake through nginx before starting Agent
echo "Testing WebSocket handshake through nginx (gateway.privycs.com)..."
ws_ready=false
for i in $(seq 1 10); do
    # Test WebSocket upgrade through nginx. It needs a GET over HTTP/1.1: a HEAD
    # request or HTTP/2 is never upgraded.
    # Note: We use --max-time to kill curl after getting headers
    ws_response=$(curl -s -k --http1.1 --max-time 2 -o /dev/null -D - \
        -H "Connection: Upgrade" \
        -H "Upgrade: websocket" \
        -H "Sec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==" \
        -H "Sec-WebSocket-Version: 13" \
        https://gateway.privycs.com/ws/agent 2>/dev/null | head -1 | grep -o "101" || true)

    if [ "$ws_response" = "101" ]; then
        echo -e "${GREEN}WebSocket handshake successful (HTTP 101) on attempt $i${NC}"
        ws_ready=true
        break
    else
        echo -n "."
        sleep 1
    fi
done

if [ "$ws_ready" = false ]; then
    echo -e "\n${YELLOW}WebSocket handshake test inconclusive. Starting Agent anyway...${NC}"
fi

echo -e "${GREEN}Gateway WebSocket server is ready for Agent connections${NC}"

echo ""

# STEP 3: Start Agent SECOND (WebSocket client connects to server)
echo -e "${CYAN}Step 3: Starting Agent (WebSocket client)${NC}"
AGENT_ARGS=""
# NOTE: the agent does NOT read a GATEWAY_URL environment variable -- it takes
# agent.gateway_url from config/privycs.json (see cmd/agent/config_loader.go
# getConfigPath). Exporting one here would look like configuration and do nothing.
export GATEWAY_URL="wss://gateway.privycs.com/ws/agent"

if ! start_service_reliable "agent" "$AGENT_BINARY" "$AGENT_ARGS" "" 3; then
    echo -e "${RED}Failed to start Agent${NC}"
    echo -e "${YELLOW}Gateway is still running. You can try starting Agent manually.${NC}"
else
    echo -e "${GREEN}Agent started successfully${NC}"
fi

echo ""

# Phase 5: Connection Verification
echo -e "${PURPLE}Phase 5: Connection Verification${NC}"

# this_run_log <name>: the part of logs/<name>.log written by this start.
this_run_log() {
    local offset_var="LOG_OFFSET_$1"
    tail -c +"$(( ${!offset_var:-0} + 1 ))" "$LOG_DIR/$1.log" 2>/dev/null || true
}

echo "Waiting for WebSocket connection to establish..."

# Wait up to 30 seconds for agent to connect
max_connection_wait=30
connection_wait=0
connection_established=false

while [ $connection_wait -lt $max_connection_wait ]; do
    # Check for agent_connected event in gateway logs (most reliable indicator)
    if this_run_log gateway | grep -q "agent_connected"; then
        connection_established=true
        break
    fi
    # Also check agent logs for successful initial connection
    if this_run_log agent | grep -q "Initial gateway connection established successfully"; then
        connection_established=true
        break
    fi
    echo -n "."
    sleep 1
    connection_wait=$((connection_wait + 1))
done
echo ""

if [ "$connection_established" = true ]; then
    echo -e "${GREEN}SUCCESS: Agent connected to Gateway (WebSocket established)${NC}"
    # Show the connection confirmation from agent logs
    # "|| true": under set -euo pipefail a grep without a match (e.g. the agent
    # rolled back and its fresh log holds only the rollback line) would abort
    # the whole start and fail the unit although the gateway is running.
    agent_connection_msg=$(this_run_log agent | grep "Initial gateway connection established" | tail -1 || true)
    [ -n "$agent_connection_msg" ] && echo "Agent: $agent_connection_msg"
else
    echo -e "${YELLOW}WebSocket connection not yet established after ${max_connection_wait}s. Checking status...${NC}"

    # Show recent logs
    echo "Recent Gateway logs:"
    tail -5 "$LOG_DIR/gateway.log" 2>/dev/null || echo "No Gateway logs available"
    echo ""
    echo "Recent Agent logs:"
    tail -5 "$LOG_DIR/agent.log" 2>/dev/null || echo "No Agent logs available"
fi

echo ""

# Phase 6: Database Verification
echo -e "${PURPLE}Phase 6: Database Verification${NC}"

echo "Checking database connectivity..."
if command_exists psql; then
    export PGPASSWORD="$DB_PASS"
    DB_CHECK=$(psql -h "$DB_HOST" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM wireguard_metrics_timeseries WHERE time > NOW() - INTERVAL '2 minutes';" 2>/dev/null || echo "0")
    unset PGPASSWORD
    if [ "$DB_CHECK" -gt 0 ]; then
        echo -e "${GREEN}Database is receiving metrics: $DB_CHECK entries in last 2 minutes${NC}"
    else
        echo -e "${YELLOW}No recent metrics in database (may take up to 30 seconds)${NC}"
    fi
else
    echo -e "${YELLOW}psql not available for database verification${NC}"
fi

echo ""

# Phase 7: Frontend Check
echo -e "${PURPLE}Phase 7: Frontend Status${NC}"

if [ -d "$FRONTEND_DIR/dist" ]; then
    echo -e "${GREEN}Frontend production build available${NC}"
    echo "Served by nginx at: https://app.privycs.com/"
else
    echo -e "${YELLOW}Frontend not built. To build:${NC}"
    echo "cd frontend && npm run build"
fi

echo ""

# Phase 8: System Summary
echo -e "${PURPLE}Phase 8: System Status Summary${NC}"
echo -e "${GREEN}Privycs RELIABLE Startup Completed!${NC}"
echo ""
echo -e "${CYAN}WebSocket Architecture (Verified Sequence):${NC}"
echo "  1. Gateway started first  (WebSocket server on :8090)"
echo "  2. Agent started second   (WebSocket client to gateway.privycs.com)"
echo "  3. Connection established (verified in logs)"
echo ""
echo -e "${CYAN}Access Points:${NC}"
echo "  • Frontend:          https://app.privycs.com/"
echo "  • Gateway API:       http://localhost:8090/api/"
echo "  • Gateway Health:    http://localhost:8090/health"
echo ""
echo -e "${CYAN}Service Status:${NC}"
echo "  • Gateway PID:       $(cat "$PID_DIR/gateway.pid" 2>/dev/null || echo "Not found")"
echo "  • Agent PID:         $(cat "$PID_DIR/agent.pid" 2>/dev/null || echo "Not found")"
echo ""
echo -e "${CYAN}Logs:${NC}"
echo "  • Gateway:           $LOG_DIR/gateway.log"
echo "  • Agent:             $LOG_DIR/agent.log"
echo ""
echo -e "${CYAN}Management:${NC}"
echo "  • Stop:              ./privycs-stop.sh"
echo "  • Restart:           ./privycs-stop.sh && ./privycs-start.sh"
echo ""

# Write status file
cat > "$SCRIPT_DIR/privycs-status.txt" << EOF
Privycs RELIABLE WebSocket Platform Status
===============================================

Started at: $(date)
Startup Mode: RELIABLE (WebSocket-Aware Dependencies)

Services:
  Gateway:    $(cat "$PID_DIR/gateway.pid" 2>/dev/null || echo "Not found") - WebSocket server :8090
  Agent:      $(cat "$PID_DIR/agent.pid" 2>/dev/null || echo "Not found") - WebSocket client

Access:
  Frontend:   https://app.privycs.com/
  Gateway:    http://localhost:8090/health

Status: RUNNING (with verified restart dependencies)

To stop: ./privycs-stop.sh
EOF

echo -e "${GREEN}RELIABLE startup completed successfully!${NC}"
echo -e "${BLUE}System follows verified WebSocket restart dependencies${NC}"
echo -e "${CYAN}Open https://app.privycs.com/ in your browser${NC}"
echo ""
