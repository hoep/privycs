# Privacy Overlay Guide

[Back to Index](README.md) | [WireGuard Guide](vpn-wireguard.md) | [Site-to-Site](vpn-unified.md)

---

## Overview

The privacy overlay routes your VPN clients' traffic through external VPN providers (Mullvad, ProtonVPN, etc.) or self-hosted exit nodes. Your clients connect to your Privycs gateway, and their traffic exits through a provider -- the client's real IP is never exposed to the destination.

Each provider runs in an **isolated Linux network namespace**, preventing traffic leakage between providers or to the host network.

Navigate to **Overlay** > **Providers** in the sidebar.

---

## How It Works

```mermaid
graph TD
    Client["Client Device"]
    Agent["Privycs Agent"]
    NS["Network Namespace"]
    Provider["VPN Provider Exit"]
    Internet["Destination"]

    Client -->|"WireGuard Tunnel"| Agent
    Agent -->|"Policy Routing"| NS
    NS -->|"Provider Tunnel"| Provider
    Provider -->|"Provider IP"| Internet
```

The client sees your Privycs gateway as its VPN server. The destination sees the VPN provider's IP. Your gateway acts as a transparent relay.

---

## Importing VPN Providers

### Importing a WireGuard Provider

1. Go to **Overlay** > **Providers**
2. Click the **Import** dropdown > **WireGuard**
3. **Upload the `.conf` file** from your VPN provider (drag-and-drop or click to browse, max 1 MB)
4. After upload, enter:

| Field | What to enter | Required |
|-------|--------------|----------|
| **Country Code** | ISO 2-letter code (e.g., `DE`, `US`, `NL`) | Yes |

5. Click **Import Provider**

The configuration is parsed and a provider entry is created. Each provider gets its own network namespace on the agent.

### Importing an OpenVPN Provider

1. Click the **Import** dropdown > **OpenVPN**
2. The wizard has 3 steps:

**Step 1: Upload Configuration**
- Upload the `.ovpn` or `.conf` file
- The system auto-analyzes the config and shows extracted metadata:
  - Provider name, server address, protocol, cipher, auth type
  - Any warnings about the configuration

**Step 2: External Files and Credentials**
- If the config references external files (CA cert, TLS auth key), upload them here
- Enter the provider's **username** and **password**
- Provider-specific hints are shown (e.g., "Mullvad uses your account number as username")

**Step 3: Provider Settings**

| Field | What to enter | Required |
|-------|--------------|----------|
| **Provider Name** | Descriptive name (e.g., "Mullvad Vienna") | Yes |
| **Description** | Optional note | No |
| **Country Code** | ISO 2-letter code | Yes |
| **City** | City name | No |
| **Agent** | Which site to deploy on | Yes |
| **Enable DCO** | Data Channel Offload for performance | No (default: on) |
| **Autostart Exit** | Start this exit automatically on agent boot | No (default: off) |

Click **Import Provider** to create the provider and its exit point.

---

## Linking Providers to Interfaces

After importing a provider, link it to a WireGuard **overlay_clients** interface:

1. On the Providers page, click the **Link** button on a provider
2. Select the **Interface** to link to (must be an overlay_clients interface)
3. Choose a **Routing Strategy**:

| Strategy | How it works | Best for |
|----------|-------------|----------|
| **Manual** | You manually choose which exit to use | Full control over routing |
| **Lowest Latency** | Automatically selects the fastest exit | Performance-critical use |
| **Country Preference** | Selects exits in a preferred country | Geo-specific content access |
| **Round Robin** | Rotates through exits on a timer | Privacy (changing exit regularly) |

4. Click **Link Provider**

---

## Managing Exit Points

### Viewing Exit Status

On the Providers page, each linked provider shows:
- Health status (healthy/unhealthy)
- Connected client count
- Current latency
- Country and location

### Changing Active Exit

To switch which exit your clients use:
1. Click the **Change Exit** button on the overlay_clients interface
2. Select a different exit from the available list
3. Traffic seamlessly transitions to the new exit

### Exit Pool Configuration

For interfaces with multiple linked providers:
- Configure the exit pool to set which providers are available
- Set priority/weight for each provider
- Enable/disable specific exits without unlinking them

### DNS-Only Exit Points

Some exit points should only be used for DNS routing policies (e.g., domain-based geo-unblocking for streaming services) and must not be used for standard overlay client routing. Marking an exit as **DNS Only** prevents it from being selected by:

- Geographic (geo) routing
- Lowest latency routing
- Round-robin rotation
- Automatic failover/rerouting when another exit becomes unhealthy

**How to configure:**
1. Navigate to **VPN** > **Unified** > **Exit Points**
2. Click the **edit icon** (pencil) on the exit point you want to restrict
3. Enable the **DNS Only** checkbox
4. Click **Save Changes**

DNS-only exits show a blue **DNS** badge in the exit points list for easy identification.

**When to use DNS Only:**
- Exit points in specific countries needed only for streaming service geo-unblocking via domain routing rules
- Exit points that have limited bandwidth and should not carry full client traffic
- Exit points on providers that restrict usage to DNS resolution only

**Important:** DNS routing policies that explicitly reference an exit point by ID are not affected by the DNS-only flag. Those policies will continue to work as configured. The flag only prevents the exit from being automatically selected by overlay routing algorithms.

---

## Bypass Networks

Bypass networks let you route specific traffic around the overlay provider exit while still keeping it inside the VPN tunnel. Traffic to bypassed destinations still travels through the VPN tunnel from the client to the Privycs agent -- the agent then routes it out through its standard internet connection (eth0) instead of forwarding it through the overlay provider.

**Normal overlay flow:** Client -> VPN Tunnel -> Agent -> Overlay Exit (e.g., Mullvad) -> Internet

**Bypass flow:** Client -> VPN Tunnel -> Agent -> Agent's eth0 -> Internet

The destination sees the agent's public IP for bypassed traffic. The client's real IP is never exposed.

This is different from **Excluded Networks** (OpenVPN `net_gateway` or omitting from WireGuard AllowedIPs), which are client-side and cause traffic to never enter the VPN tunnel at all.

### Configuring Bypass Networks

When editing a peer on an overlay_clients interface:
1. Find the **Bypass Networks** section
2. Add CIDR ranges that should bypass the overlay exit
3. Common examples:
   - Streaming service IP ranges (to use the agent's geo-location instead of the provider's)
   - Banking service IP ranges (to avoid foreign IP blocks)

Traffic to bypass networks exits through the agent's standard internet connection, not through the VPN provider exit.

---

## Setting Up Privacy Routing (Full Workflow)

### Step 1: Import Your Provider

Download your VPN provider's WireGuard config file and import it (see above).

### Step 2: Create an Overlay Clients Interface

1. Go to **VPN** > **WireGuard** > **Interfaces**
2. Click **Create Interface** > **Setup Wizard**
3. Select use case: **Exit Node**
4. Configure the interface (address, port, MTU)
5. In the overlay providers step, select your imported provider
6. Choose a routing strategy
7. Create the interface

### Step 3: Add Client Peers

1. Go to **VPN** > **WireGuard** > **Peers**
2. Click **Add Peer** > **Add Simple**
3. Select the overlay_clients interface
4. Configure tunnel type:
   - **Full**: All client traffic goes through the provider exit
   - **Split**: Only specific networks go through the provider
5. Optionally add bypass networks for local access
6. Create the peer and distribute the client config

### Step 4: Verify

1. Client connects to your Privycs gateway
2. Check the [Active Shields](vpn-unified.md#active-shields) page to see the connection
3. Client's traffic exits through the VPN provider (verify with a "what is my IP" check)

---

## Monitoring Overlay Connections

### Active Shields Dashboard

Navigate to **VPN** > **Active Shields** for real-time overlay visualization:
- Geographic map showing client-to-exit connections
- Per-connection metrics (latency, bandwidth, packet loss)
- Connection health indicators

### Shield Metrics

The agent collects overlay metrics every 30 seconds:
- Per-peer bandwidth and latency
- Namespace health
- Exit point availability
- GeoIP data for client endpoints

### Exit Point Health Reporting

Each agent runs its own health checks on local VPN exit namespaces and reports
results to the gateway via WebSocket (`peer_health_report` message). This ensures
that exit points on remote agents (not the gateway server) are correctly monitored.

Health checks include:
- **ICMP ping** through the namespace (preferred, gives accurate RTT)
- **TLS handshake** fallback (for providers that block ICMP)
- **WireGuard handshake** check (recent handshake = tunnel connected)

Results (health_status, is_connected, latency_ms) are stored per-peer in the
database and broadcast to the frontend for real-time UI updates. When an exit
becomes unhealthy, clients are immediately rerouted to a healthy alternative.

---

## Overlay-Client Routing Cleanup Worker

When a client peer is removed from the gateway database, the agent
keeps a small set of routing artefacts on the host (a per-client
routing rule, a per-client routing table, and any iptables MASQUERADE
entries created when that client was active). Without explicit
cleanup these artefacts accumulate on long-running agents — they
never break anything, but they show up as orphan entries when an
operator inspects `ip rule` or `ip route`.

The gateway runs a cleanup worker that reconciles agent-side
routing state against the database every five minutes. The worker
is implemented per ADR-008 and is on by default in v0.8.1.143 and
later.

### What it does

1. For every connected agent, the worker compares the routing rules
   the agent reports against the live `wireguard_peers` and OpenVPN
   client tables.
2. Any routing rule or table that the agent owns but the database
   no longer has a peer for is flagged as an orphan.
3. The worker sends the agent a typed cleanup command for each
   orphan. The command is name-prefix-whitelisted on the agent side:
   only `overlay_client_*` and `xproto_client_*` artefacts are
   actually removed. Any other rule or table — including main,
   local, default, and IPSec-specific tables — is rejected by the
   agent regardless of what the gateway sends.

### Operational properties

- **Connected-agents only.** The worker skips any agent whose
  WebSocket channel is down at tick time, so the cleanup pace
  follows agent availability and never targets stale state from a
  rebooting host.
- **IPSec artefacts are filtered out.** Orphan detection consults
  the `ipsec_connections` table separately so the existing
  IPSec-specific grace-period teardown remains the only path that
  removes IPSec state.
- **Reconnect-safe.** A peer that gets cleaned up after an
  intentional removal can simply reconnect — its routing rebuilds
  automatically on the next handshake. The cleanup is therefore
  recoverable; you don't need to run any restore step if you remove
  a peer by mistake.

### Disabling the worker

Set the environment variable
`PRIVYCS_OVERLAY_CLEANUP_WORKER_ENABLED=false` on the gateway host
and restart the gateway. The worker logs a "disabled by env var"
line on startup; without the flag, the start-up line reads
`Started (enforce mode, interval=5m0s, grace=10m0s)`.

The kill switch is intended for one-off diagnostic windows where an
operator wants to inspect orphan growth before letting the worker
clear it. There is no scenario in which the worker is harmful
during normal operation — leaving it on is the supported state.

### What you'll see in logs

The first reconciliation tick after a clean restart prints
`overlay-cleanup: 0 orphans across N agents`. When the worker
removes orphans, each removal is logged with the agent ID, the
artefact type, and the matched name prefix. Operators inspecting
historical state should look for the worker's enforcement count
in the gateway log to understand churn.

---

## Cloning Overlay Interfaces Across Agents

You can clone an overlay_clients interface (e.g., wgShield1) from one agent to another to create a redundant shield setup on a different server.

### How to clone

1. Navigate to **VPN** > **WireGuard** > **Interfaces**
2. Click the **Clone** button on the interface you want to duplicate
3. Select the target agent and optionally override the address/name
4. Click **Clone Interface**

### What gets cloned

- All peers (with new keys generated or preserved)
- Peer bypass networks
- Routing rules (geo, round-robin, latency policies)
- Connect client credentials
- PostUp/PostDown scripts (interface names and subnets are automatically remapped)

### Cross-agent clone behavior

When cloning to a **different agent**, the system automatically handles several differences:

- **IP addresses are remapped**: If the target uses a different subnet (e.g., 10.100.113.x -> 10.101.113.x), both `allowed_ips` and `wg_interface_ip` are updated accordingly
- **Exit peer assignments are cleared**: Since exit points have different IDs on each agent, routing rules are created with `routing_provider_peer_id = NULL`. The geo/latency optimizer will automatically select the correct exit on the target agent when clients first connect.
- **Provider interface linkage**: The cloned interface is linked to the provider interface on the target agent (e.g., wgVPNProviders2 instead of wgVPNProviders1)

**Important:** After cloning, clients need to download new configurations pointing to the target agent's endpoint. The old configurations will still connect to the source agent.

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| Provider shows unhealthy | Check the provider's WireGuard config is valid. Verify the provider server is reachable |
| Client connects but no internet | Verify the overlay namespace has connectivity. Check that the provider credentials are correct |
| Slow speeds through provider | Try a provider server closer to your agent's location. Check MTU settings |
| DNS leaks (client resolves outside VPN) | Verify CoreDNS is running. Check DNS configuration on the overlay_clients interface |
| Can't access local LAN while connected | Add your LAN subnet to the peer's Excluded Networks (client-side AllowedIPs exclusion) or Bypass Networks (agent-side routing via eth0) |
| Cloned interface clients not routed | After cross-agent clone, wait for clients to reconnect -- the geo optimizer auto-assigns exits on first connect. Check that the target agent has provider exits configured. |
