# Routing Architecture Concepts

**Version:** 0.6.2.1
**Last Updated:** 2025-10-23
**Audience:** System Administrators, DevOps Engineers

## Table of Contents

1. [Overview](#overview)
2. [Architecture Layers](#architecture-layers)
3. [Layer 1: Networks](#layer-1-networks)
4. [Layer 2: Route Templates](#layer-2-route-templates)
5. [Layer 3: Agent Groups](#layer-3-agent-groups)
6. [Layer 4: Route Assignments](#layer-4-route-assignments)
7. [Practical Examples](#practical-examples)
8. [Advanced Features](#advanced-features)
9. [Best Practices](#best-practices)
10. [Troubleshooting](#troubleshooting)

---

## Overview

The Privycs Routing Architecture provides centralized, scalable, and auditable management of network routes across distributed agents. Instead of manually configuring routes on individual servers, administrators define routing policies centrally and the system automatically distributes and maintains them.

### Key Benefits

- **Centralized Control:** Manage all routes from a single web interface
- **Scalability:** Configure routes for hundreds of agents with a single assignment
- **Consistency:** Ensure identical routing configuration across agent groups
- **Auditability:** Complete audit trail of all routing changes
- **Automation:** Automatic route synchronization and verification
- **Flexibility:** Override template values per agent or group as needed
- **High Availability:** Built-in failover and health check support

### Architecture Philosophy

The routing system follows a four-layer hierarchical model:

```
Layer 1: Networks (Infrastructure Catalog)
         ↓
Layer 2: Route Templates (Reusable Definitions)
         ↓
Layer 3: Agent Groups (Bulk Targets)
         ↓
Layer 4: Route Assignments (Concrete Deployments)
```

Each layer builds upon the previous one, creating a flexible and maintainable routing management system.

---

## Architecture Layers

### The Four-Layer Model

The routing architecture separates concerns into distinct layers, each with specific responsibilities:

| Layer | Component | Purpose | UI Path |
|-------|-----------|---------|---------|
| 1 | Networks | Infrastructure inventory | `/connectivity/networks` |
| 2 | Route Templates | Reusable route definitions | `/connectivity/templates` |
| 3 | Agent Groups | Logical agent grouping | `/connectivity/groups` |
| 4 | Route Assignments | Template-to-target mapping | `/connectivity/assignments` |

### Data Flow

```
Administrator Creates Template
         ↓
Administrator Creates Assignment (Template → Group)
         ↓
Gateway Sends routing_sync WebSocket Message
         ↓
Agents Receive Desired Routes
         ↓
Agents Calculate Route Delta (Add/Remove/Update)
         ↓
Agents Execute ip route Commands
         ↓
Agents Verify Installation Success
         ↓
Agents Send Acknowledgment to Gateway
         ↓
Gateway Logs Sync Result in Audit Log
```

---

## Layer 1: Networks

**Purpose:** Central catalog of all networks in your infrastructure

### What Are Networks?

Networks represent the destination networks that your agents need to reach. This includes:
- Office LANs (branch offices, headquarters)
- Data center networks (production, staging, backup)
- Cloud networks (AWS VPCs, Azure VNets, GCP networks)
- Partner networks (B2B connections, external services)
- Management networks (monitoring, logging, backup systems)

### Network Attributes

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| Network Name | String | Yes | Human-readable identifier |
| Network CIDR | String | Yes | IP range in CIDR notation (e.g., 192.168.10.0/24) |
| Network Type | Enum | Yes | datacenter, office, cloud, partner, management |
| Location | String | No | Physical or logical location |
| VLAN ID | Integer | No | VLAN tag for tagged networks |
| Description | Text | No | Detailed description and documentation |
| Tags | Array | No | Flexible tagging for organization |
| Is Active | Boolean | Yes | Enable/disable network without deletion |

### Network Discovery

Networks can be added in two ways:

1. **Manual Creation:** Administrator creates network entry via UI
2. **Automatic Discovery:** Agent reports routes to unknown networks, system suggests adding them

### Example Networks

```yaml
Network 1:
  Name: "Munich Office LAN"
  CIDR: "192.168.50.0/24"
  Type: "office"
  Location: "Munich, Germany"
  VLAN: 100
  Tags: ["production", "europe", "office-network"]
  Description: "Munich branch office local network"

Network 2:
  Name: "AWS Production VPC"
  CIDR: "10.0.0.0/16"
  Type: "cloud"
  Location: "eu-central-1"
  Tags: ["aws", "production", "cloud"]
  Description: "Primary AWS VPC for production workloads"

Network 3:
  Name: "Partner XYZ Integration"
  CIDR: "172.20.0.0/16"
  Type: "partner"
  Tags: ["partner", "b2b", "external"]
  Description: "Private network connection to Partner XYZ"
```

### Use Cases for Networks

- **Documentation:** Central inventory of all reachable networks
- **Planning:** Network topology visualization and planning
- **Discovery:** Identify unknown networks from agent reports
- **Compliance:** Track which networks are accessible from where
- **Template Reference:** Templates can reference networks by name instead of CIDR

---

## Layer 2: Route Templates

**Purpose:** Reusable route definitions for common routing scenarios

### What Are Route Templates?

Route templates are "recipes" for routes that can be reused across multiple agents. Instead of defining the same route 50 times for 50 agents, you define it once in a template and assign it to all agents that need it.

### Template Attributes

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| Template Name | String | Yes | Unique identifier for the template |
| Description | Text | No | Detailed explanation of the route purpose |
| Destination Network | UUID | Optional | Reference to network catalog entry |
| Destination CIDR | String | Optional | Direct CIDR notation (if not using network ref) |
| Gateway | IP Address | Optional | Next-hop gateway IP (omit for directly connected) |
| Interface Name | String | Optional | Network interface (e.g., eth0, wg0) |
| Metric | Integer | Yes | Route priority (lower = higher priority) |
| Routing Table ID | Integer | Yes | Linux routing table (254 = main, custom tables supported) |
| Failover Enabled | Boolean | No | Enable failover to secondary gateway |
| Failover Gateway | IP Address | No | Secondary gateway for failover |
| Health Check Enabled | Boolean | No | Enable active health monitoring |
| Health Check Interval | Seconds | No | How often to check gateway health |
| Health Check Timeout | Seconds | No | Health check timeout threshold |
| Tags | Array | No | Template categorization and filtering |

### Template Types

#### 1. Basic Static Route

Simple route with fixed gateway:

```yaml
Template: "Office Network Standard Route"
Destination CIDR: "192.168.10.0/24"
Gateway: "10.100.111.1"
Interface: "wgRouter1"
Metric: 100
Routing Table: 254 (main)
Description: "Standard route to Munich office via WireGuard VPN"
```

#### 2. Direct Route (No Gateway)

For directly connected networks:

```yaml
Template: "WireGuard Peer Network Direct"
Destination CIDR: "10.8.0.0/24"
Interface: "wg0"
Metric: 0
Routing Table: 254 (main)
Description: "Direct route to WireGuard peer network"
```

#### 3. High-Availability Route with Failover

Route with automatic failover:

```yaml
Template: "Production Network HA Route"
Destination CIDR: "172.16.0.0/16"
Gateway: "10.0.0.1"
Failover Enabled: true
Failover Gateway: "10.0.0.2"
Health Check Enabled: true
Health Check Interval: 30
Health Check Timeout: 5
Interface: "eth1"
Metric: 50
Description: "Production network with automatic failover"
```

#### 4. Custom Routing Table

Route in non-main routing table:

```yaml
Template: "VPN-Only Traffic Route"
Destination CIDR: "192.168.200.0/24"
Gateway: "10.100.111.10"
Interface: "wgVPN"
Metric: 100
Routing Table: 100 (custom)
Description: "Routes through dedicated VPN table"
```

### Template Benefits

- **Reusability:** Define once, use many times
- **Consistency:** All agents get identical route configuration
- **Maintainability:** Update template = all assignments update automatically
- **Standardization:** Enforce best practices and approved configurations
- **Versioning:** Track template changes over time

---

## Layer 3: Agent Groups

**Purpose:** Logical grouping of agents for bulk operations

### What Are Agent Groups?

Agent groups allow you to organize agents into logical collections based on their role, location, environment, or any other criteria. Instead of assigning routes to individual agents, you assign to groups.

### Group Attributes

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| Group Name | String | Yes | Unique identifier for the group |
| Description | Text | No | Explanation of group purpose |
| Tags | Array | No | Flexible categorization |
| Is Active | Boolean | Yes | Enable/disable group without deletion |
| Members | Array | Yes | List of agent IDs in this group |

### Group Examples

#### By Function/Role

```yaml
Group: "Production Web Servers"
Members:
  - agent-web-01
  - agent-web-02
  - agent-web-03
  - agent-web-04
Tags: ["production", "web", "frontend"]
Description: "All production web/frontend servers"

Group: "Production Database Servers"
Members:
  - agent-db-01
  - agent-db-02
  - agent-db-replica-01
Tags: ["production", "database", "critical"]
Description: "Production database cluster nodes"
```

#### By Location

```yaml
Group: "Munich Office Agents"
Members:
  - agent-munich-gw
  - agent-munich-vpn
  - agent-munich-monitor
Tags: ["office", "munich", "germany"]
Description: "All agents deployed in Munich office"

Group: "Cloud Agents (AWS)"
Members:
  - agent-aws-eu-web-01
  - agent-aws-eu-api-01
  - agent-aws-eu-worker-01
Tags: ["aws", "cloud", "eu-central-1"]
Description: "Agents running in AWS eu-central-1"
```

#### By Environment

```yaml
Group: "Development Environment"
Members:
  - agent-dev-01
  - agent-dev-02
  - agent-staging-01
Tags: ["development", "non-production", "testing"]
Description: "Development and staging agents"

Group: "Production Critical"
Members:
  - agent-web-01
  - agent-web-02
  - agent-db-01
  - agent-api-01
Tags: ["production", "critical", "24x7"]
Description: "Mission-critical production services"
```

#### By Customer (Multi-Tenant)

```yaml
Group: "Customer A Agents"
Members:
  - agent-customer-a-app-01
  - agent-customer-a-app-02
  - agent-customer-a-db-01
Tags: ["customer-a", "tenant", "isolated"]
Description: "Dedicated agents for Customer A infrastructure"

Group: "Customer B Agents"
Members:
  - agent-customer-b-app-01
  - agent-customer-b-db-01
Tags: ["customer-b", "tenant", "isolated"]
Description: "Dedicated agents for Customer B infrastructure"
```

### Group Membership

- **Multiple Membership:** An agent can belong to multiple groups
- **Dynamic Membership:** Add/remove agents from groups at any time
- **Inheritance:** Route assignments to groups apply to all members

### Group Benefits

- **Scalability:** Assign routes to 100 agents with one group assignment
- **Flexibility:** Organize agents by any criteria that makes sense for your infrastructure
- **Rollout Control:** Test on development group before production group
- **Separation:** Customer A agents never see Customer B routes

---

## Layer 4: Route Assignments

**Purpose:** Concrete assignment of templates to agents or groups

### What Are Route Assignments?

Assignments connect route templates with their targets (agents or groups). This is where the "desired state" is defined: which agents should have which routes.

### Assignment Attributes

| Attribute | Type | Required | Description |
|-----------|------|----------|-------------|
| Route Template | UUID | Yes | Reference to template to assign |
| Target Type | Enum | Yes | "agent" or "group" |
| Target ID | String | Yes | Agent ID or Group ID |
| Override Gateway | IP Address | No | Override template gateway for this assignment |
| Override Metric | Integer | No | Override template metric |
| Override Interface | String | No | Override template interface |
| Override Table ID | Integer | No | Override template routing table |
| Enabled | Boolean | Yes | Enable/disable assignment without deletion |
| Created By | UUID | Auto | User who created assignment |
| Created At | Timestamp | Auto | When assignment was created |

### Assignment Types

#### 1. Simple Group Assignment

Assign template to all members of a group:

```yaml
Assignment:
  Template: "Office Network Standard Route"
  Target Type: "group"
  Target ID: "production-web-servers"
  Overrides: None
  Enabled: true

Result: All 4 production web servers receive the route
```

#### 2. Assignment with Gateway Override

Same template, different gateway per target:

```yaml
Assignment 1:
  Template: "Cloud VPC Route"
  Target Type: "group"
  Target ID: "web-servers"
  Override Gateway: "10.0.0.1"
  Enabled: true

Assignment 2:
  Template: "Cloud VPC Route"
  Target Type: "group"
  Target ID: "database-servers"
  Override Gateway: "10.0.0.2" # Different gateway for DB servers
  Enabled: true
```

#### 3. Assignment with Metric Override

Adjust route priority per environment:

```yaml
Assignment 1:
  Template: "Partner Network Route"
  Target Type: "group"
  Target ID: "production-servers"
  Override Metric: 50 # High priority for production
  Enabled: true

Assignment 2:
  Template: "Partner Network Route"
  Target Type: "group"
  Target ID: "development-servers"
  Override Metric: 200 # Lower priority for development
  Enabled: true
```

#### 4. Temporary Assignment (Enabled/Disabled)

Assignment that can be toggled without deletion:

```yaml
Assignment:
  Template: "Maintenance Network Route"
  Target Type: "group"
  Target ID: "all-agents"
  Enabled: false # Disabled during normal operation

During Maintenance:
  Enabled: true # Enable to provide access

After Maintenance:
  Enabled: false # Disable again without deleting assignment
```

### Assignment Lifecycle

1. **Creation:** Administrator creates assignment in UI
2. **Validation:** System validates template and target exist
3. **Synchronization:** Gateway sends routing_sync to target agents
4. **Application:** Agents execute ip route commands
5. **Verification:** Agents verify routes are installed
6. **Acknowledgment:** Agents confirm success/failure to Gateway
7. **Audit:** System logs assignment creation and sync results

### Assignment Conflict Resolution

If multiple assignments affect the same destination:

- **Same Target, Same Template:** Only one assignment allowed (unique constraint)
- **Same Target, Different Templates:** Last assignment wins (based on metric)
- **Overlapping CIDRs:** More specific route wins (longest prefix match)

---

## Practical Examples

### Example 1: New Office Branch

**Scenario:** New branch office opened in Berlin with network 192.168.60.0/24

#### Step 1: Create Network

```
UI: /connectivity/networks
Action: Click "Add Network"

Network Name: Berlin Office LAN
Network CIDR: 192.168.60.0/24
Network Type: office
Location: Berlin, Germany
VLAN: 160
Tags: [office, berlin, germany]
Description: Berlin branch office local network
```

#### Step 2: Create Route Template

```
UI: /connectivity/templates
Action: Click "Add Template"

Template Name: Route to Berlin Office
Destination Network: Berlin Office LAN
Gateway: 10.100.111.20 (VPN Gateway in Berlin)
Interface: wgRouter1
Metric: 100
Description: Standard route to Berlin office via WireGuard
```

#### Step 3: Create Agent Group (if needed)

```
UI: /connectivity/groups
Action: Click "Add Group"

Group Name: Berlin Office Access Required
Members:
  - agent-web-01 (needs access)
  - agent-web-02 (needs access)
  - agent-api-01 (needs access)
  - agent-crm-01 (needs access)
Tags: [berlin-access, production]
Description: Agents that require access to Berlin office
```

#### Step 4: Create Assignment

```
UI: /connectivity/assignments
Action: Click "Assign Route"

Template: Route to Berlin Office
Target Type: Group
Target: Berlin Office Access Required
Overrides: None
Enabled: true
```

#### What Happens Automatically

1. Gateway sends WebSocket message to all 4 agents
2. Each agent receives: "Add route 192.168.60.0/24 via 10.100.111.20 dev wgRouter1 metric 100"
3. Agents execute: `sudo ip route add 192.168.60.0/24 via 10.100.111.20 dev wgRouter1 metric 100`
4. Agents verify route is installed
5. Agents send ACK to Gateway
6. Gateway logs successful synchronization
7. Route visible in agent's routing table: `ip route show | grep 192.168.60`

### Example 2: Phased Rollout

**Scenario:** New critical route must be tested before production rollout

#### Phase 1: Development Testing

```
Assignment:
  Template: New Critical Route
  Target: Group "Development Agents"
  Enabled: true

Monitor: Check development agents for issues
Duration: 1 week
```

#### Phase 2: Staging Validation

```
Assignment:
  Template: New Critical Route
  Target: Group "Staging Agents"
  Enabled: true

Validation: Run integration tests on staging
Duration: 3 days
```

#### Phase 3: Production Rollout

```
Assignment:
  Template: New Critical Route
  Target: Group "Production Agents"
  Enabled: true

Result: Confident rollout after successful testing
```

### Example 3: Multi-Tenant Isolation

**Scenario:** Multiple customers share infrastructure, each needs isolated routing

#### Customer A Routes

```
Template: Customer A Private Network
Destination: 172.20.0.0/16
Gateway: 10.200.1.1

Assignment:
  Template: Customer A Private Network
  Target: Group "Customer A Agents"

Result: Only Customer A agents have route to 172.20.0.0/16
```

#### Customer B Routes

```
Template: Customer B Private Network
Destination: 172.21.0.0/16
Gateway: 10.200.2.1

Assignment:
  Template: Customer B Private Network
  Target: Group "Customer B Agents"

Result: Only Customer B agents have route to 172.21.0.0/16
```

#### Verification

```
Customer A Agent: ip route show | grep 172.
  → Shows only 172.20.0.0/16

Customer B Agent: ip route show | grep 172.
  → Shows only 172.21.0.0/16

Result: Complete isolation between customers
```

### Example 4: High-Availability Configuration

**Scenario:** Critical production network needs failover capability

```
Template: Production Network HA
Destination: 10.50.0.0/16
Gateway: 10.0.0.1
Failover Gateway: 10.0.0.2
Health Check Enabled: true
Health Check Interval: 30 seconds
Health Check Timeout: 5 seconds

Assignment:
  Template: Production Network HA
  Target: Group "Production Critical Servers"

Behavior:
  - Agents monitor primary gateway (10.0.0.1) every 30 seconds
  - If primary fails 3 consecutive health checks
  - Agents automatically switch to failover gateway (10.0.0.2)
  - When primary recovers, agents switch back
  - All failover events logged for auditing
```

---

## Advanced Features

### 1. Route Override Hierarchy

Overrides allow fine-tuning without template duplication:

```
Template Defines:
  Gateway: 10.0.0.1
  Metric: 100
  Interface: eth0

Assignment 1 (no override):
  Result: Uses template values exactly

Assignment 2 (gateway override):
  Override Gateway: 10.0.0.2
  Result: Uses 10.0.0.2 but keeps metric 100 and interface eth0

Assignment 3 (multiple overrides):
  Override Gateway: 10.0.0.3
  Override Metric: 50
  Result: Uses 10.0.0.3 with metric 50, interface still eth0
```

### 2. Custom Routing Tables

Linux supports multiple routing tables for policy routing:

```
Template: VPN-Only Traffic
Destination: 192.168.100.0/24
Gateway: 10.200.1.1
Routing Table: 100 (custom table)

Usage: Traffic marked for VPN uses table 100
       Other traffic uses main table (254)

Configuration Required:
  - ip rule add fwmark 0x100 table 100
  - ip route add default via 10.200.1.1 table 100
  - iptables -t mangle -A OUTPUT -d 192.168.100.0/24 -j MARK --set-mark 0x100
```

### 3. Conditional Routing Based on Source

Route assignments can be conditional:

```
Template: Different Route for Internal Traffic
Destination: 10.0.0.0/8
Gateway: 10.1.1.1

Assignment 1:
  Target: Group "Internal Network Agents"
  Override Gateway: 10.1.1.1 (internal gateway)

Assignment 2:
  Target: Group "DMZ Agents"
  Override Gateway: 10.2.2.1 (DMZ gateway)

Result: Same destination, different paths based on source location
```

### 4. Metric-Based Load Balancing

Use metrics for primitive load balancing:

```
Template 1: Primary Path
Destination: 10.100.0.0/16
Gateway: 10.0.0.1
Metric: 50

Template 2: Secondary Path
Destination: 10.100.0.0/16
Gateway: 10.0.0.2
Metric: 100

Assignment: Both templates to same group

Result: Primary path preferred, secondary used if primary unavailable
```

### 5. Route Templating Variables

Future feature: Variable substitution in templates:

```
Template: Office Route Pattern
Destination: 192.168.{{office_id}}.0/24
Gateway: 10.100.111.{{office_id}}

Assignment:
  Target: Group "Berlin Agents"
  Variables: {office_id: 60}
  Result: Route to 192.168.60.0/24 via 10.100.111.60

Assignment:
  Target: Group "Munich Agents"
  Variables: {office_id: 50}
  Result: Route to 192.168.50.0/24 via 10.100.111.50
```

---

## Best Practices

### Template Design

1. **Descriptive Names:** Use clear, descriptive template names
   - Good: "Production Database Network via Primary Gateway"
   - Bad: "Route 1"

2. **Documentation:** Always fill description field with purpose and context

3. **Consistent Metrics:**
   - 0-49: Direct routes (highest priority)
   - 50-99: Primary routes via main gateways
   - 100-199: Standard routes
   - 200-299: Backup routes
   - 300+: Low-priority or fallback routes

4. **Tagging:** Use consistent tags for filtering and organization
   - Tags: ["production", "critical", "24x7"]
   - Tags: ["development", "non-critical", "testing"]

5. **Failover Planning:** Enable health checks and failover for critical routes

### Group Organization

1. **Single Responsibility:** Each group should have clear purpose
   - Good: "Production Web Servers" - specific and clear
   - Bad: "Mixed Production Stuff" - vague and broad

2. **Hierarchical Grouping:** Use groups at different levels
   - Top Level: "All Production Agents"
   - Mid Level: "Production Web Tier", "Production Data Tier"
   - Specific: "Production Frontend Servers"

3. **Dynamic Membership:** Review and update group membership regularly

4. **Overlap Strategy:** Decide upfront if agents can be in multiple groups

### Assignment Strategy

1. **Prefer Groups Over Individual Agents:** Assign to groups for scalability

2. **Test Before Production:** Use development/staging groups first

3. **Document Overrides:** When using overrides, document why in assignment notes

4. **Regular Audit:** Review assignments quarterly for accuracy

5. **Cleanup:** Remove assignments for decommissioned infrastructure

### Operational Procedures

#### Before Creating Assignment

1. Verify template is correct (test manually on one agent first)
2. Confirm target group contains correct agents
3. Check for conflicting assignments
4. Plan rollback procedure if needed

#### During Rollout

1. Monitor agent sync acknowledgments
2. Check audit log for errors
3. Verify routes on sample agents: `ip route show`
4. Test connectivity to destination networks

#### After Rollout

1. Document assignment in change management system
2. Update network documentation
3. Monitor for routing issues for 24 hours
4. Schedule review after 1 week

---

## Troubleshooting

### Routes Not Appearing on Agent

**Symptoms:** Assignment created but routes not visible on target agent

**Diagnostic Steps:**

1. Check assignment status:
   ```
   UI: /connectivity/assignments
   Verify: Assignment shows as "Enabled"
   ```

2. Check agent connectivity:
   ```
   UI: /servers/{agent-id}
   Verify: Agent shows as "Connected" with recent last-seen timestamp
   ```

3. Check routing sync log:
   ```
   Database Query:
   SELECT * FROM routing_sync_log
   WHERE agent_id = 'your-agent-id'
   ORDER BY sync_timestamp DESC LIMIT 10;

   Look for: error_message field for sync failures
   ```

4. Check agent logs:
   ```
   Agent Log: /var/log/privycs-agent.log
   Search for: "routing_sync" or "route" messages
   Look for: Error messages or failed ip route commands
   ```

5. Manual verification on agent:
   ```
   ssh agent-hostname
   sudo ip route show
   # Should show the assigned route
   ```

**Common Causes:**

- Agent not connected to Gateway (WebSocket disconnected)
- Template references non-existent network
- Route conflicts with existing kernel routes
- Insufficient permissions (agent needs sudo for ip route)
- Firewall blocking connectivity to gateway

### Assignment Not Syncing

**Symptoms:** Assignment created but sync never triggered

**Diagnostic Steps:**

1. Check Gateway logs:
   ```
   Gateway Log: /var/log/privycs-gateway.log
   Search for: "routing_sync" messages
   Look for: Agent ID and sync trigger events
   ```

2. Verify WebSocket connection:
   ```
   Gateway Log: grep "WebSocket" /var/log/privycs-gateway.log
   Confirm: Agent has active WebSocket connection
   ```

3. Check assignment target:
   ```
   UI: /connectivity/assignments
   Verify: Target group/agent exists and is active
   ```

4. Manual sync trigger (for testing):
   ```
   Database Execute:
   UPDATE route_assignments
   SET updated_at = NOW()
   WHERE id = 'assignment-uuid';

   This forces re-sync on next sync cycle
   ```

### Route Verification Failures

**Symptoms:** Routes installed but agent reports verification failure

**Diagnostic Steps:**

1. Check route is actually installed:
   ```
   ssh agent-hostname
   sudo ip route show | grep <destination-cidr>
   ```

2. Check gateway reachability:
   ```
   ping -c 3 <gateway-ip>
   # Gateway must be reachable for verification
   ```

3. Check routing table:
   ```
   # If using custom routing table
   sudo ip route show table <table-id>
   ```

4. Review verification timeout:
   ```
   Agent Config: route_verification_timeout
   Default: 5 seconds
   Consider: Increase for slow networks
   ```

### Group Assignment Not Reaching All Members

**Symptoms:** Some group members receive routes, others don't

**Diagnostic Steps:**

1. Verify group membership:
   ```
   UI: /connectivity/groups/{group-id}
   Check: All expected agents are listed as members
   ```

2. Check individual agent status:
   ```
   UI: /servers
   Filter: By group membership
   Verify: All agents show "Connected" status
   ```

3. Check sync log for each agent:
   ```
   Database Query:
   SELECT agent_id, success, error_message
   FROM routing_sync_log
   WHERE agent_id IN (SELECT agent_id FROM agent_group_members WHERE agent_group_id = 'group-uuid')
   ORDER BY sync_timestamp DESC;
   ```

4. Compare successful vs failed agents:
   ```
   Look for: Common patterns in failures
   Check: Agent versions (mixed versions can cause issues)
   ```

### Performance Issues with Large Assignments

**Symptoms:** Slow synchronization when assigning to large groups

**Diagnostic Steps:**

1. Check group size:
   ```
   Database Query:
   SELECT COUNT(*) FROM agent_group_members WHERE agent_group_id = 'group-uuid';
   ```

2. Monitor Gateway CPU/Memory during sync:
   ```
   Gateway Host: top, htop
   Look for: Resource exhaustion during sync
   ```

3. Check sync batch size:
   ```
   Gateway Config: routing_sync_batch_size
   Default: Sync all agents simultaneously
   Consider: Batching for very large groups (500+ agents)
   ```

4. Review network latency:
   ```
   Gateway to Agent latency affects sync duration
   High latency = longer sync times
   ```

**Optimization:**

For groups with 1000+ agents:
- Consider sub-groups with staggered assignments
- Increase Gateway resources
- Use async sync mode (if available)

### Conflicting Routes

**Symptoms:** Multiple assignments create conflicting routes

**Resolution Priority:**

1. Most Specific CIDR wins (longest prefix match)
   - 192.168.10.0/24 beats 192.168.0.0/16

2. Lower Metric wins (higher priority)
   - Metric 50 beats Metric 100

3. Assignment order (last created wins if all else equal)

**Diagnostic:**

```
Database Query:
SELECT ra.*, rt.destination_cidr, rt.metric
FROM route_assignments ra
JOIN route_templates rt ON ra.route_template_id = rt.id
WHERE ra.target_id = 'agent-or-group-id'
  AND ra.enabled = true
ORDER BY rt.destination_cidr, rt.metric;

Look for: Overlapping CIDRs with same metric
```

---

## Migration from Manual Route Management

### Step 1: Document Existing Routes

```bash
# On each agent, capture current routes
ssh agent-01
sudo ip route show > routes-agent-01.txt

# Review for patterns
cat routes-agent-01.txt
```

### Step 2: Identify Common Routes

Analyze captured routes to find:
- Routes present on multiple agents (candidates for templates)
- Agent-specific routes (may need overrides)
- Legacy routes that can be removed

### Step 3: Create Templates for Common Routes

For each common route pattern:
1. Create network entry (if destination is known network)
2. Create route template
3. Document any variations

### Step 4: Create Agent Groups

Group agents by:
- Common routing requirements
- Functional role
- Location or environment

### Step 5: Create Assignments

Start with non-critical routes:
1. Assign to development group first
2. Verify routes are applied correctly
3. Gradually roll out to production

### Step 6: Remove Manual Routes

Once templates are active:
```bash
# On each agent
ssh agent-01
# Remove manually configured routes
sudo ip route del <old-route>
# Template-managed routes remain
```

### Step 7: Monitor and Validate

- Check routing_sync_log for errors
- Verify connectivity to all destinations
- Update documentation

---

## Conclusion

The Privycs Routing Architecture provides enterprise-grade route management with:

- **Centralization:** Single source of truth for all routing configuration
- **Automation:** Automatic distribution and verification
- **Scalability:** Manage thousands of routes across hundreds of agents
- **Flexibility:** Override capabilities for special cases
- **Reliability:** Health checks, failover, and rollback support
- **Auditability:** Complete audit trail of all changes

By organizing routes into Networks, Templates, Groups, and Assignments, the system enables maintainable and scalable routing infrastructure management.

For additional help, consult:
- `ROUTING_ARCHITECTURE.md` - Technical implementation details
- `ROUTING_COMPLIANCE_REPORT.md` - Security and compliance information
- `VERSION_0.6.2.md` - Release notes and migration guide
