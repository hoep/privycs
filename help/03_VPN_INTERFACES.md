# VPN Interfaces

## What are WireGuard Interfaces?

A **WireGuard interface** is a virtual network interface on your server that serves as VPN entry point.

**Analogy:**
- Interface = Hotel entrance
- Peers = Hotel guests entering through the door
- Server = The hotel building itself

**Technical:**
An interface (e.g., `wg0`) is a network adapter with:
- Own IP range (e.g., 10.8.0.0/24)
- Own port (e.g., 51820 UDP)
- Public/private key pair
- List of peers (clients)

**Why is this important?** Without interface, clients cannot connect. The interface is the foundation for all VPN connections.

**Where to find this:** Click "Interfaces" in sidebar (globe icon) or go to `/interfaces`

---

## Understanding Interface Types

### 1. Full-Tunnel VPN (Road Warrior)

**What is this?**
The **entire** internet traffic of the client goes through VPN.

**When to use?**
- Home office employees
- Mobile devices (phone, laptop)
- Secure access to corporate resources
- Bypass geo-restrictions

**Configuration:**
```
Interface IP: 10.8.0.1/24
Allowed IPs (Client): 0.0.0.0/0, ::/0
DNS: 1.1.1.1

Meaning:
0.0.0.0/0 = All IPv4 traffic
::/0 = All IPv6 traffic
```

**Advantage:**
- Maximum security (everything encrypted)
- Central control over internet access
- Unified security policies

**Disadvantage:**
- High server load (high bandwidth)
- Slower for client (everything through VPN)
- Split-tunneling not possible

### 2. Site-to-Site VPN

**What is this?**
Connection between two **networks** (e.g., Munich office ↔ Berlin office).

**When to use?**
- Connect multiple company locations
- Connect datacenter with office
- Hybrid cloud setup

**Configuration:**
```
Munich Interface:
IP: 10.100.0.1/30
Allowed IPs: 192.168.1.0/24 (Berlin network)

Berlin Interface:
IP: 10.100.0.2/30
Allowed IPs: 192.168.2.0/24 (Munich network)

Result:
Munich (192.168.2.x) can reach Berlin (192.168.1.x)
```

**Advantage:**
- Transparent connection between locations
- Like one large LAN
- Resource sharing (file servers, printers, etc.)

**Disadvantage:**
- More complex routing configuration
- Both sides need static IPs or DynDNS

### 3. Split-Tunnel VPN

**What is this?**
Only **specific** traffic goes through VPN, rest directly to internet.

**When to use?**
- Access to corporate intranet, but internet normal
- Save bandwidth
- Optimize performance

**Configuration:**
```
Interface IP: 10.8.0.1/24
Allowed IPs (Client): 192.168.1.0/24, 10.0.0.0/8

Meaning:
Only traffic to 192.168.1.x and 10.x.x.x goes through VPN
Everything else (Google, YouTube, etc.) goes direct
```

**Advantage:**
- Lower server load
- Faster for client
- More flexible

**Disadvantage:**
- Less secure (only corporate traffic encrypted)
- Client can bypass VPN for corporate access

---

## Create Interface (Step-by-Step)

### Prerequisites

- At least one connected server
- Server status: Online
- WireGuard installed on server

### Step 1: Start Interface Wizard

1. Click **"Interfaces"** in sidebar
2. Click blue button **"Add Interface"** (top right)

You now see the interface wizard:

```
┌────────────────────────────────────────┐
│ Create VPN Interface                   │
├────────────────────────────────────────┤
│ Step 1 of 6: Select Server             │
└────────────────────────────────────────┘
```

### Step 2: Select Server

```
┌────────────────────────────────────────┐
│ Select Server                          │
├────────────────────────────────────────┤
│ ○ vpn-gateway-01    Munich    ● Online│
│ ○ vpn-gateway-02    Berlin    ● Online│
│ ○ vpn-gateway-03    Hamburg   ○ Offline│
│                                        │
│ [Cancel]                      [Next >] │
└────────────────────────────────────────┘
```

Select an **Online** server. You cannot select offline servers.

**Tip:** Choose server geographically close to your users (Munich for southern Germany, Berlin for northern Germany).

### Step 3: Choose Protocol

```
┌────────────────────────────────────────┐
│ Select VPN Protocol                    │
├────────────────────────────────────────┤
│ ● WireGuard (Recommended)              │
│   Modern, fast, secure                 │
│                                        │
│ ○ OpenVPN                              │
│   Legacy, broader device support       │
│                                        │
│ ○ Multi-Protocol                       │
│   Both WireGuard and OpenVPN           │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Recommendation:** Choose **WireGuard**.

**Why WireGuard?**
- Faster (up to 2x faster than OpenVPN)
- More secure (modern cryptography)
- Simpler (less configuration)
- Less code (smaller attack surface)

**When OpenVPN?**
- Old devices that don't support WireGuard
- Corporate environments with OpenVPN mandate
- TCP-based (works behind strict firewalls)

### Step 4: Choose Interface Type

```
┌────────────────────────────────────────┐
│ Select Interface Type                  │
├────────────────────────────────────────┤
│ ● Full-Tunnel (Road Warrior)           │
│   All client traffic through VPN       │
│   Use case: Remote employees, mobile   │
│                                        │
│ ○ Site-to-Site                         │
│   Connect two networks                 │
│   Use case: Office to office           │
│                                        │
│ ○ Split-Tunnel                         │
│   Only specific traffic through VPN    │
│   Use case: Corporate intranet access  │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

Choose based on your use case (see "Understanding Interface Types" above).

### Step 5: Basic Configuration

```
┌────────────────────────────────────────┐
│ Basic Configuration                    │
├────────────────────────────────────────┤
│ Interface Name: wg0                    │
│ (wg0, wg1, wg2, ...)                   │
│                                        │
│ Display Name: Client VPN               │
│ (Human-readable name)                  │
│                                        │
│ Listen Port: 51820                     │
│ (UDP port, 1024-65535)                 │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Interface Name:**
- Linux adapter name
- Must start with `wg`
- Standard: `wg0` (first interface), `wg1` (second), etc.
- **Important:** Must be unique on server

**Display Name:**
- Display name in Privycs
- Free choice, spaces allowed
- Examples: "Client VPN", "Site-to-Site Berlin", "Mobile Devices"

**Listen Port:**
- UDP port for WireGuard
- Standard: 51820
- Must be open on server firewall
- **Important:** Must be unique per server (not 2x 51820)

**Tip:** If you have multiple interfaces:
```
wg0 → Port 51820 (Client VPN)
wg1 → Port 51821 (Site-to-Site Berlin)
wg2 → Port 51822 (Site-to-Site Munich)
```

### Step 6: Network Configuration

```
┌────────────────────────────────────────┐
│ Network Configuration                  │
├────────────────────────────────────────┤
│ Interface IP Address:                  │
│ 10.8.0.1/24                            │
│ (Server IP in VPN network)             │
│                                        │
│ IP Range for Clients:                  │
│ 10.8.0.2 - 10.8.0.254                  │
│ (254 addresses available)              │
│                                        │
│ DNS Servers for Clients:               │
│ Primary:   1.1.1.1  (Cloudflare)       │
│ Secondary: 1.0.0.1  (Cloudflare)       │
│ [Change DNS]                           │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Interface IP Address:**
- Server's IP address in VPN network
- Must be in private IP range
- Standard: 10.8.0.1/24

**Common ranges:**
```
10.8.0.0/24   → 254 clients (small)
10.8.0.0/16   → 65,534 clients (large)
172.16.0.0/12 → Alternative to 10.x.x.x
```

**IP Range for Clients:**
- Automatically calculated from interface IP
- 10.8.0.1/24 → Clients get 10.8.0.2 to 10.8.0.254
- First IP (.1) is always the server
- Last IP (.255) is broadcast

**DNS Servers:**
- Which DNS servers clients should use
- **Cloudflare (1.1.1.1)**: Fast, private, recommended
- **Google (8.8.8.8)**: Fast, but Google tracks
- **Quad9 (9.9.9.9)**: Security-focused, blocks malware domains
- **Own DNS**: e.g., 192.168.1.1 (corporate DNS)

**Tip:** For split-tunnel VPN, use corporate DNS so internal domains resolve.

### Step 7: Advanced Options (optional)

```
┌────────────────────────────────────────┐
│ Advanced Options                       │
├────────────────────────────────────────┤
│ MTU: 1420                              │
│ (Maximum Transmission Unit)            │
│                                        │
│ Persistent Keepalive: 25 seconds       │
│ (Keep connection alive)                │
│                                        │
│ IP Forwarding:                         │
│ [✓] Enable IPv4 Forwarding             │
│ [✓] Enable IPv6 Forwarding             │
│                                        │
│ Firewall (NAT):                        │
│ [✓] Enable MASQUERADE for VPN traffic  │
│                                        │
│ [< Back]             [Create Interface]│
└────────────────────────────────────────┘
```

**MTU (Maximum Transmission Unit):**
- Maximum packet size
- Standard: 1420 (optimal for WireGuard)
- **Don't change** unless you know what you're doing
- Too large: Packets fragmented (slow)
- Too small: Overhead increases (slow)

**Persistent Keepalive:**
- How often client sends "I'm still here"
- Standard: 25 seconds (good)
- **Why?** Keeps connection through NAT/firewall open
- 0 = Off (only for server-to-server)
- 15-30 seconds = Normal (mobile/laptops)

**IP Forwarding:**
- MUST be enabled for VPN
- IPv4: For normal IPv4 clients
- IPv6: For IPv6 support

**MASQUERADE (NAT):**
- MUST be enabled for internet access
- Translates VPN IPs (10.8.0.x) to server IP
- Without MASQUERADE: Clients have no internet

**Warning:** All 4 options should be ENABLED (default).

### Step 8: Summary and Create

```
┌────────────────────────────────────────┐
│ Summary                                │
├────────────────────────────────────────┤
│ Server:        vpn-gateway-01          │
│ Protocol:      WireGuard               │
│ Type:          Full-Tunnel             │
│ Interface:     wg0                     │
│ Display Name:  Client VPN              │
│ Port:          51820 UDP               │
│ IP Address:    10.8.0.1/24             │
│ Client IPs:    10.8.0.2 - 10.8.0.254   │
│ DNS:           1.1.1.1, 1.0.0.1        │
│                                        │
│ [< Back]         [Create & Deploy]     │
└────────────────────────────────────────┘
```

Check all information. Click **"Create & Deploy"**.

**What happens now?**

```
[Privycs] Deploying interface...
[1/5] Generating WireGuard keys...        ✓
[2/5] Creating interface configuration... ✓
[3/5] Deploying to server...              ✓
[4/5] Starting WireGuard interface...     ✓
[5/5] Configuring firewall rules...       ✓

✅ Interface wg0 successfully deployed!

You can now add peers to this interface.
```

**Duration:** 10-30 seconds

---

## Interface List

After creation, you see your interface in the list:

```
┌──────────────────────────────────────────────────────────────┐
│ VPN Interfaces                          [Add Interface]      │
├──────────────────────────────────────────────────────────────┤
│ Name  Type        Server           IP          Port  Peers   │
├──────────────────────────────────────────────────────────────┤
│ wg0   Full-Tunnel vpn-gateway-01  10.8.0.1/24 51820 12 ● Up │
│ wg1   Site-to-Site vpn-gateway-01 10.9.0.1/30 51821  1 ● Up │
│ wg2   Split-Tunnel vpn-gateway-02 10.10.0.1/24 51820 5 ○ Down│
└──────────────────────────────────────────────────────────────┘
```

**Status symbols:**
- **● Up (Green)**: Interface running, receiving connections
- **○ Down (Gray)**: Interface stopped
- **⚠️ Warning (Yellow)**: Interface running but issues
- **❌ Error (Red)**: Interface failed

**Peer count:**
- How many clients configured on this interface
- **Active:** Green highlighted
- **Inactive:** Gray highlighted

---

## Interface Detail View

Click interface name for details:

```
┌──────────────────────────────────────────────────────────────┐
│ Interface: wg0 (Client VPN)          [Edit] [Delete] [Export]│
├──────────────────────────────────────────────────────────────┤
│ Overview | Peers | Configuration | Statistics | Logs         │
└──────────────────────────────────────────────────────────────┘
```

### Tab: Overview

**Interface information:**
```
┌─────────────────────────────────────┐
│ Interface Details                   │
├─────────────────────────────────────┤
│ Name:          wg0                  │
│ Display Name:  Client VPN           │
│ Server:        vpn-gateway-01       │
│ Type:          Full-Tunnel          │
│ Status:        ● Up                 │
│ Uptime:        45d 12h 34m          │
│                                     │
│ IP Address:    10.8.0.1/24          │
│ Listen Port:   51820 UDP            │
│ Public Key:    abc123def456...      │
│                                     │
│ Total Peers:   12                   │
│ Active Peers:  8                    │
│ Traffic RX:    234.5 GB             │
│ Traffic TX:    189.2 GB             │
└─────────────────────────────────────┘
```

**Actions:**
- **Start/Stop**: Start or stop interface
- **Restart**: Restart interface (when problems)
- **Rebuild**: Regenerate configuration

### Tab: Peers

List of all peers (clients) on this interface:

```
┌──────────────────────────────────────────────────────────────┐
│ Peers on wg0                                   [Add Peer]    │
├──────────────────────────────────────────────────────────────┤
│ Name           IP          Last Seen    RX      TX    Status │
├──────────────────────────────────────────────────────────────┤
│ laptop-max     10.8.0.2    1m ago      1.2 GB  0.8 GB ● On  │
│ iphone-sarah   10.8.0.3    5m ago      0.5 GB  0.2 GB ● On  │
│ macbook-tom    10.8.0.4    2h ago      0.1 GB  0.1 GB ○ Off │
└──────────────────────────────────────────────────────────────┘
```

**Details:** See document "04_VPN_PEERS.md"

### Tab: Configuration

**View configuration file:**

```
┌────────────────────────────────────────┐
│ WireGuard Configuration                │
├────────────────────────────────────────┤
│ [Interface]                            │
│ PrivateKey = aBcDeFgHiJkLmNoPqRsTuVwXyZ│
│ Address = 10.8.0.1/24                  │
│ ListenPort = 51820                     │
│ PostUp = iptables -A FORWARD -i wg0 ...│
│ PostDown = iptables -D FORWARD -i wg0..│
│                                        │
│ [Peer] # laptop-max                    │
│ PublicKey = xYzAbCdEfGhIjKlMnOpQrStUvW │
│ AllowedIPs = 10.8.0.2/32               │
│                                        │
│ [Peer] # iphone-sarah                  │
│ PublicKey = qWeRtYuIoPaSdFgHjKlZxCvBnM │
│ AllowedIPs = 10.8.0.3/32               │
│                                        │
│ [Download Config] [Copy to Clipboard]  │
└────────────────────────────────────────┘
```

**What for?**
- Debugging
- Manual configuration on server
- Import into other tools

### Tab: Statistics

**Traffic statistics:**

Shows charts for:
- Bandwidth (RX/TX over time)
- Active peers (count over time)
- Data volume per peer
- Uptime history

**Tip:** Use this for capacity planning. If constantly > 80% utilization, you need second interface or stronger server.

### Tab: Logs

**Interface-specific logs:**

```
2025-10-24 14:32:15 [INFO] Interface wg0 started
2025-10-24 14:32:10 [INFO] Peer laptop-max connected
2025-10-24 14:28:42 [WARN] High traffic: 850 Mbps
2025-10-24 14:15:09 [ERROR] Failed to add peer: Invalid key
2025-10-24 14:05:33 [INFO] Peer iphone-sarah disconnected
```

---

## Start/Stop Interface

### Stop Interface

**When?**
- Maintenance work
- Temporarily block access
- Change configuration

**How?**
1. Interfaces → [Select interface]
2. Click **"Stop"** button (top right)
3. Confirm

**What happens?**
- Interface shuts down
- All peers disconnected
- No new connections possible
- Configuration remains

**Warning:** Users immediately lose VPN connection!

### Start Interface

**How?**
1. Interfaces → [Select stopped interface]
2. Click **"Start"** button
3. Wait 5-10 seconds

**What happens?**
- Interface starts
- Peers can reconnect
- Firewall rules applied

---

## Export/Import Configuration

### Export

**What for?**
- Backup configuration
- Migration to other server
- Manual client configuration

**How?**
1. Interfaces → [Select interface]
2. Click **"Export"** button
3. File downloads: `wg0.conf`

**Content:**
```
[Interface]
PrivateKey = ...
Address = 10.8.0.1/24
ListenPort = 51820
...

[Peer]
PublicKey = ...
AllowedIPs = 10.8.0.2/32
...
```

### Import

**What for?**
- Adopt existing configuration
- Quick setup
- Migration from other VPN system

**How?**
1. Interfaces → **"Import Configuration"** button
2. Select `.conf` file
3. Privycs automatically parses file
4. Wizard pre-filled with values from file
5. Check values
6. **"Create & Deploy"**

**Tip:** Also works with configurations from other WireGuard systems.

---

## Common Problems

### Problem: Interface Won't Start

**Symptoms:**
- Status remains "Down"
- Logs show errors

**Solutions:**

**1. Port already in use:**
```
Error: Address already in use
```
→ Solution: Choose different port (e.g., 51821 instead of 51820)

**2. IP conflict:**
```
Error: RTNETLINK answers: File exists
```
→ Solution: Choose different IP range (e.g., 10.9.0.0/24)

**3. WireGuard not installed:**
```
Error: wireguard-tools not found
```
→ Solution: Server → Config → Services → Install WireGuard

### Problem: Clients Cannot Connect

**Checklist:**

1. **Interface running?**
   - Status must be "● Up"
   - If "Down": Start

2. **Firewall open?**
   - Port 51820 UDP must be reachable
   - Test: `nc -zvu SERVER_IP 51820`

3. **Correct endpoint address?**
   - Client config must have correct server IP
   - DNS name must resolve

4. **Peer added?**
   - Peer must be in interface peer list
   - Public keys must match

### Problem: VPN Connects But No Internet

**Cause 1: NAT not enabled**
```
Solution:
Interface → Config → "Enable MASQUERADE" activate
Restart interface
```

**Cause 2: IP forwarding disabled**
```
Solution:
Server → Config → VPN → Enable IP forwarding
```

**Cause 3: Firewall blocks**
```
Solution:
Server → Config → Firewall → Add FORWARD rule:
Source: 10.8.0.0/24
Action: ACCEPT
```

---

## Best Practices

### 1. Interface Planning

**Recommended structure:**
```
wg0 → Client VPN (employees)
      IP: 10.8.0.0/24
      Port: 51820

wg1 → Site-to-Site (location A)
      IP: 10.100.1.0/30
      Port: 51821

wg2 → Site-to-Site (location B)
      IP: 10.100.2.0/30
      Port: 51822

wg3 → Guest WiFi VPN (restricted)
      IP: 10.99.0.0/24
      Port: 51823
```

### 2. IP Ranges Don't Overlap

**Wrong:**
```
wg0: 10.8.0.0/24  ← Overlap!
wg1: 10.8.0.0/24  ← Overlap!
```

**Correct:**
```
wg0: 10.8.0.0/24
wg1: 10.9.0.0/24
```

### 3. Choose DNS Wisely

**For full-tunnel (entire internet through VPN):**
```
DNS: 1.1.1.1, 1.0.0.1 (Cloudflare - fast and private)
```

**For split-tunnel (only corporate network):**
```
DNS: 192.168.1.1 (corporate DNS - so internal domains resolve)
```

### 4. Documentation

Document each interface:
```
Interface: wg0
Purpose: Employee VPN for remote work
Created: 2025-10-01
Port: 51820
IP Range: 10.8.0.0/24 (254 IPs)
Max. Clients: 200 (reserve for growth)
DNS: Cloudflare (1.1.1.1)
Notes: Full-tunnel, all employees use this
```

---

**Next step:** Read "04_VPN_PEERS.md" to learn how to add clients (peers).

**Version:** 1.0
**Date:** October 2025
