# Cross-Protocol Exit Pools: Mix WireGuard and OpenVPN Exits in One Client Interface

Every overlay VPN client needs an exit point -- a server where encrypted traffic leaves the tunnel and enters the public internet. In a simple deployment, each client connects to one exit on one protocol. But real-world networks are not simple.

Some exit servers run WireGuard. Others run OpenVPN. Some regions only have coverage on one protocol. A client in Vienna should be able to reach a WireGuard exit in Frankfurt, an OpenVPN exit in Amsterdam, and a WireGuard exit in Zurich -- all from the same client interface, all managed from one configuration screen.

Privycs solves this with cross-protocol exit pools. A single overlay client interface can draw from exits across multiple protocols, multiple provider interfaces, and multiple agents. The routing engine picks the best available exit based on latency, geography, or manual selection.

---

## How Exit Pools Work

Every overlay client interface has a primary provider -- the overlay_providers interface that supplies its default exit points. For a WireGuard Shield interface, this is typically a WireGuard Providers interface on the same agent, containing dozens of exit peers across different countries.

But sometimes the primary provider is not enough. Maybe you want to add OpenVPN exits for countries where your WireGuard provider has no coverage. Maybe you have a second WireGuard provider on a different agent with exits in Asia-Pacific. Maybe you want to mix protocols for redundancy.

The Exit Pool Configuration dialog lets you assign additional exits from any provider on the same agent. These cross-protocol assignments supplement the primary provider exits. The routing engine considers all available exits -- primary and additional -- when selecting the best path for a client.

---

## Agent-Scoped Availability

Not every exit is available to every client. A WireGuard Shield interface on Agent A cannot use exits that only exist on Agent B. The VPN tunnel terminates on a specific server, and the exit namespace must be reachable from that server's network stack.

Privycs enforces this automatically. When you open the exit assignment dialog, only exits from the same agent are shown. If your client runs on the Vienna server, you see Vienna's exits. If it runs on the Helsinki server, you see Helsinki's exits.

This sounds obvious, but getting it wrong is easy. In earlier versions, the available exits API returned exits from all agents. An administrator could assign an exit that existed on a completely different server, and the routing would silently fail. Agent-scoped filtering prevents this class of misconfiguration entirely.

---

## The Assignment Model

Each cross-protocol exit assignment has three properties:

**Priority** determines the selection order. Lower numbers are preferred. A priority-1 WireGuard exit in Frankfurt will be chosen before a priority-5 OpenVPN exit in Amsterdam, assuming both are healthy.

**Weight** controls load distribution within the same priority level. Two exits at priority 1 with weights 70 and 30 will receive approximately 70% and 30% of new connections.

**Enabled** lets you temporarily disable an exit without removing the assignment. Useful during maintenance windows or when investigating performance issues with a specific exit.

---

## Primary Provider Filtering

When assigning additional exits, you only want to see exits that are not already available through the primary provider. If your Shield interface uses VPNProviders1 as its primary provider, all 100 exits from VPNProviders1 are already available -- listing them again in the cross-protocol assignment dialog would be confusing and error-prone.

Privycs filters these out automatically. The assignment panel knows which provider interface is the primary, and excludes all exits belonging to that interface. What remains are genuinely additional exits: different providers, different protocols, different coverage.

---

## Routing Across Protocols

The routing engine treats all exits uniformly regardless of protocol. A WireGuard exit with 15ms latency and an OpenVPN exit with 22ms latency are compared on the same scale. The routing policy -- lowest latency, geographic nearest, round robin, or manual -- applies identically.

This means a client configured for "lowest latency" routing will automatically prefer a WireGuard exit in the same city over an OpenVPN exit on a different continent, even though they come from different protocols and different provider interfaces.

Round robin rotation works across protocols too. A client configured for round robin in the "Europe" region will cycle through WireGuard exits in Frankfurt, OpenVPN exits in Amsterdam, and WireGuard exits in London -- all in the same rotation pool.

---

## When to Use Cross-Protocol Pools

**Geographic coverage gaps.** Your WireGuard provider has excellent coverage in Europe but nothing in South America. Add OpenVPN exits for Sao Paulo and Buenos Aires.

**Protocol redundancy.** If WireGuard exits in a region go down, OpenVPN exits in the same region take over automatically. The routing engine skips unhealthy exits regardless of protocol.

**Migration periods.** You are migrating from OpenVPN to WireGuard but want to keep both available during the transition. Cross-protocol pools let clients use both without reconfiguration.

**Specialized exits.** Some exits might be optimized for streaming (OpenVPN with specific MTU settings), others for low latency (WireGuard with kernel-mode). Different use cases, same client interface.

---

## Configuration in Practice

Open the Exit Pool Configuration dialog for any overlay client interface. The top section shows the primary provider with its total exits, connected count, and offline count. Below that, the cross-protocol assignment panel lists currently assigned additional exits and lets you add more.

Click "Assign Exits" to see all available exits on the same agent that are not already assigned and not part of the primary provider. Filter by protocol type, search by name or country. Select the exits you want, set priority and weight, and save.

The changes take effect immediately. The routing engine picks up the new exits on the next routing decision. No client reconnection needed, no configuration push required. The exit pool is a server-side concept -- clients never know whether their traffic exits through a primary provider exit or a cross-protocol assignment.
