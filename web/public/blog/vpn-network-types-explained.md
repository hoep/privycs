# Five Types of VPN Networks: Server Networks, Peer Networks, Exit Networks, Bypass Networks, and Excluded Networks

Every VPN routes traffic. But not all traffic should be routed the same way. A site-to-site link between two offices has different requirements than a privacy tunnel through an exit provider. A remote worker needs access to internal servers but wants their local printer to still work.

Privycs handles these scenarios with five distinct network routing concepts. They control where traffic enters the tunnel, where it exits, and what gets excluded entirely. Understanding the differences is the key to building a VPN that works exactly how you need it.

---

## 1. Server Networks -- What You Can Reach Through the VPN

**Direction:** Server tells the client: "These networks are accessible through me."

**Technical implementation:** Becomes the `AllowedIPs` field in the client's WireGuard configuration. In OpenVPN, these are `push "route"` directives.

**When empty:** Full tunnel -- all traffic goes through the VPN (`0.0.0.0/0, ::/0`).

**When populated:** Split tunnel -- only the listed networks go through the VPN.

### Example: Office Split Tunnel

Your company has three office networks. You want remote workers to access them through the VPN, but stream YouTube directly:

```
Server Networks: 10.10.10.0/24, 10.10.20.0/24, 10.10.30.0/24
```

The client's WireGuard config becomes:

```ini
[Peer]
AllowedIPs = 10.10.10.0/24, 10.10.20.0/24, 10.10.30.0/24
```

Traffic to `10.10.10.50` (office file server) goes through the VPN. Traffic to `youtube.com` goes directly. The client decides locally based on the routing table.

### Example: Full Tunnel (Privacy)

No server networks defined. AllowedIPs becomes `0.0.0.0/0, ::/0`. Everything goes through the VPN. Your ISP sees only encrypted WireGuard traffic, nothing else.

---

## 2. Peer Networks -- What Exists Behind Your Device

**Direction:** Client tells the server: "I have these networks behind me."

**Technical implementation:** Added to the server's routing table. Traffic destined for these networks is forwarded through the peer's tunnel.

### Example: Site-to-Site VPN

Your home office has a LAN at `192.168.9.0/24`. Your company server needs to reach devices on that LAN (a NAS, a development machine, a printer).

```
Peer Networks: 192.168.9.0/24
```

The server learns: "To reach `192.168.9.0/24`, send packets through this peer's WireGuard tunnel." Other peers on the VPN can now access your home LAN through the server.

### Example: Multi-Site Routing

Three offices, each as a WireGuard router peer:

| Peer | Peer Networks |
|------|--------------|
| Vienna Office | 10.10.10.0/24, 10.10.20.0/24 |
| Graz Branch | 10.20.10.0/24 |
| Milan Office | 10.30.10.0/24 |

The VPN server aggregates all three into its routing table. A device in Vienna can reach a printer in Milan by sending traffic through the VPN. The server knows which peer to forward to based on the destination IP.

---

## 3. Exit Networks -- Where Your Traffic Leaves the VPN

**Direction:** Server routes traffic through a VPN exit provider (Mullvad, ProtonVPN, or a self-hosted exit node).

**Technical implementation:** Exit points run in isolated Linux network namespaces. Each namespace has its own routing table, firewall rules, and tunnel to the provider. Traffic enters through a veth pair and exits through the provider's tunnel.

### Example: Privacy Overlay

You connect to your Privycs gateway as a "shielded" client. Your traffic path:

```
Your device (10.100.113.2)
  -> WireGuard tunnel to gateway
    -> Gateway routes to exit namespace (ns-AT-VIE-MV-001)
      -> OpenVPN/WireGuard tunnel to Mullvad Vienna
        -> Internet (with Mullvad's IP address)
```

Your ISP sees: encrypted WireGuard traffic to your gateway.
Websites see: Mullvad's IP address in Vienna.
Your gateway sees: encrypted traffic passing through to the exit namespace.

### Example: Geo-Routing

Different exit points for different use cases:

| Exit | Provider | Location | Use Case |
|------|----------|----------|----------|
| AT-VIE-MV-001 | Mullvad | Vienna | Default browsing |
| US-NYC-MV-302 | Mullvad | New York | US streaming |
| JP-TYO-MV-201 | Mullvad | Tokyo | Japanese content |

The routing manager selects the best exit based on health, latency, and configured policies. If an exit goes down, traffic is automatically rerouted to a healthy one.

---

## 4. Bypass Networks -- Stay in the Tunnel, Skip the Exit

**Direction:** Server-side rule: "This traffic stays in the VPN tunnel but does NOT go through the exit provider."

**Technical implementation:** IP rules in the overlay namespace route specified destination CIDRs directly instead of through the provider tunnel. The traffic remains encrypted in the WireGuard tunnel between client and server, but exits at the server instead of the provider.

**Key property:** Traffic is still encrypted. Your ISP cannot see the destination. The difference is WHERE it exits -- at your server instead of at the VPN provider.

### Example: Access Office Network Through Privacy Tunnel

You use a full tunnel through Mullvad for privacy. But you also need to reach your office network at `10.10.10.0/24`. Without bypass networks, that traffic would go: your device -> gateway -> Mullvad -> internet -> office. That makes no sense -- the office is directly reachable from the gateway.

```
Bypass Networks: 10.10.10.0/24
```

Now the traffic path is:

```
10.10.10.50 (office server):
  Your device -> WireGuard tunnel -> Gateway -> [Bypass: direct route] -> 10.10.10.50

youtube.com:
  Your device -> WireGuard tunnel -> Gateway -> Mullvad -> youtube.com
```

Both paths are encrypted in the WireGuard tunnel. The difference is the exit point: office traffic exits at your gateway, internet traffic exits at Mullvad.

### Example: Streaming with Internal Access

You have a shielded VPN for privacy. Bypass networks let you access internal resources without leaving the tunnel:

```
Bypass Networks:
  10.10.10.0/24    (Office LAN)
  10.20.10.0/24    (Branch office)
  192.168.9.0/24   (Home NAS)
  10.100.10.0/24   (Server management)
```

Internet traffic -> Mullvad exit (privacy protected).
Internal traffic -> direct from gateway (fast, no provider hop).
All traffic -> encrypted in the WireGuard tunnel (ISP sees nothing).

---

## 5. Excluded Networks -- Remove from the Tunnel Entirely

**Direction:** Client-side rule: "This traffic does NOT enter the VPN tunnel at all."

**Technical implementation:** For OpenVPN, this uses `push "route X.X.X.X net_gateway"` which tells the client to route the specified network through its local gateway instead of the tunnel. For WireGuard, the system auto-calculates AllowedIPs by subtracting excluded CIDRs from `0.0.0.0/0` using CIDR arithmetic.

**Key property:** Traffic is NOT encrypted. Your ISP CAN see the destination. Only use this for networks that are already local (same LAN).

### Example: Local Network Printer

You have a full tunnel VPN for privacy. But your network printer at `192.168.1.0/24` is on your local WiFi. Without excluded networks, print jobs would go: your device -> VPN tunnel -> server -> internet -> back to your printer. That fails because `192.168.1.0/24` is not routable on the internet.

```
Excluded Networks: 192.168.1.0/24
```

**WireGuard AllowedIPs calculation:**

Before:
```ini
AllowedIPs = 0.0.0.0/0, ::/0
```

After (auto-calculated via CIDR subtraction):
```ini
AllowedIPs = 0.0.0.0/1, 128.0.0.0/2, 192.0.0.0/9, 192.128.0.0/11,
             192.160.0.0/13, 192.168.0.0/24, 192.168.2.0/23,
             192.168.4.0/22, 192.168.8.0/21, 192.168.16.0/20,
             192.168.32.0/19, 192.168.64.0/18, 192.168.128.0/17,
             192.169.0.0/16, 192.170.0.0/15, 192.172.0.0/14,
             192.176.0.0/12, 192.192.0.0/10, 193.0.0.0/8,
             194.0.0.0/7, 196.0.0.0/6, 200.0.0.0/5,
             208.0.0.0/4, 224.0.0.0/3, ::/0
```

This is the mathematical complement of `0.0.0.0/0` minus `192.168.1.0/24`. Every IP address on the internet is covered EXCEPT `192.168.1.0/24`. Traffic to the printer goes directly over WiFi.

**OpenVPN equivalent:**
```
push "route 192.168.1.0 255.255.255.0 net_gateway"
```

Much simpler syntax, but same effect.

### Example: Smart Home Devices

Your IoT devices (smart lights, thermostat, security cameras) are on `192.168.2.0/24`. They need local access and cannot be reached through the VPN:

```
Excluded Networks:
  192.168.1.0/24   (Local LAN with printer)
  192.168.2.0/24   (IoT / Smart Home)
```

Everything else goes through the VPN. Local devices remain accessible.

---

## Bypass vs Excluded -- The Critical Difference

These two concepts sound similar but have fundamentally different security properties:

| Property | Bypass Networks | Excluded Networks |
|----------|----------------|-------------------|
| **Where it's enforced** | Server (IP rules) | Client (AllowedIPs / net_gateway) |
| **Traffic encrypted?** | Yes (in WireGuard tunnel) | No (leaves tunnel entirely) |
| **ISP can see destination?** | No | Yes |
| **Use case** | Internal networks reachable from server | Local networks on client's LAN |
| **WireGuard support** | Yes | Yes (CIDR subtraction) |
| **OpenVPN support** | Yes | Yes (net_gateway) |

**Rule of thumb:**
- If the network is reachable from the VPN **server** -> use **Bypass**
- If the network is reachable from the **client's local network** -> use **Excluded**

---

## Putting It All Together

A realistic enterprise setup using all five concepts:

```mermaid
graph LR
    A[Alice Laptop] -->|WireGuard Tunnel| B[Privycs Gateway]
    A -.->|Local WiFi| E1[Home LAN 192.168.1.0/24]
    B -->|Overlay| C[Mullvad Vienna]
    C --> D[Internet]
    B -->|Bypass| F1[Office 10.10.10.0/24]
    B -->|Bypass| F2[Servers 10.10.20.0/24]
    B -->|Bypass| F3[Mgmt 10.100.10.0/24]

    style A fill:#00cdab,color:#fff
    style B fill:#1e293b,color:#fff
    style C fill:#8b5cf6,color:#fff
    style D fill:#64748b,color:#fff
    style E1 fill:#ef4444,color:#fff
    style F1 fill:#3b82f6,color:#fff
    style F2 fill:#3b82f6,color:#fff
    style F3 fill:#3b82f6,color:#fff
```

<div style="display:flex;flex-wrap:wrap;gap:12px;margin:8px 0 24px 0;font-size:13px">
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#00cdab;display:inline-block"></span> VPN Client</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#1e293b;display:inline-block"></span> Gateway</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#8b5cf6;display:inline-block"></span> Exit Provider</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#ef4444;display:inline-block"></span> Excluded (no tunnel)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#3b82f6;display:inline-block"></span> Bypass (in tunnel, skip exit)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#64748b;display:inline-block"></span> Internet</span>
</div>

```mermaid
graph LR
    P1[Vienna LAN 10.10.10.0/24] -->|Peer Networks| R[Vienna Router]
    P2[Vienna Servers 10.10.20.0/24] -->|Peer Networks| R
    R -->|WireGuard Tunnel| G[Privycs Gateway]
    G -.->|Server Networks| S1[Graz 10.20.10.0/24]
    G -.->|Server Networks| S2[Milan 10.30.10.0/24]

    style R fill:#00cdab,color:#fff
    style G fill:#1e293b,color:#fff
    style S1 fill:#f59e0b,color:#fff
    style S2 fill:#f59e0b,color:#fff
    style P1 fill:#10b981,color:#fff
    style P2 fill:#10b981,color:#fff
```

<div style="display:flex;flex-wrap:wrap;gap:12px;margin:8px 0 24px 0;font-size:13px">
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#00cdab;display:inline-block"></span> Router / Client</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#1e293b;display:inline-block"></span> Gateway</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#f59e0b;display:inline-block"></span> Server Networks (AllowedIPs)</span>
<span style="display:inline-flex;align-items:center;gap:5px"><span style="width:14px;height:14px;border-radius:3px;background:#10b981;display:inline-block"></span> Peer Networks (behind router)</span>
</div>

---

## Configuration in Privycs

All five network types are configurable through the web UI:

1. **Server Networks:** Edit peer -> Tunnel Mode -> Split Tunnel -> enter network CIDRs
2. **Peer Networks:** Edit peer -> Networks Behind Peer -> enter CIDRs (routing interfaces)
3. **Exit Networks:** Overlay -> Providers -> assign exit points to interfaces
4. **Bypass Networks:** Edit peer -> Bypass Networks -> select from network list (overlay clients)
5. **Excluded Networks:** Edit peer -> Full Tunnel -> Excluded Networks -> select networks to exclude

The config generator handles the rest. WireGuard AllowedIPs, OpenVPN push routes, and server-side IP rules are all computed automatically.

---

*Available in Privycs v0.8.1.104. See the [Admin Guide](/docs/vpn-wireguard) for configuration details.*
