# The 4-Layer Routing System: Networks, Templates, Agent Groups, and Assignments

Most VPN platforms give you a flat list of routes. Add a route here, push it to clients there. It works for ten users on one server. It falls apart when you have fifty users across three servers with different routing requirements per department.

Privycs uses a 4-layer routing system that separates what you want to route from where you want to route it. Define your networks once. Create routing templates that reference those networks. Group your agents by function or geography. Then assign templates to groups. Changes propagate automatically.

---

## Why Layers Matter

Consider this scenario:

- You have 3 offices (Berlin, Vienna, New York)
- Each office has a Privycs agent
- The engineering team needs access to `10.50.0.0/16` (production) and `10.60.0.0/16` (staging)
- The sales team needs access to `10.70.0.0/16` (CRM network) only
- All teams need access to `10.80.0.0/16` (shared services)

With flat routing, you configure 3 agents x 3 route sets = 9 configurations. Add a fourth office and you have 12. Change the staging subnet and you update it in 3 places. Add a new team with different requirements and the combinatorial explosion begins.

With layered routing:

1. Define the **networks** once: production, staging, CRM, shared services
2. Create **templates**: "engineering-access" (production + staging + shared), "sales-access" (CRM + shared)
3. Create **agent groups**: "all-offices" (Berlin, Vienna, New York)
4. Create **assignments**: engineering-access → all-offices, sales-access → all-offices

Add a fourth office? Add it to the agent group. The assignments already exist. Change the staging subnet? Update one network definition. All templates referencing it update automatically.

---

## Layer 1: Networks

Networks are the atomic building blocks. A network is a named collection of CIDR ranges with metadata:

```
Network: "Production Environment"
  CIDR: 10.50.0.0/16
  Description: Production Kubernetes cluster and databases
  Tags: production, critical

Network: "Shared Services"
  CIDR: 10.80.0.0/16, 10.81.0.0/24
  Description: DNS, monitoring, logging infrastructure
  Tags: shared, infrastructure
```

### Properties

- **Name**: Human-readable identifier
- **CIDR ranges**: One or more IPv4/IPv6 subnets
- **Description**: What this network contains (documentation)
- **Tags**: For filtering and organization

### Why This Layer Exists

Without named networks, every route is a bare CIDR range. `10.50.0.0/16` means nothing in a list of twenty routes. "Production Environment" tells you immediately what you are granting access to.

Named networks also prevent duplication. If three templates all need the shared services network, they reference the same network object. When shared services adds a subnet, you update one definition.

Navigate to **Connectivity** > **Networks** to manage network definitions.

---

## Layer 2: Route Templates

A route template combines networks into a routing policy. It defines which networks are accessible and how traffic reaches them:

```
Template: "Engineering Full Access"
  Networks:
    - Production Environment (10.50.0.0/16)
    - Staging Environment (10.60.0.0/16)
    - Shared Services (10.80.0.0/16, 10.81.0.0/24)
  Routing Mode: Split Tunnel
  DNS: Use VPN DNS for matched networks
  Priority: 100
```

### Template Properties

- **Name**: Descriptive identifier
- **Networks**: References to Layer 1 network definitions
- **Routing mode**: Full tunnel (all traffic) or split tunnel (only specified networks)
- **DNS policy**: Whether DNS for matched domains goes through the VPN
- **Priority**: When multiple templates apply, higher priority wins
- **Protocol hints**: Optional per-protocol settings (WireGuard AllowedIPs, OpenVPN push routes)

### Template Composition

Templates can include other templates. If you have a "Base Access" template with shared services and a "Engineering Access" template that needs everything in Base Access plus production, you can compose them:

```
Template: "Base Access"
  Networks: Shared Services

Template: "Engineering Access"
  Includes: Base Access
  Networks: Production Environment, Staging Environment
```

This avoids duplicating the shared services reference. When Base Access changes, Engineering Access inherits the change.

Navigate to **Connectivity** > **Route Templates** to create and manage templates.

---

## Layer 3: Agent Groups

Agent groups organize your servers by function, geography, or any criterion that makes sense for your deployment:

```
Group: "European Offices"
  Agents:
    - agent-berlin
    - agent-vienna

Group: "All Offices"
  Agents:
    - agent-berlin
    - agent-vienna
    - agent-new-york

Group: "Production Gateways"
  Agents:
    - agent-prod-eu
    - agent-prod-us
```

### Why Groups Instead of Individual Agents

Assigning templates directly to agents works but does not scale:

- Add a new office → manually assign all templates to the new agent
- Remove an agent → manually clean up all template assignments
- Reorganize → re-do everything

With groups, adding a new office means adding the agent to the appropriate group. All existing template assignments apply automatically.

### Dynamic Groups

Groups can be static (manually managed) or dynamic (based on agent tags):

- **Static**: You explicitly add and remove agents
- **Tag-based**: All agents with tag `region:europe` are automatically in the "European" group

Navigate to **Connectivity** > **Agent Groups** to manage groups.

---

## Layer 4: Assignments

Assignments are the glue. An assignment says: "Apply this template to all agents in this group."

```
Assignment: "Engineering → European Offices"
  Template: Engineering Full Access
  Agent Group: European Offices
  Status: Active
  Applied to: agent-berlin, agent-vienna (2 agents)

Assignment: "Sales → All Offices"
  Template: Sales CRM Access
  Agent Group: All Offices
  Status: Active
  Applied to: agent-berlin, agent-vienna, agent-new-york (3 agents)
```

### Assignment Properties

- **Template**: Which route template to apply (Layer 2)
- **Agent Group**: Which agents to apply it to (Layer 3)
- **Status**: Active or paused (paused assignments are not pushed to agents)
- **Schedule**: Optional time-based activation (e.g., maintenance windows)
- **Override settings**: Per-assignment overrides for template defaults

### Conflict Resolution

When multiple assignments apply to the same agent, Privycs resolves conflicts by priority:

1. Higher priority template wins for overlapping networks
2. More specific CIDR ranges take precedence over less specific ones
3. Explicit deny rules override allow rules at any priority

Navigate to **Connectivity** > **Assignments** to create and manage assignments.

---

## How It All Fits Together

```
Layer 1: Networks
    ├── Production (10.50.0.0/16)
    ├── Staging (10.60.0.0/16)
    ├── CRM (10.70.0.0/16)
    └── Shared (10.80.0.0/16)

Layer 2: Route Templates
    ├── Engineering Access → [Production, Staging, Shared]
    ├── Sales Access → [CRM, Shared]
    └── Base Access → [Shared]

Layer 3: Agent Groups
    ├── European Offices → [agent-berlin, agent-vienna]
    └── All Offices → [agent-berlin, agent-vienna, agent-new-york]

Layer 4: Assignments
    ├── Engineering Access → European Offices
    ├── Sales Access → All Offices
    └── Base Access → All Offices
```

**Result on agent-berlin:**
- Engineering Access networks: 10.50.0.0/16, 10.60.0.0/16, 10.80.0.0/16
- Sales Access networks: 10.70.0.0/16, 10.80.0.0/16
- Base Access networks: 10.80.0.0/16 (already covered by the above)

**Result on agent-new-york:**
- Sales Access networks: 10.70.0.0/16, 10.80.0.0/16
- Base Access networks: 10.80.0.0/16

New York does not get engineering access because the assignment targets European Offices only.

---

## Day-to-Day Operations

### Adding a New Office

1. Install the Privycs agent on the new server
2. Add the agent to the appropriate groups (e.g., "All Offices")
3. Done. Existing assignments push routes automatically.

### Changing a Network Subnet

1. Edit the network definition (Layer 1)
2. All templates referencing it update automatically
3. All assignments using those templates push the change to agents
4. Client configurations update on next connect

### Creating Access for a New Team

1. Define any new networks the team needs (Layer 1)
2. Create a route template combining those networks (Layer 2)
3. Create an assignment targeting the appropriate agent group (Layer 4)
4. The team's VPN clients receive the routes

### Temporary Access

1. Create an assignment with a schedule
2. Set start and end times
3. The template activates and deactivates automatically
4. No manual intervention needed

---

## Compared to Flat Routing

| Operation | Flat Routing | 4-Layer System |
|-----------|-------------|----------------|
| Add an office | Configure all routes on new agent | Add agent to group |
| Change a subnet | Update on every agent | Update one network definition |
| New team access | Create routes on every agent | Create template + assignment |
| Audit who has access | Check each agent individually | Read assignments |
| Temporary access | Set timer, remember to revoke | Schedule on assignment |
| Scale to 20 agents | 20x configuration effort | Same effort as 3 agents |

The 4-layer system adds initial setup complexity compared to flat routing. For a single server with five users, flat routing is fine. For anything larger -- multiple servers, multiple teams, changing requirements -- the layered approach pays for itself within the first month.
