# ROUTING ARCHITECTURE - WORLD-CLASS VPN ROUTING

**Version:** 2.0.0 (v0.6.2.x)
**Date:** 23. Oktober 2025
**Status:** Architecture Design - Ready for Implementation
**Compliance:** CLAUDE.md Enterprise Development Standards

---

## EXECUTIVE SUMMARY

Enterprise-grade routing architecture for Privycs VPN with **centralized network catalog**, **reusable route templates**, **event-driven synchronization**, and **zero-configuration persistence**.

### Design Philosophy

```yaml
CORE_PRINCIPLES:
  define_once_assign_many:
    - "Networks defined once in central catalog"
    - "Route templates reusable across agents"
    - "Agent groups enable bulk assignment"
    - "Single point of update propagates to all"

  event_driven_sync:
    - "Agent connect triggers route synchronization"
    - "Gateway pushes routes from database"
    - "Agent compares desired vs current state"
    - "Delta applied atomically with sudo"

  zero_persistence:
    - "No config file manipulation (Proxmox-safe)"
    - "No systemd services for routing"
    - "Database is single source of truth"
    - "Container restart = automatic restoration"

  interface_independence:
    - "Routes exist independently of interface state"
    - "Configure routes before interface exists"
    - "Interface DOWN does not delete routes"
```

---

## VERSION TRACKING

```yaml
DEVELOPMENT_CYCLE: "v0.6.2.x"

release_versioning:
  major: 0         # Pre-1.0 development
  minor: 6         # Feature set number
  patch: 2         # Routing architecture implementation
  build: x         # Incremental build number

previous_versions:
  v0.6.1.x: "Geolocation database management"
  v0.6.0.x: "WireGuard interface management"
  v0.5.x.x: "Security services (CrowdSec, Suricata)"

current_scope:
  - "Centralized network catalog"
  - "Route template system"
  - "Event-driven route synchronization"
  - "Agent group management"
  - "Bulk route assignment"
```

---

## ARCHITECTURE LAYERS

```
┌────────────────────────────────────────────────────────────┐
│              LAYER 5: FRONTEND UI                          │
│  /connectivity - Network Catalog, Route Templates, Groups  │
└────────────────────────────────────────────────────────────┘
                           ↓
┌────────────────────────────────────────────────────────────┐
│            LAYER 4: GATEWAY API                            │
│  - Network CRUD                                            │
│  - Route Template CRUD                                     │
│  - Assignment Management                                   │
│  - Agent Connect → Route Sync Trigger                      │
└────────────────────────────────────────────────────────────┘
                           ↓
┌────────────────────────────────────────────────────────────┐
│        LAYER 3: ROUTING ORCHESTRATOR                       │
│  - sendRoutingSyncToAgent() on WebSocket connect           │
│  - Route expansion (templates → actual routes)             │
│  - Agent group resolution                                  │
└────────────────────────────────────────────────────────────┘
                           ↓
┌────────────────────────────────────────────────────────────┐
│           LAYER 2: AGENT ROUTE MANAGER                     │
│  - Receive routing_sync command via WebSocket             │
│  - Get current kernel state (ip route show)               │
│  - Calculate delta (desired - current)                     │
│  - Apply changes atomically (sudo ip route)                │
└────────────────────────────────────────────────────────────┘
                           ↓
┌────────────────────────────────────────────────────────────┐
│            LAYER 1: KERNEL ROUTING                         │
│  - Linux routing tables (main + custom 100-252)            │
│  - Policy routing (ip rule)                                │
│  - iptables/nftables ACL enforcement                       │
└────────────────────────────────────────────────────────────┘
```

---

## DATABASE SCHEMA

### Layer 1: Network Catalog (Central Definitions)

```sql
CREATE TABLE networks (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Network Identification
    network_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,

    -- Network Configuration
    network_cidr CIDR NOT NULL,

    -- Network Metadata
    network_type VARCHAR(50),
    location VARCHAR(100),
    cost_center VARCHAR(50),

    -- Tags for filtering and grouping
    tags TEXT[],

    -- State
    is_active BOOLEAN DEFAULT TRUE,

    -- Metadata
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ
);

CREATE INDEX idx_networks_cidr ON networks USING GIST(network_cidr inet_ops);
CREATE INDEX idx_networks_type ON networks(network_type);
CREATE INDEX idx_networks_tags ON networks USING GIN(tags);

COMMENT ON TABLE networks IS
'Central network catalog - define networks once, reference everywhere';
```

### Layer 2: Route Templates (Reusable Route Definitions)

```sql
CREATE TABLE route_templates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Template Identification
    template_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,

    -- Destination (reference to network catalog OR direct CIDR)
    destination_network_id UUID REFERENCES networks(id) ON DELETE CASCADE,
    destination_cidr CIDR,

    -- Route Configuration
    gateway INET,
    metric INTEGER DEFAULT 100,
    routing_table_id INTEGER DEFAULT 254,
    routing_table_name VARCHAR(50) DEFAULT 'main',

    -- Route Behavior
    route_type route_type NOT NULL DEFAULT 'static',
    auto_apply BOOLEAN DEFAULT TRUE,

    -- Failover Configuration (template-level)
    failover_enabled BOOLEAN DEFAULT FALSE,
    health_check_enabled BOOLEAN DEFAULT FALSE,
    health_check_target INET,
    health_check_interval INTEGER DEFAULT 30,

    -- Tags
    tags TEXT[],

    -- State
    is_active BOOLEAN DEFAULT TRUE,

    -- Metadata
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ,

    -- Constraints
    CHECK (
        (destination_network_id IS NOT NULL) OR (destination_cidr IS NOT NULL)
    )
);

CREATE INDEX idx_route_templates_network ON route_templates(destination_network_id);
CREATE INDEX idx_route_templates_tags ON route_templates USING GIN(tags);

COMMENT ON TABLE route_templates IS
'Reusable route definitions - define once, assign to multiple agents';
```

### Layer 3: Agent Groups (for bulk assignment)

```sql
CREATE TABLE agent_groups (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    group_name VARCHAR(100) NOT NULL UNIQUE,
    description TEXT,

    -- Tags
    tags TEXT[],

    -- Metadata
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID REFERENCES users(id)
);

CREATE TABLE agent_group_members (
    agent_group_id UUID NOT NULL REFERENCES agent_groups(id) ON DELETE CASCADE,
    agent_id UUID NOT NULL REFERENCES agents(id) ON DELETE CASCADE,

    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (agent_group_id, agent_id)
);

CREATE INDEX idx_agent_group_members_agent ON agent_group_members(agent_id);

-- Pre-populate example groups
INSERT INTO agent_groups (group_name, description) VALUES
    ('All Agents', 'All registered agents'),
    ('Production Servers', 'Production environment agents'),
    ('Development Servers', 'Development environment agents'),
    ('Branch Offices', 'Remote office agents');
```

### Layer 4: Route Assignments (Template → Agent/Group)

```sql
CREATE TYPE assignment_target_type AS ENUM ('agent', 'agent_group', 'interface');

CREATE TABLE route_assignments (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    -- Source: Route Template
    route_template_id UUID NOT NULL REFERENCES route_templates(id) ON DELETE CASCADE,

    -- Target: Agent, Agent Group, or Interface
    target_type assignment_target_type NOT NULL,
    agent_id UUID REFERENCES agents(id) ON DELETE CASCADE,
    agent_group_id UUID REFERENCES agent_groups(id) ON DELETE CASCADE,
    interface_id UUID REFERENCES wireguard_interfaces(id) ON DELETE CASCADE,

    -- Assignment Overrides (optional - override template defaults)
    override_gateway INET,
    override_metric INTEGER,
    override_interface VARCHAR(15),

    -- State
    enabled BOOLEAN NOT NULL DEFAULT TRUE,

    -- Metadata
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_by UUID REFERENCES users(id),
    updated_at TIMESTAMPTZ,

    -- Constraints
    CHECK (
        (target_type = 'agent' AND agent_id IS NOT NULL) OR
        (target_type = 'agent_group' AND agent_group_id IS NOT NULL) OR
        (target_type = 'interface' AND interface_id IS NOT NULL)
    ),

    -- Unique constraint: Template can only be assigned once per target
    UNIQUE(route_template_id, agent_id),
    UNIQUE(route_template_id, agent_group_id),
    UNIQUE(route_template_id, interface_id)
);

CREATE INDEX idx_route_assignments_template ON route_assignments(route_template_id);
CREATE INDEX idx_route_assignments_agent ON route_assignments(agent_id) WHERE agent_id IS NOT NULL;
CREATE INDEX idx_route_assignments_group ON route_assignments(agent_group_id) WHERE agent_group_id IS NOT NULL;

COMMENT ON TABLE route_assignments IS
'Assign route templates to agents, agent groups, or interfaces';
```

### Layer 5: Materialized Routes View (For Agent Sync)

```sql
-- View that expands route assignments into actual routes per agent
CREATE VIEW agent_routes_expanded AS
SELECT
    a.id AS agent_id,
    rt.id AS route_template_id,
    rt.template_name,

    -- Destination (resolved from network catalog or direct CIDR)
    COALESCE(n.network_cidr, rt.destination_cidr) AS destination_cidr,
    COALESCE(n.network_name, rt.destination_cidr::TEXT) AS destination_name,

    -- Gateway (with assignment override support)
    COALESCE(ra.override_gateway, rt.gateway) AS gateway,

    -- Metric (with assignment override support)
    COALESCE(ra.override_metric, rt.metric) AS metric,

    -- Interface (with assignment override support)
    ra.override_interface AS interface_name,

    -- Routing table
    rt.routing_table_id,
    rt.routing_table_name,

    -- Route behavior
    rt.route_type,
    rt.auto_apply,

    -- Failover config
    rt.failover_enabled,
    rt.health_check_enabled,
    rt.health_check_target,
    rt.health_check_interval,

    -- State
    ra.enabled AS assignment_enabled,
    rt.is_active AS template_active

FROM agents a

-- Direct agent assignment
LEFT JOIN route_assignments ra ON (
    ra.agent_id = a.id
    AND ra.target_type = 'agent'
    AND ra.enabled = TRUE
)

-- Agent group assignment
LEFT JOIN agent_group_members agm ON agm.agent_id = a.id
LEFT JOIN route_assignments ra_group ON (
    ra_group.agent_group_id = agm.agent_group_id
    AND ra_group.target_type = 'agent_group'
    AND ra_group.enabled = TRUE
)

-- Combine direct + group assignments
LEFT JOIN route_assignments ra_combined ON (
    ra_combined.id = COALESCE(ra.id, ra_group.id)
)

-- Route template
INNER JOIN route_templates rt ON rt.id = ra_combined.route_template_id

-- Network catalog (optional)
LEFT JOIN networks n ON n.id = rt.destination_network_id

WHERE rt.is_active = TRUE
  AND ra_combined.enabled = TRUE;

COMMENT ON VIEW agent_routes_expanded IS
'Materialized view of all routes per agent (expanded from templates and assignments)';
```

---

## EVENT-DRIVEN SYNCHRONIZATION FLOW

```
┌─────────────────────────────────────────────────────────────┐
│  EVENT: AGENT CONNECTS VIA WEBSOCKET                        │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  GATEWAY: Agent authentication successful                   │
│  Trigger: sendRoutingSyncToAgent(agentID)                   │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  GATEWAY: Load routes from database                         │
│  Query: SELECT * FROM agent_routes_expanded                 │
│         WHERE agent_id = $1                                 │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  GATEWAY: Send routing_sync command via WebSocket           │
│  Payload: {routes: [...], policies: [...], acls: [...]}    │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  AGENT: Receive routing_sync command                        │
│  Action: handleRoutingSync(command)                         │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  AGENT: Get current kernel routing state                    │
│  Command: sudo ip route show table all                      │
│  Parse: Extract managed routes only                         │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  AGENT: Calculate delta                                     │
│  routes_to_add = desired - current                          │
│  routes_to_remove = current - desired                       │
│  routes_to_update = changed metric/gateway                  │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  AGENT: Apply changes atomically                            │
│  1. Remove obsolete routes (sudo ip route del)              │
│  2. Add new routes (sudo ip route add)                      │
│  3. Update changed routes (sudo ip route replace)           │
│  4. Apply policies (sudo ip rule)                           │
│  5. Apply ACLs (sudo iptables)                              │
└─────────────────────────────────────────────────────────────┘
                          ↓
┌─────────────────────────────────────────────────────────────┐
│  AGENT: Report back to Gateway                              │
│  Response: {success: true, routes_applied: 12, ...}         │
└─────────────────────────────────────────────────────────────┘
```

---

## GATEWAY IMPLEMENTATION

### WebSocket Connect Handler

```go
// handleAgentConnect - Modified to trigger route sync
func (g *Gateway) handleAgentConnect(agentID uuid.UUID, conn *websocket.Conn) error {
    log.Printf("[Gateway] Agent connected: %s", agentID)

    // Existing authentication and registration logic
    // ...

    // NEW: Send routing sync immediately after connect
    if err := g.sendRoutingSyncToAgent(agentID); err != nil {
        log.Printf("[Gateway] Failed to send routing sync to agent %s: %v", agentID, err)
        // Do not fail connection, just log - agent can request sync later
    }

    // Rest of connection handling
    // ...

    return nil
}
```

### Route Synchronization Logic

```go
// sendRoutingSyncToAgent loads routes from DB and sends to agent
func (g *Gateway) sendRoutingSyncToAgent(agentID uuid.UUID) error {
    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()

    // Load routes for this agent (expands templates and assignments)
    routes, err := g.db.GetRoutesForAgent(ctx, agentID)
    if err != nil {
        return fmt.Errorf("failed to load agent routes: %w", err)
    }

    // Load routing policies for this agent
    policies, err := g.db.GetPoliciesForAgent(ctx, agentID)
    if err != nil {
        return fmt.Errorf("failed to load policies: %w", err)
    }

    // Load ACLs for this agent
    acls, err := g.db.GetACLsForAgent(ctx, agentID)
    if err != nil {
        return fmt.Errorf("failed to load ACLs: %w", err)
    }

    // Build routing sync command
    syncCmd := &RoutingSyncCommand{
        Routes:    convertRoutesToDTO(routes),
        Policies:  convertPoliciesToDTO(policies),
        ACLs:      convertACLsToDTO(acls),
        Timestamp: time.Now(),
    }

    // Send command to agent
    cmd := &Command{
        ID:      uuid.New().String(),
        Type:    "routing_sync",
        Payload: syncCmd,
    }

    response, err := g.agentManager.SendCommandWithTimeout(ctx, agentID, cmd, 30*time.Second)
    if err != nil {
        return fmt.Errorf("failed to send routing sync command: %w", err)
    }

    if !response.Success {
        return fmt.Errorf("agent routing sync failed: %s", response.Error)
    }

    log.Printf("[Gateway] Routing sync completed for agent %s: %d routes, %d policies, %d ACLs",
        agentID, len(routes), len(policies), len(acls))

    return nil
}
```

### Database Query for Route Expansion

```go
// GetRoutesForAgent loads and expands routes for an agent
func (db *Database) GetRoutesForAgent(ctx context.Context, agentID uuid.UUID) ([]RouteDTO, error) {
    query := `
        SELECT
            route_template_id,
            template_name,
            destination_cidr,
            destination_name,
            gateway,
            metric,
            interface_name,
            routing_table_id,
            routing_table_name,
            route_type,
            auto_apply,
            failover_enabled,
            health_check_enabled,
            health_check_target,
            health_check_interval
        FROM agent_routes_expanded
        WHERE agent_id = $1
          AND template_active = TRUE
          AND assignment_enabled = TRUE
        ORDER BY metric ASC;
    `

    rows, err := db.QueryContext(ctx, query, agentID)
    if err != nil {
        return nil, fmt.Errorf("query failed: %w", err)
    }
    defer rows.Close()

    routes := []RouteDTO{}
    for rows.Next() {
        var r RouteDTO
        if err := rows.Scan(
            &r.ID, &r.RouteName, &r.DestinationCIDR, &r.DestinationName,
            &r.Gateway, &r.Metric, &r.InterfaceName,
            &r.RoutingTableID, &r.RoutingTableName,
            &r.RouteType, &r.AutoApply,
            &r.FailoverEnabled, &r.HealthCheckEnabled,
            &r.HealthCheckTarget, &r.HealthCheckInterval,
        ); err != nil {
            return nil, fmt.Errorf("scan failed: %w", err)
        }
        routes = append(routes, r)
    }

    return routes, nil
}
```

---

## AGENT IMPLEMENTATION

### Routing Sync Handler

```go
// handleRoutingSync processes routing_sync command from Gateway
func (a *Agent) handleRoutingSync(cmd *Command) *CommandResult {
    var syncCmd RoutingSyncCommand
    if err := mapstructure.Decode(cmd.Payload, &syncCmd); err != nil {
        return errorResult("Invalid routing_sync payload", err)
    }

    log.Printf("[Agent] Routing sync received: %d routes, %d policies, %d ACLs",
        len(syncCmd.Routes), len(syncCmd.Policies), len(syncCmd.ACLs))

    // Get current kernel routing state
    currentRoutes, err := a.getCurrentKernelRoutes()
    if err != nil {
        return errorResult("Failed to get current kernel routes", err)
    }

    // Calculate delta (what needs to change)
    routeDelta := a.calculateRouteDelta(currentRoutes, syncCmd.Routes)

    log.Printf("[Agent] Route delta: +%d -%d ~%d",
        len(routeDelta.ToAdd), len(routeDelta.ToRemove), len(routeDelta.ToUpdate))

    // Apply changes atomically
    stats := &RoutingSyncStats{}

    // Remove obsolete routes
    for _, route := range routeDelta.ToRemove {
        if err := a.removeRoute(route); err != nil {
            log.Printf("[Agent] Failed to remove route %s: %v", route.DestinationCIDR, err)
            stats.Errors = append(stats.Errors, fmt.Sprintf("remove %s: %v", route.DestinationCIDR, err))
        } else {
            stats.RoutesRemoved++
        }
    }

    // Add new routes
    for _, route := range routeDelta.ToAdd {
        if err := a.addRoute(route); err != nil {
            log.Printf("[Agent] Failed to add route %s: %v", route.DestinationCIDR, err)
            stats.Errors = append(stats.Errors, fmt.Sprintf("add %s: %v", route.DestinationCIDR, err))
        } else {
            stats.RoutesAdded++
        }
    }

    // Update changed routes
    for _, route := range routeDelta.ToUpdate {
        if err := a.updateRoute(route); err != nil {
            log.Printf("[Agent] Failed to update route %s: %v", route.DestinationCIDR, err)
            stats.Errors = append(stats.Errors, fmt.Sprintf("update %s: %v", route.DestinationCIDR, err))
        } else {
            stats.RoutesUpdated++
        }
    }

    // Return result
    success := len(stats.Errors) == 0

    log.Printf("[Agent] Routing sync completed: success=%v, routes: +%d -%d ~%d",
        success, stats.RoutesAdded, stats.RoutesRemoved, stats.RoutesUpdated)

    return &CommandResult{
        Success: success,
        Result:  stats,
    }
}
```

### Current State Detection

```go
// getCurrentKernelRoutes reads current routing table from kernel
func (a *Agent) getCurrentKernelRoutes() ([]KernelRoute, error) {
    cmd := exec.Command("sudo", "ip", "route", "show", "table", "all")
    output, err := cmd.CombinedOutput()
    if err != nil {
        return nil, fmt.Errorf("ip route show failed: %w", err)
    }

    routes := []KernelRoute{}
    lines := strings.Split(string(output), "\n")

    for _, line := range lines {
        if strings.TrimSpace(line) == "" {
            continue
        }

        // Parse route line
        route, err := parseIPRouteShowLine(line)
        if err != nil {
            continue
        }

        // Only track routes we manage (skip kernel-generated routes)
        if route.Proto == "kernel" || route.Scope == "host" {
            continue
        }

        routes = append(routes, route)
    }

    return routes, nil
}
```

### Route Application

```go
// addRoute adds a route to kernel routing table
func (a *Agent) addRoute(route RouteDTO) error {
    args := []string{"route", "add", route.DestinationCIDR}

    if route.Gateway != nil {
        args = append(args, "via", *route.Gateway)
    }

    if route.InterfaceName != nil {
        args = append(args, "dev", *route.InterfaceName)
    }

    if route.Metric > 0 {
        args = append(args, "metric", strconv.Itoa(route.Metric))
    }

    if route.RoutingTableID != nil && *route.RoutingTableID != 254 {
        args = append(args, "table", strconv.Itoa(*route.RoutingTableID))
    }

    cmd := exec.Command("sudo", append([]string{"ip"}, args...)...)
    if output, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("ip route add failed: %w (output: %s)", err, string(output))
    }

    log.Printf("[Agent] Route added: %s", route.DestinationCIDR)
    return nil
}

// removeRoute removes a route from kernel routing table
func (a *Agent) removeRoute(route KernelRoute) error {
    args := []string{"route", "del", route.DestinationCIDR}

    if route.Table != 254 {
        args = append(args, "table", strconv.Itoa(route.Table))
    }

    cmd := exec.Command("sudo", append([]string{"ip"}, args...)...)
    if output, err := cmd.CombinedOutput(); err != nil {
        // Ignore "No such process" errors (route already gone)
        if !strings.Contains(string(output), "No such process") {
            return fmt.Errorf("ip route del failed: %w (output: %s)", err, string(output))
        }
    }

    log.Printf("[Agent] Route removed: %s", route.DestinationCIDR)
    return nil
}

// updateRoute updates an existing route (replace)
func (a *Agent) updateRoute(route RouteDTO) error {
    args := []string{"route", "replace", route.DestinationCIDR}

    if route.Gateway != nil {
        args = append(args, "via", *route.Gateway)
    }

    if route.InterfaceName != nil {
        args = append(args, "dev", *route.InterfaceName)
    }

    if route.Metric > 0 {
        args = append(args, "metric", strconv.Itoa(route.Metric))
    }

    if route.RoutingTableID != nil && *route.RoutingTableID != 254 {
        args = append(args, "table", strconv.Itoa(*route.RoutingTableID))
    }

    cmd := exec.Command("sudo", append([]string{"ip"}, args...)...)
    if output, err := cmd.CombinedOutput(); err != nil {
        return fmt.Errorf("ip route replace failed: %w (output: %s)", err, string(output))
    }

    log.Printf("[Agent] Route updated: %s", route.DestinationCIDR)
    return nil
}
```

---

## FRONTEND ARCHITECTURE

### New Navigation Item

```yaml
NAVIGATION_STRUCTURE:
  main_menu:
    - Home
    - Servers
    - Connectivity        # NEW - Routing configuration
    - Config
    - Security

  connectivity_submenu:
    - Networks           # Network catalog
    - Route Templates    # Reusable route definitions
    - Agent Groups       # Group management
    - Assignments        # Route assignments
```

### Frontend Components (Tailwind Plus)

```yaml
COMPONENT_USAGE:
  networks_catalog:
    layout: "Grid layout with cards"
    components:
      - "ui-templates/application-ui/lists/grid_lists/simple_cards.vue"
      - "ui-templates/elements/badges/flat.vue" (for network types)
      - "ui-templates/overlays/modals/with_form.vue" (for add/edit)

  route_templates:
    layout: "Table with actions"
    components:
      - "ui-templates/application-ui/lists/tables/simple.vue"
      - "ui-templates/elements/badges/flat_pill.vue" (for tags)
      - "ui-templates/elements/buttons/buttons_with_leading_icons.vue"

  assignment_view:
    layout: "Two-column selection interface"
    components:
      - "ui-templates/application-ui/lists/split_lists/with_secondary_action.vue"
      - "ui-templates/forms/checkboxes/list_with_description.vue"
      - "ui-templates/forms/input_groups/input_with_inline_add_on.vue"
```

---

## USE CASE EXAMPLE

```yaml
SCENARIO: "Office Berlin Network for 50 Agents"

step_1_define_network:
  action: "Create network in catalog"
  ui: "/connectivity/networks → Add Network"
  input:
    network_name: "Office Berlin"
    network_cidr: "10.10.10.0/24"
    network_type: "office"
    location: "Berlin, Germany"
    tags: ["production", "eu"]

step_2_create_route_template:
  action: "Create route template"
  ui: "/connectivity/templates → Create Template"
  input:
    template_name: "Office Berlin via VPN Gateway"
    destination_network_id: "<office_berlin_uuid>"
    gateway: "10.100.111.1"
    metric: 100
    routing_table_id: 100

step_3_create_agent_group:
  action: "Create agent group"
  ui: "/connectivity/groups → Create Group"
  input:
    group_name: "EU Production Servers"
    agent_ids: [agent1, agent2, ..., agent50]

step_4_assign_route_to_group:
  action: "Assign route template to group"
  ui: "/connectivity/templates/{id}/assign → Agent Groups"
  input:
    route_template_id: "<office_berlin_route_uuid>"
    target_type: "agent_group"
    agent_group_id: "<eu_production_uuid>"

result:
  - "Route automatically deployed to 50 agents"
  - "Agent connect triggers route sync"
  - "Office IP changes: 1x template update propagates to all 50 agents"
```

---

## ADVANTAGES

```yaml
BENEFITS:
  define_once_assign_many:
    - "1 network definition for unlimited routes"
    - "1 route template for unlimited agents"
    - "Change propagates automatically to all assignments"

  bulk_operations:
    - "Assign route to 100 agents with 1 click (group assignment)"
    - "Change network IP: all routes updated automatically"
    - "Deactivate template: route removed from all agents"

  visibility:
    - "Which agents use which networks?"
    - "Which routes are assigned to an agent?"
    - "Where is network X used?"

  proxmox_safe:
    - "No config file manipulation"
    - "Container restart restores routes automatically"
    - "Config reset has no impact"

  self_healing:
    - "Agent disconnect/reconnect restores routes"
    - "Manual route deletion restored on next sync"
    - "Network config change: routes re-applied"

  flexibility:
    - "Agent-specific overrides (different gateway for Agent A)"
    - "Group assignment + individual assignment combinable"
    - "Tags for filtering and bulk operations"
```

---

## IMPLEMENTATION PHASES

### Phase 1: Core Infrastructure (7-10 days)

**Database Schema:**
- networks table (network catalog)
- route_templates table (reusable route definitions)
- agent_groups table (bulk assignment)
- route_assignments table (template → agent/group mapping)
- agent_routes_expanded view (materialized routes)

**Gateway Implementation:**
- sendRoutingSyncToAgent on WebSocket connect
- CRUD API for networks, route templates, agent groups
- Route assignment API
- Database queries for route expansion

**Agent Implementation:**
- handleRoutingSync command handler
- getCurrentKernelRoutes (parse ip route show)
- calculateRouteDelta (desired vs current)
- addRoute/removeRoute/updateRoute with sudo

**Testing:**
- Unit tests for route delta calculation
- Integration tests for WebSocket route sync
- Manual testing with Proxmox container restarts

---

### Phase 2: Frontend UI (5-7 days)

**New Route: /connectivity**

**Pages:**
- /connectivity/networks (Network Catalog)
- /connectivity/templates (Route Templates)
- /connectivity/groups (Agent Groups)
- /connectivity/assignments (Route Assignments)

**Components (Tailwind Plus):**
- Network catalog grid with cards
- Route templates table
- Agent group management
- Assignment interface (two-column selection)

**Features:**
- Add/Edit/Delete networks
- Add/Edit/Delete route templates
- Create/manage agent groups
- Assign routes to agents/groups
- Override support (per-assignment)

---

### Phase 3: Advanced Features (7-10 days)

**Policy-Based Routing:**
- routing_policies table
- ip rule management
- Source-based routing

**Granular ACLs:**
- route_access_control table
- Peer-level restrictions
- iptables enforcement

**High Availability:**
- Health check system
- Failover controller
- Route state machine

---

## TOTAL TIMELINE: 19-27 DAYS (3-5 WEEKS)

---

## COMPLIANCE & SECURITY

### CLAUDE.md Compliance

- No hardcoded values (all from database)
- Clean architecture (layered design)
- Comprehensive error handling
- Complete audit trail
- Input validation on all APIs
- No emojis in commits or logs
- sudo usage for system commands

### Security Features

- Database is single source of truth
- Agent never writes to database
- Complete audit trail (who, what, when)
- ACL enforcement via iptables
- Route state history for rollback
- Health monitoring for failover

---

## READY FOR IMPLEMENTATION

**Version:** v0.6.2.x
**Status:** Architecture approved, ready for Phase 1 implementation
**Next Step:** Database schema creation and Gateway WebSocket integration

---
