# WireGuard Guide

[Back to Index](README.md) | [OpenVPN Guide](vpn-openvpn.md) | [IPSec Guide](vpn-ipsec.md) | [Site-to-Site](vpn-unified.md)

---

## Overview

WireGuard is the fastest and simplest VPN protocol in Privycs. Use it for remote access, site-to-site tunnels, and privacy overlay routing.

Navigate to **VPN** > **WireGuard** > **Interfaces** to manage WireGuard.

### Post-Quantum Status (Harvest-Now-Decrypt-Later)

WireGuard on Privycs is **post-quantum safe by default** since v0.8.1.159. Every newly created peer ships with a 256-bit Preshared Key (PSK) that the Noise IKpsk2 handshake mixes into the session-key derivation alongside the classical Curve25519 ECDH agreement. The session stays confidential as long as either input remains unbroken — Shor's algorithm breaks the curve but not the symmetric PSK, so traffic recorded today cannot be decrypted later as long as the PSK stays secret. See [Post-Quantum Safe Peers (Default)](#post-quantum-safe-peers-default) below for details.

This is the same defence-in-depth pattern that the [IPSec PQ-Safe toggle](vpn-ipsec.md#post-quantum-safe-connections-rfc-8784-ppk) enables for IKEv2 via RFC 8784 PPK. The difference is that WireGuard has it on by default — every peer is PQ-Safe out of the box.

---

## Creating an Interface

### Using the Setup Wizard (Recommended)

1. Go to **VPN** > **WireGuard** > **Interfaces**
2. Click **Create Interface** > **Setup Wizard**

The wizard walks you through configuration in steps:

#### Step 1: Select Use Case

Choose what you want to build:

| Use Case | What it creates | When to use |
|----------|----------------|-------------|
| **VPN Server** | Server interface accepting client connections | Standard remote access VPN |
| **Site-to-Site** | Routing interface for inter-site connectivity | Connect office networks |
| **Exit Node** | Overlay interface for privacy routing | Route client traffic through VPN providers |
| **Overlay Provider** | Provider exit point connection | Connect to commercial VPN services |

Your selection automatically sets the interface role and mode.

#### Step 2: Network Configuration

| Field | What to enter | Default | Notes |
|-------|--------------|---------|-------|
| **Target Agent** | Select which site to deploy on | -- | Required. Choose from your enrolled sites |
| **Interface Name** | Name for the WireGuard interface | `wg0` | Must be unique on the agent. Max 15 characters for Linux |
| **Listen Port** | UDP port WireGuard listens on | `51820` | Auto-suggests next available port. Must not conflict with existing interfaces |
| **IPv4 Address (CIDR)** | Interface IP and subnet | `10.8.0.1/24` | This becomes the server's VPN IP. Peers get IPs from this subnet |
| **IPv6 Address (CIDR)** | Optional IPv6 address | Empty | For dual-stack VPN. E.g., `fd00::1/64` |
| **MTU** | Maximum packet size | `1420` | Optimal for WireGuard over IPv4. Lower to 1380 if you have connectivity issues |
| **Description** | Optional note | Empty | For your reference |
| **Auto-Start on Boot** | Start interface when agent boots | On | Disable only if you want to start manually |

#### Step 3: Overlay Providers (overlay roles only)

If you selected Exit Node or Overlay Provider, you configure which VPN providers to route through.

#### Step 4: Routing Policy (overlay roles only)

| Strategy | How it works |
|----------|-------------|
| **Manual** | You choose which exit to use |
| **Lowest Latency** | Automatically selects the fastest exit |
| **Country Preference** | Selects exits in a preferred country |
| **Round Robin** | Rotates through exits on a timer |
| **Random** | Random exit selection |

Set **Rotation Interval** (minutes) if using Round Robin. Set to 0 to disable rotation.

#### Step 5: Review and Create

Review all settings and click **Create Interface**. The interface deploys to the agent immediately.

### Using Expert Mode

Click **Create Interface** > **Expert Mode** for manual configuration without the wizard. You get the same fields in a single form.

---

## Managing Interfaces

### Interface List

The Interfaces page shows four stat cards:

| Card | What it means |
|------|---------------|
| **Total Interfaces** | All WireGuard interfaces across all sites |
| **Active Interfaces** | Currently running (green means started) |
| **Total Peers** | Sum of all peers across all interfaces |
| **Connected Peers** | Peers with an active WireGuard handshake |

### Interface Actions

For each interface you can:
- **Start/Stop/Restart**: Control the interface service
- **Edit**: Modify interface settings
- **View Peers**: Jump to the peers filtered for this interface
- **Delete**: Remove the interface (stops it first)

### Filters

- **Agent Filter**: Show interfaces from a specific site only
- **Status Filter**: Show only Active, Inactive, or All
- **Search**: Filter by interface name

---

## Adding Peers (Clients)

Navigate to **VPN** > **WireGuard** > **Peers**.

### Tabs

| Tab | What it shows |
|-----|---------------|
| **Standard Clients** | Regular VPN client connections |
| **Connect Clients** | Clients enrolled via enrollment tokens (automated provisioning) |
| **VPN Exit Points** | Overlay provider exit peers |
| **Geo** | Geographic map of peer locations |
| **Templates** | Saved peer configurations for quick reuse |

### Add Simple Peer (Quick Setup)

Click **Add Peer** > **Add Simple**. This is the fastest way to add a client.

| Field | What to enter | Required | Notes |
|-------|--------------|----------|-------|
| **Peer Name** | Friendly name (e.g., "John's Laptop") | No | For your reference |
| **Device Type** | What device this peer runs on | No | Affects the icon shown. Options: Desktop, Laptop, Phone, Tablet, Server, Router, IoT, Other |
| **Interface** | Which WireGuard interface to add this peer to | Yes | Select from dropdown |
| **Template** | Apply a saved template | No | Auto-fills settings from the template |
| **Assigned User** | Link peer to a user account | No | For access control and tracking |
| **Access Duration** | Time-limited access | No | Options: Permanent, 1h, 4h, 8h, 24h, 7d, 30d. Peer expires after duration |
| **Public Key** | WireGuard public key | Yes | Click "Generate Key Pair" to create one, or paste an existing key |
| **Preshared Key (PQ-Safe)** | Post-quantum-resistant tunnel protection | Auto | Generated automatically when the modal opens; toggle off only for compatibility with legacy clients that cannot honour the PSK |
| **Peer IP (IPv4)** | Client's tunnel IP | Yes | Auto-suggested as next available IP from the interface subnet |
| **Peer IP (IPv6)** | Client's IPv6 tunnel IP | No | Auto-suggested if interface has IPv6 |
| **Tunnel Type** | Full or Split tunnel | No | Only shown for overlay_clients interfaces. Full = all traffic through VPN. Split = only specific networks |
| **Allowed IPs** | Networks this peer can access | Auto | Auto-configured based on tunnel type |
| **Bypass Networks** | Networks that bypass the overlay exit (traffic still goes through VPN tunnel to agent, then exits via agent's eth0 instead of the overlay provider) | No | Only for overlay_clients. Use for destinations that should see the agent's IP instead of the provider's IP |

### Add Extended Peer (Full Configuration)

Click **Add Peer** > **Add Manually** for access to all fields.

Additional fields beyond Simple mode:

| Field | What to enter | When to use |
|-------|--------------|-------------|
| **Endpoint** | Peer's public IP:port | For site-to-site or provider connections where the peer has a known public address |
| **Persistent Keepalive** | Seconds between keepalive packets | Set to `25` if the peer is behind NAT. Set to `0` to disable |
| **Server Networks** | Networks the peer can access (via NetworkSelector) | For routing interfaces with split tunnel. Select from your network catalog |
| **Peer Networks** | Networks behind the peer | For routing interfaces. Tells the server what subnets are reachable through this peer |

### Add from Template

Click **Add Peer** > **Add from Template** to start with a saved configuration. Templates pre-fill allowed IPs, tunnel type, keepalive, and other settings. You can override any field before creating.

---

## Post-Quantum Safe Peers (Default)

Privycs creates every WireGuard peer with a 256-bit preshared key (PSK) by
default. The PSK is mixed into the Noise IKpsk2 handshake alongside the
existing X25519 elliptic-curve exchange, so the session stays confidential
as long as **either** input remains unbroken — a property that is not
affected by Shor's algorithm against the classical curve. This is the
recommended Harvest-Now-Decrypt-Later defence for traffic that may need
to remain confidential into the post-quantum era.

### What you see in the UI

All three peer-create modals expose the PSK in slightly different ways:

- **Add Simple** and **Add Manually** show a prominent **PQ-Safe**
  panel with a toggle. The protected state shows a green shield and
  success styling; turning the toggle off switches the panel to an
  amber warning explaining the consequence. Default is **on**, with
  a fresh PSK generated when the modal opens.
- **Add from Template** shows a compact **PQ-Safe status indicator**.
  For regular peers it confirms that the backend will auto-generate a
  PSK on creation. For VPN-provider imports it parses the imported
  config: if the file already carries a `PresharedKey =` line, the
  status reads "PSK present"; if the provider's config omits one, a
  one-click **Generate** button appears so the imported peer still
  ships PQ-Safe.

PSK generation is dispatched in the background as soon as the modal
opens, so the field populates within roughly 25 ms regardless of how
slow other initialisation work happens to be (template loading, next-
available-IP suggestion, etc.).

### When to turn it off

The toggle exists only for compatibility — most modern WireGuard clients
honour PSKs, but a small minority of pre-1.0 implementations or vendor
forks may not. If you need to inter-operate with such a client, switch
the toggle off, but be aware that the peer becomes harvestable: an
attacker recording the session today can decrypt it once a sufficiently
large quantum computer becomes available.

If you turn it off in error, edit the peer and re-generate the PSK; both
sides will reconnect on the next handshake.

### Existing peers created before v0.8.1.159

Peers that pre-date the default-on behaviour may have been created
without a PSK. Open the peer in the edit dialog to see the current
state. The PSK can be added retroactively by re-creating the peer
config (export & re-import on the client) — the public/private keypair
stays the same, only the symmetric PSK changes.

---

## Editing Peers

Click the **Edit** icon on any peer in the table.

All fields from the Add dialogs are editable except the **Public Key** (shown read-only with a copy button).

Special rules for specific interface types:
- **Overlay Providers**: Peer name is strict (max 15 bytes, no special characters) because it becomes a Linux network namespace name
- **Overlay Clients**: Bypass Networks section lets you add/remove networks that bypass the overlay provider exit (traffic still goes through VPN to agent, but exits via agent's eth0)

### Setting Persistent Keepalive

If a peer is behind NAT and connections drop after idle time, edit the peer and:
1. Set **Persistent Keepalive** to `25` seconds
2. Or click the "Set recommended (25s)" button

---

## AllowedIPs Calculator

When configuring which networks a peer can access, click the calculator icon to open the **AllowedIPs Generator**.

### Presets

| Preset | Result | Use Case |
|--------|--------|----------|
| **Full Tunnel** | `0.0.0.0/0, ::/0` | All traffic through VPN |
| **Split Tunnel (Exclude Local)** | Full tunnel minus RFC1918 private ranges | VPN for internet, local LAN direct |
| **Comprehensive Exclusion** | Full tunnel minus all private, link-local, multicast | Maximum exclusion of non-routable addresses |
| **Server Network Only** | Just the server's subnet | Access only VPN resources, everything else direct |

### Custom Exclusions

You can also build custom configurations:
1. Set **Allowed IPs** (base networks, e.g., `0.0.0.0/0`)
2. Add **Excluded IPs** (networks to remove)
3. Use the **Common Exclusions** dropdown for pre-defined sets:
   - Private Networks (10.0.0.0/8, 172.16.0.0/12, 192.168.0.0/16)
   - Loopback (127.0.0.0/8)
   - Link-Local (169.254.0.0/16)
   - Multicast (224.0.0.0/4)

The calculator computes the resulting CIDR ranges and shows the result.

---

## Downloading Client Configuration

After creating a peer, click the **download icon** to get the client configuration.

### Platform Selection

| Platform | What you get |
|----------|-------------|
| **Linux** | `.conf` file for `wg-quick` |
| **Windows** | `.conf` file for WireGuard Windows client |
| **Android** | QR code + `.conf` file for WireGuard app |
| **iOS** | QR code + `.conf` file for WireGuard app |

### Using the QR Code

On Android or iOS, open the WireGuard app, tap the **+** button, and select "Scan from QR code". Point your camera at the QR code shown in the dialog.

### Importing the Private Key

If you generated the key pair on the client side (and only pasted the public key during peer creation), you will need to manually insert your private key into the downloaded `.conf` file. The dialog provides an input field for this.

---

## Peer Templates

Templates let you save common peer configurations for reuse.

### Creating a Template

1. Go to **Peers** > **Templates** tab
2. Click **Add Template**
3. Configure the template with your desired defaults (allowed IPs, keepalive, tunnel type, etc.)
4. Save

### Using a Template

When adding a new peer, select the template from the **Template** dropdown. All template values are pre-filled. You can override any field before creating the peer.

---

## Monitoring WireGuard

### Interface Stats

The Interfaces page shows real-time stats: total peers, connected peers, and per-interface status.

### Peer Connection Status

In the Peers table:
- **Green dot**: Peer has completed a WireGuard handshake recently (connected)
- **Gray dot**: No recent handshake (disconnected or idle)
- **Last Seen**: When the last handshake occurred
- **Traffic**: Total RX/TX bytes for this peer

### Real-Time Detection

Privycs uses kernel-level monitoring (`dmesg` parsing) to detect peer connections within ~5 seconds, much faster than handshake timeout polling.

---

## AmneziaWG (DPI Bypass)

AmneziaWG is a WireGuard fork that adds transport-layer obfuscation so the
VPN handshake is not recognisable to Deep-Packet-Inspection filters used in
censored networks. The cryptography (Curve25519, ChaCha20-Poly1305) is
identical to vanilla WireGuard — only the framing is randomised.

Switch the **DPI Bypass Mode (AmneziaWG)** toggle on in the interface
create/edit wizard to enable obfuscation. The toggle is greyed out for
agents that have not installed the AmneziaWG kernel module + tools
(see [Installation](installation.md#step-3b-amneziawg-kernel-module-optional----dpi-bypass-obfuscation)).

### Recommended-values profiles

The wizard offers two preset profiles via the Generate Recommended buttons.
H1-H4 are always randomised per click so every interface gets unique
magic-header values.

| Profile | When to use | Jc / Jmin / Jmax | S1 / S2 / S3 / S4 | I1 mimicry |
|---|---|---|---|---|
| **Default** | ISP-level blocking, untrusted networks | 7 / 16 / 80 | 24 / 32 / 16 / 8 | none |
| **Aggressive (DPI)** | Active-probing environments (Russia TSPU, China GFW, Iran) | 15 / 40 / 500 | 64 / 64 / 32 / 24 | TLS 1.2 Client Hello mimicry |

The aggressive profile sends a first packet shaped like a TLS Client Hello
record so censor active-probing sees TLS-looking bytes instead of a
WireGuard fingerprint. Bandwidth overhead is roughly +200-400 bytes per
handshake plus a larger junk burst (~5-7 KB instead of ~1 KB at default).
Steady-state tunnel traffic is unaffected.

### Per-peer Junk overrides (Mobile-Roaming)

Per the AmneziaWG specification, only `Jc`, `Jmin` and `Jmax` may vary per
peer. The `H1-H4`, `S1-S4` and `I1-I5` fields are tunnel-wide and must
match between server and every connected peer.

When a peer roams between networks with different DPI environments (home
Wi-Fi vs. cellular vs. censored hotel Wi-Fi) the operator can override
just those three values on the peer-edit form. The override section
appears only on peers attached to obfuscation-enabled interfaces.

### Switching profile — what happens to existing peers

Changing **any** tunnel-wide AWG field after peers are already connected
will break their existing `.conf` files. Per AWG spec the peer's
client sends with the old H1/S1/I1; the server now expects the new
values and drops the incoming packets as invalid.

The wizard shows a confirmation dialog on save with a clear warning. The
required operator workflow:

1. Confirm the dialog. The agent restarts the interface; all peers
   disconnect.
2. For every peer: open the Peers view, click Download Config (or Show QR).
   The newly-generated `.conf` automatically contains the updated AWG
   fields. Peer identity (private key, allowed IPs, name) is preserved —
   only the `[Interface]` section changes.
3. Distribute the new `.conf` (or QR) to the user.
4. The user re-imports / re-scans in their AmneziaWG client.

For >50 peers consider a maintenance window. For deployments at this
scale the redistribution is the operator's responsibility — Privycs does
not push new client configs automatically.

### Client compatibility

Vanilla WireGuard clients (official wireguard-tools, the WireGuard
Windows / macOS / iOS / Android apps) will silently ignore the AWG fields
and fail to handshake against an obfuscated server. Use one of:

- **Privycs VPN Desktop / Android / iOS** clients — auto-detect AWG fields
  in the enrollment payload and switch protocol modes transparently.
- **AmneziaVPN** apps (App Store / Play Store) — import the `.conf`
  manually.
- **amneziawg-tools** CLI on Linux — `awg-quick up <iface>` consumes the
  same `.conf` format.

---

## Common Use Cases

### Remote Access VPN (Road Warrior)

1. Create a **VPN Server** interface on your site
2. Add peers for each user/device
3. Set tunnel type to **Full** for all traffic through VPN, or **Split** for specific networks only
4. Distribute `.conf` files or QR codes to users

### Office-to-Office Connection

1. Create a **Routing** interface on each site
2. Add a peer on Site A pointing to Site B (and vice versa)
3. Set **Server Networks** to networks behind each site
4. Set **Peer Networks** to networks behind the remote site
5. Set **Persistent Keepalive** to `25` on both sides

Or use the [Quick S2S Wizard](vpn-unified.md) for automatic setup.

### Privacy Routing Through VPN Provider

1. Import your VPN provider's WireGuard config (see [Privacy Overlay Guide](overlay-privacy.md))
2. Create an **Exit Node** interface
3. Add client peers to the exit node interface
4. Client traffic exits through the VPN provider

---

## Troubleshooting

| Problem | Solution |
|---------|----------|
| Peer shows disconnected | Check client config matches server. Verify UDP port is open in firewall |
| Handshake but no traffic | Check AllowedIPs on both sides. Verify iptables NAT/MASQUERADE rules |
| High latency | Try lowering MTU (e.g., 1380). Check if the path has packet fragmentation |
| Peer behind NAT disconnects | Set Persistent Keepalive to 25 seconds |
| Port conflict on interface creation | The wizard auto-suggests available ports. If manual, check which ports are already in use |
