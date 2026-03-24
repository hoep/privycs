# MTU: The Silent Performance Killer in Every VPN Deployment

Your VPN works. Users connect, traffic flows, everything looks fine. Then someone opens a large file transfer, a video call starts stuttering, or a specific website refuses to load. The dashboard shows the tunnel is up. Latency looks normal. Bandwidth is fine. But something is wrong.

The problem is almost always MTU.

---

## What MTU Actually Is

Maximum Transmission Unit is the largest packet size a network link can carry without splitting it into pieces. Ethernet defaults to 1500 bytes. Every packet that exceeds the link MTU gets fragmented -- split into smaller pieces, each with its own header overhead, reassembled at the destination.

For a normal network connection, you never think about MTU. Your operating system sets it to 1500, the network handles the rest.

VPNs change everything.

---

## Why VPNs Break MTU

Every VPN protocol wraps your original packet inside another packet. WireGuard adds 60 bytes of overhead (20 bytes IP header, 8 bytes UDP header, 32 bytes WireGuard header). OpenVPN adds 60-70 bytes. IPSec adds 70-100 bytes depending on the cipher suite.

A 1500-byte application packet inside a WireGuard tunnel becomes a 1560-byte packet on the wire. But the wire only accepts 1500. Something has to give.

Three things can happen:

**1. Fragmentation.** The oversized packet gets split into two smaller packets. Each fragment carries its own header overhead. The receiver has to reassemble them. This works, but doubles the packet count for large transfers and adds latency.

**2. Path MTU Discovery.** The sender receives an ICMP "Packet Too Big" message and learns to send smaller packets. This is the correct behavior -- but it requires ICMP to be allowed through all firewalls in the path. Many enterprise firewalls block ICMP.

**3. Black hole.** The packet is too large, fragmentation is disabled (DF bit set), and ICMP is blocked. The packet silently disappears. The sender retransmits. The retransmission also disappears. The connection hangs.

The third scenario is why some websites load fine through your VPN and others time out. The site that sends 800-byte responses works perfectly. The site that sends 1400-byte responses hits the MTU wall.

---

## The Double Encapsulation Problem

It gets worse with overlay routing. When a client connects through a shielded interface, their traffic goes through two VPN tunnels:

```
Client App (1340 bytes max)
  -> Inner WireGuard tunnel (+60 bytes = 1400)
    -> Outer Provider tunnel (+60 bytes = 1460)
      -> Physical wire (1500 limit)
```

Two layers of encapsulation means 120 bytes of overhead. A client configured with MTU 1420 (correct for single encapsulation) will produce packets of 1480 bytes after the first tunnel -- and 1540 bytes after the second. That exceeds 1500 and causes fragmentation or black holes.

The correct MTU for a double-encapsulated client is 1340, not 1420. But how do you know which clients need which value?

---

## The Protocol Differences

Each VPN protocol has different overhead:

| Protocol | Single Encapsulation | Double Encapsulation | Overhead |
|----------|---------------------|---------------------|----------|
| WireGuard | 1420 | 1340 | 60 bytes |
| OpenVPN | 1420 | 1320 | 60-70 bytes |
| IPSec | 1400 | 1320 | 70-100 bytes |

IPSec has the largest overhead because ESP includes an Initialization Vector, padding, and an authentication tag. OpenVPN's overhead varies depending on whether you use TLS-crypt (adds a HMAC) or compression.

These numbers assume a 1500-byte physical link. If your users are on PPPoE (1492 bytes), mobile networks (variable), or satellite links, the numbers shrink further.

---

## What Privycs Does Automatically

When you download a client configuration from Privycs, the MTU is already set correctly based on the interface type:

- **Standard WireGuard client**: `MTU = 1420`
- **Shielded WireGuard client** (routed through VPN provider exit): `MTU = 1340`
- **Shielded OpenVPN client** (routed through VPN provider exit): `tun-mtu 1320` with `mssfix 1280`
- **Shielded IPSec client** (routed through VPN provider exit): `TunnelMTU = 1320` in mobileconfig
- **IPSec namespace veth**: MTU 1400 (accounts for ESP overhead)

The gateway knows whether a client is on a standard or overlay interface and calculates the correct MTU. You do not need to do this math yourself.

MSS clamping (`iptables -t mangle --clamp-mss-to-pmtu`) is automatically applied when traffic crosses protocol boundaries -- for example, when an OpenVPN client's traffic is routed through a WireGuard overlay exit.

---

## The MTU Discovery Tool

Sometimes the automatic values are not enough. A client behind a restrictive corporate firewall might have a path MTU lower than 1500. A site-to-site tunnel over a VPN provider might have additional overhead you did not account for. A misconfigured intermediate router might fragment silently.

Privycs includes a built-in MTU Discovery tool at `/tools/mtu-discovery` that tests the actual path MTU for every peer and client on every interface.

### How It Works

The tool sends ICMP echo requests with the Don't Fragment (DF) bit set, using a binary search to find the maximum packet size that passes through the tunnel without fragmentation:

1. Start with range 576-1500 (IPv4) or 1280-1500 (IPv6)
2. Test the midpoint: `ping -M do -s {size} -c 1 -W 2 {target}`
3. If the ping succeeds, the MTU is at least this large -- try higher
4. If the ping fails (fragmentation needed), the MTU is lower -- try lower
5. Converge to the exact maximum in about 10 steps

The entire discovery takes 10-20 seconds per target. Multiple targets are tested concurrently (up to 5 in parallel).

### What It Tests

The tool handles all three VPN protocols:

**WireGuard peers:** Pings the peer's tunnel IP directly. For site-to-site routing peers (where allowed_ips is a subnet like `10.60.10.0/24`), the tool automatically tries the subnet gateway (.1 and .254 as fallback).

**OpenVPN clients:** Pings the assigned IP (`10.100.121.2`). No interface binding -- the kernel routes through the correct tun interface automatically.

**IPSec connections:** Pings the virtual IP or remote address. For overlay IPSec through namespace-isolated tunnels, the tool is not yet testing inside the namespace.

**Overlay providers:** Pings `1.1.1.1` from inside the network namespace (`ip netns exec ns-US-LAX-MV-201 ping ...`). This tests the actual path MTU through the VPN provider's tunnel to the internet -- the real bottleneck for shielded clients.

### What It Shows

For each tested target, the tool displays:

- **Path MTU**: The maximum packet size that passed through the tunnel
- **Recommended MTU**: The value the client should use (equals the path MTU for normal clients, path MTU minus 80 for overlay providers)
- **Config MTU**: The currently configured value
- **Status**: Optimal (green), acceptable (yellow), problematic (red), or unreachable

A recommendation banner summarizes the findings: if any discovered MTU is lower than the configured value, it warns about potential fragmentation and suggests the correct setting.

### Interface Recommendations

Above the discovery results, the tool shows a configuration overview for every interface on the selected agent:

| Interface | Role | Server MTU | Client MTU | Encapsulation |
|-----------|------|-----------|-----------|---------------|
| WireGuard Standard | Server / Client | 1420 | 1420 | Single (WireGuard) |
| WireGuard Shielded | Overlay Client | 1420 | 1340 | Double (Client WG + Provider WG) |
| OpenVPN Shielded | Overlay Client | 1320 | 1320 | Double (Client OVPN + Provider WG) |
| IPSec Shielded | Overlay Client | 1320 | 1320 | Double (Client IPSec + Provider WG) |

If any interface has a misconfigured MTU, a "Fix" button appears. One click updates the value in the database, regenerates the WireGuard config file on the agent, and restarts the interface. The next WireGuard sync confirms the new value -- no manual intervention needed.

---

## When You Should Run MTU Discovery

- **After deploying a new site.** The path between your server and VPN provider might have a lower MTU than expected.
- **When users report slow transfers or hanging connections.** Fragmentation is the most common cause.
- **After changing VPN providers or datacenter locations.** Different providers have different path MTUs.
- **When adding mobile users.** Cellular networks often have lower path MTUs than wired connections.
- **Periodically.** Network conditions change. An ISP upgrade or routing change can alter the path MTU.

---

## The Math You Do Not Have to Do

The key insight about VPN MTU: the ping inside the tunnel measures the tunnel capacity. That is the value the client should use as its MTU. You do not need to manually subtract WireGuard overhead, because the overhead is added outside the tunnel by the kernel, not inside.

The one exception is overlay providers. When you ping `1.1.1.1` from inside the provider namespace, you measure the outer tunnel capacity. A shielded client's packet will be wrapped in a second tunnel inside that, so you subtract the inner tunnel overhead (60 bytes for WireGuard, plus 20 bytes safety margin).

The tool does this calculation for you. You see the recommended value. You click fix if it is wrong. Done.

---

## Recommended MTU Values

### By Protocol and Encapsulation

| Scenario | Server MTU | Client MTU | Overhead | Notes |
|----------|-----------|-----------|----------|-------|
| WireGuard (standard) | 1420 | 1420 | 60 bytes | Single tunnel, most common setup |
| WireGuard (shielded/overlay) | 1420 | 1340 | 120 bytes | Double encapsulation through VPN provider |
| OpenVPN UDP (standard) | 1420 | 1420 | 60-70 bytes | tun-mtu 1420 in server config |
| OpenVPN UDP (shielded) | 1320 | 1320 | 130 bytes | tun-mtu 1320, mssfix 1280 |
| OpenVPN TCP (standard) | 1400 | 1400 | 80-90 bytes | TCP-in-TCP adds overhead |
| IPSec IKEv2 (standard) | 1400 | 1400 | 70-100 bytes | ESP header + IV + padding + auth tag |
| IPSec IKEv2 (shielded) | 1320 | 1320 | 180 bytes | ESP inside WireGuard tunnel |
| Site-to-site WireGuard | 1420 | 1420 | 60 bytes | Same MTU on both sides |

### By Link Type

| Link Type | Physical MTU | WireGuard Client | WireGuard Shielded | OpenVPN Shielded |
|-----------|-------------|-----------------|-------------------|-----------------|
| Ethernet (standard) | 1500 | 1420 | 1340 | 1320 |
| PPPoE (DSL) | 1492 | 1412 | 1332 | 1312 |
| Mobile 4G/5G | 1440-1500 | 1380-1420 | 1280-1340 | 1260-1320 |
| Satellite (Starlink) | 1440 | 1380 | 1280 | 1260 |
| VPN-in-VPN (double NAT) | 1420 | 1340 | 1260 | 1240 |
| IPv6 only | 1500 | 1400 | 1320 | 1300 |
| Jumbo Frames (datacenter) | 9000 | 8920 | 8840 | 8820 |

### Quick Reference: What to Set Where

| Setting | Where | Default | When to Change |
|---------|-------|---------|---------------|
| Server interface MTU | WireGuard `.conf` on server | 1420 | Only if physical link MTU < 1500 |
| Client MTU | Downloaded `.conf` file | 1420 / 1340 (shielded) | If MTU Discovery shows lower path MTU |
| Namespace veth MTU | Set by agent at namespace creation | 1420 (WG) / 1400 (IPSec) | Never -- managed automatically |
| OpenVPN tun-mtu | Server config + CCD push | 1420 / 1320 (shielded) | If clients report slow large transfers |
| OpenVPN mssfix | CCD push for overlay clients | 1280 | Only for overlay, prevents TCP fragmentation |
| IPSec TunnelMTU | iOS mobileconfig | 1320 | Only for overlay IPSec on iOS |
| MSS Clamping | iptables mangle FORWARD | Auto (--clamp-mss-to-pmtu) | Applied automatically for cross-protocol routing |

### Troubleshooting Decision Tree

**Symptom: Large file transfers are slow or stall**
- Run MTU Discovery on the affected peers
- If discovered MTU < configured MTU: reduce client MTU to discovered value
- If discovered MTU = configured MTU: check for MSS clamping (should be automatic)

**Symptom: Specific websites time out but others work**
- Classic MTU black hole: ICMP blocked somewhere in the path
- Reduce client MTU by 100 bytes and test again
- If that fixes it, binary search for the exact working value (or use the MTU Discovery tool)

**Symptom: VoIP/video calls have quality issues through VPN**
- Fragmentation adds latency to every packet
- Ensure client MTU is set correctly (no fragmentation needed)
- Check if the provider tunnel has lower MTU than expected

**Symptom: Connected but no traffic flows**
- MTU set too high causes silent packet drops (DF bit + no ICMP)
- Try MTU 1280 (IPv6 minimum, works everywhere)
- If traffic flows at 1280: increase gradually to find the maximum

---

## The Bottom Line

Every VPN deployment has an MTU configuration. Most administrators set it once and forget it. When things break, they troubleshoot DNS, firewalls, routing tables -- everything except the 4-digit number that determines whether large packets actually arrive.

Privycs sets the right MTU automatically for each protocol and encapsulation depth. The MTU Discovery tool verifies it against reality. And when reality does not match the configuration, one click fixes it.

Because a VPN that fragments every large packet is a VPN that works 90% of the time. And 90% is not good enough.
