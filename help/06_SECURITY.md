# Security Monitoring

## Security Systems in Privycs

Privycs protects you with two powerful systems:

1. **CrowdSec**: Community-based threat detection
2. **Suricata IDS**: Intrusion Detection System

**Where to Find This:** Security (shield icon) in the sidebar

---

## Understanding CrowdSec

**What is CrowdSec?**
A collective security system. When server A is attacked, it automatically protects servers B, C, D.

**How Does It Work?**
1. Attack is detected (e.g., SSH Bruteforce)
2. IP is blocked locally
3. IP is reported to CrowdSec Cloud
4. All other Privycs servers receive update
5. Attacker is blocked everywhere

**Auto-Ban Rules:**
- 5 failed SSH logins → 4h ban
- Port scanning → 24h ban
- HTTP attacks → 12h ban
- DDoS attempts → 7d ban

---

## Suricata IDS

**What is Suricata?**
An Intrusion Detection System that analyzes network traffic.

**What Does It Detect?**
- Malware traffic
- Exploit attempts
- Unusual protocols
- Command & Control servers
- Data exfiltration

**Modes:**
- **IDS (Detect)**: Only warn (default)
- **IPS (Prevent)**: Block (advanced)

**Recommendation:** Keep IDS mode until you are familiar with the system.

---

## Security Center Navigation

```
Security Center
──────────────────────────────────────────────
Metrics | Blocklists | Top Attackers | Countries | Decisions | Configuration
```

### Tab: Metrics

**Overview of Security Metrics:**

```
┌────────────────────────────────────────┐
│ Security Metrics (All Agents)          │
├────────────────────────────────────────┤
│ Active Bans:       42                  │
│ Protected Agents:  3                   │
│ Total Alerts (1h): 15                  │
│ Blocked IPs:       1,234               │
│                                        │
│ IPv4 Bans: 1,180                       │
│ IPv6 Bans: 54                          │
└────────────────────────────────────────┘
```

**Interpretation:**
- **0-20 Bans**: Normal (background noise)
- **20-100 Bans**: Elevated activity
- **100+ Bans**: Attack in progress

### Tab: Blocklists

**Currently Blocked IPs:**

```
┌──────────────────────────────────────────────────────────────┐
│ Active Bans                                                  │
├──────────────────────────────────────────────────────────────┤
│ IP Address       Reason          Duration  Expires           │
├──────────────────────────────────────────────────────────────┤
│ 185.220.101.23   SSH Bruteforce  4h        in 2h 15m        │
│ 45.142.212.61    Port Scan       24h       in 18h 32m       │
│ 198.98.51.189    HTTP Attack     12h       in 8h 45m        │
└──────────────────────────────────────────────────────────────┘
```

**Actions:**
- **Unban**: Manually release IP
- **Extend**: Extend ban duration
- **Whitelist**: Permanently allow IP

### Tab: Top Attackers

**The Most Active Attackers:**

```
┌──────────────────────────────────────────────────────────────┐
│ Top 10 Attackers (Last 24h)                                  │
├──────────────────────────────────────────────────────────────┤
│ Rank  IP Address       Attacks  Types                        │
├──────────────────────────────────────────────────────────────┤
│ #1    185.220.101.23   245      SSH, Port Scan               │
│ #2    45.142.212.61    189      HTTP, SQL Injection          │
│ #3    198.98.51.189    156      DDoS, Amplification          │
└──────────────────────────────────────────────────────────────┘
```

**Useful For:**
- Detecting coordinated attacks
- Whitelist decisions
- Geo-blocking candidates

### Tab: Countries

**Attacks by Country:**

```
┌────────────────────────────────────────┐
│ Attacks by Country (Last 7 Days)       │
├────────────────────────────────────────┤
│ Country        Attacks    % of Total   │
├────────────────────────────────────────┤
│ CN China       1,245      42%          │
│ RU Russia        856      29%          │
│ US USA           423      14%          │
│ NL Netherlands   234       8%          │
└────────────────────────────────────────┘
```

**Enable Geo-Blocking:**
1. Select countries
2. "Block Selected Countries"
3. Confirm

**Warning:** Do not block countries where legitimate users are located.

### Tab: Configuration

**CrowdSec Settings:**

```
┌────────────────────────────────────────┐
│ CrowdSec Configuration                 │
├────────────────────────────────────────┤
│ [✓] Enable CrowdSec                    │
│ [✓] Share detections with cloud        │
│                                        │
│ Ban Durations:                         │
│ SSH Bruteforce:    4 hours             │
│ Port Scan:         24 hours            │
│ HTTP Attack:       12 hours            │
│ Critical:          7 days              │
│                                        │
│ Thresholds:                            │
│ SSH failures:      5 attempts          │
│ Port scan speed:   50 ports/min        │
└────────────────────────────────────────┘
```

**Suricata Settings:**

```
┌────────────────────────────────────────┐
│ Suricata Configuration                 │
├────────────────────────────────────────┤
│ [✓] Enable Suricata IDS                │
│ [ ] Enable IPS mode (block threats)    │
│                                        │
│ Ruleset: Emerging Threats Open        │
│ Update: Daily at 3:00 AM               │
│                                        │
│ Alert Threshold: Medium                │
│ [Low] [Medium] [High] [Critical]       │
└────────────────────────────────────────┘
```

---

## Manual Actions

### Manually Block IP

1. Security → Blocklists
2. "Add Manual Ban"
3. Enter IP: `123.45.67.89`
4. Duration: `24h` or `permanent`
5. Reason: "Suspicious activity"
6. "Ban IP"

### Unban IP

1. Security → Blocklists
2. Search for IP
3. Click "Unban"
4. Confirm

**When to Use:**
- False positive (legitimate IP blocked)
- Ban duration expired but still active
- Testing

### Permanently Allow IP (Whitelist)

1. Security → Configuration → Whitelist
2. "Add IP to Whitelist"
3. Enter IP
4. Description: "Office Static IP"
5. "Add"

**Warning:** Whitelisted IPs will NEVER be blocked, even during attacks.

---

## Understanding Alerts

See separate document: **07_ALERTS.md**

---

## Best Practices

### 1. Regular Reviews

**Daily:**
- Check top attackers
- Review new critical alerts

**Weekly:**
- Review blocklist (false positives?)
- Analyze geo statistics

**Monthly:**
- Clean up whitelist
- Optimize CrowdSec configuration

### 2. Maintain Whitelist

**Always Whitelist:**
- Own office IPs
- VPN server IPs (important)
- Monitoring systems
- Backup servers

### 3. Geo-Blocking with Caution

**ONLY Block When:**
- You are 100% certain you have no users there
- Many attacks originate from this country
- As a temporary measure

**DO NOT Block:**
- USA (many cloud services)
- EU countries (employees might travel)
- Your own country

### 4. Test IPS Mode

**Before Activating IPS:**
1. Collect IDS logs for 1 week
2. Analyze false positives
3. Optimize whitelist
4. Enable IPS in test environment
5. Only then production

### 5. Incident Response Plan

**During Major Attack:**
1. View Security → Top Attackers
2. Geo-blocking for top countries (temporary)
3. Increase ban durations (4h → 24h)
4. Collect Alerts → Details
5. Inform team
6. Post-mortem after attack

---

**Next Step:** 07_ALERTS.md for alert management

**Version:** 1.0
**Date:** October 2025
