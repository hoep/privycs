# Peer Templates: Define Once, Deploy Everywhere

Adding a new VPN user should take 30 seconds. Select a template, enter a name, click create. The user gets the right tunnel configuration, the right routing policy, the right bypass networks, and the right DNS settings -- without the administrator remembering which of the fifteen configuration options apply to this particular use case.

Peer templates in Privycs encode your organization's VPN policies into reusable configurations. Instead of manually setting tunnel type, AllowedIPs, bypass networks, routing strategy, and DNS for every new peer, you define these once in a template and apply it with a single click.

---

## The Problem Templates Solve

Consider adding a new shielded client to your overlay VPN:

**Without templates:**
1. Create peer on the overlay_clients interface
2. Set tunnel type to "full" (all traffic through VPN)
3. Set AllowedIPs to `0.0.0.0/0, ::/0`
4. Add bypass networks: `203.0.113.0/24` (banking), `198.51.100.0/24` (streaming)
5. Set routing policy to "geo"
6. Configure DNS to use VPN DNS
7. Hope you remembered all six steps correctly

**With templates:**
1. Create peer using "Full Shielded Client" template
2. Done

The template encodes steps 2-6. Every peer created from this template gets identical configuration. No steps forgotten, no inconsistencies between peers.

---

## Template Structure

A peer template defines the default values for a new peer:

### WireGuard Templates

| Field | Description | Example |
|-------|-------------|---------|
| **Template Name** | Human-readable identifier | "Full Shielded Client" |
| **Tunnel Type** | Full or split tunnel | `full` |
| **Allowed IPs** | Networks routed through the VPN | `0.0.0.0/0, ::/0` |
| **Bypass Networks** | Networks that bypass the overlay exit | `203.0.113.0/24` |
| **Persistent Keepalive** | NAT keepalive interval | `25` |
| **DNS** | DNS server configuration | `10.100.10.150` |
| **Interface** | Which interface to create peers on | `wgShield1` |

### OpenVPN Templates

| Field | Description | Example |
|-------|-------------|---------|
| **Template Name** | Identifier | "OpenVPN Road Warrior" |
| **Tunnel Type** | Full or split | `full` |
| **Push Routes** | Routes pushed to the client | `route 10.50.0.0 255.255.0.0` |
| **DNS Servers** | DNS pushed to client | `dhcp-option DNS 10.100.10.150` |
| **Compression** | LZO/LZ4 compression | `lz4-v2` |

### IPSec Templates

| Field | Description | Example |
|-------|-------------|---------|
| **Template Name** | Identifier | "IKEv2 Mobile Client" |
| **Traffic Selectors** | Networks accessible through the tunnel | `10.0.0.0/8` |
| **DNS** | DNS server for the connection | `10.100.10.150` |
| **Certificate Profile** | Which CA to issue certificates from | `privycs-ca-1` |

---

## Creating Templates

### In the Dashboard

1. Navigate to **VPN** > **WireGuard** > **Templates** (or OpenVPN/IPSec Templates)
2. Click **Create Template**
3. Fill in the configuration fields
4. Click **Save Template**

### From an Existing Peer

If you already have a peer configured exactly the way you want:

1. Open the peer's configuration
2. Click **Save as Template**
3. Name the template
4. The peer's current settings become the template defaults

This is the fastest way to create templates -- configure one peer perfectly, then template it for all future peers.

---

## Using Templates

### Quick Add (One Click)

The fastest path to a new peer:

1. Navigate to **VPN** > **Unified** > **Peers**
2. Click **Add from Template**
3. Select the template (e.g., "Full Shielded Client")
4. Enter the peer name
5. Click **Create**

The peer is created with all template values pre-applied:
- AllowedIPs set to `0.0.0.0/0, ::/0` (full tunnel)
- Bypass networks configured
- Routing policy assigned
- DNS configured
- IP address auto-assigned from the interface pool

### Extended Add (Template + Overrides)

Sometimes you need a template's defaults but with one or two changes:

1. Click **Add Extended**
2. Select a template
3. All fields are pre-filled with template values
4. Modify the fields you want to change
5. Click **Create**

The template provides the baseline. You override only what differs.

### Simple Add (No Template)

For one-off configurations that do not match any template:

1. Click **Add Simple** or **Add Manually**
2. Configure every field manually
3. Click **Create**

This is available but should be the exception, not the rule.

---

## Common Template Patterns

### Full Shielded Client

For users whose entire internet traffic should exit through the overlay:

```
Tunnel Type: Full
AllowedIPs: 0.0.0.0/0, ::/0
Bypass Networks: [banking IPs], [local streaming IPs]
Routing Policy: geo
DNS: VPN DNS (10.100.10.150)
```

### Split Tunnel Office Access

For users who only need access to internal networks:

```
Tunnel Type: Split
AllowedIPs: 10.50.0.0/16, 10.60.0.0/16, 10.80.0.0/16
Bypass Networks: (none)
Routing Policy: (none -- no overlay)
DNS: VPN DNS for internal domains only
```

### Mobile Device (iOS/Android)

For mobile devices connecting via IPSec IKEv2:

```
Traffic Selectors: 0.0.0.0/0 (full tunnel)
DNS: 10.100.10.150
Include All Networks: true
Exclude Local Networks: true
Certificate Profile: privycs-ca-1
```

### Connect Client Auto-Enrollment

For devices enrolled via the Connect client:

```
Tunnel Type: Full
AllowedIPs: 0.0.0.0/0, ::/0
Persistent Keepalive: 25
Auto-assigned IP: Yes
Interface: wgMobile1
```

---

## Templates and Cross-Protocol Consistency

You might have WireGuard, OpenVPN, and IPSec clients that all need the same access. Templates help maintain consistency across protocols:

| Template | WireGuard | OpenVPN | IPSec |
|----------|-----------|---------|-------|
| "Full Shield" | AllowedIPs: `0.0.0.0/0` | `redirect-gateway def1` | TS: `0.0.0.0/0` |
| "Office Only" | AllowedIPs: `10.50.0.0/16` | `push route 10.50.0.0 255.255.0.0` | TS: `10.50.0.0/16` |
| "Split + DNS" | AllowedIPs: `10.0.0.0/8` + VPN DNS | `push route` + `dhcp-option DNS` | TS: `10.0.0.0/8` + DNS |

Each protocol expresses the same intent differently. Templates abstract this away -- the administrator thinks in terms of "full shield" or "office only," not protocol-specific syntax.

---

## Template Versioning

Templates evolve over time. When you update a template:

- **Existing peers are not affected.** They keep their current configuration.
- **New peers** created from the template get the updated values.
- **To update existing peers**: Use bulk operations to apply the new template values to selected peers.

This is intentional. Changing a template should not silently modify the configuration of running VPN clients. The administrator explicitly decides when to propagate changes.

---

## Bulk Operations

Templates enable efficient bulk operations:

### Bulk Create

Create 20 peers from the same template in one operation:

1. Select a template
2. Upload a CSV with peer names (and optional overrides)
3. All peers are created with template defaults + any CSV-specified overrides

### Bulk Update

Apply template changes to existing peers:

1. Select peers to update
2. Select the template to apply
3. Choose which fields to update (all, or specific fields only)
4. Preview changes
5. Apply

### Bulk Export

Export configurations for all peers created from a template:

1. Select the template
2. Click **Export All Configurations**
3. Download a ZIP with individual `.conf` files for each peer

---

## When Not to Use Templates

Templates add value when you have repeating patterns. If every peer has a unique configuration with no overlap, templates add overhead without benefit.

In practice, most organizations have 3-5 distinct peer profiles:
- Full shielded (privacy overlay)
- Office access (split tunnel to internal networks)
- Mobile device (IKEv2 full tunnel)
- Site-to-site (inter-office connectivity)
- Connect client (automated enrollment)

Five templates cover 95% of new peer creation. The remaining 5% use manual configuration.
