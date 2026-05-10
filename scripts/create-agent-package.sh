#!/bin/bash

# Privycs Agent Deployment Package Creator
# Creates ready-to-deploy agent packages for remote servers
#
# Optional flags (anywhere on the command line):
#   --with-amneziawg   Bundle scripts/install_amneziawg.sh into the package
#                      and have install-agent.sh run it after the agent
#                      service is set up. Required for AWG-capable agents.

set -e

WITH_AMNEZIAWG=false
POSITIONAL=()
for arg in "$@"; do
    case "$arg" in
        --with-amneziawg) WITH_AMNEZIAWG=true ;;
        --help|-h)
            echo "Usage: $0 [--with-amneziawg] <agent-id> [gateway-host]"
            echo "Example: $0 server-02 10.100.10.150"
            echo "Example: $0 --with-amneziawg server-02 10.100.10.150"
            exit 0
            ;;
        *) POSITIONAL+=("$arg") ;;
    esac
done

AGENT_ID="${POSITIONAL[0]:-}"
GATEWAY_HOST="${POSITIONAL[1]:-localhost}"
OUTPUT_DIR="./dist/agents"

if [[ -z "$AGENT_ID" ]]; then
    echo "Usage: $0 [--with-amneziawg] <agent-id> [gateway-host]"
    echo "Example: $0 server-02 10.100.10.150"
    exit 1
fi

mkdir -p "$OUTPUT_DIR"

PACKAGE_DIR="$OUTPUT_DIR/privycs-agent-$AGENT_ID"
rm -rf "$PACKAGE_DIR"
mkdir -p "$PACKAGE_DIR"

echo "Creating deployment package for Agent: $AGENT_ID"
echo "Target Gateway: $GATEWAY_HOST"

# 1. BUILD AGENT BINARY
echo "Building agent binary..."
cd cmd/agent
go build -o "../../$PACKAGE_DIR/privycs-agent" .
cd ../..
echo "Agent binary built"

# 2. COPY ROOT CA CERTIFICATE (for Gateway trust)
if [[ -f "./ssl/ca/privycs-root-ca.crt" ]]; then
    cp "./ssl/ca/privycs-root-ca.crt" "$PACKAGE_DIR/"
    echo "Root CA certificate included"
else
    echo "Root CA not found, using self-signed fallback"
    cp "./ssl/privycs.crt" "$PACKAGE_DIR/gateway-trust.crt"
fi

# 3. CREATE AGENT-SPECIFIC CONFIGURATION
cat > "$PACKAGE_DIR/agent-config.json" <<EOF
{
  "environment": "production",
  "agent": {
    "server_id": "$AGENT_ID",
    "location": "$AGENT_ID-location",
    "api_port": 8080,
    "metrics_port": 8081,
    "monitoring_enabled": true,
    "wireguard_monitor_interval": "10s",
    "metrics_collection_interval": "5s"
  },
  "gateway": {
    "host": "$GATEWAY_HOST",
    "port": 443,
    "websocket_url": "wss://$GATEWAY_HOST:443/ws/metrics",
    "tls_enabled": true,
    "tls_skip_verify": false,
    "ca_cert_file": "./privycs-root-ca.crt"
  },
  "database": {
    "disabled": true,
    "note": "Remote agents do not connect to database directly"
  },
  "logging": {
    "level": "info",
    "format": "json",
    "enable_debug": false
  }
}
EOF
echo "Agent configuration created"

# 4. CREATE INSTALLATION SCRIPT
cat > "$PACKAGE_DIR/install-agent.sh" <<'EOF'
#!/bin/bash

# Privycs Agent Installation Script
set -e

INSTALL_DIR="/opt/privycs"
SERVICE_DIR="/etc/systemd/system"
USER="privycs"

echo "Installing Privycs Agent..."

# Create user and directories
sudo useradd -r -d "$INSTALL_DIR" -s /bin/false "$USER" 2>/dev/null || true
sudo mkdir -p "$INSTALL_DIR"
sudo chown "$USER:$USER" "$INSTALL_DIR"

# Copy files
sudo cp ./privycs-agent "$INSTALL_DIR/"
sudo cp ./agent-config.json "$INSTALL_DIR/"
sudo cp ./privycs-root-ca.crt "$INSTALL_DIR/" 2>/dev/null || sudo cp ./gateway-trust.crt "$INSTALL_DIR/privycs-root-ca.crt"
sudo chown "$USER:$USER" "$INSTALL_DIR"/*
sudo chmod +x "$INSTALL_DIR/privycs-agent"

# Optional: install AmneziaWG kernel module + tools.
# Only runs if install_amneziawg.sh is present in the package directory
# (build-time flag --with-amneziawg in create-agent-package.sh). Failures
# here are non-fatal — the agent will still start without AWG support.
if [ -x ./install_amneziawg.sh ]; then
    echo "AmneziaWG installer detected — installing kernel module + tools..."
    if sudo ./install_amneziawg.sh; then
        echo "AmneziaWG ready."
    else
        echo "AmneziaWG install failed (non-fatal). Agent will start without AWG support."
    fi
fi

# Create systemd service
sudo tee "$SERVICE_DIR/privycs-agent.service" > /dev/null <<EOL
[Unit]
Description=Privycs Enterprise VPN Agent
After=network.target
Wants=network.target

[Service]
Type=simple
User=$USER
WorkingDirectory=$INSTALL_DIR
ExecStart=$INSTALL_DIR/privycs-agent
Environment=PRIVYCS_CONFIG_PATH=$INSTALL_DIR/agent-config.json
Restart=always
RestartSec=5
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
EOL

# Enable and start service
sudo systemctl daemon-reload
sudo systemctl enable privycs-agent
sudo systemctl start privycs-agent

echo "Privycs Agent installed and started!"
echo "Check status: sudo systemctl status privycs-agent"
echo "View logs: sudo journalctl -u privycs-agent -f"
EOF

chmod +x "$PACKAGE_DIR/install-agent.sh"
echo "Installation script created"

# 5. CREATE UNINSTALL SCRIPT
cat > "$PACKAGE_DIR/uninstall-agent.sh" <<'EOF'
#!/bin/bash

# Privycs Agent Uninstallation Script
set -e

echo "Uninstalling Privycs Agent..."

# Stop and disable service
sudo systemctl stop privycs-agent 2>/dev/null || true
sudo systemctl disable privycs-agent 2>/dev/null || true
sudo rm -f "/etc/systemd/system/privycs-agent.service"
sudo systemctl daemon-reload

# Remove files
sudo rm -rf "/opt/privycs"

# Remove user (optional)
# sudo userdel privycs 2>/dev/null || true

echo "Privycs Agent uninstalled!"
EOF

chmod +x "$PACKAGE_DIR/uninstall-agent.sh"
echo "Uninstallation script created"

# 6. CREATE README
cat > "$PACKAGE_DIR/README.md" <<EOF
# Privycs Agent Deployment Package

**Agent ID:** $AGENT_ID
**Gateway Host:** $GATEWAY_HOST
**Package Created:** $(date)

## Installation

1. Copy this entire directory to the target server
2. Run the installation script:
   \`\`\`bash
   sudo ./install-agent.sh
   \`\`\`

## Verification

Check agent status:
\`\`\`bash
sudo systemctl status privycs-agent
sudo journalctl -u privycs-agent -f
\`\`\`

## Configuration

Agent configuration: \`/opt/privycs/agent-config.json\`

## Uninstallation

To remove the agent:
\`\`\`bash
sudo ./uninstall-agent.sh
\`\`\`

## Files Included

- \`privycs-agent\` - Agent binary
- \`agent-config.json\` - Configuration
- \`privycs-root-ca.crt\` - Gateway trust certificate
- \`install-agent.sh\` - Installation script
- \`uninstall-agent.sh\` - Uninstallation script

## Support

For issues, check the main Privycs documentation.
EOF

echo "README created"

# 6b. OPTIONAL — INCLUDE AMNEZIAWG INSTALLER
if [[ "$WITH_AMNEZIAWG" == "true" ]]; then
    if [[ -f "./scripts/install_amneziawg.sh" ]]; then
        cp "./scripts/install_amneziawg.sh" "$PACKAGE_DIR/install_amneziawg.sh"
        chmod +x "$PACKAGE_DIR/install_amneziawg.sh"
        echo "AmneziaWG installer bundled — agent will install AWG kernel module on deploy"
    else
        echo "WARN: --with-amneziawg requested but ./scripts/install_amneziawg.sh not found"
        echo "      Continuing without AWG bundling."
    fi
fi

# 7. CREATE PACKAGE ARCHIVE
cd "$OUTPUT_DIR"
tar -czf "privycs-agent-$AGENT_ID.tar.gz" "privycs-agent-$AGENT_ID/"
cd - > /dev/null

echo ""
echo "Agent deployment package created!"
echo "Package location: $OUTPUT_DIR/privycs-agent-$AGENT_ID.tar.gz"
echo "Extract directory: $PACKAGE_DIR/"
if [[ "$WITH_AMNEZIAWG" == "true" ]]; then
    echo "AmneziaWG: bundled (install-agent.sh will install kernel module + tools)"
else
    echo "AmneziaWG: not bundled (re-run with --with-amneziawg if AWG support is needed)"
fi
echo ""
echo "DEPLOYMENT INSTRUCTIONS:"
echo "1. Copy package to target server:"
echo "   scp $OUTPUT_DIR/privycs-agent-$AGENT_ID.tar.gz user@server:/tmp/"
echo ""
echo "2. On target server:"
echo "   cd /tmp"
echo "   tar -xzf privycs-agent-$AGENT_ID.tar.gz"
echo "   cd privycs-agent-$AGENT_ID"
echo "   sudo ./install-agent.sh"
echo ""
echo "3. Verify installation:"
echo "   sudo systemctl status privycs-agent"
