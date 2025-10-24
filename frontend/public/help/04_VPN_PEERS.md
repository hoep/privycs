# Manage VPN Clients (Peers)

## What are Peers?

A **Peer** is a client device (laptop, phone, tablet, etc.) that connects to your VPN.

**Analogy:**
- Interface = Hotel entrance
- Peer = Hotel guest with room key
- Public Key = The room key (unique per guest)

**Technical:**
A peer has:
- Own VPN IP address (e.g., 10.8.0.2/32)
- Public/private key pair (WireGuard identity)
- Allowed IPs (which networks it can reach)
- Optional: Endpoint (for site-to-site)

**Why is this important?** Without peer, users cannot connect to VPN. Each user needs their own peer.

**Where to find this:** Click "Peers" in sidebar (user icon) or go to `/peers`

---

## Peer List

```
┌──────────────────────────────────────────────────────────────┐
│ VPN Peers                                      [Add Peer]    │
├──────────────────────────────────────────────────────────────┤
│ Name        Interface  IP         Last Seen    Status  ⚡    │
├──────────────────────────────────────────────────────────────┤
│ laptop-max  wg0        10.8.0.2   Just now     ● Online [✓] │
│ iphone-sara wg0        10.8.0.3   5m ago       ● Online [✓] │
│ macbook-tom wg0        10.8.0.4   2h ago       ○ Offline [ ]│
│ site-berlin wg1        10.9.0.2   Just now     ● Online [✓] │
└──────────────────────────────────────────────────────────────┘
```

**Columns:**
- **Name**: Your chosen name (e.g., "laptop-max-mustermann")
- **Interface**: On which interface (wg0, wg1, etc.)
- **IP**: VPN IP of peer
- **Last Seen**: When was last connection
- **Status**: Online (green) or Offline (gray)
- **⚡ (Actions)**: Quick-actions (Edit, Delete, Download Config)

**Last Seen Meaning:**
- **"Just now"** / **< 3 min**: Peer definitely online
- **3-10 min**: Peer probably online (keepalive interval)
- **> 10 min**: Peer offline or device sleeping

---

## Add Peer (Step-by-Step)

### Prerequisites

- At least one interface must exist
- Interface must be "Up" (active)
- Free IP address available in interface range

### Step 1: Add Peer Button

1. Click **"Peers"** in sidebar
2. Click **"Add Peer"** (blue button top right)

### Step 2: Select Interface

```
┌────────────────────────────────────────┐
│ Create Peer                            │
├────────────────────────────────────────┤
│ Select Interface:                      │
│ ● wg0 - Client VPN (10.8.0.0/24)      │
│   12 peers, 242 IPs free              │
│                                        │
│ ○ wg1 - Site-to-Site (10.9.0.0/30)    │
│   1 peer, 1 IP free                   │
│                                        │
│ [Cancel]                      [Next >] │
└────────────────────────────────────────┘
```

Select interface where peer should connect.

**Tip:** "IPs free" shows how many clients can still be added.

### Step 3: Basic Information

```
┌────────────────────────────────────────┐
│ Peer Information                       │
├────────────────────────────────────────┤
│ Peer Name: *                           │
│ [laptop-max-mustermann]                │
│ (Unique, descriptive name)             │
│                                        │
│ Description (optional):                │
│ [Max Mustermann's work laptop]         │
│                                        │
│ User Assignment (optional):            │
│ [Select User...]  ▼                    │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**Peer Name (required):**
- Unique name for peer
- Letters, numbers, hyphens only
- No spaces, no special characters
- **Recommendation**: `device-firstname-lastname`
  - `laptop-max-mustermann`
  - `iphone-sarah-schmidt`
  - `macbook-tom-weber`

**Description:**
- Optional description
- Examples:
  - "Max Mustermann's work laptop (ThinkPad X1)"
  - "Sarah's iPhone 13 Pro"
  - "Tom's MacBook Pro for home office"

**User Assignment:**
- Which user owns this peer?
- Optional but recommended for audit trail
- Enables later filtering: "Show all peers of Max"

### Step 4: IP Configuration

```
┌────────────────────────────────────────┐
│ IP Configuration                       │
├────────────────────────────────────────┤
│ VPN IP Address:                        │
│ ● Auto-assign next free IP             │
│   Suggested: 10.8.0.2/32               │
│                                        │
│ ○ Manual IP selection                  │
│   IP: [10.8.0.__]/32                   │
│                                        │
│ Allowed IPs (Routing):                 │
│ [0.0.0.0/0, ::/0]                      │
│                                        │
│ Presets: [Full Tunnel ▼]              │
│                                        │
│ [< Back]                      [Next >] │
└────────────────────────────────────────┘
```

**VPN IP Address:**

**Option A: Auto-assign (Recommended)**
- Privycs automatically chooses next free IP
- No conflicts possible
- Simple and fast

**Option B: Manual**
- You choose specific IP
- Useful for:
  - Site-to-site (fixed IPs for servers)
  - Special firewall rules per IP
  - IP-based access control

**Warning:** When manual:
- IP must be in interface range (10.8.0.0/24 → 10.8.0.2-254)
- IP must not be already assigned
- IP .1 is always the server (don't use)

**Allowed IPs (Routing):**

Determines which networks peer can reach via VPN.

**Presets:**

**1. Full Tunnel** (all traffic through VPN):
```
Allowed IPs: 0.0.0.0/0, ::/0

Meaning:
0.0.0.0/0 = Entire IPv4 internet
::/0 = Entire IPv6 internet

Result:
All internet connections go through VPN
```

**2. Split Tunnel** (only corporate network through VPN):
```
Allowed IPs: 192.168.1.0/24, 10.0.0.0/8

Meaning:
Only traffic to 192.168.1.x and 10.x.x.x goes through VPN
Everything else (Google, YouTube, etc.) goes direct

Result:
Access to corporate intranet, but internet stays fast
```

**3. Custom** (own definition):
```
Allowed IPs: 192.168.1.0/24, 172.16.0.0/12

You determine exactly which networks are reachable
```

**Tip:** For normal remote employees: "Full Tunnel" for maximum security.

### Step 5: Advanced Options

```
┌────────────────────────────────────────┐
│ Advanced Options                       │
├────────────────────────────────────────┤
│ Persistent Keepalive:                  │
│ [25] seconds                           │
│ (0 = disabled, 15-30 recommended)      │
│                                        │
│ Endpoint (for Site-to-Site):           │
│ [____________________]                 │
│ (Leave empty for client peers)         │
│                                        │
│ Pre-Shared Key (PSK):                  │
│ [✓] Generate PSK (quantum-resistant)   │
│                                        │
│ Expiry (optional):                     │
│ [ ] Peer expires on: [Select Date]     │
│                                        │
│ [< Back]              [Create Peer]    │
└────────────────────────────────────────┘
```

**Persistent Keepalive:**
- How often peer sends "I'm still here" signal
- **0**: Off (only for site-to-site server-to-server)
- **15-30**: Normal (mobile devices, laptops)
- **< 15**: Very frequent (more battery drain)
- **> 30**: Rare (VPN may disconnect on NAT)

**Recommendation:** 25 seconds (default)

**Endpoint:**
- Only relevant for site-to-site VPN
- Format: `server-ip:port` (e.g., `89.123.45.67:51820`)
- For normal client peers: **Leave empty**

**Pre-Shared Key (PSK):**
- Additional encryption (besides WireGuard keys)
- **Post-Quantum Security**: Protects against future quantum computers
- **Recommendation**: Enable (no disadvantage, more security)

**Expiry:**
- Peer expires after date
- Useful for:
  - Temporary employees (interns)
  - Guests with time-limited access
  - Test accounts
- Peer automatically disabled after expiration

### Step 6: Summary

```
┌────────────────────────────────────────┐
│ Summary                                │
├────────────────────────────────────────┤
│ Name:          laptop-max-mustermann   │
│ Interface:     wg0 (Client VPN)        │
│ VPN IP:        10.8.0.2/32             │
│ Allowed IPs:   0.0.0.0/0, ::/0         │
│ Keepalive:     25 seconds              │
│ PSK:           Enabled                 │
│                                        │
│ Configuration will be auto-generated   │
│                                        │
│ [< Back]              [Create Peer]    │
└────────────────────────────────────────┘
```

Click **"Create Peer"**.

**What happens?**
```
[Privycs] Creating peer...
[1/4] Generating WireGuard keys...        ✓
[2/4] Assigning IP address...             ✓
[3/4] Adding peer to interface...         ✓
[4/4] Generating client configuration...  ✓

✅ Peer created successfully!

Download configuration:
[QR Code]  [Download .conf]  [Copy to Clipboard]
```

---

## Download Peer Configuration

After creation, you see 3 options:

### Option 1: QR Code

```
┌────────────────────────────────────────┐
│ QR Code for Mobile Devices            │
├────────────────────────────────────────┤
│                                        │
│     ████ ▄▄▄▄▄ █▀█ █▄█▀▀ ▄▄▄▄▄ ████   │
│     ████ █   █ █▄▀ ▀█▀█▀ █   █ ████   │
│     ████ █▄▄▄█ ▀ █ ▄ ██▀ █▄▄▄█ ████   │
│     ...                                │
│                                        │
│ Scan with WireGuard app:               │
│ 1. Open WireGuard app on phone         │
│ 2. Tap "+" → "Scan QR Code"            │
│ 3. Scan this code                      │
│ 4. Name tunnel and save                │
│                                        │
│ [Download PNG]                         │
└────────────────────────────────────────┘
```

**For:** iPhone, Android phones
**App:** WireGuard (free in App Store / Play Store)

**Step-by-step (phone):**
1. Open WireGuard app
2. "+" button → "Create from QR code"
3. Point camera at QR code
4. Tunnel name: "Company VPN" (or own name)
5. "Create Tunnel" → Done!

**Tip:** Save QR code as PNG and send via email to user (secure, contains private key - only send encrypted or hand over personally).

### Option 2: Download .conf File

**For:** Windows, macOS, Linux laptops/desktops

**File:** `laptop-max-mustermann.conf`

**Content:**
```
[Interface]
PrivateKey = cOmPlExPrIvAtEkEy123456789aBcDeF=
Address = 10.8.0.2/32
DNS = 1.1.1.1, 1.0.0.1

[Peer]
PublicKey = sErVeRpUbLiCkEy987654321FeDcBa=
PresharedKey = pSkKeY111222333444555666777888=
Endpoint = vpn.example.com:51820
AllowedIPs = 0.0.0.0/0, ::/0
PersistentKeepalive = 25
```

**Installation on computer:**

**Windows:**
1. Install WireGuard for Windows (wireguard.com/install/)
2. Open WireGuard
3. "Import Tunnel(s) from File"
4. Select `.conf` file
5. Click "Activate"

**macOS:**
1. Install WireGuard for macOS (App Store)
2. Open WireGuard
3. "Import Tunnel from File"
4. Select `.conf` file
5. Toggle to "On"

**Linux:**
1. Install WireGuard: `sudo apt install wireguard`
2. Copy config: `sudo cp laptop-max.conf /etc/wireguard/wg0.conf`
3. Start VPN: `sudo wg-quick up wg0`
4. Auto-start: `sudo systemctl enable wg-quick@wg0`

### Option 3: Copy to Clipboard

Copies configuration to clipboard. Useful for:
- Paste into email (encrypted!)
- Manually create .conf file
- Troubleshooting

**Warning:** Private key is included! Don't share in public channels!

---

## Monitor Peer Status

### Peer Detail View

Click peer name for details:

```
┌──────────────────────────────────────────────────────────────┐
│ Peer: laptop-max-mustermann           [Edit] [Delete] [⚙️]   │
├──────────────────────────────────────────────────────────────┤
│ Overview | Traffic | Configuration | Activity Log            │
└──────────────────────────────────────────────────────────────┘
```

### Tab: Overview

```
┌─────────────────────────────────────┐
│ Peer Information                    │
├─────────────────────────────────────┤
│ Name:          laptop-max-mustermann│
│ User:          Max Mustermann       │
│ Interface:     wg0 (Client VPN)     │
│ VPN IP:        10.8.0.2/32          │
│ Status:        ● Online             │
│ Public Key:    abc123...            │
│                                     │
│ Connection Details:                 │
│ Endpoint:      78.54.123.45:43210   │
│               (Client's real IP)    │
│ Last Handshake: 45 seconds ago      │
│ Online Since:  Oct 24, 14:32        │
│ Session Time:  2h 15m               │
│                                     │
│ Traffic (Current Session):          │
│ Received (RX): 245.8 MB             │
│ Sent (TX):     189.2 MB             │
│ Total:         435.0 MB             │
│                                     │
│ Traffic (All Time):                 │
│ Total RX:      12.4 GB              │
│ Total TX:       8.9 GB              │
│ Total:         21.3 GB              │
└─────────────────────────────────────┘
```

**Status Indicators:**

**● Online (Green):**
- Last handshake < 3 minutes
- Peer actively sending traffic
- Connection stable

**⚠️ Idle (Yellow):**
- Last handshake 3-10 minutes
- Connection exists but no traffic
- Normal for inactive devices

**○ Offline (Gray):**
- Last handshake > 10 minutes
- Peer disconnected VPN
- Device turned off or lost WiFi

**Endpoint:**
- Client's real IP address (behind NAT)
- Changes on location change (e.g., home → office)
- Port is random (NAT port)

**Last Handshake:**
- When was last communication
- WireGuard sends regular keepalive (every 25s)
- < 1 minute = Definitely active
- 1-3 minutes = Probably active
- > 3 minutes = Idle or offline

### Tab: Traffic

**Traffic charts:**

```
┌──────────────────────────────────────────────────────────────┐
│ Traffic Statistics                                           │
├──────────────────────────────────────────────────────────────┤
│ Bandwidth (Last 24h)                                         │
│ ┌────────────────────────────────────────────────────────┐  │
│ │ 10 MB/s ┤              ╱╲                               │  │
│ │         │             ╱  ╲                              │  │
│ │  5 MB/s ┤   ╱╲      ╱    ╲      ╱╲                     │  │
│ │         │  ╱  ╲    ╱      ╲    ╱  ╲                    │  │
│ │  0 MB/s ┴─────────────────────────────────────────     │  │
│ │         0h    6h    12h   18h   24h                    │  │
│ └────────────────────────────────────────────────────────┘  │
│                                                              │
│ Total Data Transfer (Last 30 Days)                          │
│ ┌────────────────────────────────────────────────────────┐  │
│ │ Day      RX       TX       Total                       │  │
│ ├──────────────────────────────────────────────────────┤  │
│ │ Oct 24   1.2 GB   0.8 GB   2.0 GB                     │  │
│ │ Oct 23   0.9 GB   0.5 GB   1.4 GB                     │  │
│ │ Oct 22   1.5 GB   1.1 GB   2.6 GB                     │  │
│ │ ...                                                    │  │
│ └────────────────────────────────────────────────────────┘  │
└──────────────────────────────────────────────────────────────┘
```

**Usage:**
- Detect traffic patterns
- Identify heavy users
- Capacity planning

**Typical Values:**
- **Office work**: 0.5-2 GB/day
- **Video conferences**: 2-5 GB/day
- **Streaming**: 5-20 GB/day
- **Torrents**: 50+ GB/day (against policy?)

### Tab: Configuration

Shows peer configuration (as above in "Download .conf").

**Actions:**
- **Re-download**: Download config again
- **QR Code**: Generate QR code again
- **Reset Keys**: Generate new keys (old config invalid!)

### Tab: Activity Log

```
┌──────────────────────────────────────────────────────────────┐
│ Activity Log                                                 │
├──────────────────────────────────────────────────────────────┤
│ 2025-10-24 16:45:22 [INFO] Peer disconnected                │
│ 2025-10-24 14:32:15 [INFO] Peer connected from 78.54.123.45 │
│ 2025-10-24 14:30:10 [INFO] Peer added to interface wg0      │
│ 2025-10-23 18:12:05 [INFO] Peer disconnected                │
│ 2025-10-23 08:45:33 [INFO] Peer connected from 78.54.123.45 │
└──────────────────────────────────────────────────────────────┘
```

**What is logged?**
- Peer added/deleted
- Connections (connect/disconnect)
- IP changes (roaming)
- Configuration changed
- Errors (e.g., auth failed)

**Tip:** Use this for troubleshooting or compliance (who connected when?).

---

## Edit Peer

### What Can Be Changed?

**Changeable:**
- ✅ Name
- ✅ Description
- ✅ User assignment
- ✅ Allowed IPs
- ✅ Keepalive
- ✅ Expiry date
- ✅ Enabled/disabled status

**NOT changeable (after creation):**
- ❌ VPN IP address (delete and recreate)
- ❌ Public/private keys (reset keys = new config)
- ❌ Interface (move peer = delete and recreate)

### Step-by-Step

1. Peers → [Select peer]
2. Click **"Edit"** button
3. Change desired fields
4. **"Save Changes"**

**Warning:** If you change "Allowed IPs":
- Peer must download config again
- Old config won't work correctly
- Notify user!

---

## Temporarily Disable Peer

**When?**
- User on vacation
- Temporarily block access (security incident)
- Stolen device
- Employee left (permanent: delete)

**How?**
1. Peers → [Select peer]
2. Toggle **"Enabled"** to "Disabled"
3. Confirm

**What happens?**
- Peer removed from WireGuard config
- Existing connections disconnected
- New connections rejected
- Peer remains in list (can be reactivated)

**Reactivate:**
- Toggle back to "Enabled"
- Peer can immediately reconnect

---

## Delete Peer

**Warning:** Irreversible! Config becomes invalid!

**When?**
- Employee permanently left
- Device disposed/replaced
- Test peer no longer needed

**How?**
1. Peers → [Select peer]
2. Click **"Delete"** button (red)
3. Confirm: Enter peer name

**What happens?**
- Peer removed from WireGuard config
- VPN IP released (can be reassigned)
- All traffic statistics deleted
- Config file no longer works

**Tip:** Before deletion: Export traffic statistics (for compliance/archive).

---

## Bulk Operations

### Create Multiple Peers at Once

**Useful for:**
- New department (20 employees)
- Training (30 participants)
- Event (100 guests)

**How?**
1. Peers → **"Bulk Create"** button
2. Upload CSV file or enter list

**CSV format:**
```csv
name,description,user_email,allowed_ips
laptop-max-mustermann,Max's Laptop,max@example.com,0.0.0.0/0
iphone-sarah-schmidt,Sarah's iPhone,sarah@example.com,0.0.0.0/0
macbook-tom-weber,Tom's MacBook,tom@example.com,0.0.0.0/0
```

3. **"Import & Create"**
4. Privycs creates all peers
5. Download ZIP with all configs

### Delete Multiple Peers

1. Peers → Activate checkboxes at peers
2. **"Actions"** → "Delete Selected"
3. Confirm

**Warning:** All selected peers will be deleted!

---

## Connect Mobile Devices (iOS/Android)

### iPhone/iPad

**App:** WireGuard (App Store, free)

**Method 1: QR Code (simple)**
1. Open WireGuard app
2. "+" → "Create from QR code"
3. Scan QR code (displayed in Privycs)
4. Tunnel name: "Company VPN"
5. "Add Tunnel"
6. Toggle to "On"

**Method 2: Manual Entry**
1. WireGuard app → "+" → "Add Empty Tunnel"
2. Name: "Company VPN"
3. Copy and paste configuration from Privycs
4. "Save"
5. Toggle to "On"

**Test VPN:**
- Open Safari → whatismyip.com
- IP should be VPN server IP
- If own IP: VPN not active

**Tip:** Enable "On Demand":
- Settings → VPN → WireGuard
- "Connect On Demand" → On
- VPN connects automatically on WiFi/Cellular

### Android

**App:** WireGuard (Play Store, free)

**Same process as iOS:**
1. Open app
2. "+" → "Scan from QR code"
3. Scan QR code
4. Enter tunnel name
5. Toggle to "On"

**Always-On VPN (Android 8+):**
- Settings → Network & Internet → VPN
- WireGuard → Gear icon
- Enable "Always-on VPN"
- Enable "Block connections without VPN" (for max security)

---

## Connect Laptop/Desktop

### Windows

**Prerequisite:** Windows 10/11

**Installation:**
1. Download WireGuard for Windows: https://www.wireguard.com/install/
2. Run installer
3. Open WireGuard
4. "Add Tunnel" → "Add from file"
5. Select `.conf` file (downloaded from Privycs)
6. Click "Activate"

**Auto-start:**
- Right-click tunnel
- "Edit Tunnel" → Enable "Block untunneled traffic" (recommended)
- Right-click → "Toggle on reboot" (VPN starts automatically)

### macOS

**Prerequisite:** macOS 10.14+

**Installation:**
1. Install WireGuard from App Store
2. Open app
3. "Import from File"
4. Select `.conf` file
5. "Allow" (when system asks)
6. Toggle to "On"

**Menu bar icon:**
- WireGuard appears in menu bar
- Click → Quick on/off toggle

### Linux

**Ubuntu/Debian:**
```bash
# Install WireGuard
sudo apt update
sudo apt install wireguard

# Upload config file (e.g., via SCP)
scp laptop-max.conf user@laptop:/tmp/

# Install config
sudo cp /tmp/laptop-max.conf /etc/wireguard/wg0.conf
sudo chmod 600 /etc/wireguard/wg0.conf

# Start VPN
sudo wg-quick up wg0

# Enable auto-start
sudo systemctl enable wg-quick@wg0

# Check status
sudo wg show
```

**Arch Linux:**
```bash
sudo pacman -S wireguard-tools
# Rest as above
```

**Fedora/RHEL:**
```bash
sudo dnf install wireguard-tools
# Rest as above
```

---

## Troubleshooting

### Problem: Peer Won't Connect

**Checklist:**

**1. Interface running?**
- Interfaces → [Check interface] → Status must be "● Up"

**2. Correct endpoint address?**
- Peer config must have correct server IP/DNS
- `Endpoint = vpn.example.com:51820` (not 192.168.x.x)

**3. Firewall blocking?**
- Server firewall: Port 51820 UDP open?
- Client firewall: Outgoing UDP allowed?
- Router: NAT traversal working?

**4. DNS problem?**
- Test: `ping vpn.example.com` (on client)
- If doesn't resolve: DNS problem

**5. Keys correct?**
- Public keys must match
- If doubt: Delete peer and recreate

### Problem: VPN Connects But No Internet

**Cause 1: Allowed IPs wrong**
```
Solution:
Peers → [Peer] → Edit
Allowed IPs: 0.0.0.0/0, ::/0 (for full-tunnel)
```

**Cause 2: NAT not enabled (interface)**
```
Solution:
Interfaces → [Interface] → Config
Enable MASQUERADE: Activate
```

**Cause 3: DNS not set**
```
Solution:
Peers → [Peer] → Edit
DNS: Add 1.1.1.1, 1.0.0.1 (in client config)
```

### Problem: Peer Connected But Very Slow

**Possible Causes:**

**1. Server overloaded**
- Dashboard → Check system health
- CPU > 80%? → Stronger server or load balancing

**2. MTU problem**
```
Solution:
Interface → Edit → Set MTU to 1380 (instead of 1420)
Reconnect peers
```

**3. Routing loops**
- Check split-tunnel allowed IPs
- Avoid overlapping ranges

**4. Server internet connection slow**
- Test: Speedtest on server CLI
- If < 100 Mbps: Upgrade or different server

---

## Best Practices

### 1. Naming Convention

**Recommended scheme:**
```
[device]-[firstname]-[lastname]

Examples:
laptop-max-mustermann
iphone-sarah-schmidt
macbook-tom-weber
ipad-lisa-mueller
```

**For site-to-site:**
```
site-[location]

Examples:
site-berlin
site-munich
site-aws-frankfurt
```

### 2. User Assignment

Always assign users for:
- Audit trail (who connected when?)
- Compliance (GDPR: who accesses data?)
- Quick finding (show all peers of Max)
- Automatic cleanup (user deleted → delete peers)

### 3. Use Descriptions

**Good:**
```
Name: laptop-max-mustermann
Description: Max Mustermann's ThinkPad X1 Carbon (9th Gen),
             Serial: 1234ABCD, purchased 2023-05
```

**Bad:**
```
Name: laptop-01
Description: -
```

In 6 months you won't remember who "laptop-01" belongs to.

### 4. Expiry for Temporary Peers

**Always set expiry for:**
- Interns: Date = end of internship
- Guests: Date = end of visit
- Test accounts: Date = in 7 days
- External contractors: Date = project end

**Advantage:**
- Automatic cleanup
- No "dead" peers
- Security (forgotten accounts get disabled)

### 5. Regular Audit

**Check monthly:**
```
- Which peers offline > 30 days? → Delete
- Which peers have > 100 GB traffic? → Check (against policy?)
- Which users have > 5 peers? → Clean up (old devices)
- Are there peers without user assignment? → Assign or delete
```

### 6. PSK for All Peers

**Always enable pre-shared key:**
- Additional security
- Post-quantum resistant
- No performance impact
- No disadvantage

**Tip:** Bulk-enable for existing peers:
1. Peers → Select all
2. Actions → "Enable PSK"
3. All peers get PSK

**Warning:** Users must download config again!

---

**Next step:** Read "05_ROUTING.md" to learn how to set up network routing.

**Version:** 1.0
**Date:** October 2025
