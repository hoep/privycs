# Device Posture & Traffic Flows

[Back to Index](README.md) | [Security Center](security-center.md) | [CrowdSec & Suricata](security-deployment.md)

---

## Overview

Device Posture Checks and Traffic Flow Logging form Privycs's Zero Trust verification layer:
- **Posture** answers: "Is this device trustworthy?"
- **Traffic Flows** answers: "What is this device doing on the network?"

Navigate to **Access Control** > **Device Posture** or **Traffic Flows** tabs.

---

## Device Posture Checks

### How It Works

Every agent periodically collects information about its host system: OS version, firewall status, encryption, installed software. This report is sent to the gateway, which evaluates it against your defined policies. If violations are found, the configured enforcement action is applied.

### Compliance Dashboard

At the top of the Device Posture tab, three stat cards show:

| Card | What it means | Color |
|------|---------------|-------|
| **Compliant** | Devices passing all active policies | Green |
| **Non-compliant** | Devices with at least one policy violation | Red |
| **Unknown** | Devices that haven't reported posture yet | Gray |

### Creating a Posture Policy

1. Click **Add Policy**
2. Fill in the policy form:

| Field | What to enter | Notes |
|-------|--------------|-------|
| **Name** | Policy name | E.g., "Baseline Security" |
| **Description** | What this policy enforces | E.g., "Minimum security requirements for all sites" |
| **Action** | What happens on violation | See Enforcement Actions below |
| **Priority** | Evaluation order (0-100) | Higher priority policies are evaluated first. Use quick presets: 0, 5, 10, 50, 100 |
| **Enabled** | Active toggle | Disable to pause enforcement without deleting |

3. Add one or more **Rules** to the policy:

| Field | Options | Example |
|-------|---------|---------|
| **Check Type** | What to verify on the device | See Check Types table below |
| **Operator** | How to compare | `equals`, `not_equals`, `gte` (>=), `lte` (<=), `contains`, `regex` |
| **Expected Value** | The value to compare against | E.g., `true`, `5.15`, `Ubuntu` |

4. Click **Create**

### Check Types

| Check Type | What it verifies | Typical Expected Value |
|-----------|-----------------|----------------------|
| `firewall_enabled` | Host firewall is active (iptables rules exist) | `true` |
| `disk_encryption` | Full disk encryption is enabled | `true` |
| `antivirus_active` | Antivirus service is running (ClamAV, CrowdSec) | `true` |
| `crowdsec_enabled` | CrowdSec is installed and running | `true` |
| `suricata_enabled` | Suricata is installed and running | `true` |
| `wireguard_installed` | WireGuard tools are installed | `true` |
| `openvpn_installed` | OpenVPN is installed | `true` |
| `strongswan_installed` | strongSwan is installed | `true` |
| `auto_updates_enabled` | Automatic system updates are enabled | `true` |
| `os_version` | Operating system version | `22.04` (with `gte` operator) |
| `os_name` | Operating system name | `Ubuntu` (with `equals`) |
| `kernel_version` | Linux kernel version | `5.15` (with `gte` operator) |
| `client_version` | Privycs agent version | `0.7.6` (with `gte` operator) |

### Operators Explained

| Operator | Symbol | Use Case |
|----------|--------|----------|
| `equals` | = | Exact match. E.g., firewall_enabled = true |
| `not_equals` | != | Must not match. E.g., os_name != Windows |
| `gte` | >= | Greater than or equal. E.g., kernel_version >= 5.15 |
| `lte` | <= | Less than or equal |
| `contains` | ~ | Substring match. E.g., os_name contains "Ubuntu" |
| `regex` | .* | Regular expression. E.g., kernel_version matches `6\.\d+` |

### Enforcement Actions

| Action | What happens | Network impact |
|--------|-------------|----------------|
| **Warn** | Notification sent to admin. Violation logged. | None -- no network changes |
| **Block** | iptables FORWARD DROP rule applied for the agent | Agent's VPN traffic is completely blocked |
| **Quarantine** | Restricted iptables rules applied | Agent can only reach the gateway (DNS, DHCP). No access to other network resources |

The action with the **highest severity** among all violated policies takes effect (block > quarantine > warn).

### Viewing Device Compliance

The compliance table shows each agent's status:

| Column | What it shows |
|--------|---------------|
| **Agent / Hostname** | Agent name and ID |
| **Status** | Compliance status with animated dot (green = compliant, red = non-compliant) |
| **Last Checked** | When the last posture report was received |
| **Violations** | Number of policy violations |
| **Actions** | Trigger manual check, view detail report |

### Viewing a Posture Report

Click the **eye icon** on any agent to see its full posture report:

- Each check type is listed with its current value
- Green checkmark for passing checks, red X for failures
- **Uptime** is formatted as days, hours, minutes, seconds (e.g., "5d 12h 34m 15s")
- **Violations section** shows which rules failed, with expected vs actual values

### Triggering a Manual Check

Click the **refresh icon** on an agent row. The button spins while waiting for the agent to send a fresh posture report.

### Configuring Check Interval

By default, agents report posture every 5 minutes. To change:

1. Go to **Settings** > **Compliance Reporting**
2. Under **Device Posture Check Interval**, use quick presets (1m, 2m, 5m, 10m, 30m) or enter a custom value (30-86400 seconds)

---

## Traffic Flow Logging

### How It Works

The agent uses Linux `conntrack` (connection tracking) to capture network flow data. Every 60 seconds, it reports active connections through VPN interfaces to the gateway. The data is stored in a 4-tier timeseries for long-term analysis.

### Dashboard

At the top of the Traffic Flows tab:

| Stat Card | What it shows |
|-----------|---------------|
| **Total Flows** | Total connections in the selected time window |
| **Unique Destinations** | Number of distinct destination IPs |
| **TCP Flows** | TCP connection count |
| **UDP Flows** | UDP connection count |

### Filtering Flows

| Filter | Options | What it does |
|--------|---------|-------------|
| **Agent** | All Agents / specific agent | Show flows from one site only |
| **Protocol** | All / TCP / UDP / ICMP | Filter by network protocol |
| **Port** | Number input | Filter by destination port |
| **Time Range** | 1H, 1D, 1W, 1M, 1Y | Show flows within this window |

The **Data Source Badge** shows whether you're viewing raw data (high detail, short time range) or aggregated data (less detail, longer time range):
- **Raw Data**: Available for the last ~2 hours. Shows individual connections with source IPs
- **Aggregated**: For longer time ranges. Source IPs are removed to reduce data volume

### Flow Table

| Column | What it shows | Sortable |
|--------|---------------|----------|
| **Time** | When the flow was recorded | Yes |
| **Agent** | Which site captured it | Yes |
| **Protocol** | TCP, UDP, or ICMP | Yes |
| **Source** | Source IP address | Yes |
| **Destination:Port** | Destination IP and port | Yes |
| **Process** | Process name if available | No |
| **RX** | Bytes received (formatted: B/KB/MB/GB) | Yes |
| **TX** | Bytes transmitted | Yes |
| **Conns** | Connection count | Yes |

Click any column header to sort. Pagination shows 20 flows per page.

### Top Destinations

Below the table, a **Top Destinations** card shows the top destinations by connection count as horizontal bars. This quickly identifies the most-accessed services.

### Configuring Collection Interval

By default, agents collect flow data every 60 seconds. To change:

1. Go to **Settings** > **Compliance Reporting**
2. Under **Traffic Flow Collection Interval**, use quick presets (10s, 30s, 60s, 2m, 5m)

### Data Retention

Traffic flow data follows the 4-tier retention pipeline:

| Tier | Retention | Detail Level |
|------|-----------|-------------|
| Raw | 6 hours | Per-connection with source IPs |
| 1-minute | 7 days | Aggregated, source IPs removed |
| 5-minute | 30 days | Further aggregated |
| Hourly | 365 days | Long-term trends |

The API automatically selects the best tier based on your time range filter.

---

## Policy Examples

### Example 1: Basic Security Baseline

**Policy**: "Minimum Security"
**Action**: Warn
**Priority**: 10

| Check Type | Operator | Value |
|-----------|----------|-------|
| firewall_enabled | equals | true |
| auto_updates_enabled | equals | true |

This policy warns if any site doesn't have a firewall or automatic updates enabled.

### Example 2: Security Tools Required

**Policy**: "Security Stack Required"
**Action**: Block
**Priority**: 50

| Check Type | Operator | Value |
|-----------|----------|-------|
| crowdsec_enabled | equals | true |
| suricata_enabled | equals | true |

This policy blocks VPN traffic from sites that don't have both CrowdSec and Suricata running.

### Example 3: OS Version Enforcement

**Policy**: "Minimum OS Version"
**Action**: Quarantine
**Priority**: 25

| Check Type | Operator | Value |
|-----------|----------|-------|
| os_name | contains | Ubuntu |
| os_version | gte | 22.04 |
| kernel_version | gte | 5.15 |

This policy quarantines sites running outdated Ubuntu versions or kernels.
