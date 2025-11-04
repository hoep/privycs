# WireGuard Interface Role+Mode Selection - User Guide

**Version:** v0.7.1.28
**Target Audience:** System Administrators, Network Engineers
**Difficulty:** Intermediate

## Table of Contents

1. [Introduction](#introduction)
2. [Concepts](#concepts)
3. [The 9 Role×Mode Combinations](#the-9-rolemode-combinations)
4. [Step-by-Step Guide](#step-by-step-guide)
5. [Use Case Examples](#use-case-examples)
6. [Troubleshooting](#troubleshooting)

## Introduction

The Role+Mode model provides a flexible framework for configuring WireGuard interfaces based on your specific network topology needs. Instead of choosing a single "interface type", you now select:

1. **Interface Role**: The business purpose (server, routing, overlay)
2. **Interface Mode**: How it connects (server, client, hybrid)

This combination (9 total possibilities) allows for precise configuration of complex network topologies.

## Concepts

### Interface Role (Purpose)

**Server Role** - Traditional VPN with NAT
- Always performs Network Address Translation (NAT)
- Best for remote access VPN scenarios
- Clients appear with the VPN server's IP when accessing internet

**Routing Role** - Site-to-Site without NAT
- Never performs NAT
- Routes traffic between networks without address translation
- Preserves original source IP addresses
- Best for site-to-site VPN and mesh networks

**Overlay Role** - Multi-Hop/Chain VPN
- Selective NAT (only on exit nodes)
- Supports VPN chaining and multi-hop configurations
- Entry/bridge nodes don't NAT, exit nodes do

### Interface Mode (Connectivity)

**Server Mode** - Listen for incoming connections
- Has ListenPort configured
- Does NOT have peer endpoints
- Accepts connections from other peers

**Client Mode** - Connect to remote peers
- Does NOT have ListenPort
- Has peer endpoints configured
- Initiates connections to remote peers

**Hybrid Mode** - Both directions
- Has BOTH ListenPort AND peer endpoints
- Can accept AND initiate connections
- Used for mesh topologies (Router1 scenario)

## The 9 Role×Mode Combinations

### Server Role Combinations

#### 1. Server + Server: VPN Server
**NAT:** Always enabled
**Use Case:** Traditional remote access VPN server

**Configuration:**
- Listen Port: Required (e.g., 51820)
- Peer Endpoints: Not needed
- PostUp: `iptables -A FORWARD -i wg0 -j ACCEPT; iptables -t nat -A POSTROUTING -o eth0 -j MASQUERADE`

**Example Scenario:** Company VPN server for remote employees

#### 2. Server + Client: VPN Client
**NAT:** Enabled
**Use Case:** Connecting to a remote VPN server

**Configuration:**
- Listen Port: Not needed
- Peer Endpoints: Required (remote server)
- PostUp: Similar NAT rules as Server+Server

**Example Scenario:** Branch office connecting to HQ VPN

#### 3. Server + Hybrid: Cascaded VPN
**NAT:** Enabled
**Use Case:** VPN server that also connects to upstream VPN

**Configuration:**
- Listen Port: Required
- Peer Endpoints: Required (upstream VPN)
- Both accepts clients AND connects upstream

**Example Scenario:** Regional VPN hub that connects to central hub

### Routing Role Combinations

#### 4. Routing + Server: Site Hub
**NAT:** Disabled
**Use Case:** Hub in hub-and-spoke site-to-site VPN

**Configuration:**
- Listen Port: Required
- Peer Endpoints: Not needed
- PostUp: `iptables -A FORWARD -i wg0 -j ACCEPT` (NO NAT)

**Example Scenario:** Data center accepting connections from branch offices

#### 5. Routing + Client: Site Spoke
**NAT:** Disabled
**Use Case:** Spoke connecting to hub

**Configuration:**
- Listen Port: Not needed
- Peer Endpoints: Required (hub)
- No NAT, just routing

**Example Scenario:** Branch office connecting to data center

#### 6. Routing + Hybrid: Site Mesh (Router1)
**NAT:** Disabled
**Use Case:** Mesh routing node that both accepts and initiates connections

**Configuration:**
- Listen Port: Required
- Peer Endpoints: Required
- Full mesh routing capability

**Example Scenario:** Router1 in a multi-site mesh network where each site can connect to multiple others

**This is the Router1 scenario!**

### Overlay Role Combinations

#### 7. Overlay + Server: Chain Entry
**NAT:** Disabled
**Use Case:** Entry point for VPN chain

**Configuration:**
- Listen Port: Required
- Peer Endpoints: Not needed
- Entry node doesn't NAT

**Example Scenario:** First hop in a multi-hop VPN chain

#### 8. Overlay + Client: Chain Exit
**NAT:** Enabled
**Use Case:** Exit point for VPN chain

**Configuration:**
- Listen Port: Not needed
- Peer Endpoints: Required
- Exit node performs NAT

**Example Scenario:** Final hop that exits to internet

#### 9. Overlay + Hybrid: Chain Bridge
**NAT:** Disabled
**Use Case:** Middle node in VPN chain

**Configuration:**
- Listen Port: Required
- Peer Endpoints: Required
- Bridge node just forwards

**Example Scenario:** Intermediate hop in multi-hop chain

## Step-by-Step Guide

### Creating a New WireGuard Interface

**Step 1: Navigate to Interfaces**
1. Log in to Privycs Dashboard
2. Go to "VPN" → "Interfaces"
3. Click "Add Interface" or "Create WireGuard Interface"

**Step 2: Select Agent**
- Choose the target agent/server where the interface will be created

**Step 3: Basic Configuration**
- Interface Name: `wg0`, `wg1`, etc.
- Listen Port: Port number (e.g., 51820) - *only if Server or Hybrid mode*
- MTU: Usually 1420 (default)

**Step 4: Choose Role** (Column 2 in modal)

Three options with visual cards:
- **Server** - VPN Server (Always NAT badge)
- **Routing** - Site-to-Site (No NAT badge)
- **Overlay** - Multi-Hop VPN (Selective NAT badge)

**Step 5: Choose Mode** (Column 3 in modal)

Three options:
- **Server** - Accept connections (requires ListenPort)
- **Client** - Connect to peers (requires endpoints)
- **Hybrid** - Both (requires ListenPort AND endpoints)

**Step 6: Network Configuration**
- Address: IP address(es) for the interface (e.g., `10.8.0.1/24`)
- DNS (optional): DNS servers (e.g., `1.1.1.1, 1.0.0.1`)

**Step 7: NAT Configuration** (Auto-configured based on Role+Mode)
- External Interface: Auto-detected or manual (e.g., `eth0`)
- IPv4 NAT: Enabled/Disabled based on role
- IPv6 NAT: Optional

**Step 8: Add Peers** (if Client or Hybrid mode)
- Public Key: Peer's public key
- Endpoint: `ip:port` of peer (e.g., `10.0.0.1:51820`)
- Allowed IPs: Networks allowed through peer

**Step 9: Review and Create**
- Review configuration summary
- Click "Create Interface"

### Modifying Existing Interface

1. Navigate to Interface Detail view
2. Click "Edit" button
3. Modify Role/Mode if needed (will regenerate PostUp/PostDown)
4. Save changes

## Use Case Examples

### Example 1: Simple Remote Access VPN

**Scenario:** Company wants to provide VPN access for 50 remote employees.

**Solution:** Server + Server
- Role: server
- Mode: server
- Listen Port: 51820
- Address: 10.8.0.1/24
- NAT: Enabled automatically

**Result:** Employees connect, get 10.8.0.x addresses, access internet through company IP

### Example 2: Multi-Site Network

**Scenario:** 3 offices need to communicate, each with local networks:
- HQ: 192.168.1.0/24
- Branch A: 192.168.2.0/24
- Branch B: 192.168.3.0/24

**Solution:**

**HQ (Hub):** Routing + Server
- Listen Port: 51820
- Address: 10.10.0.1/24
- NAT: Disabled

**Branch A (Spoke):** Routing + Client
- No Listen Port
- Peer Endpoint: HQ_IP:51820
- Address: 10.10.0.2/24
- NAT: Disabled

**Branch B (Spoke):** Routing + Client
- No Listen Port
- Peer Endpoint: HQ_IP:51820
- Address: 10.10.0.3/24
- NAT: Disabled

**Result:** All sites can route to each other while preserving source IPs

### Example 3: Mesh Network (Router1 Scenario)

**Scenario:** 4 data centers need full mesh connectivity.

**Solution:** All nodes use Routing + Hybrid

**DC1:** Routing + Hybrid
- Listen Port: 51820
- Address: 10.20.0.1/24
- Peers: DC2, DC3, DC4 endpoints

**DC2, DC3, DC4:** Same configuration pattern

**Result:** Every DC can accept connections from AND initiate connections to all others

### Example 4: Privacy-Focused Multi-Hop VPN

**Scenario:** User wants to route traffic through 3 VPN servers for privacy.

**Solution:**

**Entry Node:** Overlay + Server
- Listen Port: 51820
- NAT: Disabled

**Middle Node:** Overlay + Hybrid
- Listen Port: 51821
- Peer: Entry node
- NAT: Disabled

**Exit Node:** Overlay + Client
- Peer: Middle node
- NAT: Enabled

**Result:** Traffic goes Entry → Middle → Exit → Internet

## Troubleshooting

### Issue: "Invalid role+mode combination" error

**Cause:** Selected combination doesn't match configuration
**Solution:**
- Server/Hybrid mode requires Listen Port
- Client/Hybrid mode requires peer endpoints
- Check validation message for specific requirements

### Issue: NAT not working

**Cause:** Wrong role selected
**Solution:**
- Use Server role for NAT (always enabled)
- Routing role never performs NAT (by design)
- Overlay role only NATs on client mode

### Issue: Peers can't connect

**Cause:** Wrong mode selected
**Solution:**
- If peers should connect TO this interface: use Server or Hybrid mode
- If this interface connects TO peers: use Client or Hybrid mode
- For full mesh: always use Hybrid mode

### Issue: Can't see Router1/Mesh option

**Cause:** Misunderstanding - Router1 is not a separate option
**Solution:** Router1 = Routing + Hybrid combination

### Issue: PostUp/PostDown commands not generated

**Cause:** Using legacy interface_type instead of role+mode
**Solution:** Provide both interface_role AND interface_mode in API request

### Issue: Migration from legacy interfaces

**Cause:** Existing interfaces use old interface_type field
**Solution:** Use backfill endpoint (Admin only):
```bash
POST /api/v1/interfaces/backfill-role-mode
```

## Quick Reference Table

| Scenario | Role | Mode | NAT | ListenPort | Endpoints |
|----------|------|------|-----|------------|-----------|
| VPN Server | server | server | Yes | Yes | No |
| VPN Client | server | client | Yes | No | Yes |
| Regional Hub | server | hybrid | Yes | Yes | Yes |
| Site Hub | routing | server | No | Yes | No |
| Site Spoke | routing | client | No | No | Yes |
| Router1/Mesh | routing | hybrid | No | Yes | Yes |
| Chain Entry | overlay | server | No | Yes | No |
| Chain Exit | overlay | client | Yes | No | Yes |
| Chain Bridge | overlay | hybrid | No | Yes | Yes |

## Best Practices

1. **Start Simple**: Begin with Server+Server for basic VPN needs
2. **Plan Topology**: Draw your network diagram before choosing roles/modes
3. **Use Routing for Site-to-Site**: Preserves IPs, better for network management
4. **Hybrid for Mesh**: Always use Hybrid mode for full mesh topologies
5. **Test Configuration**: Verify connectivity after each interface creation
6. **Document Setup**: Keep notes on why you chose specific combinations
7. **Monitor NAT**: Check if NAT is appropriate for your use case

## Support

- **Documentation:** [API_ROLE_MODE_ENDPOINTS.md](API_ROLE_MODE_ENDPOINTS.md)
- **Implementation Details:** [TODOS_WIREGUARD.md](../TODOS_WIREGUARD.md)
- **Issue Tracking:** GitHub Issues

## Version History

- **v0.7.1.28** (2025-11-04): Initial user guide release
