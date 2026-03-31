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

## Troubleshooting

| Problem | Solution |
|---------|----------|
| Provider shows unhealthy | Check the provider's WireGuard config is valid. Verify the provider server is reachable |
| Client connects but no internet | Verify the overlay namespace has connectivity. Check that the provider credentials are correct |
| Slow speeds through provider | Try a provider server closer to your agent's location. Check MTU settings |
| DNS leaks (client resolves outside VPN) | Verify CoreDNS is running. Check DNS configuration on the overlay_clients interface |
| Can't access local LAN while connected | Add your LAN subnet to the peer's Excluded Networks (client-side AllowedIPs exclusion) or Bypass Networks (agent-side routing via eth0) |
