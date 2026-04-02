# Scaling Beyond One Server: Multi-Agent VPN Architecture with WebSocket Coordination

A single-server VPN works until it does not. You add more clients. You need exit points in more countries. You want redundancy. Suddenly one server is not enough, and you face the architectural question that every growing VPN deployment hits: how do you coordinate multiple servers without turning operations into a full-time job?

Privycs uses a hub-and-spoke model. One gateway server runs the management plane -- the dashboard, the API, the database. Multiple agent servers run the data plane -- the VPN tunnels, the namespaces, the exit points. Agents connect to the gateway over persistent WebSocket connections and execute commands in real time.

---

## Gateway and Agents

The **gateway** is the brain. It runs the HTTP API, serves the web dashboard, manages the PostgreSQL database, and coordinates all agents. There is exactly one gateway in a deployment. It does not terminate VPN tunnels itself (though the system agent on the same server can).

**Agents** are the muscle. Each agent runs on a separate server, manages WireGuard/OpenVPN/IPSec interfaces, creates network namespaces, configures iptables rules, and reports metrics. An agent connects to the gateway via a single WebSocket connection and authenticates with a pre-shared token.

The **system agent** is special. It runs on the same server as the gateway, handling local VPN interfaces. It behaves identically to remote agents but has the advantage of local database access and zero network latency for control messages.

---

## WebSocket: The Control Channel

Every agent maintains a persistent WebSocket connection to the gateway. This connection carries all control traffic in both directions:

**Gateway to agent:** Interface creation, peer configuration, DNS zone updates, config sync, binary updates, health check requests.

**Agent to gateway:** Metrics reports, peer connection events, health status, WireGuard sync data, namespace status, system resource usage.

The WebSocket connection is the single source of truth for agent liveness. If the connection drops, the gateway marks the agent as offline and stops routing decisions that depend on it. When the connection recovers, the agent reports its full state and the gateway reconciles.

This is deliberately simple. There is no message queue, no service mesh, no consensus protocol. One TCP connection per agent, bidirectional JSON messages, automatic reconnection. The simplicity is the point -- fewer moving parts means fewer failure modes.

---

## What Runs Where

Understanding the split between gateway and agent is key to operating a multi-agent deployment.

**Gateway responsibilities:**
- Web dashboard and API
- Database (PostgreSQL) for all configuration and state
- User authentication and authorization
- Routing decisions (which exit for which client)
- Metric aggregation and history
- Certificate authority management
- CrowdSec decision aggregation

**Agent responsibilities:**
- WireGuard/OpenVPN/IPSec interface management
- Network namespace creation and lifecycle
- iptables/nftables rule configuration
- DNS configuration (CoreDNS, dnsmasq)
- System metrics collection (CPU, memory, disk, network)
- Peer health monitoring (ICMP probes through namespaces)
- Binary self-update execution

The gateway never touches iptables. The agent never reads the database. This separation means an agent crash does not affect the dashboard, and a gateway restart does not drop VPN tunnels.

---

## Agent Health Monitoring

With multiple agents, knowing the health of each one becomes critical. Privycs monitors agents at two levels.

**Connection-level health** is binary: is the WebSocket connected or not? The gateway tracks last-seen timestamps and marks agents as disconnected after a configurable timeout. The dashboard shows real-time connection status for every agent.

**Service-level health** is richer. Each agent periodically reports the status of all services it manages: WireGuard interfaces, OpenVPN processes, IPSec daemons, CoreDNS, dnsmasq. The health report includes which services are running, which have failed, and the overall health percentage.

**Peer health monitoring** goes deeper. Agents probe their VPN peers through network namespaces using ICMP, with TLS and TCP fallbacks. Health reports flow to the gateway, which updates peer status in the database. The dashboard shows real-time peer health across all agents.

---

## Configuration Sync

When you change a DNS zone in the dashboard, every agent that serves that zone needs the update. When you add a peer, the agent hosting that interface needs the configuration. When you update CrowdSec ban lists, all agents need the new rules.

Privycs uses targeted sync rather than broadcast. The gateway knows which agent owns which interface, which agent serves which DNS zone, which agent runs which security service. Configuration changes are sent only to the agents that need them.

For DNS, the gateway sends zone file updates to each agent, which writes them to disk and triggers a CoreDNS reload. For WireGuard, peer additions trigger a targeted config sync to the specific agent. For CrowdSec, manual bans are synced to all agents because every agent needs the full ban list.

---

## Binary Updates

Agents auto-update when the gateway has a newer binary. The process is fully automated:

1. Agent checks its version against the gateway's reference version
2. If a newer binary is available, the agent downloads it from the gateway
3. The agent verifies the SHA256 checksum
4. The old binary is backed up, the new binary replaces it
5. The agent restarts itself
6. Post-update health checks verify everything works
7. If health checks fail, automatic rollback to the backed-up binary

The dashboard shows update status for all agents: which are current, which have updates available, which are in the process of updating. A "Update All Agents" button triggers parallel updates across the fleet.

---

## Practical Deployment Patterns

**Two-server setup.** One gateway+system-agent in a data center, one remote agent in a different location. The gateway handles European exits, the remote agent handles US exits. Clients are distributed across both based on their Shield interface assignment.

**Hub-and-spoke.** One gateway in your primary data center, agents in each geographic region. Frankfurt, New York, Singapore, Sao Paulo. Each agent manages local exits. The gateway provides a unified view of all 200+ exits across all regions.

**Site-to-site backbone.** Agents at each office location, connected via WireGuard site-to-site tunnels. The gateway manages the mesh topology. Each agent provides local VPN access for its office while routing inter-office traffic through the backbone.

The architecture scales linearly. Adding a new region means deploying a new agent, enrolling it with the gateway, and creating interfaces. The gateway handles coordination. The agent handles execution. No reconfiguration of existing agents needed.
