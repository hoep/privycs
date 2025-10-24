# Server Management

## What is a Server/Agent in Privycs?

A **Server** (also called "Agent") is a Linux computer running the Privycs software. This server:

- Provides VPN connections (WireGuard, OpenVPN)
- Monitors security threats (CrowdSec, Suricata)
- Routes network traffic
- Sends metrics to Privycs central (CPU, RAM, traffic)

**Server Examples:**
- **VPN Gateway**: Main entry point for remote employees
- **Site Gateway**: Connects Munich office with Berlin office
- **Security Gateway**: Monitors and filters internet traffic
- **Routing Node**: Connects different networks

**Why is this important?** Without servers, you cannot provide VPN connections. Servers are the foundation of your VPN infrastructure.

**Where to find this:** Click "Servers" in the sidebar (server icon)

---

## Server Overview

### Server List

When you click "Servers", you see a table of all your servers:

```
┌──────────────────────────────────────────────────────────────┐
│ Servers                                          [Add Server] │
├──────────────────────────────────────────────────────────────┤
│ Name            Status    Location  CPU   RAM   Uptime       │
├─────────────────────────────────────────────────────────────┤
│ vpn-gateway-01  ● Online  Munich    35%   8%    45d 12h      │
│ vpn-gateway-02  ● Online  Berlin    42%   12%   23d 6h       │
│ vpn-gateway-03  ○ Offline Hamburg   -     -     -            │
└──────────────────────────────────────────────────────────────┘
```

### Column Descriptions

**Name:**
- Your chosen name for the server
- Should be unique and descriptive
- Examples: `vpn-gateway-01`, `munich-vpn`, `site-to-site-berlin`

**Status:**
- ● **Green (Online)**: Server connected and operational
- ○ **Gray (Offline)**: Server unreachable
- ⚠️ **Yellow (Warning)**: Server connected but issues (e.g., high CPU)
- ❌ **Red (Error)**: Server connected but critical errors

**Location:**
- Optional location name
- Helps with geographical organization
- Examples: Munich, Berlin, Datacenter-1, AWS-eu-central-1

**CPU:**
- Processor utilization in percent
- **Green (0-70%)**: Normal
- **Yellow (70-85%)**: Elevated
- **Red (85-100%)**: Critical

**RAM:**
- Memory utilization in percent
- Same color coding as CPU

**Uptime:**
- How long the server runs without restart
- Format: `XXd XXh` (days and hours)
- Example: `45d 12h` = 45 days and 12 hours

---

## Add Server (Step-by-Step)

### Prerequisites

**Before you begin, you need:**

1. **Linux Server** with:
   - Ubuntu 20.04+, Debian 11+, CentOS 8+, or Rocky Linux 8+
   - At least 2 CPU cores
   - At least 2GB RAM (4GB recommended)
   - At least 20GB disk space
   - Root access (sudo)

2. **Network Requirements:**
   - Public IP address (for VPN clients) or
   - Private IP (for site-to-site VPN)
   - Open firewall ports (see below)

3. **SSH Access:**
   - Access via SSH to the server
   - Root or sudo privileges

### Firewall Ports

**These ports must be open:**

| Port | Protocol | Purpose | Importance |
|------|----------|---------|------------|
| 51820 | UDP | WireGuard VPN | Critical |
| 1194 | UDP/TCP | OpenVPN (optional) | Optional |
| 443 | TCP | Privycs Agent → Gateway | Critical |
| 22 | TCP | SSH Management | Recommended |

**Warning:** Port 51820 and 443 are MANDATORY. Without these, the server cannot function.

### Step 1: Click Add Server Button

1. Go to: Servers (sidebar)
2. Click the blue button **"Add Server"** (top right)

You now see the "Add Server" dialog:

```
┌────────────────────────────────────────┐
│ Add Server                             │
├────────────────────────────────────────┤
│                                        │
│ Server Name: [________________]        │
│                                        │
│ Location (optional): [____________]    │
│                                        │
│ Description (optional):                │
│ [_________________________________]    │
│                                        │
│ [Cancel]            [Generate Script]  │
└────────────────────────────────────────┘
```

### Step 2: Enter Server Information

**Server Name (required):**
- Unique name for your server
- Letters, numbers, hyphens only
- No spaces, no special characters
- Examples: `vpn-gateway-01`, `munich-main`, `site-berlin`

**Location (optional):**
- Where is the server located?
- Examples: `Munich Office`, `AWS Frankfurt`, `Hetzner FSN1`
- Helps organize large server fleets

**Description (optional):**
- Additional information
- Examples: `Main VPN gateway for remote employees`, `Site-to-Site to Berlin HQ`

**Tip:** Choose descriptive names. In 6 months you won't remember what `server-01` was.

### Step 3: Generate Installation Script

Click **"Generate Script"**.

You now see the installation script:

```
┌──────────────────────────────────────────────────────────┐
│ Server Installation Script                              │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ Copy this script and run it on your Linux server:       │
│                                                          │
│ ┌────────────────────────────────────────────────────┐ │
│ │ curl -sSL https://privycs.example.com/install.sh | │ │
│ │ sudo bash -s -- \                                  │ │
│ │   --token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9... │ │
│ │   --gateway https://privycs.example.com            │ │
│ │   --name vpn-gateway-01                            │ │
│ └────────────────────────────────────────────────────┘ │
│                                                          │
│ Installation Token (valid for 24h):                     │
│ eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...                │
│                                                          │
│ [Copy Script]                              [Done]       │
└──────────────────────────────────────────────────────────┘
```

**Important:** This token is only valid for 24 hours. If you need more time, generate a new one.

### Step 4: Execute Script on Server

**On your Linux server:**

1. **Establish SSH connection:**
```bash
ssh root@your-server.example.com
```

2. **Execute installation script:**
```bash
curl -sSL https://privycs.example.com/install.sh | sudo bash -s -- \
  --token eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9... \
  --gateway https://privycs.example.com \
  --name vpn-gateway-01
```

3. **Installation runs:**
```
[Privycs] Installing Privycs Agent...
[1/8] Detecting system...                      ✓ Ubuntu 22.04
[2/8] Installing dependencies...               ✓ Done
[3/8] Installing WireGuard...                  ✓ Done
[4/8] Installing CrowdSec...                   ✓ Done
[5/8] Installing Suricata...                   ✓ Done
[6/8] Configuring Privycs Agent...             ✓ Done
[7/8] Connecting to Gateway...                 ✓ Connected
[8/8] Starting services...                     ✓ Running

✅ Privycs Agent successfully installed!

Server Name: vpn-gateway-01
Agent ID: agent-abc123def456
Gateway: https://privycs.example.com
Status: Connected ●

Next steps:
1. Check server status in Privycs Dashboard
2. Create WireGuard interfaces
3. Add VPN peers
```

**Tip:** Installation takes 3-5 minutes. Wait until all 8 steps complete.

### Step 5: Check Server Status

**In Privycs:**

1. Go to: Servers
2. Your new server should now appear as **"Online"** (green)
3. Click server name for details

**If server remains offline:**
- Wait 30 seconds (connection establishment takes time)
- Check firewall rules (port 443 TCP must be open)
- Check server logs: `sudo journalctl -u privycs-agent -f`

---

## Server Detail View

When you click a server name, you see the server detail page:

```
┌──────────────────────────────────────────────────────────────┐
│ Server: vpn-gateway-01                    [Edit] [Delete]    │
├──────────────────────────────────────────────────────────────┤
│ Overview | Config | Routing | Monitoring | Logs              │
├──────────────────────────────────────────────────────────────┤
│                                                              │
│  [Detail content by tab]                                     │
│                                                              │
└──────────────────────────────────────────────────────────────┘
```

### Tab 1: Overview

**What do you see here?**

#### Server Information
```
┌─────────────────────────────────────┐
│ Server Information                  │
├─────────────────────────────────────┤
│ Name:           vpn-gateway-01      │
│ Agent ID:       agent-abc123def456  │
│ Status:         ● Online            │
│ Location:       Munich Office       │
│ IP Address:     89.123.45.67        │
│ Hostname:       vpn-gw-01.local     │
│ Uptime:         45d 12h 34m         │
│ Last Seen:      2 minutes ago       │
└─────────────────────────────────────┘
```

**Status Meanings:**
- **● Online (Green)**: Server running, everything ok
- **○ Offline (Gray)**: Server unreachable for > 5 minutes
- **⚠️ Warning (Yellow)**: Server running but performance issues
- **❌ Error (Red)**: Server running but critical errors

**Last Seen:**
- **"Just now"**: Connection is live
- **"2 minutes ago"**: Last connection 2 minutes ago (still ok)
- **"15 minutes ago"**: Connection issues (check!)
- **"2 hours ago"**: Server probably offline

#### System Metrics
```
┌─────────────────────────────────────┐
│ System Metrics                      │
├─────────────────────────────────────┤
│ Operating System: Ubuntu 22.04 LTS  │
│ Kernel:          5.15.0-76-generic  │
│ Architecture:    x86_64             │
│                                     │
│ CPU:             Intel Xeon 4 Cores │
│ CPU Usage:       35% ✓              │
│                                     │
│ RAM:             16GB Total         │
│ RAM Usage:       8.9% (1.4GB) ✓     │
│                                     │
│ Disk:            100GB SSD          │
│ Disk Usage:      45% (45GB) ✓       │
│                                     │
│ Network:         eth0: 1 Gbps       │
└─────────────────────────────────────┘
```

**Tip:** Green checkmarks ✓ mean values are in normal range.

#### Installed Services
```
┌─────────────────────────────────────┐
│ Services Status                     │
├─────────────────────────────────────┤
│ Privycs Agent    ● Running          │
│ WireGuard        ● Running (wg0)    │
│ CrowdSec         ● Running          │
│ Suricata IDS     ● Running          │
│ iptables         ● Active (42 rules)│
└─────────────────────────────────────┘
```

**Service Status:**
- **● Running (Green)**: Service is running
- **○ Stopped (Gray)**: Service stopped (intentionally or error)
- **⚠️ Warning (Yellow)**: Service running but issues
- **❌ Failed (Red)**: Service crashed

**Actions on Failed:**
1. Click "Restart Service"
2. Wait 10 seconds
3. If still failed: Logs tab → find errors

#### VPN Interfaces
```
┌─────────────────────────────────────┐
│ VPN Interfaces                      │
├─────────────────────────────────────┤
│ wg0  ● Active  10.8.0.1/24  12 Peers│
│ wg1  ○ Down    10.9.0.1/24   0 Peers│
└─────────────────────────────────────┘
```

**What does this mean?**
- **wg0 Active**: Interface running, 12 clients connected
- **wg1 Down**: Interface exists but is stopped

**Tip:** Click interface to jump to interface detail page.

#### Current Peers
```
┌─────────────────────────────────────┐
│ Connected Peers                     │
├─────────────────────────────────────┤
│ laptop-max         Last seen: 1m ago│
│ iphone-sarah       Last seen: 5m ago│
│ macbook-tom        Last seen: 2h ago│
└─────────────────────────────────────┘
```

**Last Seen Meaning:**
- **< 3 minutes**: Peer is online
- **3-10 minutes**: Peer probably online (keepalive interval)
- **> 10 minutes**: Peer offline or sleeping

### Tab 2: Config (Configuration)

In Config tab you see **additional subtabs**:

```
Config
───────────────────────────────────────────────────────
Endpoints | System | Monitoring | VPN | Firewall | Security | Routing | Drift | History
```

#### Config → Endpoints

**What are Endpoints?**
The addresses where the server is reachable.

```
┌─────────────────────────────────────┐
│ Public Endpoints                    │
├─────────────────────────────────────┤
│ IPv4: 89.123.45.67                  │
│ IPv6: 2a01:4f8:c2c:123::1           │
│                                     │
│ DNS Name: vpn.example.com           │
│           vpn-gw-01.example.com     │
│                                     │
│ WireGuard Port: 51820 (UDP)         │
│ OpenVPN Port:   1194 (UDP)          │
└─────────────────────────────────────┘
```

**Why is this important?** VPN clients must know where to connect. Endpoint address is used in peer configuration.

**Typical Configuration:**
- **Fixed IP**: `89.123.45.67:51820`
- **DNS Name**: `vpn.example.com:51820` (better, because IP can change)
- **DynDNS**: `home-router.dyndns.org:51820` (for home servers)

#### Config → System

**System-wide settings:**

```
┌─────────────────────────────────────┐
│ System Configuration                │
├─────────────────────────────────────┤
│ Hostname: vpn-gw-01.local           │
│ Timezone: Europe/Berlin (UTC+2)     │
│ NTP Servers: 0.de.pool.ntp.org      │
│                                     │
│ Automatic Updates:                  │
│ [✓] Security Updates                │
│ [✓] Privycs Agent Updates           │
│ [ ] Kernel Updates (manual)         │
│                                     │
│ Monitoring Intervals:               │
│ Metrics: Every 30s                  │
│ Logs:    Every 60s                  │
│                                     │
│ [Save Configuration]                │
└─────────────────────────────────────┘
```

**Tip:** Always enable "Security Updates". Kernel updates should be done manually during maintenance windows.

#### Config → VPN

**WireGuard-specific settings:**

```
┌─────────────────────────────────────┐
│ VPN Configuration                   │
├─────────────────────────────────────┤
│ IP Forwarding:                      │
│ [✓] IPv4 Forwarding                 │
│ [✓] IPv6 Forwarding                 │
│                                     │
│ Default MTU: 1420                   │
│ Keepalive: 25 seconds               │
│                                     │
│ DNS Servers for Clients:            │
│ Primary:   1.1.1.1 (Cloudflare)     │
│ Secondary: 1.0.0.1 (Cloudflare)     │
│                                     │
│ [Save Configuration]                │
└─────────────────────────────────────┘
```

**IP Forwarding:** MUST be enabled, otherwise server cannot forward traffic.
**MTU:** Maximum Transmission Unit - standard 1420 for WireGuard (optimal)
**Keepalive:** How often clients send "I'm still here" (25s is good)

#### Config → Firewall

**Manage firewall rules:**

```
┌─────────────────────────────────────────────────────┐
│ Firewall Rules (iptables)                           │
├─────────────────────────────────────────────────────┤
│ [✓] Enable Firewall                                 │
│                                                     │
│ Default Policy:                                     │
│ INPUT:   DROP (Deny all, allow explicit)           │
│ FORWARD: DROP (Deny all, allow explicit)           │
│ OUTPUT:  ACCEPT (Allow all outgoing)               │
│                                                     │
│ ┌─────────────────────────────────────────────────┐│
│ │ Rule | Source      | Dest Port | Action        ││
│ ├──────┼─────────────┼───────────┼───────────────┤│
│ │ 1    | Any         | 22 (SSH)  | ACCEPT        ││
│ │ 2    | Any         | 51820 UDP | ACCEPT        ││
│ │ 3    | 10.8.0.0/24 | Any       | ACCEPT        ││
│ │ 4    | Any         | Any       | DROP (logged) ││
│ └─────────────────────────────────────────────────┘│
│                                                     │
│ NAT (MASQUERADE):                                   │
│ [✓] Enable NAT for VPN clients (10.8.0.0/24)       │
│                                                     │
│ [Add Rule]  [Import Rules]  [Export Rules]         │
└─────────────────────────────────────────────────────┘
```

**Important Default Rules:**
1. **SSH (22)**: So you can log in
2. **WireGuard (51820 UDP)**: So VPN works
3. **VPN Network (10.8.0.0/24)**: So clients have internet
4. **Default DROP**: Everything else is blocked (secure!)

**Warning:** If you delete rule 1 (SSH), you cannot log in anymore!

#### Config → Security

**CrowdSec and Suricata settings:**

```
┌─────────────────────────────────────┐
│ Security Configuration              │
├─────────────────────────────────────┤
│ CrowdSec:                           │
│ [✓] Enable CrowdSec                 │
│ [✓] Auto-Ban after 5 attempts       │
│ [✓] Share data with CrowdSec Cloud  │
│ Ban Duration: 4 hours               │
│                                     │
│ Suricata IDS:                       │
│ [✓] Enable Suricata                 │
│ [✓] Log all alerts                  │
│ [ ] Block mode (IPS)                │
│ Ruleset: ET Open + Custom           │
│                                     │
│ Geo-Blocking:                       │
│ [ ] Enable Geo-Blocking             │
│ Block Countries: [Select...]        │
│                                     │
│ [Save Configuration]                │
└─────────────────────────────────────┘
```

**Recommendations:**
- **CrowdSec**: Always enabled
- **Auto-Ban**: Yes, but not too strict (5 attempts is good)
- **Suricata IDS**: Yes, but block mode only if you know what you're doing
- **Geo-Blocking**: Only if needed (can lock out real users)

### Tab 3: Monitoring

**Real-time monitoring and metrics:**

```
┌──────────────────────────────────────────────────────────┐
│ System Monitoring                                        │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ CPU Usage (Last 24h)                                     │
│ ┌────────────────────────────────────────────────────┐  │
│ │ 100% ┤                    ╱╲                        │  │
│ │      │                   ╱  ╲                       │  │
│ │  50% ┤     ╱╲          ╱    ╲                      │  │
│ │      │    ╱  ╲        ╱      ╲                     │  │
│ │   0% ┴────────────────────────────────────────     │  │
│ └────────────────────────────────────────────────────┘  │
│                                                          │
│ RAM Usage (Last 24h)                                     │
│ [Similar chart]                                          │
│                                                          │
│ Network Traffic (Last 24h)                               │
│ [RX/TX chart]                                            │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

**What do you see?**
- **CPU spikes**: When was server busy?
- **RAM trends**: Is RAM continuously increasing? (memory leak?)
- **Network traffic**: When is peak traffic time?

**Tip:** Use these charts for capacity planning. If CPU often > 80%, you need a stronger server.

### Tab 4: Logs

**View server logs in real-time:**

```
┌──────────────────────────────────────────────────────────┐
│ Server Logs                          [Download] [Clear]  │
├──────────────────────────────────────────────────────────┤
│ Filter: [All Logs ▼] Search: [________________] [Filter] │
├──────────────────────────────────────────────────────────┤
│                                                          │
│ 2025-10-24 14:32:15 [INFO] WireGuard interface wg0 up   │
│ 2025-10-24 14:32:10 [INFO] Peer laptop-max connected    │
│ 2025-10-24 14:28:42 [WARN] High CPU usage: 87%          │
│ 2025-10-24 14:15:09 [ERROR] Failed to start wg1         │
│ 2025-10-24 14:05:33 [INFO] CrowdSec banned 45.142.212.x │
│                                                          │
└──────────────────────────────────────────────────────────┘
```

**Log Levels:**
- **[INFO]**: Normal information (e.g., "Peer connected")
- **[WARN]**: Warnings (e.g., "High CPU", "Slow DNS")
- **[ERROR]**: Errors (e.g., "Service failed", "Connection lost")
- **[CRITICAL]**: Critical errors (e.g., "Out of memory", "Disk full")

**Filter Options:**
- **All Logs**: Show everything
- **Privycs Agent**: Only agent logs
- **WireGuard**: Only VPN logs
- **CrowdSec**: Only security logs
- **Suricata**: Only IDS logs
- **System**: Only system logs (kernel, systemd)

**Tip:** When troubleshooting:
1. Filter to ERROR/CRITICAL
2. Narrow time range (e.g., last hour)
3. Search keywords (e.g., "failed", "error", peer name)

---

## Monitor Server Status

### Status Indicators

**Green (● Online):**
```
Everything ok:
- Server is connected
- All services running
- Metrics in normal range
- Last contact < 3 minutes
```

**Yellow (⚠️ Warning):**
```
Server running but:
- CPU/RAM > 80%
- Disk > 90%
- Service has issues
- Last contact 3-10 minutes
```

**Red (❌ Error):**
```
Critical issues:
- Important service crashed
- CPU/RAM > 95%
- Disk > 98%
- Massive errors in logs
```

**Gray (○ Offline):**
```
Server unreachable:
- Last contact > 10 minutes
- Network problem
- Server shut down
- Agent crashed
```

### Automatic Checks

Privycs automatically checks every 30 seconds:

1. **Connectivity**: Is server reachable?
2. **Services**: Are all services running?
3. **Resources**: CPU, RAM, disk in green range?
4. **VPN Status**: Are interfaces working?
5. **Security**: Are CrowdSec/Suricata running?

**When problems occur:**
- **Notification**: You receive a notification
- **Alert**: Alert is shown in alert center
- **Dashboard**: Server is marked as warning/error

---

## Remove Server

**Warning:** Removing a server is irreversible!

### Step-by-Step

1. **Open server detail:**
   - Servers → [Select server]

2. **Click Delete button:**
   - Top right: "Delete" button (red)

3. **Confirmation:**
```
┌────────────────────────────────────────┐
│ ⚠️ Delete Server                       │
├────────────────────────────────────────┤
│ Are you sure you want to delete this   │
│ server?                                │
│                                        │
│ Server: vpn-gateway-01                 │
│ Interfaces: 2 (will be deleted)        │
│ Peers: 12 (will be deleted)            │
│                                        │
│ This action cannot be undone!          │
│                                        │
│ Type server name to confirm:           │
│ [________________]                     │
│                                        │
│ [Cancel]              [Delete Server]  │
└────────────────────────────────────────┘
```

4. **Enter server name** to confirm

5. **Click "Delete Server"**

**What happens?**
- Server is removed from Privycs
- All interfaces on this server deleted
- All peers on these interfaces deleted
- Agent on server is **NOT** uninstalled

**After server deletion:**

**Option A: Also uninstall agent**
```bash
# On Linux server via SSH:
sudo /opt/privycs/uninstall.sh
```

**Option B: Re-add server later**
```bash
# Agent continues running, can be reconnected with new token
sudo /opt/privycs/agent reconnect --token NEW_TOKEN
```

---

## Troubleshooting: Server Offline

### Problem: Server Shows "Offline"

**Possible Causes and Solutions:**

#### Cause 1: Network Problem

**Symptoms:**
- Server was online, now suddenly offline
- Ping doesn't work: `ping 89.123.45.67`

**Solution:**
1. Check your internet connection
2. Check firewall (port 443 TCP must be open)
3. Check server firewall: `sudo ufw status` or `sudo iptables -L`

#### Cause 2: Privycs Agent Stopped

**Symptoms:**
- Server is reachable via SSH
- But Privycs shows "Offline"

**Solution:**
```bash
# SSH to server
ssh root@your-server.example.com

# Check agent status
sudo systemctl status privycs-agent

# If stopped: Start
sudo systemctl start privycs-agent

# Enable auto-start
sudo systemctl enable privycs-agent
```

#### Cause 3: Server Restarted

**Symptoms:**
- Uptime is very short (< 10 minutes)
- Server goes offline briefly, then online

**Solution:**
- Normal after update/maintenance
- Agent restarts automatically
- Wait 1-2 minutes

#### Cause 4: Too Little RAM

**Symptoms:**
- Server goes offline repeatedly
- Logs show "Out of memory"
- System very slow

**Solution:**
```bash
# Check RAM usage
free -h

# If > 90% full:
# Option A: Restart services (short-term)
sudo systemctl restart privycs-agent

# Option B: Install more RAM (long-term)
```

#### Cause 5: Disk Full

**Symptoms:**
- Disk usage 98%+
- Logs show "No space left on device"

**Solution:**
```bash
# Check disk usage
df -h

# Rotate log files
sudo journalctl --vacuum-time=7d

# Delete old logs
sudo find /var/log -type f -name "*.log" -mtime +30 -delete
```

### Problem: Server Doesn't Connect Initially

**After installation, server shows "Offline":**

#### Check 1: Installation Successful?

```bash
# On server:
sudo systemctl status privycs-agent

# Should show: active (running)
# If not: Check logs
sudo journalctl -u privycs-agent -n 50
```

#### Check 2: Gateway Reachable?

```bash
# On server:
curl https://privycs.example.com/health

# Should show: {"status":"ok"}
# If not: DNS/firewall problem
```

#### Check 3: Token Still Valid?

Token is only valid for 24h. If expired:
1. Privycs → Servers → [Server] → "Regenerate Token"
2. Enter new token on server:
```bash
sudo /opt/privycs/agent reconnect --token NEW_TOKEN
```

#### Check 4: Firewall Blocking?

```bash
# Test outgoing connection on port 443
nc -zv privycs.example.com 443

# Should show: Connection succeeded
# If not: Add firewall rule
```

---

## Best Practices for Server Management

### 1. Naming Convention

**Recommended naming scheme:**
```
[function]-[location]-[number]

Examples:
vpn-gateway-munich-01
vpn-gateway-berlin-02
site-to-site-aws-01
security-gateway-office-01
```

**Why?** In 6 months with 20 servers, you'll still know what's what.

### 2. Regular Updates

**Update schedule:**
```
Daily:     Security updates (automatic)
Weekly:    Privycs agent updates (automatic)
Monthly:   Kernel updates (manual, maintenance window)
```

**Plan maintenance windows:**
- Every 1st Sunday of month, 2:00 AM
- Inform users beforehand
- Backup before update
- Have rollback plan ready

### 3. Set Up Monitoring

**What to monitor?**
- CPU > 80% for > 10 minutes → Alert
- RAM > 90% → Alert
- Disk > 85% → Warning, > 95% → Alert
- Server offline > 5 minutes → Alert

**Email notifications:**
Settings → Email & SMTP → Enable notifications

### 4. Backup Strategy

**What to backup?**
```
/etc/privycs/          - Configuration
/etc/wireguard/        - WireGuard configs
/var/lib/crowdsec/     - CrowdSec data
```

**How often?**
- Daily: Automatic backup
- Before updates: Manual backup
- Retention: 30 days

**Backup command:**
```bash
sudo /opt/privycs/scripts/backup.sh
```

### 5. Security Hardening

**Minimum measures:**
```
[✓] SSH only with key (no password)
[✓] Firewall enabled (only necessary ports open)
[✓] Automatic security updates
[✓] Fail2ban or CrowdSec
[✓] Root login disabled
[✓] Regular log analysis
```

**Recommended measures:**
```
[✓] 2FA for SSH
[✓] Intrusion detection (Suricata)
[✓] File integrity monitoring (AIDE)
[✓] SELinux or AppArmor
[✓] VPN for management (no direct SSH from internet)
```

### 6. Documentation

**Document per server:**
```
Server: vpn-gateway-munich-01
─────────────────────────────
IP:        89.123.45.67
Provider:  Hetzner
Location:  Hetzner FSN1-DC14
vCPU:      4 Cores
RAM:       8GB
Disk:      80GB SSD
OS:        Ubuntu 22.04 LTS

Purpose:   VPN gateway for remote employees
Contact:   Max Mustermann (max@example.com)
SSH-Key:   /keys/vpn-gw-munich-01.pem

Interfaces:
- wg0: Client VPN (10.8.0.0/24)
- wg1: Site-to-Site Berlin (10.9.0.0/24)

Maintenance:
Last updates: 2025-10-01
Next maintenance: 2025-11-03 02:00
```

---

## Frequently Asked Questions

### How many servers can I have?

**Answer:** Unlimited. Privycs scales horizontally. Large installations have 100+ servers.

### Can I run servers in cloud?

**Answer:** Yes! Works with:
- AWS EC2
- Azure VMs
- Google Cloud Compute
- Hetzner Cloud
- DigitalOcean Droplets
- Own servers (on-premise)

### Does every server need a public IP?

**Answer:** Depends:
- **VPN gateway for clients**: Yes, public IP required
- **Site-to-site in internal network**: No, private IP sufficient
- **Behind NAT**: Possible, but set up port forwarding

### Can I use Windows Server?

**Answer:** No, currently Linux only:
- Ubuntu 20.04+
- Debian 11+
- CentOS 8+ / Rocky Linux 8+
- Fedora 35+
- Arch Linux (experimental)

**Planned:** Windows Server support for version 2.1

### How much RAM does a server need?

**Answer:** Depends on usage:
```
Small installation (1-10 peers):
- Minimum: 1GB RAM
- Recommended: 2GB RAM

Medium installation (10-100 peers):
- Minimum: 2GB RAM
- Recommended: 4GB RAM

Large installation (100-1000 peers):
- Minimum: 4GB RAM
- Recommended: 8-16GB RAM

Enterprise (1000+ peers):
- Minimum: 8GB RAM
- Recommended: 16-32GB RAM
```

### Can I rename server afterwards?

**Answer:** Yes:
1. Servers → [Server] → Edit button
2. Enter new name
3. Save

**Warning:** Configuration files on server do not change automatically.

---

**Next step:** Read "03_VPN_INTERFACES.md" to learn how to create VPN interfaces.

**Version:** 1.0
**Date:** October 2025
