# Welcome to Privycs

## What is Privycs?

Privycs is a professional Enterprise VPN Management Platform that enables you to centrally manage and monitor secure VPN connections. With Privycs, you can:

- **Manage multiple VPN servers** centrally (WireGuard, OpenVPN, and Multi-Protocol)
- **Create VPN clients** (Peers) for your users and devices
- **Configure network routing** between different locations
- **Detect and defend against security threats** in real-time
- **Monitor and optimize system performance**

## Why is this important?

In today's connected world, secure communication is critical. Privycs provides you with:

- **Centralized Management**: All VPN servers and clients in one place
- **Real-time Monitoring**: See immediately what's happening in your network
- **Automated Security**: CrowdSec and Suricata protect you automatically
- **Professional Features**: Enterprise-grade VPN management without complexity

---

## Main Features Overview

### 1. Dashboard
Your central overview of the entire system:
- Real-time system health
- Number of active servers, interfaces, and peers
- Traffic statistics
- Current alerts and threats

**Where to find it?** Click "Dashboard" (house icon) in the left sidebar

### 2. Server Management
Manage your VPN servers (also called "Agents"):
- Add and configure servers
- Monitor server status in real-time
- Display system metrics (CPU, RAM, network)
- Adjust server configuration

**Where to find it?** Click "Servers" (server icon)

### 3. VPN Interfaces
WireGuard interfaces are your virtual network adapters:
- Create new VPN interfaces
- Full-Tunnel or Site-to-Site connections
- Configure IP addresses and DNS
- Start/stop interfaces

**Where to find it?** Click "Interfaces" (globe icon)

### 4. VPN Clients (Peers)
Peers are the end devices that connect to your VPN:
- Create new clients for users
- Generate QR codes for mobile devices
- Monitor client connections
- Traffic statistics per client

**Where to find it?** Click "Peers" (user icon)

### 5. Connectivity (Routing)
The intelligent routing system with 4 levels:
- **Networks**: Network definitions (e.g., "Munich Office 192.168.1.0/24")
- **Route Templates**: Routing templates (which networks communicate with each other)
- **Agent Groups**: Group servers for easier management
- **Assignments**: Assign routing templates to server groups

**Where to find it?** Click "Connectivity" (arrows icon)

### 6. Security
Monitor and control your network security:
- **CrowdSec**: Community-based threat detection
- **Suricata IDS**: Intrusion Detection System
- **Active Bans**: Currently blocked IP addresses
- **Geo-Blocking**: Country-based blocking

**Where to find it?** Click "Security" (shield icon)

### 7. Alerts
Centrally manage security alerts:
- Browse CrowdSec alerts
- Filter Suricata IDS alarms
- Analyze alert details
- View alert history

**Where to find it?** Click "Alerts" (bell icon)

### 8. User Management
Manage administrators and users:
- Create new users
- Assign roles and permissions
- Reset passwords
- Configure OAuth login (Google, GitHub, etc.)

**Where to find it?** Click "Users" (user group icon)

### 9. Access Control
Fine-grained access control:
- Which user can see what
- Which user can edit what
- Role-based access rights

**Where to find it?** Click "Access Control" (key icon)

### 10. Settings
System-wide configuration:
- **SSL/TLS**: Manage certificates
- **System**: Gateway URL, ports, etc.
- **OAuth**: Set up login providers
- **E-Mail**: SMTP for notifications
- **Tools**: Utilities like IP lookup

**Where to find it?** Click "Settings" (gear icon) at the bottom of the sidebar

---

## How do I navigate the system?

### The left sidebar

The sidebar is your main navigation:

```
┌─────────────────────────┐
│ Privycs                 │  ← Logo and title
│ Secure.Private.Simple.  │
├─────────────────────────┤
│ Dashboard         ●     │  ← Homepage (numbers show count)
│ Servers          [3]    │  ← 3 servers connected
│ Interfaces       [5]    │  ← 5 interfaces active
│ Peers            [12]   │  ← 12 clients connected
│ Users            [4]    │  ← 4 users in system
│ Access Control          │
│ Connectivity            │
│ Security         [2]    │  ← 2 active bans
│ Alerts           [5]    │  ← 5 new alerts
│ Analytics               │
│ Documentation           │  ← These help documents
├─────────────────────────┤
│ Settings                │  ← System settings
│ [Avatar] Admin          │  ← Your user profile
│ admin@example.com       │
└─────────────────────────┘
```

**Tip:** Click the arrow icon at the top left to minimize the sidebar and get more space.

### Tabs and subtabs

Many pages have multiple tabs:

**Example: Server Detail Page**
```
Server "vpn-gateway-01"
─────────────────────────────────────────
Overview | Config | Routing | Monitoring | Logs

When you click "Config", you see additional subtabs:
Endpoints | System | Monitoring | VPN | Firewall | Security | Routing | Drift | History
```

### Breadcrumbs navigation

At the top of many pages you see the current path:
```
Servers > vpn-gateway-01 > Config > VPN
```
Click on any part to go back.

---

## First Steps for New Administrators

### Step 1: Login

1. Open Privycs in your browser (e.g., https://privycs.your-company.com)
2. Enter your email and password
3. Click "Sign In"

**Tip:** Enable "Remember me" so you don't have to login every visit.

**Warning:** After 5 failed login attempts, your account will be temporarily locked.

### Step 2: Understand the Dashboard

After login, you land on the Dashboard. Here you see:

1. **System Health**: Green checkmarks = everything ok, yellow/red exclamation marks = problem
2. **Statistics Cards**: Show number of servers, clients, traffic
3. **Traffic Diagram**: Real-time traffic of all servers
4. **Current Alerts**: Security alerts from the last few hours

**Why is this important?** The Dashboard is your "control tower" - one glance shows you if everything is running or if you need to take action.

### Step 3: Add Your First Server

**Prerequisite:** You need a Linux server (Ubuntu 20.04+, Debian 11+, etc.)

1. Click "Servers" in the sidebar
2. Click the blue "Add Server" button
3. Enter a name (e.g., "vpn-gateway-01")
4. Copy the installation script
5. Run the script on your Linux server
6. Wait until the server shows as "Connected"

**Detailed instructions:** See document "02_SERVERS.md"

### Step 4: Create Your First VPN Interface

**Prerequisite:** At least one server must be connected

1. Click "Interfaces"
2. Click "Add Interface"
3. Select your server
4. Choose "WireGuard" as protocol
5. Enter a name (e.g., "client-vpn")
6. Choose "Full-Tunnel" as interface type
7. Configure:
   - **Interface Name**: wg0 (default)
   - **Listen Port**: 51820 (default)
   - **IP Address**: 10.8.0.1/24 (default)
   - **DNS**: 1.1.1.1, 1.0.0.1 (Cloudflare)
8. Click "Create & Deploy"

**Why is this important?** The interface is the "entrance door" to your VPN. Without an interface, no clients can connect.

**Detailed instructions:** See document "03_VPN_INTERFACES.md"

### Step 5: Create Your First Client (Peer)

**Prerequisite:** At least one interface must exist

1. Click "Peers"
2. Click "Add Peer"
3. Select the interface (e.g., "client-vpn")
4. Enter a name (e.g., "Laptop-Max-Mustermann")
5. Configure:
   - **IP Address**: 10.8.0.2/32 (next free IP)
   - **Allowed IPs**: 0.0.0.0/0, ::/0 (route everything over VPN)
6. Click "Create"
7. Download the configuration file or scan the QR code with your WireGuard app

**Why is this important?** Without a peer, no device can connect to your VPN.

**Detailed instructions:** See document "04_VPN_PEERS.md"

### Step 6: Monitor Security

1. Click "Security"
2. View the different tabs:
   - **Metrics**: Overview of bans, agents, alerts
   - **Blocklists**: Which IPs are blocked
   - **Top Attackers**: Who tries to attack most frequently
   - **Countries**: From which countries attacks come
3. Click "Alerts" for detailed security alerts

**Why is this important?** Privycs protects you automatically, but you should know what's happening.

**Detailed instructions:** See documents "06_SECURITY.md" and "07_ALERTS.md"

---

## Where to Find What - Quick Navigation

### "I want to add a new VPN server"
→ Servers (sidebar) → Add Server

### "I want to create a new VPN interface"
→ Interfaces (sidebar) → Add Interface

### "I want to create a new VPN client"
→ Peers (sidebar) → Add Peer

### "I want to see if all servers are online"
→ Dashboard (sidebar) → System Health card

### "I want to see how much traffic is running"
→ Dashboard → Bandwidth diagram at bottom

### "I want to see which attacks were blocked"
→ Security (sidebar) → Tab "Top Attackers"

### "I want to see all security alerts"
→ Alerts (sidebar)

### "I want to create a new administrator"
→ Users (sidebar) → Add User

### "I want to set up routing between locations"
→ Connectivity (sidebar) → Networks → Templates → Groups → Assignments

### "I want to upload SSL certificates"
→ Settings (bottom of sidebar) → SSL Configuration

### "I want to set up email notifications"
→ Settings → Email & SMTP Configuration

### "I want to look up an IP address"
→ Settings → Tools → IP Lookup Tool

### "I want to view server logs"
→ Servers → [select server] → Logs Tab

### "I want to see which firewall rules are active"
→ Servers → [select server] → Config → Firewall

### "I want to change my own password"
→ Click your avatar at bottom of sidebar → User Settings

---

## Live Status and Real-time Updates

### What does "Live" mean?

Privycs uses WebSocket connections for real-time updates. This means:

- **Server Status**: Updated automatically (every 30 seconds)
- **Traffic Statistics**: Displayed live in the dashboard
- **Alerts**: Appear immediately when a threat is detected
- **Peer Connections**: Show immediately when a client goes online/offline

### Live Indicator

At the top right of the dashboard you see:
```
● Live
```

- **Green dot**: WebSocket connection active, you see real-time data
- **Red dot**: Connection interrupted, data not updating live

**Tip:** If the dot is red, reload the page (F5).

---

## Frequently Asked Questions (FAQ)

### What is the difference between Server and Agent?

**Answer:** It's the same thing. We sometimes call it "Server", sometimes "Agent":
- **Server** = The physical or virtual Linux server
- **Agent** = The Privycs software running on the server

### What is the difference between Interface and Peer?

**Answer:**
- **Interface** = The VPN server (e.g., wg0), the "door" to your VPN
- **Peer** = A VPN client (laptop, phone, etc.) that comes through the "door"

Analogy: Interface = hotel entrance, Peers = hotel guests

### Why do I see no data in the dashboard?

**Possible causes:**
1. No server connected yet → Servers → Add Server
2. WebSocket connection interrupted → Reload page (F5)
3. Server offline → Servers → Check server status
4. No traffic yet → Wait for clients to connect

### How many servers can I connect?

**Answer:** Unlimited. Privycs is designed for enterprise environments with hundreds of servers.

### Can I have multiple WireGuard interfaces on one server?

**Answer:** Yes! You can have, for example:
- wg0 for employee VPN (Full-Tunnel)
- wg1 for Site-to-Site VPN (Munich location)
- wg2 for Site-to-Site VPN (Berlin location)

### How secure is Privycs?

**Answer:** Very secure:
- **WireGuard**: State-of-the-art VPN encryption
- **CrowdSec**: Community-based threat detection
- **Suricata IDS**: Intrusion Detection System
- **Auto-Ban**: Automatic blocking of attackers
- **TLS**: All connections encrypted
- **RBAC**: Role-based access control

---

## Keyboard Shortcuts (Recommended)

| Shortcut | Function |
|----------|----------|
| `F5` | Reload page |
| `Ctrl + K` | Open search (planned) |
| `Esc` | Close dialog |
| `Ctrl + ,` | Open settings |

**Tip:** In tables you can navigate with arrow keys.

---

## Need More Help?

### Documentation Structure

These help documents are organized as follows:

1. **00_START.md** ← You are here - Overview and introduction
2. **01_DASHBOARD.md** - Understanding and using the dashboard
3. **02_SERVERS.md** - Adding and managing servers
4. **03_VPN_INTERFACES.md** - Creating VPN interfaces
5. **04_VPN_PEERS.md** - Managing VPN clients (peers)
6. **05_ROUTING.md** - Routing system (4 levels)
7. **06_SECURITY.md** - Security monitoring
8. **07_ALERTS.md** - Alert management
9. **08_USERS.md** - User management
10. **09_SETTINGS.md** - System settings
11. **10_TROUBLESHOOTING.md** - Problem solving
12. **11_BEST_PRACTICES.md** - Best practices

### Support Channels

**Technical Support:** support@privycs.com
**Community Forum:** https://community.privycs.com (planned)
**GitHub Issues:** https://github.com/hoep/privycs/issues

---

## Next Steps

**Recommended order for new administrators:**

1. ✅ **START.md read** - This file (done!)
2. 📊 **DASHBOARD.md read** - Understand the dashboard
3. 🖥️ **SERVERS.md read** - Add your first server
4. 🌐 **VPN_INTERFACES.md read** - Create your first interface
5. 👥 **VPN_PEERS.md read** - Create your first client
6. 🔒 **SECURITY.md read** - Monitor security
7. 🛡️ **BEST_PRACTICES.md read** - Follow recommendations

**Tip:** Take 10-15 minutes per document. After about 2 hours you'll know all important functions.

---

## Glossary

| Term | Meaning |
|------|---------|
| **Agent** | Privycs software on a server (= Server) |
| **Interface** | WireGuard network adapter (e.g., wg0) |
| **Peer** | VPN client (laptop, phone, etc.) |
| **Full-Tunnel** | All internet traffic over VPN |
| **Site-to-Site** | VPN between two locations |
| **CIDR** | IP address range (e.g., 10.8.0.0/24) |
| **Allowed IPs** | Which IPs a peer can reach |
| **Listen Port** | Port on which VPN listens (e.g., 51820) |
| **Public Key** | Public WireGuard key |
| **Endpoint** | Server address + port (e.g., vpn.company.com:51820) |
| **Keepalive** | Interval for connection checks (seconds) |
| **CrowdSec** | Community-based threat detection |
| **Suricata** | Intrusion Detection System (IDS) |
| **IDS** | Intrusion Detection System |
| **IPS** | Intrusion Prevention System |
| **RBAC** | Role-Based Access Control |
| **SMTP** | Email sending protocol |
| **OAuth** | Login with Google, GitHub, etc. |
| **TLS/SSL** | Encryption protocol |

---

**Version:** 1.0
**Date:** October 2025
**For:** Privycs Enterprise VPN Management Platform

**Copyright © 2025-2026 Peter Hoellwarth.**
This documentation is part of Privycs and is provided under the same terms as
the software: the Elastic License 2.0 with a supplemental term. See the LICENSE
file distributed with Privycs.
