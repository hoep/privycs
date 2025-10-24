# Understanding and Configuring Network Routing

## What is the Routing System?

The Privycs Routing System is an intelligent 4-layer system that automatically manages network routes between your servers.

**The Problem Without Routing:**
You have servers in Munich, Berlin, and Hamburg. Without routing, the networks cannot communicate with each other. You must manually configure routes on each server.

**The Solution With Privycs Routing:**
You define networks, create templates, group servers, and assign them - Privycs automatically configures all routes on all servers.

**Where to Find This:** Click on "Connectivity" (arrows icon) in the sidebar

---

## The 4 Layers of the Routing System

```
Layer 1: Networks (Network Definitions)
         ↓
Layer 2: Route Templates (Routing Templates)
         ↓
Layer 3: Agent Groups (Server Groups)
         ↓
Layer 4: Assignments (Template → Group Assignment)
```

### Layer 1: Networks (Define Networks)

**What are Networks?**
A logical network with name, CIDR, type, and location.

**Example:**
```
Name: Office Munich
CIDR: 192.168.1.0/24
Type: office
Location: Munich, Germany
```

**Why is This Important?**
Instead of writing "192.168.1.0/24" everywhere, you simply say "Office Munich". If the IP changes, you only change it in one place.

### Layer 2: Route Templates (Define Routing Rules)

**What are Templates?**
A template that defines: "Network A should be able to reach Network B".

**Example:**
```
Template: "Office-to-Office Connectivity"
Source Networks: Office Munich, Office Berlin
Destination Networks: Office Munich, Office Berlin
Metric: 100
```

**Meaning:** Munich can reach Berlin, Berlin can reach Munich.

### Layer 3: Agent Groups (Group Servers)

**What are Groups?**
A collection of servers (agents) that should be configured identically.

**Example:**
```
Group: "Germany Offices"
Members: vpn-munich-01, vpn-berlin-01, vpn-hamburg-01
```

**Why Groups?**
Instead of assigning the same template 3 times, you assign it once to the group.

### Layer 4: Assignments (Bring Everything Together)

**What are Assignments?**
The assignment of a template to a group.

**Example:**
```
Assignment:
Template: "Office-to-Office Connectivity"
→ Assigned to Group: "Germany Offices"

Result:
All servers in "Germany Offices" automatically receive routes to all office networks
```

---

## Practical Example: Location Connectivity

**Scenario:**
You have 3 offices:
- Munich: 192.168.1.0/24
- Berlin: 192.168.2.0/24
- Hamburg: 192.168.3.0/24

All offices should be able to communicate with each other.

### Step 1: Create Networks

1. Click: **Connectivity → Networks → Add Network**

**Network 1:**
```
Network Name: Office Munich
CIDR: 192.168.1.0/24
Type: office
Location: Munich, Germany
Status: Active
```

**Network 2:**
```
Network Name: Office Berlin
CIDR: 192.168.2.0/24
Type: office
Location: Berlin, Germany
Status: Active
```

**Network 3:**
```
Network Name: Office Hamburg
CIDR: 192.168.3.0/24
Type: office
Location: Hamburg, Germany
Status: Active
```

**Result:** 3 networks defined

### Step 2: Create Route Template

2. Click: **Connectivity → Route Templates → Add Template**

```
Template Name: Inter-Office Routing
Description: All offices can reach each other

Source Networks:
[✓] Office Munich
[✓] Office Berlin
[✓] Office Hamburg

Destination Networks:
[✓] Office Munich
[✓] Office Berlin
[✓] Office Hamburg

Gateway Type: Direct
Metric: 100
Enabled: Yes
```

**What Does This Mean?**
- Each office (Source) can reach each office (Destination)
- Direct Gateway = Direct connection (no intermediate hop)
- Metric 100 = Priority (lower number = preferred)

### Step 3: Create Agent Group

3. Click: **Connectivity → Agent Groups → Add Group**

```
Group Name: German Offices
Description: All office gateway servers in Germany

Members:
[✓] vpn-gateway-munich-01
[✓] vpn-gateway-berlin-01
[✓] vpn-gateway-hamburg-01
```

### Step 4: Create Assignment

4. Click: **Connectivity → Assignments → Add Assignment**

```
Select Template: Inter-Office Routing
Select Agent Group: German Offices

Priority: 100
Auto-Sync: Enabled
```

5. Click: **Create & Deploy**

**What Happens Now?**

```
[Privycs] Deploying routing configuration...
[1/3] Syncing to vpn-gateway-munich-01...    ✓
[2/3] Syncing to vpn-gateway-berlin-01...    ✓
[3/3] Syncing to vpn-gateway-hamburg-01...   ✓

Routes deployed successfully

Added routes:
- Munich → Berlin (192.168.2.0/24)
- Munich → Hamburg (192.168.3.0/24)
- Berlin → Munich (192.168.1.0/24)
- Berlin → Hamburg (192.168.3.0/24)
- Hamburg → Munich (192.168.1.0/24)
- Hamburg → Berlin (192.168.2.0/24)
```

**Testing:**

From Munich:
```bash
ping 192.168.2.1  # Berlin Gateway - should work
ping 192.168.3.1  # Hamburg Gateway - should work
```

---

## Connectivity Navigation

```
Connectivity
────────────────────────────────────────
Networks | Route Templates | Agent Groups | Assignments
```

### Tab: Networks

**List of All Defined Networks:**

```
┌──────────────────────────────────────────────────────────────┐
│ Networks                                      [Add Network]  │
├──────────────────────────────────────────────────────────────┤
│ Name           CIDR            Type      Location    Status  │
├──────────────────────────────────────────────────────────────┤
│ Office Munich  192.168.1.0/24  office    Munich      ● Active│
│ Office Berlin  192.168.2.0/24  office    Berlin      ● Active│
│ VPN Clients    10.8.0.0/24     vpn       Virtual     ● Active│
│ DMZ Network    172.16.0.0/24   dmz       Datacenter  ○ Disabled│
└──────────────────────────────────────────────────────────────┘
```

**Network Types:**
- **office**: Office network
- **vpn**: VPN client network
- **datacenter**: Data center
- **dmz**: DMZ (demilitarized zone)
- **cloud**: Cloud network (AWS, Azure)
- **custom**: Custom

**Actions:**
- **Add**: Add new network
- **Edit**: Edit network (name, CIDR, etc.)
- **Disable/Enable**: Disable network (routes will be removed)
- **Delete**: Delete network (only if not used in templates)

### Tab: Route Templates

**List of All Routing Templates:**

```
┌──────────────────────────────────────────────────────────────┐
│ Route Templates                           [Add Template]     │
├──────────────────────────────────────────────────────────────┤
│ Name                  Sources  Dest  Groups  Status          │
├──────────────────────────────────────────────────────────────┤
│ Inter-Office Routing  3        3     1       ● Active (3/3)  │
│ VPN-to-Office         1        3     1       ● Active (1/1)  │
│ Default Internet      1        1     2       ○ Disabled      │
└──────────────────────────────────────────────────────────────┘
```

**Column Explanation:**
- **Sources**: Number of source networks
- **Dest**: Number of destination networks
- **Groups**: Assigned to how many groups
- **Status**: Active (X/Y) = X of Y servers successfully synced

**Template Details:**

Click on template name:

```
┌────────────────────────────────────────┐
│ Template: Inter-Office Routing         │
├────────────────────────────────────────┤
│ Source Networks:                       │
│ • Office Munich (192.168.1.0/24)       │
│ • Office Berlin (192.168.2.0/24)       │
│ • Office Hamburg (192.168.3.0/24)      │
│                                        │
│ Destination Networks:                  │
│ • Office Munich (192.168.1.0/24)       │
│ • Office Berlin (192.168.2.0/24)       │
│ • Office Hamburg (192.168.3.0/24)      │
│                                        │
│ Gateway: Direct                        │
│ Metric: 100                            │
│                                        │
│ Assigned to Groups:                    │
│ • German Offices (3 agents)            │
│                                        │
│ Sync Status:                           │
│ ✓ vpn-gateway-munich-01: Synced       │
│ ✓ vpn-gateway-berlin-01: Synced       │
│ ✓ vpn-gateway-hamburg-01: Synced      │
└────────────────────────────────────────┘
```

### Tab: Agent Groups

**List of All Server Groups:**

```
┌──────────────────────────────────────────────────────────────┐
│ Agent Groups                              [Add Group]        │
├──────────────────────────────────────────────────────────────┤
│ Name              Members  Templates  Status                │
├──────────────────────────────────────────────────────────────┤
│ German Offices    3        1          ● All Online          │
│ Cloud Gateways    2        2          ⚠ 1 Offline          │
│ DMZ Firewalls     1        3          ● All Online          │
└──────────────────────────────────────────────────────────────┘
```

**Group Details:**

```
┌────────────────────────────────────────┐
│ Group: German Offices                  │
├────────────────────────────────────────┤
│ Members:                               │
│ ● vpn-gateway-munich-01 (Online)       │
│ ● vpn-gateway-berlin-01 (Online)       │
│ ● vpn-gateway-hamburg-01 (Online)      │
│                                        │
│ Assigned Templates:                    │
│ • Inter-Office Routing                 │
│                                        │
│ [Add Member] [Remove Member]           │
└────────────────────────────────────────┘
```

**Add Member:**
1. Open group → **Add Member**
2. Select server → **Add**
3. Auto-Sync automatically deploys template to new server

### Tab: Assignments

**Assignments of Templates to Groups:**

```
┌──────────────────────────────────────────────────────────────┐
│ Route Assignments                         [Add Assignment]   │
├──────────────────────────────────────────────────────────────┤
│ Template              Group          Priority  Status        │
├──────────────────────────────────────────────────────────────┤
│ Inter-Office Routing  German Offices  100      ● Synced (3/3)│
│ VPN-to-Office         VPN Gateways    200      ● Synced (1/1)│
│ Default Internet      All Servers     300      ⚠ Partial(2/3)│
└──────────────────────────────────────────────────────────────┘
```

**Priority:**
- Lower number = Higher priority
- In conflicts, lower number wins
- Default: 100

**Status:**
- **● Synced (X/X)**: All servers successfully configured
- **⚠ Partial (X/Y)**: Only X of Y servers synced
- **Failed**: Sync failed
- **○ Disabled**: Assignment disabled

---

## Checking Routing Status

### Global Routing Status

**Connectivity → Dashboard (planned feature):**

```
┌────────────────────────────────────────┐
│ Routing Overview                       │
├────────────────────────────────────────┤
│ Networks:        12 active             │
│ Templates:       5 active              │
│ Groups:          3 groups              │
│ Assignments:     6 active              │
│                                        │
│ Sync Status:                           │
│ ✓ All synced:    8 agents              │
│ ⚠ Partial:      1 agent               │
│ ✗ Failed:       0 agents               │
└────────────────────────────────────────┘
```

### Per-Server Routing Status

**Servers → [Server] → Routing Tab:**

```
┌────────────────────────────────────────┐
│ Routing Configuration (vpn-munich-01)  │
├────────────────────────────────────────┤
│ Active Routes: 12                      │
│ Last Sync: 2 minutes ago               │
│ Sync Status: ✓ Success                 │
│                                        │
│ Route Table:                           │
│ Destination        Gateway    Metric   │
│ 192.168.2.0/24     10.100.0.2  100     │
│ 192.168.3.0/24     10.100.0.3  100     │
│ 10.8.0.0/24        wg0         10      │
│ ...                                    │
│                                        │
│ [Force Resync] [View Full Table]      │
└────────────────────────────────────────┘
```

**Force Resync:**
- Use when: Routing is not working
- Deletes all routes and redeploys
- Takes 10-30 seconds

---

## Advanced Routing Scenarios

### Scenario 1: Hub-and-Spoke

**Architecture:**
- Hub: Headquarters Munich
- Spokes: Branch offices Berlin, Hamburg, Frankfurt

**Requirement:**
- All branches can reach headquarters
- Branches CANNOT communicate with each other

**Configuration:**

**Networks:**
```
Hub: Office Munich (192.168.1.0/24)
Spoke 1: Office Berlin (192.168.2.0/24)
Spoke 2: Office Hamburg (192.168.3.0/24)
Spoke 3: Office Frankfurt (192.168.4.0/24)
```

**Template 1: Spokes to Hub**
```
Name: Spoke-to-Hub
Source Networks: Berlin, Hamburg, Frankfurt
Destination Networks: Munich
```

**Template 2: Hub to Spokes**
```
Name: Hub-to-Spoke
Source Networks: Munich
Destination Networks: Berlin, Hamburg, Frankfurt
```

**Result:**
- Berlin → Munich: ✓
- Munich → Berlin: ✓
- Berlin → Hamburg: ✗ (no direct path)

### Scenario 2: Full Mesh

**Architecture:**
All locations can reach all others.

**Template:**
```
Name: Full-Mesh Connectivity
Source Networks: ALL (Munich, Berlin, Hamburg, Frankfurt)
Destination Networks: ALL (Munich, Berlin, Hamburg, Frankfurt)
```

**Result:**
Everyone can reach everyone (12 routes with 4 locations).

### Scenario 3: Segmentation (Security)

**Requirement:**
- Production networks separated from development
- Management network can reach everything

**Networks:**
```
Production: 10.10.0.0/16
Development: 10.20.0.0/16
Management: 10.99.0.0/24
```

**Template 1: Management Access**
```
Source: Management
Destination: Production, Development
→ Admins can reach everything
```

**Template 2: Production Isolation**
```
Source: Production
Destination: ONLY Production
→ Prod can only reach Prod
```

**Template 3: Dev Isolation**
```
Source: Development
Destination: ONLY Development
→ Dev can only reach Dev
```

---

## Common Problems

### Problem: Routing Not Working

**Symptoms:**
- Ping to other network fails
- `ping 192.168.2.1` → "Destination Host Unreachable"

**Debugging:**

**Step 1: Route Present on Server?**
```bash
# On server via SSH
ip route show

# Should show:
192.168.2.0/24 via 10.100.0.2 dev wg1
```

**If Route Missing:**
- Connectivity → Assignments → Force Resync

**Step 2: Gateway Reachable?**
```bash
ping 10.100.0.2  # Gateway IP

# If not reachable:
# Problem is VPN connection, not routing
```

**Step 3: Firewall Blocking?**
```bash
# Check firewall status
sudo iptables -L FORWARD -v -n

# Should have ACCEPT for:
# Source: 192.168.1.0/24
# Destination: 192.168.2.0/24
```

**If Blocked:**
- Servers → [Server] → Config → Firewall
- Add rule: FORWARD from 192.168.1.0/24 to 192.168.2.0/24 ACCEPT

### Problem: Routing Partially Works

**Symptom:**
- Munich → Berlin: ✓ works
- Berlin → Munich: ✗ does not work

**Cause:**
Routing is not symmetrically configured.

**Solution:**
Template must have BOTH directions:
```
Source: Munich, Berlin
Destination: Munich, Berlin
```

NOT just:
```
Source: Munich
Destination: Berlin
```

### Problem: Route Conflicts

**Symptom:**
Logs show "Route already exists" or "Conflict detected"

**Cause:**
Two templates trying to set the same route.

**Example:**
```
Template 1: Munich → Berlin via Gateway A
Template 2: Munich → Berlin via Gateway B
```

**Solution:**
- Use Priority (Metric)
- Template 1: Metric 100 (preferred)
- Template 2: Metric 200 (backup)

---

## Best Practices

### 1. Descriptive Names

**Good:**
```
Network: Office-Munich-LAN
Template: Inter-Office-Full-Mesh
Group: Germany-Office-Gateways
```

**Bad:**
```
Network: Net1
Template: Template-A
Group: Group1
```

### 2. Group Networks Logically

**By Function:**
- All office networks: `office-*`
- All VPN networks: `vpn-*`
- All cloud networks: `cloud-*`

**By Location:**
- `munich-*`
- `berlin-*`
- `aws-eu-central-*`

### 3. Keep Templates Small

**Better:**
```
Template 1: Office-to-Office (offices only)
Template 2: VPN-to-Office (VPN clients only)
Template 3: DMZ-Rules (DMZ only)
```

**Worse:**
```
Template 1: Everything-to-Everything (100 networks)
```

**Why?**
- Easier to debug
- More flexible for changes
- More transparent

### 4. Groups by Role

**Recommended:**
```
Group: Office-Gateways (all office locations)
Group: VPN-Servers (all VPN servers)
Group: Security-Appliances (firewalls, IDS)
```

**Advantage:**
Add new server to group → Routing automatically configured

### 5. Use Metric Wisely

**Example: Redundancy**
```
Template: Primary-Route
Metric: 100

Template: Backup-Route
Metric: 200
```

**Result:**
- Normally: Primary route
- On failure: Automatic backup route

### 6. Documentation

**Document per Template:**
```
Template: Inter-Office Routing
Purpose: Connects all German offices with each other
Created: 2025-10-01
Networks: Munich (192.168.1.0/24), Berlin (192.168.2.0/24)
Notes: Full-mesh, all can reach all
       On problems: Max Mustermann (max@example.com)
```

---

**Next Step:** Read "06_SECURITY.md" to learn how to monitor security.

**Version:** 1.0
**Date:** October 2025
