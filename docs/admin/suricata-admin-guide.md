# Suricata IDS/IPS Administration Guide

**Version:** 1.0.0
**Last Updated:** October 16, 2025
**Target Audience:** System Administrators

---

## Table of Contents

1. [Overview](#overview)
2. [Prerequisites](#prerequisites)
3. [Installation](#installation)
4. [Configuration](#configuration)
5. [Monitoring](#monitoring)
6. [Auto-Ban Management](#auto-ban-management)
7. [Rule Management](#rule-management)
8. [Troubleshooting](#troubleshooting)
9. [Best Practices](#best-practices)
10. [Performance Tuning](#performance-tuning)

---

## Overview

Privycs 2.0 integrates Suricata IDS/IPS for advanced Layer 7 network security monitoring, complementing CrowdSec's Layer 3/4 protection with deep packet inspection capabilities.

### Key Features

- **Real-time threat detection** - Monitor network traffic for malicious patterns
- **Automatic IP banning** - Integrate with CrowdSec for automated response
- **Live activity dashboard** - Track security events in real-time
- **Multi-agent support** - Manage Suricata across 100+ agents simultaneously
- **Comprehensive alerting** - Categorized by severity (critical, high, medium, low)

### Architecture

```
┌─────────────┐     WebSocket      ┌──────────┐      HTTP       ┌─────────┐
│   Agent     │ ◄─────────────────► │ Gateway  │ ◄──────────────► │ Admin   │
│  Suricata   │                     │ Backend  │                  │   UI    │
└─────────────┘                     └──────────┘                  └─────────┘
      │                                   │
      │                                   │
      ▼                                   ▼
┌─────────────┐                     ┌──────────┐
│ EVE JSON    │                     │PostgreSQL│
│   Logs      │                     │TimescaleDB│
└─────────────┘                     └──────────┘
```

---

## Prerequisites

### System Requirements

**Agent (where Suricata runs):**
- Linux distribution: Ubuntu 20.04+, Debian 11+, CentOS 8+, RHEL 8+, Fedora 35+
- Minimum RAM: 2 GB
- Recommended RAM: 4 GB+
- CPU: 2+ cores
- Disk space: 10 GB+ (for logs and rules)
- Network: Dedicated network interface for monitoring

**Gateway:**
- PostgreSQL 16+ with TimescaleDB extension
- Go 1.21+
- Sufficient database storage for alert history (recommend 100 GB+)

### Required Permissions

- **Agent:** Root or sudo access for Suricata installation and service management
- **Gateway:** Admin role authentication for all API endpoints
- **Database:** Read/write permissions on Suricata tables

---

## Installation

### Step 1: Deploy Suricata on Agent

1. Navigate to **Servers → Select Agent → Configuration → Security → Suricata**
2. Click **Deploy Suricata** button
3. Configure installation parameters:

   **Network Interface:**
   ```
   - eth0: Primary ethernet interface
   - wg0: WireGuard VPN interface
   - ens18: Common interface name
   ```

   **Home Network CIDR:**
   ```
   Examples:
   - 10.8.0.0/24 (WireGuard VPN range)
   - 192.168.1.0/24 (LAN range)
   - 172.16.0.0/16 (Corporate network)
   ```

   **Operation Mode:**
   - **IDS (Intrusion Detection System):** Monitor-only, no blocking
   - **IPS (Intrusion Prevention System):** Inline blocking of threats

4. Click **Start Installation**

### Step 2: Monitor Installation Progress

The deployment modal displays real-time progress:

```
Installation Progress: 65%
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

✓ System Requirements Check
✓ Package Installation
✓ Configuration Setup
⟳ Rule Download (in progress...)
⏳ Service Configuration
⏳ Installation Verification
```

Installation typically takes 5-10 minutes depending on:
- Network speed (rule downloads)
- System resources
- Distribution package manager

### Step 3: Verify Installation

After successful installation, verify Suricata is operational:

**Status Indicators:**
- ✓ **Installed:** Suricata binary present
- ✓ **Running:** Service active
- **Version:** 7.0.0+ recommended
- **Packets/sec:** Real-time throughput metric

---

## Configuration

### Basic Configuration

Access via: **Servers → Select Agent → Configuration → Security → Suricata**

#### Network Settings

```yaml
Interface: eth0
  Description: Primary monitoring interface
  Best Practice: Use dedicated monitoring NIC

Home Network: 10.8.0.0/24
  Description: Your internal trusted network
  Best Practice: Match your actual VPN/LAN range

Mode: IDS
  IDS: Detection only (recommended initially)
  IPS: Inline prevention (production)
```

#### Auto-Ban Configuration

```yaml
Enable Auto-Ban: ✓
  Description: Automatically ban IPs triggering alerts
  Requires: CrowdSec integration active

Severity Thresholds:
  Critical: Auto-ban for 48h ✓
  High:     Auto-ban for 24h ✓
  Medium:   Auto-ban for 12h ☐
  Low:      Auto-ban for 6h  ☐

Respect CrowdSec Whitelist: ✓ (ALWAYS enabled)
  Description: Never ban whitelisted IPs
  Critical: Prevents banning trusted infrastructure
```

### Advanced Configuration

#### Rule Update Frequency

```yaml
Options:
  - Never: Manual updates only
  - Daily: Automatic daily rule updates (recommended)
  - Weekly: Automatic weekly updates
  - Monthly: Monthly update schedule
```

#### Performance Tuning

```yaml
Worker Threads: Auto (CPU cores - 1)
  Description: Parallel packet processing
  Best Practice: Leave on auto

AF_PACKET Ring Buffer: 4096
  Description: Packet capture buffer size
  Increase for high-traffic environments

Max Pending Packets: 65535
  Description: Packet queue limit
  Increase if seeing packet drops
```

---

## Monitoring

### Real-Time Dashboard

Access via: **Dashboard → Live Activity** or **Servers → Agent → Security → Suricata**

#### Key Metrics

**Performance Metrics:**
```
Packets/sec:  1,234 pps
Drop Rate:    0.02%
CPU Usage:    15.3%
Memory Usage: 512 MB
Uptime:       24h 15m 32s
```

**Alert Statistics:**
```
Total Alerts:     1,234
Critical:         12 (1.0%)
High:             45 (3.6%)
Medium:           567 (45.9%)
Low:              610 (49.5%)
```

#### Live Alert Stream

Real-time alerts display:
```
[CRITICAL] ET MALWARE Suspicious HTTP Request
  Source: 192.168.1.100:54321 → Destination: 10.0.0.50:80
  Category: Malware Command and Control Activity Detected
  Time: 2m ago
  Auto-ban: ✓ Triggered
```

### Alert Details

Click any alert to view comprehensive information:

**Alert Information:**
- Severity, Category, Signature ID
- Timestamp, Action taken

**Network Information:**
- Source/Destination IPs and ports
- Protocol, Interface

**HTTP Details** (if applicable):
- Hostname, Method, URL, User Agent

**Payload:**
- Printable payload data (first 1024 bytes)

**Actions:**
- Ban Source IP (manual)
- Copy full JSON alert data

---

## Auto-Ban Management

### How Auto-Ban Works

```
1. Suricata detects malicious traffic
2. Alert generated with severity rating
3. Gateway checks auto-ban configuration
4. If severity threshold met:
   a. Check CrowdSec whitelist (never ban whitelisted)
   b. Check for existing ban (avoid duplicates)
   c. Create CrowdSec ban decision
   d. Record in audit trail
   e. Broadcast to dashboard
5. CrowdSec enforces ban via iptables
```

### Configuration Best Practices

**Conservative Approach (Recommended for New Deployments):**
```yaml
Auto-ban Critical: ✓ (48h)
Auto-ban High:     ✓ (24h)
Auto-ban Medium:   ☐
Auto-ban Low:      ☐
```

**Aggressive Approach (Mature Deployments):**
```yaml
Auto-ban Critical: ✓ (48h)
Auto-ban High:     ✓ (24h)
Auto-ban Medium:   ✓ (12h)
Auto-ban Low:      ☐
```

### Viewing Auto-Ban History

Navigate to **Servers → Agent → Security → Suricata → Auto-Bans Tab**

Displays:
- IP address banned
- Triggering signature
- Severity level
- Ban duration
- Timestamp
- CrowdSec decision ID (for cross-reference)

### Manual Ban Override

To manually ban an IP from an alert:
1. Click alert in live stream
2. Click **Ban Source IP** button
3. Confirm action
4. Ban created with 24h default duration

---

## Rule Management

### Rule Updates

Suricata uses community-maintained rule sets for threat detection.

**Automatic Updates:**
1. Navigate to **Servers → Agent → Security → Suricata → Configuration**
2. Set **Rule Update Frequency:** Daily
3. Updates occur at 03:00 local time

**Manual Updates:**
1. Navigate to **Servers → Agent → Security → Suricata**
2. Click **Reload Rules** button
3. Wait for confirmation (typically 5-10 seconds)

### Rule Sources

Default rule sources (via suricata-update):
- **ET Open** - Emerging Threats open ruleset
- **Proofpoint ET Pro** - Commercial ruleset (if licensed)
- **OISF Trafficid** - Traffic identification rules

### Custom Rules

To add custom rules:
1. SSH to agent
2. Edit: `/var/lib/suricata/rules/suricata.rules`
3. Add custom rules:
   ```
   alert http any any -> $HOME_NET any (msg:"Custom Rule"; content:"malicious"; sid:1000001; rev:1;)
   ```
4. Reload via Dashboard or:
   ```bash
   sudo systemctl reload suricata
   ```

---

## Troubleshooting

### Suricata Not Starting

**Symptoms:**
- Service shows as stopped
- Status: Service Running: ☐

**Resolution Steps:**

1. Check service logs:
   ```bash
   sudo journalctl -u suricata -n 100 --no-pager
   ```

2. Common issues:
   - **Interface not found:** Verify interface name exists (`ip link show`)
   - **Permission denied:** Ensure agent has sudo privileges
   - **Port conflict:** Check if another process uses Suricata ports

3. Manual service restart:
   ```bash
   sudo systemctl restart suricata
   sudo systemctl status suricata
   ```

### High Drop Rate

**Symptoms:**
- Drop Rate > 1%
- Packets/sec lower than expected

**Resolution Steps:**

1. Check system resources:
   ```bash
   top
   free -h
   ```

2. Increase AF_PACKET ring buffer:
   - Edit: `/etc/suricata/suricata.yaml`
   - Set: `ring-size: 8192` (increase from 4096)

3. Add more worker threads:
   - Edit: `/etc/suricata/suricata.yaml`
   - Set: `threads: 4` (match CPU cores)

4. Restart Suricata:
   ```bash
   sudo systemctl restart suricata
   ```

### No Alerts Generated

**Symptoms:**
- Alert count remains at 0
- Live stream empty

**Resolution Steps:**

1. Verify Suricata is monitoring traffic:
   ```bash
   sudo suricatasc -c "iface-stat"
   ```

2. Check interface has traffic:
   ```bash
   sudo tcpdump -i eth0 -c 10
   ```

3. Verify rules are loaded:
   ```bash
   sudo suricatasc -c "dump-metrics" | grep rules.loaded
   ```

4. Test with EICAR test:
   ```bash
   curl -o /dev/null http://testmyids.com
   ```
   Should trigger: `GPL ATTACK_RESPONSE id check returned root`

### Auto-Ban Not Working

**Symptoms:**
- Critical alerts not triggering bans
- IP not added to CrowdSec decisions

**Resolution Steps:**

1. Verify auto-ban configuration:
   - Dashboard → Suricata → Configuration
   - Ensure **Enable Auto-Ban** is checked
   - Verify severity checkboxes

2. Check CrowdSec integration:
   ```bash
   sudo cscli decisions list
   ```

3. Verify whitelist not blocking ban:
   ```bash
   sudo cscli decisions list --ip <ip_address>
   ```

4. Check Gateway logs:
   ```bash
   journalctl -u privycs-gateway | grep AUTOBAN
   ```

---

## Best Practices

### Initial Deployment

1. **Start with IDS mode** - Monitor without blocking for 1-2 weeks
2. **Review alert patterns** - Understand normal traffic baseline
3. **Tune false positives** - Disable noisy rules
4. **Enable conservative auto-ban** - Critical + High only
5. **Gradually increase sensitivity** - Add Medium severity after confidence

### Production Operations

1. **Regular rule updates** - Enable daily automatic updates
2. **Monitor drop rate** - Keep below 0.1% for optimal detection
3. **Review auto-ban logs** - Weekly audit of banned IPs
4. **Capacity planning** - Monitor CPU/memory usage trends
5. **Backup configuration** - Export configurations before major changes

### Security Hardening

1. **Whitelist management** - Maintain accurate whitelist in CrowdSec
2. **Alert retention** - 90 days minimum for compliance
3. **Log rotation** - Prevent disk space exhaustion
4. **Access control** - Limit admin dashboard access
5. **Audit trail** - Review security event logs weekly

### Performance Optimization

1. **Dedicated monitoring NIC** - Separate interface for Suricata
2. **Sufficient RAM** - 4 GB+ for busy networks
3. **SSD storage** - Fast disk I/O for logs
4. **CPU cores** - Minimum 2 cores, scale with traffic
5. **Rule tuning** - Disable unnecessary rules for your environment

---

## Performance Tuning

### Network Traffic Scenarios

**Low Traffic (< 100 Mbps):**
```yaml
Worker Threads: 2
AF_PACKET Ring Buffer: 2048
Max Pending Packets: 32768
Expected Drop Rate: < 0.01%
```

**Medium Traffic (100-500 Mbps):**
```yaml
Worker Threads: 4
AF_PACKET Ring Buffer: 4096
Max Pending Packets: 65535
Expected Drop Rate: < 0.05%
```

**High Traffic (500+ Mbps):**
```yaml
Worker Threads: 8+
AF_PACKET Ring Buffer: 8192
Max Pending Packets: 131072
Expected Drop Rate: < 0.1%
Rule Optimization: Critical
```

### Resource Allocation

**RAM Allocation:**
```
Base: 512 MB
Per 100 Mbps: +512 MB
Rule set: +256 MB
Recommended: 2-4 GB
```

**CPU Allocation:**
```
Minimum: 2 cores
Recommended: 4 cores
High-traffic: 8+ cores
Worker threads: cores - 1
```

### Log Management

**EVE JSON Log Rotation:**
```bash
# /etc/logrotate.d/suricata
/var/log/suricata/*.json {
    daily
    rotate 7
    compress
    delaycompress
    missingok
    notifempty
    create 0640 suricata suricata
    postrotate
        /bin/systemctl reload suricata > /dev/null 2>&1 || true
    endscript
}
```

---

## Support

### Getting Help

1. **Check logs** - Gateway and agent logs contain detailed error information
2. **Review documentation** - Developer guide for API details
3. **Community** - GitHub issues for bug reports and feature requests

### Reporting Issues

When reporting issues, include:
- Privycs version
- Suricata version (`suricata --version`)
- Operating system and version
- Gateway logs (last 100 lines)
- Agent logs (last 100 lines)
- Configuration (sanitized)
- Steps to reproduce

---

## Appendix

### Configuration File Locations

```
Agent:
  Suricata Config:       /etc/suricata/suricata.yaml
  Rules Directory:       /var/lib/suricata/rules/
  EVE JSON Log:          /var/log/suricata/eve.json
  Installation Script:   /opt/privycs/scripts/install_suricata.sh

Gateway:
  Database Migrations:   database/migrations/035_*.sql, 036_*.sql
  API Handlers:          cmd/gateway/suricata_api_handlers.go
  WebSocket Handlers:    cmd/gateway/suricata_websocket_handler.go
  Auto-Ban Service:      cmd/gateway/suricata_autoban_service.go
```

### API Endpoints

```
GET    /api/v1/suricata/status         - Get Suricata status for agent
POST   /api/v1/suricata/install        - Install Suricata on agent
POST   /api/v1/suricata/control        - Control service (start/stop/restart)
GET    /api/v1/suricata/alerts         - Get alert history
GET    /api/v1/suricata/statistics     - Get alert statistics
PUT    /api/v1/suricata/config         - Update configuration
POST   /api/v1/suricata/rules/reload   - Reload rules
GET    /api/v1/suricata/stream/:id     - WebSocket installation progress
```

---

**End of Administration Guide**

For developer documentation, see: `docs/developer/suricata-developer-guide.md`
For deployment guide, see: `docs/deployment/suricata-deployment.md`
