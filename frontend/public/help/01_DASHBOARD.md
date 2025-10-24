# Understanding the Dashboard

## What is the Dashboard?

The Dashboard is your central command center for Privycs. It shows you at a glance:

- **System Health**: Is everything okay or are there problems?
- **Statistics**: How many servers, clients, how much traffic?
- **Real-time Data**: Live updates every 30 seconds
- **Current Warnings**: Security threats from the last few hours

**Where do I find it?** Click "Dashboard" (house icon) in the left sidebar or go to `/dashboard`

**Why is this important?** The Dashboard is like a car dashboard - one look tells you whether you can continue or need to stop and check.

---

## Dashboard Layout

```
┌────────────────────────────────────────────────────────────┐
│ Enterprise VPN Dashboard                    ● Live  [↻]    │
│ Real-time monitoring and management                        │
├────────────────────────────────────────────────────────────┤
│                                                            │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐ │
│  │ Servers  │  │ Bandwidth│  │  System  │  │ Security │ │
│  │    3     │  │  45 MB/s │  │  Health  │  │  2 Bans  │ │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘ │
│                                                            │
│  ┌──────────────────────────────────────────────────────┐ │
│  │        Bandwidth Traffic (Last 24h)                  │ │
│  │  [Live diagram with Traffic RX/TX]                   │ │
│  └──────────────────────────────────────────────────────┘ │
│                                                            │
│  ┌──────────────────────────────────────────────────────┐ │
│  │        Recent Security Alerts                        │ │
│  │  [List of recent alerts]                             │ │
│  └──────────────────────────────────────────────────────┘ │
│                                                            │
└────────────────────────────────────────────────────────────┘
```

---

## The Four Main Statistics Cards

### 1. Servers (Blue)

```
┌─────────────────────────┐
│ Servers                 │
│                         │
│       3                 │
│                         │
│ ↑ +1 this week         │
└─────────────────────────┘
```

**What does the card show?**
- **Large number (3)**: Number of connected servers/agents
- **Trend (↑ +1)**: Change from previous week
- **Color**: Blue gradient

**What does it mean?**
- **3 Servers**: You have 3 Linux servers with Privycs agent connected
- **↑ +1**: One server added this week
- **↓ -1**: One server removed or offline this week

**Why is this important?**
If the number suddenly drops, a server went offline. Then check:
→ Servers (sidebar) → Check server status

**Color meaning:**
- **Blue**: Neutral, normal information
- **Trend Green**: Positive development (more servers)
- **Trend Red**: Negative development (fewer servers)

---

### 2. Bandwidth (Green)

```
┌─────────────────────────┐
│ Bandwidth               │
│                         │
│  ↓ RX        ↑ TX      │
│  22.5 MB/s   22.5 MB/s │
│                         │
│ ↑ +12% usage           │
└─────────────────────────┘
```

**What does the card show?**
- **RX (Receive/Download)**: Data coming from the internet to the VPN
- **TX (Transmit/Upload)**: Data going from the VPN to the internet
- **Trend**: Change in bandwidth usage

**What do the values mean?**
- **22.5 MB/s RX**: 22.5 megabytes are downloaded per second
- **22.5 MB/s TX**: 22.5 megabytes are uploaded per second
- **+12% usage**: 12% more traffic than previous week

**Typical values:**
- **Low traffic**: 1-10 MB/s (normal office use)
- **Medium traffic**: 10-50 MB/s (multiple active users)
- **High traffic**: 50-500 MB/s (video conferences, downloads)
- **Very high traffic**: 500+ MB/s (data backups, server replication)

**Why is this important?**
- **Suddenly high traffic**: Possibly unusual activity → check
- **No traffic**: No clients connected or problem
- **Unequal RX/TX**: Normal for web browsing (more download than upload)

**Tip:** Click on the card for detailed bandwidth statistics per server and interface.

---

### 3. System Health (Orange/Yellow)

```
┌─────────────────────────┐
│ System Health           │
│                         │
│ ✓ CPU: 35%             │
│ ✓ RAM: 8.9%            │
│ ✓ Disk: 45%            │
│ ⚠ Uptime: 2d           │
│ ✓ Services: All OK     │
│                         │
│ 4/5 checks passed      │
└─────────────────────────┘
```

**What does the card show?**

System Health is a health check of your entire VPN system. It shows 5 important criteria:

#### 1. CPU Usage

**What is it?** How much processor power is currently being used.

**Rating:**
- ✅ **Green (0-70%)**: Everything ok, enough computing power available
- ⚠️ **Yellow (70-85%)**: Increased load, system under stress
- ⚠️ **Orange (85-95%)**: High load, performance degradation possible
- ❌ **Red (95-100%)**: Critical, system overloaded

**Example:**
```
✓ CPU: 35%  ← Green, everything ok
```

**What to do when red?**
1. Too many clients connected? → Check peers
2. Attack in progress? → Check Security/Alerts
3. Server too small? → More RAM/CPU needed

#### 2. RAM Usage

**What is it?** How much memory is being used.

**Rating:**
- ✅ **Green (0-70%)**: Sufficient RAM available
- ⚠️ **Yellow (70-85%)**: RAM getting tight
- ⚠️ **Orange (85-95%)**: Very little RAM free
- ❌ **Red (95-100%)**: Critical, system may crash

**Example:**
```
✓ RAM: 8.9%  ← Green, only 8.9% of 16GB used
```

**What to do when red?**
1. Restart server (short-term)
2. Install more RAM (long-term)
3. Run fewer services on the server

#### 3. Disk Usage

**What is it?** How full is the hard drive.

**Rating:**
- ✅ **Green (0-70%)**: Enough storage space
- ⚠️ **Yellow (70-85%)**: Storage space getting tight
- ⚠️ **Orange (85-95%)**: Critical, soon full
- ❌ **Red (95-100%)**: Disk almost full, system may hang

**Example:**
```
✓ Disk: 45%  ← Green, still 55% free
```

**What to do when red?**
1. Delete old log files
2. Remove unnecessary files
3. Install larger hard drive

#### 4. Uptime

**What is it?** How long the server has been running without restart.

**Rating:**
- ⚠️ **Yellow (< 7 days)**: Recently restarted (not necessarily bad)
- ✅ **Green (7-90 days)**: Stable, running well
- ⚠️ **Orange (> 90 days)**: Very long without restart (install updates!)

**Example:**
```
⚠ Uptime: 2d  ← Yellow, restarted 2 days ago
✓ Uptime: 45d ← Green, running stable for 45 days
```

**Why is this important?**
- **Very short (minutes/hours)**: Server just crashed or was restarted
- **Very long (> 3 months)**: Kernel updates were not applied (security risk!)

**Tip:** Plan a maintenance restart every 1-3 months for updates.

#### 5. Services

**What is it?** Are all important VPN services running?

**Rating:**
- ✅ **Green (All OK)**: WireGuard, CrowdSec, Suricata running
- ❌ **Red (Service Down)**: At least one service is offline

**Example:**
```
✓ Services: All OK  ← All services running
❌ Services: WireGuard Down  ← WireGuard is offline!
```

**What to do when red?**
1. Servers → [select server] → Overview → Check service status
2. Restart server (Button "Restart Services")
3. If problems persist: Check server logs

**Overall rating:**

At the bottom of the card you see:
```
4/5 checks passed  ← 4 out of 5 checks are green
```

**Meaning:**
- **5/5**: Perfect, everything green ✅
- **4/5**: One problem, see which one ⚠️
- **3/5 or less**: Multiple problems, check urgently ❌

---

### 4. Security (Purple/Violet)

```
┌─────────────────────────┐
│ Security                │
│                         │
│ Active Bans: 2         │
│ Alerts (1h): 5         │
│                         │
│ ↑ +2 bans today        │
└─────────────────────────┘
```

**What does the card show?**
- **Active Bans**: Number of currently blocked IP addresses
- **Alerts (1h)**: Security alerts from the last hour
- **Trend**: Change in security situation

**What does it mean?**
- **2 Active Bans**: 2 IP addresses are currently being blocked (e.g., after login attempts)
- **5 Alerts**: There were 5 security warnings in the last hour
- **↑ +2 bans today**: 2 new IPs blocked today

**Color meaning:**
- **Purple/Violet**: Security-relevant information
- **Trend Green**: More bans = more protection (positive in this context)
- **Trend Red**: Fewer bans = fewer attacks (also positive)

**Why is this important?**

**Normal situation:**
```
Active Bans: 0-10
Alerts (1h): 0-5
```
→ Normal internet background noise, individual port scans

**Increased activity:**
```
Active Bans: 10-50
Alerts (1h): 5-20
```
→ Light attack or automated scans, CrowdSec is working

**Attack in progress:**
```
Active Bans: 50+
Alerts (1h): 20+
```
→ Larger attack, check:
1. Security (sidebar) → Top Attackers
2. Alerts (sidebar) → Filter by last hour
3. Possibly activate geo-blocking

**Tip:** Click on the card to jump directly to the security overview.

---

## Live Status Indicator

In the top right of the dashboard header you see:

```
● Live   [↻]
```

### Live Dot (●)

**Green pulsing:**
- WebSocket connection active
- You receive real-time updates
- Data is automatically updated

**Red:**
- WebSocket connection interrupted
- No real-time updates
- You may be seeing outdated data

**What to do when red?**
1. Wait 10 seconds (reconnect attempt runs automatically)
2. If still red: Reload page (F5)
3. If still red: Check backend server

### Refresh Button (↻)

**What does the button do?**
Manually reloads all dashboard data.

**When to use?**
- After major changes (server added, interface deleted)
- If data appears outdated
- After prolonged inactivity

**Tip:** Usually not necessary, as live updates come automatically.

**During refresh:**
- Button shows rotating arrow (animation)
- Button is grayed out (disabled)
- After 2-5 seconds: New data loaded

---

## Bandwidth Traffic Diagram

Below the 4 statistics cards you see a large live diagram:

```
┌────────────────────────────────────────────────────────────┐
│ Bandwidth Traffic (Last 24h)                              │
├────────────────────────────────────────────────────────────┤
│                                                            │
│ 100 MB/s ┤                        ╱╲                      │
│          │                       ╱  ╲        ╱╲           │
│  50 MB/s ┤         ╱╲          ╱    ╲      ╱  ╲          │
│          │        ╱  ╲        ╱      ╲    ╱    ╲         │
│   0 MB/s ┴────────────────────────────────────────────    │
│          0h      6h      12h     18h     24h              │
│                                                            │
│  ─── RX (Download)   ─── TX (Upload)                     │
└────────────────────────────────────────────────────────────┘
```

### What does the diagram show?

**Time period:** Last 24 hours (calculated back from now)
**X-axis (horizontal):** Time (0h = now, 24h = 24 hours ago)
**Y-axis (vertical):** Bandwidth in MB/s (megabytes per second)

**Two lines:**
- **Blue line**: RX (Receive/Download) - data to VPN
- **Green line**: TX (Transmit/Upload) - data from VPN

### Recognizing typical patterns

#### Pattern 1: Office working hours

```
MB/s
100 ┤
    │              ╱───────╲
 50 ┤            ╱           ╲
    │         ╱                 ╲
  0 ┴────────────────────────────
    8h      12h      18h     22h

    Low → High → Low
```

**Meaning:**
- **Morning (8h)**: Traffic increases (employees start work)
- **Noon (12h-14h)**: High (full utilization)
- **Evening (18h+)**: Decreases (end of work day)
- **Night**: Minimal (only automatic backups)

**This is normal for:** Corporate VPN with standard working hours

#### Pattern 2: Consistently high

```
MB/s
100 ┤ ─────────────────────────
    │
 50 ┤
    │
  0 ┴────────────────────────────
    0h      6h      12h     18h
```

**Meaning:**
- Constant high traffic 24/7
- Server-to-server connection
- Backup jobs
- Data replication

**This is normal for:** Site-to-site VPN between data centers

#### Pattern 3: Peaks and valleys

```
MB/s
100 ┤  ╱╲    ╱╲       ╱╲
    │ ╱  ╲  ╱  ╲     ╱  ╲
 50 ┤╱    ╲╱    ╲   ╱    ╲
    │              ╲╱
  0 ┴────────────────────────────
```

**Meaning:**
- Irregular usage
- Multiple users with different working hours
- Occasional large downloads/uploads

**This is normal for:** VPN with international users or home office

#### Pattern 4: Sudden spike

```
MB/s
100 ┤           ┃
    │           ┃
 50 ┤           ┃
    │ ──────────┃──────────
  0 ┴────────────────────────────
```

**Meaning:**
- Large download/upload
- Backup job
- Data synchronization

**What to do?**
1. Check: Servers → [select server] → Monitoring → Bandwidth Details
2. Look: Which peer/client is causing traffic?
3. If unknown: Check Security/Alerts

**Warning:** If spike is very high and unexpected:
→ Could be data exfiltration (attacker downloading data)
→ Check Security Center and Alerts!

### How do I read the diagram?

**Example scenario:**

You currently see:
```
RX: 45 MB/s (blue)
TX: 15 MB/s (green)
```

**What does it mean?**
- **RX higher than TX**: Users are downloading more than uploading (normal for browsing, video streaming)
- **45 MB/s RX**: For example, 3 users watching HD video each (15 MB/s per stream)
- **15 MB/s TX**: Sending emails, small uploads

**RX and TX about equal:**
```
RX: 50 MB/s
TX: 48 MB/s
```
→ Video conference, screen sharing, or server-to-server sync

**TX higher than RX:**
```
RX: 10 MB/s
TX: 50 MB/s
```
→ Someone is uploading large files (cloud backup, file upload)

### Interactivity

**Hover (mouse over):**
- Tooltip appears with exact values for that moment
- Shows RX and TX separately

**Zoom (planned):**
- Click and drag to zoom into time range
- Double-click for zoom reset

**Tip:** If you want to see only a specific server:
→ Servers → [select server] → Monitoring → There's a server-specific bandwidth diagram

---

## Recent Security Alerts

Below the bandwidth diagram you see a table with the latest security alerts:

```
┌────────────────────────────────────────────────────────────┐
│ Recent Security Alerts (Last 1 Hour)                      │
├────────────────────────────────────────────────────────────┤
│ Time     | Source IP       | Type          | Severity    │
├──────────┼─────────────────┼───────────────┼─────────────┤
│ 14:32:15 | 185.220.101.23  | SSH Bruteforce| High        │
│ 14:28:42 | 45.142.212.61   | Port Scan     | Medium      │
│ 14:15:09 | 198.98.51.189   | HTTP Attack   | High        │
│ 14:05:33 | 192.241.234.167 | DNS Amplif.   | Critical    │
│ 13:58:21 | 104.244.78.53   | DDoS Attempt  | Critical    │
└────────────────────────────────────────────────────────────┘
```

### What does the table show?

**Columns:**
1. **Time**: When was the attack detected (HH:MM:SS)
2. **Source IP**: From which IP address did the attack come
3. **Type**: Type of attack
4. **Severity**: Severity level (Critical, High, Medium, Low)

### Understanding severity levels

**Critical - Red:**
```
❌ Critical
```
- **DDoS attack**: Attempt to bring down server
- **Exploit attempt**: Known vulnerability being exploited
- **SQL Injection**: Database attack
- **Remote Code Execution**: Attempt to execute code

**What to do?** Check immediately:
1. Alerts → View details
2. Security → Is IP blocked?
3. Check server logs

**High - Orange:**
```
⚠️ High
```
- **SSH Bruteforce**: Many login attempts
- **HTTP Attack**: Web server attack
- **Directory Traversal**: Attempt to read files

**What to do?** Check promptly (within 1 hour)

**Medium - Yellow:**
```
⚠ Medium
```
- **Port Scan**: Someone searching for open ports
- **Suspicious Traffic**: Unusual network traffic
- **Failed Login**: Individual failed logins

**What to do?** Check when convenient (end of day)

**Low - Blue:**
```
ℹ️ Low
```
- **Informational Alerts**: Normal network activity
- **Harmless Scans**: Standard internet background noise

**What to do?** Can be ignored (still logged)

### Understanding alert types

**SSH Bruteforce:**
```
Someone trying to log in via SSH with many passwords
```
**Why does this happen?** Automated bots scan the internet for SSH access
**Is it dangerous?** No, as long as:
- You have strong passwords
- CrowdSec blocks after 3-5 attempts
- Ideally: SSH key instead of password

**Port Scan:**
```
Someone checking which ports are open
```
**Why does this happen?** Reconnaissance = preparation for attack
**Is it dangerous?** No, but:
- Shows interest in your server
- Actual attack may follow
- CrowdSec automatically blocks aggressive scans

**HTTP Attack:**
```
Attack on web server (Apache, Nginx)
```
**Common types:**
- SQL Injection: `admin' OR '1'='1`
- XSS: `<script>alert('XSS')</script>`
- Path Traversal: `../../etc/passwd`

**Is it dangerous?** Depends:
- If you run a web server: Yes, check
- If not: Harmless, attacker finds nothing

**DDoS Attempt:**
```
Distributed Denial of Service - attempt to bring down server
```
**How does it work?** Many requests simultaneously → server overloaded
**Is it dangerous?** Yes, can be:
- Small DDoS: CrowdSec blocks automatically
- Large DDoS: External DDoS protection may be needed

**DNS Amplification:**
```
Abuse of your DNS server for DDoS attack against others
```
**How does it work?** Attacker forges source IP, uses your DNS for amplification
**Is it dangerous?** Yes:
- You become accomplice in DDoS attack
- Your IP can end up on blacklists
- DNS server should only respond to authorized clients

### How do I respond to alerts?

**Step-by-step:**

**1. View alert details**
- Click on the alert in the table
- Or: Alerts (sidebar) → Search for alert → Details

**2. Is the IP already blocked?**
- Security → Blocklists → Search for IP
- If YES: Good, CrowdSec has responded
- If NO: Block manually

**3. Is it a single incident or series?**
- Alerts → Filter by source IP
- If series: Possibly targeted attacks
- If single: Probably automated scan

**4. Does the attack come from one country?**
- Security → Countries Tab
- If many attacks from one country: Consider geo-blocking

**5. Are multiple servers affected?**
- Alerts → Filter by agent/server
- If only one: Local problem
- If all: Larger attack

**Tip:** Most alerts are "internet background noise" - automated scans that run constantly. CrowdSec blocks these automatically. You only need to act on Critical/High alerts.

---

## Dashboard Refresh

### Automatic refresh

**How often?**
- **Live data (WebSocket)**: Immediately on change
- **Statistics**: Every 30 seconds
- **Diagrams**: Every 60 seconds
- **Alerts**: Every 30 seconds

**What is updated?**
- Server count and status
- Bandwidth RX/TX in real-time
- System Health checks
- Security metrics
- Recent alerts list

### Manual refresh

**Refresh button (top right):**
```
[↻] Refresh
```

**Keyboard shortcut:**
```
F5  = Reload complete dashboard
```

**When to manually refresh?**
- After major changes (server added/removed)
- If live indicator is red
- If data appears inconsistent
- After extended tab switching in browser

---

## Dashboard Responsiveness (Mobile/Tablet)

The dashboard is responsive and adapts to different screen sizes:

### Desktop (> 1280px)
```
4 cards side by side
Wide diagram
Table with all columns
```

### Tablet (768px - 1280px)
```
2 cards per row
Diagram slightly narrower
Table scrollable horizontally
```

### Mobile (< 768px)
```
1 card per row (stacked vertically)
Diagram optimized for touch
Table simplified (fewer columns)
```

**Tip:** For optimal overview, use a desktop browser with at least 1920x1080 resolution.

---

## Common Dashboard Questions

### Why don't I see any data?

**Possible causes:**

**1. No server connected yet**
```
Servers: 0
Bandwidth: 0 MB/s
System Health: No data
```
→ Solution: Servers → Add Server → Add first server

**2. WebSocket connection interrupted**
```
● Live = Red
```
→ Solution: Reload page (F5)

**3. Server offline**
```
Servers: 3 → 0 (suddenly)
```
→ Solution: Servers → Check server status → Restart server

**4. Browser cache outdated**
```
Data seems outdated/frozen
```
→ Solution: Hard refresh (Ctrl+F5 or Cmd+Shift+R)

### Why is my bandwidth so high?

**Normal reasons:**
- Many users connected simultaneously
- Video conferences (Zoom, Teams, etc.)
- Cloud backups running
- Large downloads/uploads

**Unusual reasons:**
- Peer using VPN for torrents (against policy?)
- Compromised device uploading data
- DDoS attack causing traffic

**What to do?**
1. Servers → [select server] → Monitoring → Bandwidth Details
2. Look: Which peer is causing traffic?
3. Peers → [select peer] → Traffic Statistics
4. If suspicious: Temporarily disable peer

### Why is System Health red?

**Most common causes:**

**1. CPU at 100%**
→ Too many clients or attack
→ Solution: Increase server resources or distribute clients

**2. RAM at 95%+**
→ Server undersized
→ Solution: Install more RAM

**3. Disk at 98%+**
→ Hard drive full
→ Solution: Rotate logs, delete old files

**4. Service Down**
→ WireGuard or CrowdSec crashed
→ Solution: Restart service

**5. Uptime very short**
→ Server just crashed
→ Solution: Check logs, find cause

### How many security alerts are normal?

**Normal (no worries):**
```
Active Bans: 0-20
Alerts (1h): 0-10
Severity: Mostly Low/Medium
```

**Elevated (monitor):**
```
Active Bans: 20-100
Alerts (1h): 10-50
Severity: Mix of all
```

**Attack (act):**
```
Active Bans: 100+
Alerts (1h): 50+
Severity: Many High/Critical
```

**Tip:** A server on the internet will ALWAYS be scanned and attacked. This is normal. CrowdSec protects you automatically. You only need to act on unusually many Critical alerts.

---

## Dashboard Best Practices

### 1. Dashboard as monitoring screen

**Setup:**
- Large monitor (2nd screen)
- Browser in fullscreen mode (F11)
- Dashboard with auto-refresh (live updates)

**Benefit:**
- Constant overview of VPN status
- Immediate detection of problems
- Perfect for NOC (Network Operations Center)

### 2. Regular checks

**Morning (start of work):**
- System Health: Everything green?
- Server count: All online?
- Alerts: New Critical alerts overnight?

**Noon (lunch break):**
- Bandwidth: Traffic spikes noticeable?
- Security: Unusual activity?

**Evening (end of day):**
- Review alerts
- Document noticeable patterns

### 3. Alert triage

**Priority 1 (immediately):**
- Critical alerts
- System Health red
- Server offline

**Priority 2 (within 1h):**
- High alerts
- System Health orange
- Unusually high bandwidth

**Priority 3 (when convenient):**
- Medium alerts
- Review new bans

**Priority 4 (optional):**
- Low alerts
- Analyze statistic trends

### 4. Documentation

**Keep a log book:**
```
Date  | Time  | Event | Action | Result
------|-------|-------|--------|--------
24.10 | 14:30 | CPU   | Server | Resolved
      |       | 95%   | restart|
```

**Why?**
- Recognize patterns
- Identify recurring problems
- Capacity planning
- Compliance/Audit

---

**Next step:** Read "02_SERVERS.md" to learn how to add and manage servers.

**Version:** 1.0
**Date:** October 2025
