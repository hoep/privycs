#!/bin/bash

# Privycs 2.0 - Service Shutdown Script
# Stops agent and gateway services only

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

echo -e "${PURPLE}Stopping Privycs 2.0 Services${NC}"
echo -e "${BLUE}======================================${NC}"
echo "Stopping at: $(date)"
echo ""

# Function to gracefully stop a process
stop_process() {
    local process_name="$1"
    local pattern="$2"
    local max_wait="${3:-10}"
    
    echo -e "${CYAN}Step: Stopping $process_name...${NC}"
    
    # Find PIDs matching the pattern
    local pids=$(pgrep -f "$pattern" 2>/dev/null || true)
    
    if [ -z "$pids" ]; then
        echo -e "${YELLOW}No $process_name processes found${NC}"
        return 0
    fi
    
    echo -e "${YELLOW}Found $process_name processes: $pids${NC}"
    
    # Send SIGTERM first (graceful shutdown)
    echo "Sending SIGTERM to $process_name..."
    for pid in $pids; do
        if kill -TERM "$pid" 2>/dev/null; then
            echo "Sent SIGTERM to PID $pid"
        fi
    done
    
    # Wait for graceful shutdown
    local count=0
    while [ $count -lt $max_wait ]; do
        local remaining_pids=$(pgrep -f "$pattern" 2>/dev/null || true)
        if [ -z "$remaining_pids" ]; then
            echo -e "${GREEN}$process_name stopped gracefully${NC}"
            return 0
        fi
        sleep 1
        count=$((count + 1))
        echo -n "."
    done
    echo ""
    
    # Force kill if still running
    local remaining_pids=$(pgrep -f "$pattern" 2>/dev/null || true)
    if [ -n "$remaining_pids" ]; then
        echo -e "${YELLOW}Force killing $process_name (PIDs: $remaining_pids)${NC}"
        for pid in $remaining_pids; do
            if kill -KILL "$pid" 2>/dev/null; then
                echo "Force killed PID $pid"
            fi
        done
        sleep 2
        
        # Final check
        local final_pids=$(pgrep -f "$pattern" 2>/dev/null || true)
        if [ -z "$final_pids" ]; then
            echo -e "${GREEN}$process_name force stopped${NC}"
        else
            echo -e "${RED}Failed to stop $process_name (PIDs: $final_pids)${NC}"
        fi
    fi
}

# Function to stop by PID file
stop_by_pidfile() {
    local service_name="$1"
    local pidfile="$2"
    
    if [ -f "$pidfile" ]; then
        local pid=$(cat "$pidfile" 2>/dev/null || true)
        if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
            echo -e "${CYAN}Stopping $service_name (PID: $pid)${NC}"
            if kill -TERM "$pid" 2>/dev/null; then
                # Wait for graceful shutdown
                local count=0
                while [ $count -lt 10 ] && kill -0 "$pid" 2>/dev/null; do
                    sleep 1
                    count=$((count + 1))
                done
                
                # Force kill if still running
                if kill -0 "$pid" 2>/dev/null; then
                    echo -e "${YELLOW}Force killing $service_name${NC}"
                    kill -KILL "$pid" 2>/dev/null || true
                fi
            fi
        fi
        rm -f "$pidfile"
        echo -e "${GREEN}$service_name stopped${NC}"
    else
        echo -e "${YELLOW}No PID file for $service_name${NC}"
    fi
}

echo -e "${PURPLE}Stopping Core Services${NC}"

# Stop Agent first (WebSocket client) - Allow 10 seconds for graceful shutdown
# WebSocket closes in ~2s, log batcher needs additional ~2s, total ~4-5s needed
stop_process "Agent" "./bin/agent" 10
stop_by_pidfile "Agent" "$PID_DIR/agent.pid"

# Stop Gateway (WebSocket server)
stop_process "Gateway" "./bin/gateway"
stop_by_pidfile "Gateway" "$PID_DIR/gateway.pid"

echo ""
echo -e "${PURPLE}Cleanup${NC}"

# Clean up PID files
echo -e "${CYAN}Cleaning up PID files...${NC}"
if [ -d "$PID_DIR" ]; then
    rm -f "$PID_DIR"/agent.pid 2>/dev/null || true
    rm -f "$PID_DIR"/gateway.pid 2>/dev/null || true
    echo -e "${GREEN}PID files cleaned${NC}"
fi

echo ""
echo -e "${PURPLE}Verification${NC}"

# Final check for agent and gateway processes
echo -e "${CYAN}Checking for remaining processes...${NC}"
remaining_agent=$(pgrep -f "./bin/agent" 2>/dev/null || true)
remaining_gateway=$(pgrep -f "./bin/gateway" 2>/dev/null || true)

if [ -n "$remaining_agent" ] || [ -n "$remaining_gateway" ]; then
    echo -e "${YELLOW}Warning: Some processes may still be running:${NC}"
    [ -n "$remaining_agent" ] && echo "  Agent PIDs: $remaining_agent"
    [ -n "$remaining_gateway" ] && echo "  Gateway PIDs: $remaining_gateway"
else
    echo -e "${GREEN}Agent and Gateway stopped successfully${NC}"
fi

# Check if port 8090 is free (Gateway port)
if netstat -tuln 2>/dev/null | grep -q ":8090 "; then
    echo -e "${YELLOW}Port 8090 is still in use${NC}"
else
    echo -e "${GREEN}Port 8090 is free${NC}"
fi

echo ""
echo -e "${GREEN}Privycs 2.0 Services Stopped${NC}"
echo -e "${CYAN}To restart:${NC} ./privycs-start.sh"
echo ""
echo "Stopped at: $(date)"