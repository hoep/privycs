# CrowdSec & Suricata Deployment

[Back to Index](README.md) | [Security Center](security-center.md) | [Device Posture](compliance.md)

---

## Overview

Privycs integrates two complementary threat detection engines:
- **CrowdSec**: Behavioral detection with community-contributed blocklists
- **Suricata**: Signature-based Intrusion Detection/Prevention System (IDS/IPS)

Both are deployed per-site from the web interface.

---

## CrowdSec

### Deploying CrowdSec

1. Navigate to **Sites** > click your site > **Security** tab
2. In the CrowdSec section, click **Deploy CrowdSec**
3. The deployment modal opens:

**Configuration Phase:**

| Option | What it does | Default |
|--------|-------------|---------|
| **IPSet Mode** | Use ipset for efficient IP blocking (lower CPU than iptables per-rule blocking) | On (recommended) |
| **Start Service** | Automatically start CrowdSec after installation | On |

Click **Start Deployment**. The system installs CrowdSec with live progress:

**Installation Steps (7):**
1. System Requirements check
2. Package Installation (apt repository setup, package install)
3. Firewall Bouncer installation
4. Configuration
5. Hub Collections update + installation of 4 essential collections:
   - `crowdsecurity/linux` -- Linux system log parsing
   - `crowdsecurity/sshd` -- SSH brute-force detection
   - `crowdsecurity/iptables` -- Firewall log analysis
   - `crowdsecurity/base-http-scenarios` -- HTTP attack detection
6. Service Setup (systemd enable + start)
7. Verification

Progress streams in real-time via WebSocket. Each step shows a spinner while running, a checkmark on success, or an X on failure. Installation logs are displayed below the progress bar.

### CrowdSec Configuration

After deployment, the Security tab shows CrowdSec controls:

#### Service Controls

| Button | What it does |
|--------|-------------|
| **Start** | Start the CrowdSec service |
| **Stop** | Stop the CrowdSec service |
| **Restart** | Restart the service |
| **Check Updates** | Check for new CrowdSec versions |

The status badge shows **Service Active** (green, pulsing) or **Service Inactive** (gray).

#### Service Info

| Field | What it shows |
|-------|---------------|
| **Bouncer Mode** | Current bouncer type |
| **Version** | Installed CrowdSec version. Shows "Update to X" button if update available |
| **Last Update** | When CrowdSec was last updated |

#### Ban Settings

| Setting | Options | What it controls |
|---------|---------|-----------------|
| **Standard Ban Duration** | 1h, 2h, 4h (recommended), 8h, 12h, 24h, 72h, 168h | How long IPs are banned by default |
| **Progressive Ban Escalation** | On/Off | When enabled, repeat offenders get longer bans |
| **Escalation Multiplier** | 2x (Mild), 3x (Recommended), 4x (Aggressive) | How quickly ban duration increases for repeat offenses |

**Escalation Preview** (when progressive banning is on):
Shows what happens for repeat offenders:
- 1st offense: Standard duration (e.g., 4h)
- 2nd offense: 4h x 3 = 12h
- 3rd offense: 12h x 3 = 36h
- 4th offense: 36h x 3 = 108h

Click **Save Settings** to apply.

#### Collections and Scenarios

Click the **Collections** or **Scenarios** cards to view:
- Installed collection names and versions
- Active detection scenarios
- Description of what each collection/scenario detects

#### Manual Banning

1. Click **Add Ban** on the Security page
2. Enter:
   - **IP Address**: IPv4 or IPv6 to ban
   - **Ban Duration**: 1h, 4h, 24h, 7d, 30d, or Permanent
   - **Reason**: Why you're banning this IP (optional)
3. Click **Add Ban**

To remove a ban, click the **Remove** button on the ban entry and confirm.

---

## Suricata

### Deploying Suricata

1. Navigate to **Sites** > click your site > **Security** tab
2. In the Suricata section, click **Deploy Suricata**
3. Installation runs with progress streaming (similar to CrowdSec)

### Suricata Configuration

After deployment:

#### Service Controls

Same pattern as CrowdSec: Start, Stop, Restart buttons with status indicator.

#### Service Info

| Field | What it shows |
|-------|---------------|
| **Mode** | IDS (detect only) or IPS (detect and block) |
| **Engine** | Suricata version |
| **Ruleset** | Current ruleset version (rules file date + active rule count) |

#### Ruleset Management

| Action | What it does | When to use |
|--------|-------------|-------------|
| **Check Engine** | Check for Suricata engine updates | Periodically (monthly) |
| **Check Ruleset** | Check for ruleset updates | Weekly or after security advisories |
| **Update Rules** | Download and install latest rules | When "Update Available" appears |
| **Reload Rules** | Hot-reload rules without restarting Suricata | After manual rule changes |

#### Auto-Ban Configuration

Suricata can automatically ban IPs that trigger alerts:

| Setting | What it controls |
|---------|-----------------|
| **Enable Auto-Ban** | Master switch for automatic banning |
| **Critical Alerts** | Ban duration for critical severity (default: 168h / 7 days) |
| **High Severity** | Ban duration for high severity (default: 24h) |
| **Medium Severity** | Ban duration for medium severity (default: 4h) |
| **Low Severity** | Ban duration for low severity (default: 1h) |
| **Alert Threshold Count** | How many alerts before auto-ban triggers (default: 3) |
| **Time Window** | Time period for counting alerts (default: 5m). E.g., "3 alerts in 5 minutes" |
| **Respect CrowdSec Whitelist** | Skip auto-ban for IPs on the CrowdSec whitelist |

Click **Save Configuration** to apply.

#### HOME_NET Configuration

The HOME_NET variable tells Suricata which networks to protect. Set it to your VPN and internal subnets:

Example: `[10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16]`

Navigate to the HOME_NET section and update the value. Changes take effect after rules reload.

---

## When to Use Which

| Scenario | Recommended Engine |
|----------|-------------------|
| SSH brute force protection | CrowdSec (behavioral, community blocklists) |
| HTTP/web application attacks | Both (CrowdSec for behavioral, Suricata for signatures) |
| Network-level exploit detection | Suricata (signature rules for CVEs) |
| IP reputation blocking | CrowdSec (community blocklist subscriptions) |
| Protocol anomaly detection | Suricata (protocol analysis) |
| Automated threat intelligence | Both together for defense-in-depth |

**Recommendation**: Deploy both on every site for maximum coverage. CrowdSec catches behavioral patterns and community-identified threats. Suricata catches known attack signatures. Together they provide comprehensive protection.

---

## Monitoring Security Across Sites

All CrowdSec and Suricata data flows to the [Security Center](security-center.md) where you can:
- View aggregated ban counts across all sites
- Filter by specific agent
- Analyze threat trends
- Review audit logs
- See geographic attack distribution

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| CrowdSec installation fails | Check internet connectivity for apt repository access. Review installation logs |
| Suricata shows "Ruleset: 0" | Run "Update Rules" to download initial rulesets |
| High false positive rate | Review triggered scenarios. Add trusted IPs to CrowdSec whitelist |
| Service won't start | Check system resources (memory). Review service logs via Sites > Logs tab |
| Bans not being applied | Verify the bouncer is running. Check iptables rules on the agent |
