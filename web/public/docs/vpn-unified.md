# Site-to-Site & Unified Views

[Back to Index](README.md) | [WireGuard Guide](vpn-wireguard.md) | [OpenVPN Guide](vpn-openvpn.md) | [IPSec Guide](vpn-ipsec.md)

---

## Quick Site-to-Site Wizard

The fastest way to connect two sites. Navigate to **Connectivity** > **Site-to-Site** or use the **Site-to-Site** tab in **VPN** > **Unified** > **Connections**.

### Creating a S2S Link

1. Click **New Link** (or **Create First Link** if none exist)
2. The wizard opens with 3 steps:

#### Step 1: Select Sites

| Field | What to enter |
|-------|--------------|
| **Site A** | Select the first agent from the dropdown. Shows hostname and public IP |
| **Site B** | Select the second agent. The same agent cannot be selected for both sides |

Both agents must be enrolled and online.

#### Step 2: Configure Networks

For each site, select which LAN networks to share across the tunnel:

- Use the **Network Selector** to pick from your network catalog
- Or enter CIDR ranges manually
- Networks you select on Site A become accessible from Site B, and vice versa

#### Step 3: Review and Deploy

Review the configuration summary:
- Site A hostname, public IP, and selected networks
- Site B hostname, public IP, and selected networks
- WireGuard port (auto-selected starting from 51830)

Click **Deploy**. The wizard:
1. Detects public IPs from agent configurations
2. Finds available WireGuard ports on both agents
3. Generates WireGuard key pairs on both agents
4. Creates WireGuard interfaces on both sides
5. Adds bidirectional peers with correct AllowedIPs
6. Starts the interfaces
7. Polls status every 2 seconds until connected

### Link Status

| Status | What it means |
|--------|---------------|
| **Pending** | Link created, deployment not started |
| **Deploying** | Interfaces and peers being configured |
| **Connected** | Both sides have active WireGuard handshake |
| **Error** | Deployment failed (check error message) |

### Managing S2S Links

The links table shows:
- Link name
- Site A and Site B with hostnames and subnets
- Status with animated indicator
- Creation date
- **Delete** action to remove the link and clean up interfaces

### Limitations

- WireGuard protocol only (fastest and simplest for S2S)
- Requires direct IP connectivity between sites (no relay/NAT traversal)
- Interface name limited to 15 characters

---

## Unified Interface View

Navigate to **VPN** > **Unified** > **Interfaces** for a combined view of all VPN interfaces regardless of protocol.

This view shows WireGuard, OpenVPN, and IPSec interfaces in a single table. You can:
- **Filter by protocol**: Show only WireGuard, OpenVPN, or IPSec
- **Filter by status**: Active, Inactive, All
- **Search** by name
- **Click** any interface to open its protocol-specific detail page

Use this when you want a bird's-eye view of your entire VPN infrastructure.

---

## Unified Connection View

Navigate to **VPN** > **Unified** > **Connections** for all peers/clients across protocols.

### Tabs

| Tab | What it shows |
|-----|---------------|
| **Overview** | All peer and client connections across WireGuard, OpenVPN, and IPSec |
| **Connect** | Enrollment-based client provisioning |
| **Templates** | Connection templates across all protocols |
| **Site-to-Site** | S2S link management (same as Connectivity > Site-to-Site) |

### Connection List

Each connection shows:
- Protocol badge (WG / OVPN / IPSec)
- Connection name
- Status (connected/disconnected)
- IP addresses
- Traffic
- Actions (edit, delete, download config)

---

## Unified Exit Points

Navigate to **VPN** > **Unified** > **Exit Points** for all overlay exit points across WireGuard, OpenVPN, and IPSec.

Each row shows:

- Exit name and protocol logo (WireGuard, OpenVPN, IPSec / strongSwan)
- Country flag and city / region
- Health status (healthy / degraded / unhealthy / offline) with a coloured dot
- Endpoint (host:port)
- Latency in milliseconds for connected and healthy exits
- Optional **DNS** badge — see DNS-Only flag below
- Edit affordance per protocol — see Edit Dialog Behaviour below

### DNS-Only Flag

An exit can be flagged **DNS Only** to remove it from the standard
overlay-routing pool (geo, latency, round-robin, failover) while
keeping it usable for DNS routing policies. When the flag is on, a
small `DNS` badge appears next to the exit name in the row, and the
flag is shown as a toggle inside the edit dialog.

This is useful when you have an exit point that is reachable but
should not carry general traffic — for example, a DNS-resolution
node, a maintenance endpoint, or an exit you've explicitly retired
from the rotation but still want to query. Toggle DNS Only on:

1. From the row's edit button, **or** by clicking an exit on the geo map.
2. Flip the **DNS Only** toggle in the modal's policy section.
3. Save. The badge appears on the row immediately and the routing
   engine excludes the exit from auto-selection on the next refresh.

Backend support: `wireguard_peers.dns_only` and
`openvpn_overlay_exits.dns_only` are both filtered to `false` in the
auto-selection queries (geo, latency, round-robin, failover and
the cross-protocol cleanup worker). IPSec exits do not currently
expose the flag at the unified-view level — see Edit Dialog
Behaviour below for the rationale.

### Edit Dialog Behaviour

Clicking the pencil icon on an exit row routes to the right edit
surface for the protocol. The aim is feature-parity between the
unified view and the protocol-specific page so admins don't lose
fields when they edit from the dashboard.

| Protocol | What opens | Notes |
|---|---|---|
| **WireGuard** | The same shared peer-edit modal used by `/vpn/wireguard/peers/exitpoints` | Full field set including peer name, type, user assignment, tunnel mode, IPs, networks, keepalive, DNS Only toggle, and a Connected/Disconnected status pill with country chip at the top of the dialog |
| **OpenVPN** | The Add/Edit Exit modal from the OpenVPN section, opened in edit mode | Same dialog the protocol-specific page uses — no degraded copy |
| **IPSec** | Deep-link to the IPSec clients page | The unified view navigates to `/vpn/ipsec/clients/exitpoints?highlight=<id>`. The IPSec page scrolls the row into view and rings it for four seconds so you can confirm which connection you landed on before editing |

The IPSec deep-link is deliberate: IPSec connections live behind a
different API surface, have a different field shape, and don't share
the `dns_only` column on the unified view. Embedding a stripped-down
IPSec edit modal in the unified view would create a duplicate that
drifts. The deep link keeps the IPSec page as the single source of
truth for IPSec management.

---

## Unified Certificate Management

Navigate to **VPN** > **Certificates** for combined OpenVPN and IPSec certificate management.

### CAs Tab

Lists all Certificate Authorities across both protocols:
- CA name and type (OpenVPN / IPSec)
- Key type and size
- Expiration date
- Certificate count
- Actions (view, delete)

### List Tab

Shows all issued certificates:
- Subject (Common Name)
- Issuing CA
- Protocol (OpenVPN / IPSec)
- Status (valid, expired, revoked)
- Expiration date
- Actions (download, revoke, regenerate)

---

## VPN Overview Dashboard

Navigate to **VPN** > **Overview** for aggregated VPN statistics.

### Stat Cards

| Card | What it shows |
|------|---------------|
| **Total Connections** | Active peers + clients across all protocols |
| **Healthy Exit Points** | Exit points passing health checks (with progress bar) |
| **Total Interfaces** | WG + OpenVPN + IPSec interface count |
| **Traffic (24h)** | Total bandwidth across all VPN connections |

Plus protocol breakdown showing WireGuard, OpenVPN, and IPSec counts individually.

---

## Active Shields

Navigate to **VPN** > **Active Shields** for a real-time visualization of overlay client connections.

### What You See

- **Geographic Map**: Shows client locations connected to exit points with connection lines
- **Connection Table**: Per-connection details (client, exit, latency, bandwidth, status)
- **View Toggle**: Switch between Map Only, List Only, or Both

### Stat Cards

| Card | What it measures |
|------|-----------------|
| **Active Shields** | Number of live overlay connections |
| **Avg Latency** | Average latency across all connections (ms) |
| **Exit Points** | Number of unique exit servers in use |
| **Geo Routing** | Percentage of connections using geo-based routing |

This view updates every 30 seconds with fresh data from the Shield Metrics Collector.

---

## Digital Twins

A digital twin is a managed clone of a source interface on another agent. The clone -- including all its peers/clients/connections -- mirrors the source and is kept in sync automatically. The clone is read-only: you edit the source, and changes flow to the clone.

Use this to run the same interface in two places (e.g. a hot standby on a second site) without re-entering configuration by hand.

### Creating a Twin

From **VPN** > **Unified** > **Interfaces**, click **Add Digital Twin** (also available from the OpenVPN and IPSec interface views). Choose:

- **Source interface** -- the interface to clone (any protocol)
- **Target agent** -- where the clone is created
- Optional **name / IPv4 / IPv6 overrides** -- the address is re-homed into the target subnet automatically; the host identity is preserved
- **Autosync** -- keep the clone continuously converged with the source

The clone is created as a background migration job. When it finishes, the twin link is recorded and the clone appears with a twin chip.

### Marrying Existing Interfaces

If both interfaces already exist, open the **Gap Analyzer** (VPN > Unified > Connections > Gap Analyzer), select the source and the target, set the **Autosync** switch, and click **Link as digital twin**. No cloning is performed -- the existing target becomes the managed clone. Linking is refused if the target is already a clone or is itself a twin source.

### The Twin Chip

A twin interface shows a chip ("twin source" / "twin clone") in the interface list. A small dot indicates autosync state (green = on). Click the chip for a menu:

| Action | Effect |
|--------|--------|
| **Open Gap Analyzer** | Inspect the source/clone diff and resolve gaps manually |
| **Enable / Disable autosync** | Toggle autosync at any time, without re-linking |
| **Unlink twin (keep clone)** | Remove the twin relationship |

The same controls appear in the Gap Analyzer when the selected pair is already linked (a live autosync switch and an **Unlink** button replace the Link button).

### Unlinking

Unlink is **release-only**. It removes the twin relationship so the clone becomes a normal, editable interface again and autosync stops. The clone interface and all its peers/clients/connections are kept intact -- nothing is deleted.

### Autosync Behaviour

- **Add/update** changes on the source propagate to the clone within seconds (debounced).
- A periodic **backstop** catches anything the live path missed.
- **Deletions** on the source are propagated too: a clone-only entity is removed after it has stayed clone-only for a configured number of backstop passes (so a transient glitch never causes an accidental deletion). Until then the twin shows a drift status.

Global timing (debounce window, backstop interval, confirm passes, per-tick cap) and the master on/off switches are under **Settings** > **Digital Twin Autosync** -- see the [Settings Reference](settings.md).
