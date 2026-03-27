# Split Tunnel Routing Across All Protocols: Push Routes, Allowed IPs, and Traffic Selectors

Split tunneling is conceptually simple -- some traffic goes through the VPN, some does not. In practice, getting it right depends entirely on the protocol. OpenVPN uses push routes and CCD files. WireGuard uses AllowedIPs. IPSec uses traffic selectors. Each has different semantics, different failure modes, and different levels of ambiguity.

This post covers every routing concept across all three protocols in Privycs, explains the underlying mechanics, and walks through real-world configurations.

---

## The Problem: Full Tunnel vs. Split Tunnel

### Full Tunnel

A full tunnel sends all traffic through the VPN. This is simple and secure: nothing leaks.

But full tunnel has costs:

- **Bandwidth**: Every byte of Netflix, Windows Update, and iCloud Photo sync travels through your VPN server. For a company with 200 employees, this means hundreds of gigabits of traffic that never needed to be encrypted in the first place.
- **Latency**: Traffic to a server 10 ms away now takes a 200 ms detour through your VPN gateway on another continent.
- **Local resources**: The office printer, NAS, and local development server become unreachable unless they are also behind the VPN.
- **Compliance**: Some regulatory frameworks require that certain data categories never leave the corporate network, while others require that personal traffic is not routed through corporate infrastructure.

### Split Tunnel

A split tunnel routes only specific traffic through the VPN. Everything else goes through the client's normal internet connection. This is more efficient, but more complex to configure correctly.

How that complexity manifests depends on the protocol:

- **OpenVPN**: The server pushes routes to the client. Missing routes create ambiguity. Excluded networks need explicit `net_gateway` directives.
- **WireGuard**: AllowedIPs is definitive. What is listed goes through the tunnel. What is not listed stays local. No ambiguity.
- **IPSec/IKEv2**: Traffic selectors define what enters the tunnel. Like WireGuard, they are definitive -- no gaps, no OS-dependent behavior.

---

## OpenVPN Routing

### The push-reset Trap

OpenVPN servers typically push a default gateway redirect to all clients. When you want split tunnel behavior for a specific client, you start by clearing those server defaults with `push-reset` in the client's CCD file.

But `push-reset` does not just remove the VPN default route. It removes all server-pushed routes, including the implicit local gateway route that the client's operating system normally uses. After `push-reset`, the client has:

- Your explicitly pushed VPN routes (if you added any)
- Nothing else

Traffic destined for networks you did not explicitly push has no route. It does not "fall through" to the client's local internet. Depending on the client OS, it either gets dropped silently, falls into the VPN tunnel anyway via the remaining default route, or triggers an ICMP unreachable.

This is where excluded networks become critical.

### Push Routes

Push routes are server-side routing directives that tell the OpenVPN client which networks to send through the VPN tunnel. When a client connects, the server pushes these routes, and the client's operating system adds them to its routing table.

In the CCD file, they look like this:

```
push "route 10.100.0.0 255.255.0.0"
push "route 172.16.50.0 255.255.255.0"
```

Each OpenVPN client can have a CCD (Client Configuration Directory) file named after its Common Name. When the client connects, the server reads this file and applies the directives.

The flow is:

1. Client establishes the TLS tunnel with the server
2. Server looks up the client's Common Name
3. Server reads the CCD file for that Common Name
4. If the file contains `push-reset`, all server-level push directives are cleared
5. Server pushes the routes defined in the CCD file
6. Client adds these routes to its OS routing table

#### Example: Route All Public IPs Through VPN

You want all internet traffic to go through the VPN, but local network access should stay local. The approach: compute the set of all public IP ranges and push them individually.

**Input to the Subnet Calculator:**
- Allowed: `0.0.0.0/0`
- Excluded: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`

**Result:** 45 specific routes covering every public IPv4 address:

```
push "route 1.0.0.0 255.0.0.0"
push "route 2.0.0.0 254.0.0.0"
push "route 4.0.0.0 252.0.0.0"
push "route 8.0.0.0 255.0.0.0"
push "route 9.0.0.0 255.0.0.0"
push "route 11.0.0.0 255.0.0.0"
...
```

#### Example: Only Route Office Network Through VPN

The simple case. You only need access to the office network at `10.100.0.0/16`:

```
push "route 10.100.0.0 255.255.0.0"
```

One line. Traffic to `10.100.x.x` goes through the VPN. Everything else uses the client's default gateway.

### Excluded Networks (net_gateway)

Excluded networks are routes that explicitly tell the OpenVPN client: "send traffic for this network through your local gateway, NOT through the VPN." In the CCD file, they use the `net_gateway` keyword:

```
push "route 10.0.0.0 255.0.0.0 net_gateway"
push "route 172.16.0.0 255.240.0.0 net_gateway"
push "route 192.168.0.0 255.255.0.0 net_gateway"
```

The `net_gateway` directive tells the client to route this traffic through whatever gateway it was using before the VPN connected -- typically the home router or office gateway.

#### Why They Are Needed

This is the most misunderstood part of OpenVPN split tunneling. The intuition is: "If I do not push a route for a network, traffic for that network will just use the client's normal internet connection." This is wrong after `push-reset`.

Here is what actually happens:

**Without push-reset** (full tunnel mode): The server pushes a default gateway redirect. All traffic goes through the VPN.

**With push-reset but only push routes** (broken split tunnel): The server clears all defaults and pushes only your specific routes. Traffic matching those routes goes through the VPN. Traffic for everything else has no explicit route. Depending on the OS:

- On some systems, it falls back to the pre-VPN default route (this is the behavior people expect but should not rely on)
- On other systems, the traffic has no route and is dropped
- On some configurations, the pre-VPN default route was modified but not fully cleared, so traffic unpredictably goes either way

**With push-reset, push routes, AND net_gateway routes** (correct split tunnel): The server pushes VPN routes for traffic that should be tunneled, and `net_gateway` routes for traffic that should stay local. Every destination has an explicit, deterministic route.

#### The Critical Difference

Consider a client with `push-reset` and push routes for all public IPs. What happens to traffic destined for `192.168.1.100` (a local printer)?

**Without net_gateway:**
- No pushed route matches `192.168.1.0/24`
- Behavior is OS-dependent and unreliable
- On many systems, the traffic has no route and is silently dropped
- The printer is unreachable

**With net_gateway:**
- `push "route 192.168.0.0 255.255.0.0 net_gateway"` matches
- The client's OS routes this traffic through the local gateway
- The printer is reachable
- This is deterministic across all operating systems

### Networks Behind Peer (iroute)

An `iroute` directive tells the OpenVPN server that a specific network exists behind a specific client. Without iroute, the server has no way to know that traffic destined for `192.168.1.0/24` should be sent through Client A's tunnel rather than Client B's or dropped entirely.

In the CCD file:

```
iroute 192.168.1.0 255.255.255.0
```

Note: `iroute` does NOT have a `push` prefix. It is a server-side directive that affects the server's internal routing table, not the client's.

#### The Use Case: Branch Office Gateway

The canonical use case is a branch office:

- Main office has a VPN server
- Branch office has an OpenVPN client running on a router or gateway device
- Behind the branch office client is a LAN (`192.168.1.0/24`) with workstations, printers, and servers
- Main office users need to reach the branch LAN

Without `iroute`, packets to `192.168.1.50` arrive at the server and get dropped. With `iroute`, the server forwards them through the branch client's tunnel.

**Important details:**

- **iroute is server-side only.** The client never sees this directive.
- **iroute needs a companion push route.** Other clients need a pushed route for `192.168.1.0/24` so their OS knows to send that traffic into the VPN tunnel.
- **The branch client must have IP forwarding enabled.** Without `net.ipv4.ip_forward = 1` and appropriate firewall rules, packets arrive via the tunnel but never reach the LAN.

### Where to Configure (OpenVPN)

In Privycs:

1. Navigate to **VPN > OpenVPN > Clients** or **VPN > Unified > Connections**
2. Click the edit button on the client
3. **Client Push Routes**: Enter networks in CIDR notation (e.g., `10.100.0.0/16`), one per line
4. **Excluded Networks**: Enter networks to keep local (e.g., `192.168.0.0/16`), one per line
5. **Networks Behind Peer**: Enter networks behind this client (e.g., `192.168.1.0/24`), one per line
6. Save -- the gateway writes the CCD file via the agent

Privycs automatically converts CIDR notation to OpenVPN's subnet mask format and adds the appropriate `push "route ..."`, `push "route ... net_gateway"`, or `iroute` prefix.

### The Complete CCD File

For a branch office client:

```
push-reset
ifconfig-push 10.100.50.2 255.255.255.0
push "route 10.100.0.0 255.255.0.0"
iroute 192.168.1.0 255.255.255.0
```

For a remote employee with full public IP tunneling:

```
push-reset
ifconfig-push 10.100.50.3 255.255.255.0
push "route 1.0.0.0 255.0.0.0"
push "route 2.0.0.0 254.0.0.0"
push "route 4.0.0.0 252.0.0.0"
... (45 routes)
push "route 192.168.1.0 255.255.255.0"
push "route 10.0.0.0 255.0.0.0 net_gateway"
push "route 172.16.0.0 255.240.0.0 net_gateway"
push "route 192.168.0.0 255.255.0.0 net_gateway"
```

Every route is explicit. Every destination has a defined path. No OS-dependent guesswork.

---

## WireGuard Routing

### AllowedIPs

WireGuard's routing model is fundamentally different from OpenVPN's. There are no push directives, no CCD files, and no server-side route injection. Instead, routing is entirely controlled by `AllowedIPs` on each peer.

`AllowedIPs` serves two purposes simultaneously:

1. **Routing table**: Any packet destined for an IP within AllowedIPs is sent through this peer's tunnel.
2. **Access control list**: Any packet arriving from this peer with a source IP outside AllowedIPs is dropped.

This dual role means there is no ambiguity. If a CIDR is in AllowedIPs, traffic goes through the tunnel. If it is not, traffic stays local. There is no "push-reset trap" because there is nothing to reset.

#### Full Tunnel

```ini
[Peer]
PublicKey = <peer-public-key>
AllowedIPs = 0.0.0.0/0, ::/0
Endpoint = vpn.example.com:51820
```

`AllowedIPs = 0.0.0.0/0` means all IPv4 traffic goes through this peer. Combined with `::/0`, all IPv6 traffic does too.

#### Split Tunnel

```ini
[Peer]
PublicKey = <peer-public-key>
AllowedIPs = 10.100.0.0/16, 192.168.1.0/24
Endpoint = vpn.example.com:51820
```

Only traffic for `10.100.0.0/16` and `192.168.1.0/24` goes through the tunnel. Everything else -- web browsing, streaming, local network -- stays on the client's default route.

#### No Need for Excluded Networks

This is the key difference from OpenVPN. In WireGuard, you do not need explicit "excluded network" directives. Anything not listed in AllowedIPs automatically stays local. There is no `net_gateway` equivalent because there is no need for one.

Want all public IPs tunneled but private IPs local? Use the Subnet Calculator to compute AllowedIPs that cover `0.0.0.0/0` minus `10.0.0.0/8`, `172.16.0.0/12`, and `192.168.0.0/16`. The result is a set of CIDRs covering all public IP space:

```ini
AllowedIPs = 1.0.0.0/8, 2.0.0.0/7, 4.0.0.0/6, 8.0.0.0/7, 11.0.0.0/8, ...
```

No ambiguity. No OS-dependent behavior. No gaps.

### Networks Behind Peer

In WireGuard, declaring "networks behind a peer" is simply adding those CIDRs to AllowedIPs on the server side. There is no separate `iroute` concept.

**Example: Branch office with LAN `192.168.1.0/24`**

On the server's WireGuard config, the branch peer entry:

```ini
[Peer]
PublicKey = <branch-office-key>
AllowedIPs = 10.100.50.2/32, 192.168.1.0/24
```

The server automatically routes any packet destined for `192.168.1.0/24` through the branch office peer's tunnel. No companion directive needed -- AllowedIPs handles both routing and ACL.

For other clients to reach the branch LAN, their own configs need `192.168.1.0/24` in the server peer's AllowedIPs:

```ini
[Peer]
PublicKey = <server-key>
AllowedIPs = 10.100.0.0/16, 192.168.1.0/24
Endpoint = vpn.example.com:51820
```

The branch office machine still needs IP forwarding enabled and appropriate firewall rules, just like with OpenVPN.

### Subnet Calculator for WireGuard

The Subnet Calculator at **/tools/subnet-calculator** generates WireGuard AllowedIPs output directly:

1. Enter `0.0.0.0/0` as Allowed IPs
2. Add exclusions (e.g., Private Networks preset: `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`)
3. Click Calculate
4. Copy the **WireGuard AllowedIPs** output -- a comma-separated list ready for the config file

The calculator also generates platform-specific bypass scripts for Linux (`ip route`), macOS (`route -n`), and Windows (`route add`) that implement the same exclusions at the OS level. These scripts are informational -- they are not automatically applied. If you want to use them, you must manually add them to your WireGuard configuration's `PostUp`/`PostDown` directives or run them separately on the client.

### Where to Configure (WireGuard)

In Privycs, AllowedIPs is configured per peer:

1. Navigate to the WireGuard interface detail page
2. Click edit on the peer
3. **Allowed IPs**: Enter CIDRs that should be routed through the tunnel
4. **Networks Behind Peer**: Enter CIDRs for networks behind this peer (added to AllowedIPs on the server side)
5. Save -- the agent regenerates the WireGuard config and applies it

---

## IPSec / IKEv2 Routing

### Traffic Selectors

IPSec uses traffic selectors (TS) to define which traffic enters the tunnel. Unlike OpenVPN's push mechanism, traffic selectors are negotiated during IKE SA establishment and are definitive -- like WireGuard's AllowedIPs, there is no ambiguity about what goes through the tunnel.

Traffic selectors are configured per child SA in `swanctl.conf`:

```
connections {
    office {
        children {
            net {
                local_ts = 10.100.0.0/16
                remote_ts = 0.0.0.0/0
            }
        }
    }
}
```

- **`local_ts`** (local traffic selector): Defines which networks on the server side are accessible through the tunnel.
- **`remote_ts`** (remote traffic selector): Defines which traffic from the client side should enter the tunnel.

#### Full Tunnel

```
remote_ts = 0.0.0.0/0
```

All client traffic goes through the tunnel. The IPSec policy installed in the kernel's XFRM framework intercepts every packet and encrypts it.

#### Split Tunnel

```
remote_ts = 10.0.0.0/8, 172.16.0.0/12
```

Only traffic destined for `10.0.0.0/8` and `172.16.0.0/12` is intercepted by the XFRM policy. Everything else bypasses the tunnel entirely.

### Split Tunnel Behavior on Clients

Traffic selectors are pushed to clients during IKE negotiation, but how clients apply them depends on the platform:

- **iOS/macOS**: Traffic selectors are applied via the IKEv2 configuration payload. The OS installs routing policies automatically. No manual route configuration needed.
- **Windows**: Traffic selectors are applied as IPSec transport policies. The Windows IPSec driver intercepts matching traffic.
- **Linux (strongSwan)**: XFRM policies are installed in the kernel. The `ip xfrm policy` table shows exactly which traffic selectors are active.

Unlike OpenVPN, there is no "push-reset problem." Traffic selectors are negotiated as a complete set. If a destination is not covered by any traffic selector, it goes through the normal routing table -- deterministically, on every platform.

### Networks Behind Peer

IPSec uses `local_ts` on the remote side to declare which networks are behind it. This is the equivalent of OpenVPN's `iroute` and WireGuard's AllowedIPs.

**Example: Branch office declaring its LAN**

Branch office swanctl.conf:
```
connections {
    to-hq {
        children {
            branch-net {
                local_ts = 192.168.1.0/24
                remote_ts = 10.100.0.0/16
            }
        }
    }
}
```

Server swanctl.conf:
```
connections {
    branch {
        children {
            branch-net {
                local_ts = 10.100.0.0/16
                remote_ts = 192.168.1.0/24
            }
        }
    }
}
```

The server's `remote_ts` for that connection includes `192.168.1.0/24`, telling the XFRM framework to route that traffic through the branch office's SA.

### Mobile Profiles (iOS/macOS)

For mobile devices, IPSec split tunnel configuration is embedded in the mobileconfig profile:

- **Full tunnel**: Set `IncludeAllNetworks = true` combined with `ExcludeLocalNetworks = true`. This forces all traffic through the VPN while still allowing local network access (printers, AirDrop, etc.).
- **Split tunnel**: Define specific routes in the profile's `IPv4` dictionary. Only traffic matching those routes enters the tunnel.
- **Certificate-based authentication**: The profile includes the CA certificate and client certificate, enabling automatic reconnect without user interaction.
- **DNS**: The profile can include `DNSSettings` with a `ServerAddresses` array pointing to the VPN's internal DNS server, and `SupplementalMatchDomains` to scope DNS queries.

### XFRM and Kernel-Level Routing

IPSec routing operates at the kernel level through the XFRM framework, which is fundamentally different from how OpenVPN and WireGuard handle traffic:

- **No tunnel interface**: Unlike WireGuard (`wg0`) or OpenVPN (`tun0`), IPSec typically does not create a visible network interface. Traffic is intercepted by XFRM policies before it reaches the routing table.
- **Policy-based routing**: The kernel checks XFRM policies (based on traffic selectors) before normal routing. Matching traffic is encrypted and sent to the peer.
- **Mark-based rerouting**: For overlay routing scenarios, Privycs uses `set_mark_in` in the child SA configuration. This marks decapsulated packets, which forces a fresh FIB lookup via `skb_dst_drop()` so that source-based routing rules (like table 100 for DNS) work correctly.

### Where to Configure (IPSec)

In Privycs, IPSec traffic selectors are configured per interface:

1. Navigate to **VPN > IPSec > Interfaces**
2. Edit the interface or child SA
3. **Local Networks**: Enter CIDRs that should be accessible through the tunnel (maps to `local_ts`)
4. **Remote Networks**: Enter CIDRs for traffic that should enter the tunnel from the client side (maps to `remote_ts`)
5. Save -- the gateway pushes the updated swanctl.conf to the agent

---

## Bypass Networks (Overlay)

### What They Are

Bypass networks are a Privycs-specific concept for overlay/privacy tunnels. When you route a client's traffic through a commercial VPN provider (e.g., Mullvad, IVPN) via an overlay interface, all traffic goes through that provider's exit node. Bypass networks let you punch holes in this routing for specific destinations.

It is important to understand what "bypass" means here. The traffic still travels through the VPN tunnel from the client to the Privycs agent -- bypass networks do NOT cause traffic to leave the client directly. Instead, the agent routes bypassed traffic out through its own standard internet connection (eth0) rather than forwarding it into the overlay provider's exit tunnel.

**Normal overlay traffic flow:**
```
Client -> VPN Tunnel -> Agent -> Overlay Exit (e.g., Mullvad) -> Internet
```

**Bypass network traffic flow:**
```
Client -> VPN Tunnel -> Agent -> Agent's eth0 (standard interface) -> Internet
```

The destination sees the agent's public IP instead of the overlay provider's IP. The client's real IP is never exposed in either case -- the VPN tunnel between client and agent is always used.

### Bypass Networks vs. Excluded Networks

These two concepts are often confused. They operate at different points in the network path:

- **Excluded Networks** (OpenVPN `net_gateway` / omitted from WireGuard AllowedIPs): These are **client-side**. Traffic for excluded networks never enters the VPN tunnel at all. It goes directly from the client's local network interface to the destination. The flow is: `Client -> Client's local gateway -> Internet`.

- **Bypass Networks** (overlay feature): These are **server-side** (agent-side). Traffic for bypassed networks still enters the VPN tunnel and reaches the agent, but the agent routes it out through its own internet connection instead of the overlay provider. The flow is: `Client -> VPN Tunnel -> Agent -> Agent's eth0 -> Internet`.

### The Use Case: Streaming and Geo-Routing

You route all of a client's traffic through a Mullvad exit in Switzerland for privacy. But:

- Netflix needs to see your home country IP (the agent's IP) for content licensing
- Your bank blocks logins from foreign IPs
- Certain services perform poorly when routed through an additional hop

Bypass networks solve this by routing specific destinations around the overlay exit tunnel, through the agent's standard internet connection instead.

### How They Work

Bypass rules can be CIDR-based (e.g., `23.246.0.0/18` for a specific CDN range) or domain-based (e.g., `netflix.com`, `mybank.com`). Domain-based rules are resolved to IP addresses and translated into routing exceptions on the agent.

When a bypass is active:
- Traffic to the bypassed destination goes through the VPN tunnel to the agent, then out through the agent's standard internet connection (eth0)
- All other traffic goes through the VPN tunnel to the agent, then through the overlay provider's exit
- The bypass is transparent to the application -- no proxy configuration needed
- The destination sees the agent's public IP for bypassed traffic, and the overlay provider's IP for everything else

### Where to Configure

1. Navigate to the overlay client configuration
2. Click edit on the specific overlay client
3. Find the **Bypass Networks** field
4. Enter CIDR ranges or domain names
5. Save

---

## The Subnet Calculator

### Overview

The Subnet Calculator is available at **/tools/subnet-calculator** in the Privycs dashboard. It solves the CIDR exclusion problem: given a set of allowed networks and a set of excluded networks, compute the minimal set of CIDR ranges that cover the difference.

### Inputs

- **Allowed IPs**: The base networks. Default is `0.0.0.0/0` (all IPv4). This is what you want to route through the VPN before carving out exceptions.
- **Excluded IPs**: Networks to remove from the allowed set. These are the networks that should NOT go through the VPN.

### Outputs

The calculator produces outputs for all three protocols simultaneously:

**WireGuard AllowedIPs**: A comma-separated list of CIDR ranges for the `AllowedIPs` field in a WireGuard peer configuration.

**OpenVPN Push Routes**: The same ranges formatted as `push "route X.X.X.X Y.Y.Y.Y"` directives, ready to paste into a CCD file or the Privycs client push routes field.

**OpenVPN Excluded Networks (net_gateway)**: The excluded networks formatted as `push "route X.X.X.X Y.Y.Y.Y net_gateway"` directives.

**IPSec Traffic Selectors**: The ranges formatted as comma-separated CIDRs suitable for `remote_ts` or `local_ts` values in swanctl.conf.

**Platform Bypass Scripts**: OS-specific route commands for Linux (`ip route`), macOS (`route -n add`), and Windows (`route add`). These are informational reference output -- they are not automatically applied to any configuration. To use them, manually add them to your WireGuard `PostUp`/`PostDown` directives or execute them as standalone scripts on the client.

### Step-by-Step: Generate and Apply Split Tunnel Routes

1. Open the Subnet Calculator at **/tools/subnet-calculator**
2. Enter `0.0.0.0/0` as the Allowed IP (this is the default)
3. Add your exclusions. Click the **Private Networks** preset to quickly add `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`
4. Click **Calculate**
5. Copy the output for your protocol:
   - **WireGuard**: Copy the AllowedIPs line into the peer configuration
   - **OpenVPN**: Copy both the push routes and excluded networks into the client configuration
   - **IPSec**: Copy the traffic selector CIDRs into the child SA configuration
6. Save the configuration -- the gateway applies it via the agent

---

## Putting It All Together

### Real-World Scenario: Company with Branch Office

**Setup:**
- Main office in Berlin with VPN server (`10.100.0.0/16`)
- Branch office in Munich with a LAN (`192.168.1.0/24`) behind a VPN client
- Remote employees need split tunnel: public IPs through VPN, private IPs local
- Main office needs to reach branch office LAN (and vice versa)

#### OpenVPN Configuration

**Branch Office Client CCD:**
```
push-reset
ifconfig-push 10.100.50.2 255.255.255.0
push "route 10.100.0.0 255.255.0.0"
iroute 192.168.1.0 255.255.255.0
```

**Remote Employee CCD:**
```
push-reset
ifconfig-push 10.100.50.3 255.255.255.0
push "route 1.0.0.0 255.0.0.0"
push "route 2.0.0.0 254.0.0.0"
... (45 routes for all public IPs)
push "route 192.168.1.0 255.255.255.0"
push "route 10.0.0.0 255.0.0.0 net_gateway"
push "route 172.16.0.0 255.240.0.0 net_gateway"
push "route 192.168.0.0 255.255.0.0 net_gateway"
```

#### WireGuard Configuration

**Server config -- Branch Office Peer:**
```ini
[Peer]
PublicKey = <branch-key>
AllowedIPs = 10.100.50.2/32, 192.168.1.0/24
```

**Server config -- Remote Employee Peer:**
```ini
[Peer]
PublicKey = <employee-key>
AllowedIPs = 10.100.50.3/32
```

**Remote Employee client config:**
```ini
[Peer]
PublicKey = <server-key>
AllowedIPs = 1.0.0.0/8, 2.0.0.0/7, 4.0.0.0/6, 8.0.0.0/7, 11.0.0.0/8, ..., 192.168.1.0/24
Endpoint = vpn.example.com:51820
```

No excluded networks needed. Private IPs not in AllowedIPs stay local automatically.

#### IPSec Configuration

**Server swanctl.conf -- Branch Office Connection:**
```
connections {
    branch-munich {
        children {
            branch-net {
                local_ts = 10.100.0.0/16
                remote_ts = 192.168.1.0/24
            }
        }
    }
}
```

**Server swanctl.conf -- Remote Employee Connection:**
```
connections {
    employee {
        children {
            split-tunnel {
                local_ts = 10.100.0.0/16, 192.168.1.0/24
                remote_ts = 0.0.0.0/0
            }
        }
    }
}
```

Traffic selectors handle everything. No push-reset, no net_gateway, no iroute.

### Configuration Checklist

For any split tunnel deployment, regardless of protocol:

- [ ] **All VPN-destined networks** have explicit routes/AllowedIPs/traffic selectors
- [ ] **Local networks** are either explicitly excluded (OpenVPN) or simply not listed (WireGuard/IPSec)
- [ ] **Networks behind peers** are declared (iroute for OpenVPN, AllowedIPs for WireGuard, local_ts for IPSec)
- [ ] **IP forwarding** is enabled on any device acting as a gateway for a network behind it
- [ ] **Firewall rules** allow forwarded traffic between the tunnel interface and the LAN interface
- [ ] **The Subnet Calculator** was used for complex exclusion math rather than manual computation
- [ ] **DNS** is configured to use the VPN's DNS server for internal domains

---

## Protocol Comparison

| Feature | WireGuard | OpenVPN | IPSec/IKEv2 |
|---------|-----------|---------|-------------|
| Route mechanism | AllowedIPs | push "route" via CCD | Traffic Selectors (local_ts/remote_ts) |
| Full tunnel | AllowedIPs = 0.0.0.0/0 | redirect-gateway | remote_ts = 0.0.0.0/0 |
| Split tunnel | Specific AllowedIPs | push-reset + push routes | Specific remote_ts |
| Excluded networks | Not needed (not listed = local) | net_gateway routes required | Not needed (TS is definitive) |
| Networks behind peer | Add CIDRs to AllowedIPs | iroute directive | local_ts declaration |
| Route ambiguity risk | None | High (push-reset gaps) | None |
| Tunnel interface | wg0 (visible) | tun0 (visible) | None (XFRM policies) |
| Route application | Kernel routing table | OS routing table | XFRM policy database |
| Calculator output | AllowedIPs list | Push routes + net_gateway | Traffic selector CIDRs |
| Client configuration | Static per-peer | Dynamic via CCD push | Negotiated via IKE |

---

## Summary

Split tunnel routing in Privycs works across all three VPN protocols, but each uses different mechanics:

| Mechanism | OpenVPN | WireGuard | IPSec/IKEv2 |
|-----------|---------|-----------|-------------|
| **Route VPN traffic** | `push "route X.X.X.X Y.Y.Y.Y"` | `AllowedIPs = X.X.X.X/N` | `remote_ts = X.X.X.X/N` |
| **Keep traffic local (client-side)** | `push "route X.X.X.X Y.Y.Y.Y net_gateway"` | Omit from AllowedIPs | Omit from traffic selectors |
| **Declare networks behind peer** | `iroute X.X.X.X Y.Y.Y.Y` | Add to peer's AllowedIPs | `local_ts = X.X.X.X/N` |
| **Bypass overlay exit (agent-side)** | Per-client bypass rules | Per-client bypass rules | Per-client bypass rules |

The Subnet Calculator at **/tools/subnet-calculator** generates output for all three protocols from a single calculation, eliminating the manual CIDR math that makes split tunneling error-prone.

WireGuard and IPSec have an inherent advantage: their routing mechanisms are definitive. What is listed goes through the tunnel; what is not listed stays local. OpenVPN requires explicit handling of both sides -- routes into the tunnel AND routes to keep local -- making it more error-prone but also more flexible for complex CCD-based per-client configurations.

All configurations are managed per-client through the Privycs dashboard and are applied automatically via the gateway-to-agent synchronization pipeline.
