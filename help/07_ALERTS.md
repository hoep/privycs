# Notifications and Alerts

## What are Security Alerts?

Alerts are security warnings from CrowdSec and Suricata that inform you about detected threats.

**Where to Find This:** Alerts (bell icon) in the sidebar

---

## Alert Types

### CrowdSec Alerts
- SSH Bruteforce
- HTTP Attacks
- Port Scans
- DDoS Attempts

### Suricata Alerts
- Malware Detection
- Exploit Attempts
- Command & Control Traffic
- Data Exfiltration

---

## Alerts Overview

```
┌──────────────────────────────────────────────────────────────┐
│ Security Alerts                    [Filters ▼] [Search]      │
├──────────────────────────────────────────────────────────────┤
│ Time     Source IP       Type          Severity  Agent       │
├──────────────────────────────────────────────────────────────┤
│ 14:32:15 185.220.101.23  SSH Brute    High      gateway-01   │
│ 14:28:42 45.142.212.61   Port Scan    Medium    gateway-01   │
│ 14:15:09 198.98.51.189   HTTP Attack  High      gateway-02   │
│ 14:05:33 192.241.234.167 DNS Amplif.  Critical  gateway-01   │
└──────────────────────────────────────────────────────────────┘
```

### Filter Options

**By Time Period:**
- Last Hour
- Last 24 Hours
- Last 7 Days
- Custom Range

**By Severity:**
- Critical
- High
- Medium
- Low
- All

**By Alert Type:**
- CrowdSec only
- Suricata only
- All types

**By Agent:**
- All alerts (default)
- Per server

---

## Alert Details

Click on alert for complete information:

```
┌────────────────────────────────────────┐
│ Alert Details                          │
├────────────────────────────────────────┤
│ Type: SSH Bruteforce Attack            │
│ Severity: High                         │
│ Source IP: 185.220.101.23              │
│ Agent: vpn-gateway-01                  │
│ Timestamp: 2025-10-24 14:32:15         │
│                                        │
│ Attack Details:                        │
│ • 47 failed login attempts             │
│ • Usernames tried: root, admin, user   │
│ • Duration: 2 minutes                  │
│ • Protocol: SSH (Port 22)              │
│                                        │
│ Response:                              │
│ ✓ IP banned for 4 hours               │
│ ✓ Shared with CrowdSec Cloud           │
│                                        │
│ GeoIP Info:                            │
│ Country: Russia                        │
│ City: Moscow                           │
│ ASN: AS12345 (Example ISP)             │
│                                        │
│ [Ban IP] [Whitelist IP] [Ignore]       │
└────────────────────────────────────────┘
```

---

## Responding to Alerts

### Critical Alerts

**Act Immediately:**
1. View alert details
2. Is IP already blocked? (should be auto-banned)
3. If not: Manually ban
4. Inform other admins
5. Check logs (successful login?)

### High Alerts

**Review Promptly (within 1h):**
1. Read alert
2. In case of series: Consider geo-blocking
3. Document

### Medium/Low Alerts

**Review When Convenient:**
- Normal internet activity
- Automated scans
- Usually no action required

---

## Alert Export

**For Compliance/Archive:**

1. Alerts → "Export" Button
2. Choose format: CSV, JSON, PDF
3. Time period: Last 30 Days
4. "Download"

**Usage:**
- Compliance reports
- Audit trail
- Forensic analysis
- Management presentations

---

**Next Step:** 08_USERS.md for user management

**Version:** 1.0
**Date:** October 2025
