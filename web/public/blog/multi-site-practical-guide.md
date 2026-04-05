# From One Server to Three: A Practical Guide to Multi-Site VPN Deployment

You have Privycs running on one server. It handles your WireGuard clients, your overlay exits, and your DNS routing. It works well. But now you need a second server in a different datacenter -- for redundancy, for geographic distribution, or because your clients in another region are suffering high latency.

The multi-agent architecture article explains the theory. This article is the step-by-step guide to actually doing it: installing a second agent, cloning your interfaces, distributing your overlay providers, and testing failover.

---

## Before You Start

### What You Have

- **Server 1 (Gateway + Agent)**: Your existing Privycs installation running gateway and agent
- **Interface**: `wgShield1` (overlay_clients, 11 peers)
- **Provider interface**: `wgVPNProviders1` (65 Mullvad exits)
- **Routing**: GEO-based exit selection for shielded clients

### What You Want

- **Server 2 (Agent only)**: New server in a different datacenter
- **Cloned interface**: `wgShield2` (same peers, different endpoint)
- **Cloned providers**: `wgVPNProviders2` (same Mullvad exits)
- **Routing**: Same GEO-based selection, but using local exits

### Prerequisites

- A second server (VPS, dedicated, or VM) with a public IP
- SSH access to the new server
- The new server can reach your gateway on port 8090 (WebSocket)

---

## Step 1: Install the Agent

On your new server, install the Privycs agent. The agent is a single Go binary that connects to your gateway via WebSocket.

### Download and Install

```bash
# Download the latest agent binary from your gateway
curl -o /usr/local/bin/privycs-agent https://your-gateway.com/downloads/privycs-agent-linux-amd64
chmod +x /usr/local/bin/privycs-agent

# Create the configuration directory
mkdir -p /etc/privycs
```

### Configure the Agent

Create `/etc/privycs/agent.conf`:

```ini
gateway_url = wss://app.privycs.com:8090/ws/agent
agent_id = agent-datacenter-2
agent_name = Datacenter 2 (Frankfurt)
```

### Create the Systemd Service

```ini
# /etc/systemd/system/privycs-agent.service
[Unit]
Description=Privycs VPN Agent
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=/usr/local/bin/privycs-agent
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
```

### Start and Verify

```bash
systemctl enable --now privycs-agent
```

Within seconds, the agent should appear in your Privycs dashboard under **Servers**. The gateway assigns an encryption key, synchronizes configuration, and begins health monitoring.

**Verify in the dashboard:**
- Agent status: Online
- WebSocket: Connected
- System metrics: CPU, memory, disk visible

---

## Step 2: Import Overlay Providers on the New Agent

Your new agent needs its own set of VPN provider exits. These run in isolated network namespaces on the agent's server.

### Option A: Import Fresh from Provider

1. Navigate to **Overlay** > **Providers**
2. Click **Import** > **WireGuard**
3. Upload your Mullvad `.conf` files
4. Select the new agent as the deployment target
5. Import

Each exit creates a network namespace on the new agent. The gateway monitors health and latency independently.

### Option B: Bulk Import via API

If you have many exits (60+), use the API:

```bash
# Upload all .conf files in a directory
for conf in /path/to/mullvad-configs/*.conf; do
  curl -X POST https://app.privycs.com/api/v1/overlay/providers/import/wireguard \
    -H "Authorization: Bearer $TOKEN" \
    -F "config=@$conf" \
    -F "agent_id=agent-datacenter-2" \
    -F "country_code=AT"
done
```

### Verify Provider Health

After import, navigate to **Overlay** > **Providers** and filter by the new agent. Each exit should show:
- Health status: Healthy (green)
- Latency: Measured RTT through the namespace
- Connected: Yes

Allow 2-3 minutes for health checks to complete on all exits.

---

## Step 3: Clone the Client Interface

Now clone your existing `wgShield1` to the new agent. This creates `wgShield2` with all peers, routing rules, bypass networks, and connect client credentials.

### Using the Migration Dialog

1. Navigate to **VPN** > **WireGuard** > **Interfaces**
2. Find `wgShield1` and click **Clone**
3. In the clone dialog:

| Field | Value |
|-------|-------|
| **Target Agent** | agent-datacenter-2 |
| **New Interface Name** | wgShield2 (auto-generated) |
| **Address Override** | Leave empty for auto-remap (e.g., 10.101.113.x) |
| **Target Provider Interface** | wgVPNProviders2 (the provider interface on the new agent) |
| **Include Peers** | Yes |
| **Include Connect Clients** | Yes |
| **Include Overlay Providers** | No (already imported in Step 2) |

4. Click **Preview** to see what will be created
5. Click **Execute**

### What Happens During Clone

The migration service performs these steps automatically:

1. **Copy interface**: Creates `wgShield2` on agent-datacenter-2 with the same configuration
2. **Copy peers**: All 11 peers are duplicated with their names, keys, and settings
3. **Re-encrypt keys**: Private keys are decrypted with Server 1's agent key and re-encrypted with Server 2's agent key
4. **Remap IPs**: If the address space differs (10.100.113.x → 10.101.113.x), peer IPs are remapped
5. **Remap PostUp/PostDown**: Interface names and subnets in scripts are updated
6. **Copy routing rules**: Peer routing rules are copied with `server_interface_id` pointing to the new interface
7. **Clear exit assignments**: `routing_provider_peer_id` is set to NULL for cross-agent clones (GEO optimizer auto-assigns on connect)
8. **Copy bypass networks**: Per-peer bypass network configurations are duplicated
9. **Deploy**: The WireGuard configuration is built and deployed to the new agent

### Verify the Clone

After completion, check:

- **Dashboard**: `wgShield2` appears under agent-datacenter-2 with "active" status
- **Peers**: All 11 peers present with remapped IPs
- **On the agent**: `wg show wgShield2` shows the interface with all peers
- **Autostart**: Enabled for automatic startup after agent reboot

---

## Step 4: Distribute Client Configurations

Clients need new configurations pointing to the new agent's endpoint. The WireGuard keypair is identical (thanks to key re-encryption), so clients only need to change the endpoint.

### For Connect Clients

Connect clients enrolled with the enrollment system can be updated centrally:

1. Navigate to **VPN** > **Connect Clients**
2. Select clients that should use the new endpoint
3. Update their gateway endpoint to the new agent's address
4. Connect clients pull the update on their next sync

### For Manual Configurations

Clients with downloaded `.conf` files need to update one line:

```ini
# Old configuration
[Peer]
Endpoint = old-server.example.com:51820

# New configuration - change endpoint only
[Peer]
Endpoint = new-server.example.com:51820
```

Everything else (PrivateKey, PublicKey, AllowedIPs, DNS) remains identical.

### For Mobile Devices (iOS/Android)

Mobile configs need to be re-downloaded from the dashboard and re-installed. The QR code on the peer detail page generates the correct configuration for the new endpoint.

---

## Step 5: Configure GEO Routing

When clients connect to `wgShield2`, the GEO optimizer needs to select exits from `wgVPNProviders2` (on the new agent), not from `wgVPNProviders1` (on the old agent).

This is handled automatically by the clone process:

1. `wgShield2.overlay_provider_interface_id` points to `wgVPNProviders2`
2. Routing rules have `routing_provider_peer_id = NULL`
3. On first client connect, the GEO optimizer:
   - Geolocates the client IP
   - Searches exits on `wgVPNProviders2` (correct agent)
   - Selects the nearest healthy exit
   - Updates the routing rule
   - Triggers route setup on the agent

No manual configuration needed. The first connection takes 1-2 seconds longer while the GEO optimizer runs.

---

## Step 6: Test Failover

### Test 1: Client Connects to New Agent

1. Update a client's config to point to the new agent
2. Connect
3. Verify: `curl ifconfig.me` shows a Mullvad exit IP
4. Check dashboard: Client appears under `wgShield2` with active routing

### Test 2: Exit Failover

1. Client is connected through AT-VIE-MV-V101 on the new agent
2. SSH to the new agent and bring down the exit namespace
3. The health monitor detects the unhealthy exit within 30 seconds
4. The rerouter selects the next healthy Austrian exit
5. Client traffic automatically switches to the new exit
6. Verify: `curl ifconfig.me` shows a different Mullvad IP

### Test 3: Agent Failover (Manual)

1. Client is connected to `wgShield2` on agent-datacenter-2
2. Agent-datacenter-2 goes down
3. Client disconnects (WireGuard handshake times out)
4. Update client config endpoint to Server 1
5. Client connects to `wgShield1` on Server 1
6. Traffic routes through Server 1's exits

For automated failover, the client needs DNS-based endpoint resolution with health-based DNS failover -- or use the Privycs Connect client which handles reconnection automatically.

---

## Step 7: Monitor the Multi-Site Setup

### Dashboard Overview

The Privycs dashboard shows all agents on a single screen:

- **Server 1**: wgShield1 (11 peers), wgVPNProviders1 (65 exits)
- **Server 2**: wgShield2 (11 peers), wgVPNProviders2 (65 exits)
- **Per-agent metrics**: CPU, memory, bandwidth, latency
- **Per-exit health**: All 130 exits monitored independently

### Active Shields

Navigate to **VPN** > **Active Shields** for a geographic visualization:
- Client locations mapped on a world map
- Lines showing client → exit connections
- Color-coded health status
- Per-connection latency and bandwidth

### Alerts

Configure notifications for multi-site events:
- Agent goes offline
- Exit point becomes unhealthy
- Client rerouted due to exit failure
- High latency detected on an agent

---

## Scaling to Three or More Agents

Adding a third agent follows the same process:

1. Install agent on Server 3
2. Import overlay providers
3. Clone `wgShield1` (or `wgShield2`) to Server 3
4. Distribute client configs

The 4-layer routing system (Networks → Templates → Groups → Assignments) makes this scale without linear configuration growth. Add the new agent to the appropriate group, and all existing routing assignments apply automatically.

With three agents in different regions (e.g., Europe, US East, US West), the GEO optimizer routes each client through the nearest agent's exits. Clients in Austria connect through the European agent. Clients in New York connect through the US East agent. The configuration is identical -- only the endpoint address differs.

---

## What We Built

Starting from a single-server Privycs installation:

1. **Installed** a second agent in a new datacenter
2. **Imported** overlay provider exits on the new agent
3. **Cloned** the client interface with automatic key re-encryption and IP remapping
4. **Distributed** updated client configurations (endpoint change only)
5. **Verified** GEO routing selects correct local exits
6. **Tested** exit failover and agent failover scenarios
7. **Configured** monitoring and alerts for the multi-site setup

Total time: under an hour for the infrastructure. Client migration depends on how you distribute configurations.

The result: geographic redundancy, lower latency for distributed clients, and a tested failover path when one server goes down.
