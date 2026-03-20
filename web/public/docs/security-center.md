# Security Center

[Back to Index](README.md) | [CrowdSec & Suricata](security-deployment.md) | [Device Posture](compliance.md)

---

## Overview

The Security Center is your unified view of all security events across all sites. It aggregates data from CrowdSec (behavioral detection) and Suricata (signature-based IDS/IPS).

Navigate to **Security** in the sidebar.

---

## Global Agent Filter

At the top of the Security Center, a dropdown lets you filter all tabs by a specific agent (site). When you select an agent:
- All stat cards update to show only that agent's data
- All tables filter to that agent's entries
- Charts and geographic views reflect the filtered data
- The filter persists when switching between tabs

Select **All Agents** to see aggregated data across your entire infrastructure.

---

## Metrics Tab

The default view showing key security indicators.

### Stat Cards

| Card | What it shows | What to watch for |
|------|---------------|-------------------|
| **Active Bans** | Currently active IP bans (red) | Sudden spikes may indicate an ongoing attack |
| **Protected Agents** | Agents with CrowdSec/Suricata running (green) | All agents should show as protected |
| **Recent Alerts** | Security alerts in the selected time range | Rising trend may need investigation |
| **Decision Count** | Total CrowdSec decisions made | Indicates detection engine activity |

### Decision History Chart

A time-series chart showing ban activity over time:
- **Active Bans**: Number of concurrent active bans at each time point
- **New Bans**: Bans created in each time bucket
- **Expired Bans**: Bans that expired in each time bucket

**Time Range**: Use the pill buttons (1H, 1D, 1W, 1M, 1Y) to change the time window.

### Threat Domain Breakdown

Bans are categorized by threat type:
- **Reconnaissance**: Port scans, directory enumeration
- **Unauthorized Access**: Brute force, credential stuffing
- **Execution & Exploitation**: Exploit attempts, RCE
- **Command & Control**: C2 beacon traffic
- **Exfiltration & Impact**: Data exfiltration, ransomware
- **Policy & Reputation**: Known-bad IPs, reputation-based blocks

---

## Bans Tab

### Manual Bans

Bans you create manually through the interface.

**Creating a Manual Ban:**
1. Click **Add Ban**
2. Fill in:
   - **IP Address**: IPv4 or IPv6 address to ban
   - **Duration**: 1h, 4h, 24h, 7d, 30d, or Permanent
   - **Reason**: Optional description of why this IP is banned
3. Click **Add Ban**

**Managing Manual Bans:**
- **Edit**: Change ban duration or reason
- **Delete**: Remove the ban (immediately allows traffic from the IP)

### Automatic Bans

Bans created by CrowdSec and Suricata detection engines.

**Table Columns:**
- IP Address
- Scenario/Reason (what triggered the ban)
- Expires At (or "Permanent")
- Agent (which site detected the threat)
- Decision Type (origin of the ban)

**Actions:**
- **View Details**: See full ban context
- **Remove**: Delete the ban to allow traffic again

---

## Intrusion Tab

Shows Suricata IDS/IPS alerts -- signature-based detections of known attack patterns.

### Filters

| Filter | Options | What it does |
|--------|---------|-------------|
| **Time Range** | 1h, 1d, 1w, 1m, 1y | Show alerts within this window |
| **Severity** | Critical, High, Medium, Low (checkboxes) | Filter by alert severity. Default: Critical + High |

### Alert Statistics Cards

Four cards showing counts per severity level, color-coded:
- **Critical** (red): Requires immediate attention
- **High** (orange): Should be investigated soon
- **Medium** (blue): Monitor for patterns
- **Low** (gray): Informational

### Alert Table

| Column | What it shows |
|--------|---------------|
| **Time** | When the alert was triggered |
| **Agent** | Which site detected it |
| **Protocol** | Network protocol (TCP/UDP/ICMP) |
| **Severity** | Color-coded badge |
| **Signature** | IDS rule that matched |
| **Source:Dest:Port** | Network flow information |
| **RX/TX Bytes** | Data volume |
| **Connections** | Connection count |

Click any alert row to open the **Alert Detail Modal** with the full alert JSON, related context, and metadata.

---

## Analytics Tab

Consolidated security metrics and trends.

### What You See

- **Total alerts** aggregated from CrowdSec + Suricata
- **IP version breakdown** (IPv4 vs IPv6 bans)
- **Top attack scenarios** (most frequently triggered detections)
- **Top threat categories** (distribution by threat domain)
- **Trend charts** showing security activity over time

Use this tab to identify patterns: Are attacks increasing? Which scenarios trigger most? Which IPs are repeat offenders?

---

## Audit Tab

Security audit event log showing system-level security activities.

### What Gets Logged

- Service starts/stops (CrowdSec, Suricata)
- Configuration changes
- Authentication events
- Manual bans/unbans
- Policy changes

### Filtering

Filter by agent to see only a specific site's audit trail, or view all agents for a complete security timeline.

---

## Geo Tab

Geographic visualization of threat origins.

### What You See

- **World Map**: Color-coded by attack volume per country
- **Country Statistics**: Ranked list of countries by attack count
- **Attack Distribution**: Geographic patterns

This tab only appears if geolocation data is available. The agent filter affects which geographic data is shown.

---

## Security Alerts Page

Navigate to **Alerts** in the sidebar for a focused alert view.

### Stat Cards (severity-colored)

| Card | Severity | Color |
|------|----------|-------|
| **Critical** | Highest urgency | Red |
| **High** | Urgent | Orange |
| **Medium** | Important | Blue |
| **Total** | All alerts | Gray |

### Alert Table

A compact 5-column table:

| Column | What it shows |
|--------|---------------|
| **Agent / IP** | Agent name with source IP and country flag (2-line cell) |
| **Scenario / Category** | Detection name with threat category badge (2-line cell) |
| **Events** | Event count badge |
| **Time** | Relative time ("5m ago", "2h ago") |
| **Status** | "Active" (real alert) or "Sim" (simulated) |

### Severity Filter Buttons

Click the severity buttons in the header to toggle which severity levels are shown. Default: Critical + High.

### Time Range

Select 1H, 1D, 1W, 1M, or 1Y to change the alert time window.
