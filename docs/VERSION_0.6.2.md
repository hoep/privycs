# VERSION 0.6.2.x - ROUTING ARCHITECTURE

**Release Cycle:** v0.6.2.x
**Start Date:** 23. Oktober 2025
**Status:** In Development
**Compliance:** CLAUDE.md Enterprise Development Standards

---

## VERSION INFORMATION

```yaml
version_number: "0.6.2.x"
  major: 0        # Pre-1.0 development
  minor: 6        # Feature set number
  patch: 2        # Routing architecture
  build: x        # Incremental (auto-increment on commits)

previous_version: "0.6.1.x"
next_version: "0.6.3.x" (planned)
```

---

## RELEASE SCOPE

### Primary Features

```yaml
CORE_FEATURES:
  network_catalog:
    description: "Centralized network definitions"
    benefit: "Define networks once, reference everywhere"
    tables:
      - networks
      - network_tags

  route_templates:
    description: "Reusable route definitions"
    benefit: "Define routes once, assign to multiple agents"
    tables:
      - route_templates
      - route_template_tags

  agent_groups:
    description: "Agent grouping for bulk operations"
    benefit: "Assign routes to entire groups with one click"
    tables:
      - agent_groups
      - agent_group_members

  route_assignments:
    description: "Template to agent/group mapping"
    benefit: "Flexible assignment with override support"
    tables:
      - route_assignments
      - assignment_overrides

  event_driven_sync:
    description: "Routes synced on agent WebSocket connect"
    benefit: "Proxmox-safe, self-healing, zero persistence"
    components:
      - Gateway: sendRoutingSyncToAgent()
      - Agent: handleRoutingSync()
      - Delta calculation and atomic application
```

### Secondary Features

```yaml
ADDITIONAL_FEATURES:
  materialized_routes_view:
    description: "SQL view expanding templates to actual routes"
    benefit: "Single query for all agent routes"

  override_support:
    description: "Per-assignment gateway/metric/interface overrides"
    benefit: "Agent-specific customization without duplicate templates"

  tag_system:
    description: "Tagging for networks, routes, groups"
    benefit: "Filtering, searching, bulk operations"

  audit_trail:
    description: "Complete history of all routing changes"
    benefit: "Compliance, troubleshooting, rollback capability"
```

---

## ARCHITECTURE CHANGES

### New Database Tables

```sql
-- Core tables added in v0.6.2.x
CREATE TABLE networks (14 columns, 3 indexes);
CREATE TABLE route_templates (17 columns, 2 indexes);
CREATE TABLE agent_groups (5 columns, 0 indexes);
CREATE TABLE agent_group_members (3 columns, 1 index);
CREATE TABLE route_assignments (11 columns, 3 indexes);
CREATE VIEW agent_routes_expanded (materialized route expansion);

-- Total: 5 tables, 1 view, 9 indexes
```

### New API Endpoints

```yaml
GATEWAY_API_ADDITIONS:
  networks:
    - GET    /api/v1/networks
    - POST   /api/v1/networks
    - GET    /api/v1/networks/{id}
    - PUT    /api/v1/networks/{id}
    - DELETE /api/v1/networks/{id}

  route_templates:
    - GET    /api/v1/routing/templates
    - POST   /api/v1/routing/templates
    - GET    /api/v1/routing/templates/{id}
    - PUT    /api/v1/routing/templates/{id}
    - DELETE /api/v1/routing/templates/{id}

  agent_groups:
    - GET    /api/v1/agent-groups
    - POST   /api/v1/agent-groups
    - GET    /api/v1/agent-groups/{id}
    - PUT    /api/v1/agent-groups/{id}
    - DELETE /api/v1/agent-groups/{id}
    - POST   /api/v1/agent-groups/{id}/members
    - DELETE /api/v1/agent-groups/{id}/members/{agent_id}

  route_assignments:
    - GET    /api/v1/routing/templates/{id}/assignments
    - POST   /api/v1/routing/templates/{id}/assignments
    - PUT    /api/v1/routing/assignments/{id}
    - DELETE /api/v1/routing/assignments/{id}

  # Total: 19 new endpoints
```

### New Agent Commands

```yaml
AGENT_C&C_COMMANDS:
  routing_sync:
    trigger: "Agent WebSocket connect"
    payload:
      - routes: array of RouteDTO
      - policies: array of PolicyDTO
      - acls: array of ACLDTO
    response:
      - success: boolean
      - routes_added: int
      - routes_removed: int
      - routes_updated: int
      - errors: array of strings

  routing_manual_sync:
    trigger: "User-initiated sync via UI"
    description: "Force route synchronization"

  routing_get_status:
    trigger: "Health check / diagnostics"
    description: "Get current routing state from kernel"
```

### Frontend Changes

```yaml
FRONTEND_ADDITIONS:
  new_navigation:
    - Main menu item: "Connectivity"
    - Subitems:
      - Networks
      - Route Templates
      - Agent Groups
      - Assignments

  new_routes:
    - /connectivity/networks
    - /connectivity/networks/add
    - /connectivity/networks/{id}/edit
    - /connectivity/templates
    - /connectivity/templates/add
    - /connectivity/templates/{id}/edit
    - /connectivity/templates/{id}/assign
    - /connectivity/groups
    - /connectivity/groups/add
    - /connectivity/groups/{id}/edit

  new_components:
    - NetworkCatalog.vue
    - NetworkCard.vue
    - NetworkModal.vue
    - RouteTemplates.vue
    - RouteTemplateForm.vue
    - RouteAssignment.vue
    - AgentGroups.vue
    - AgentGroupForm.vue

  tailwind_plus_components:
    - Grid lists with simple cards
    - Tables with actions
    - Split lists with secondary actions
    - Modals with forms
    - Badges (flat, pill)
    - Buttons with icons
```

---

## IMPLEMENTATION PHASES

### Phase 1: Core Infrastructure (Days 1-10)

```yaml
WEEK_1:
  day_1:
    - Create database migration file
    - Implement database schema (tables + view)
    - Test schema with sample data

  day_2-3:
    - Implement Gateway database queries
    - GetRoutesForAgent() with view expansion
    - CRUD operations for networks

  day_4-5:
    - Implement Gateway WebSocket integration
    - sendRoutingSyncToAgent() on connect
    - Route template CRUD API

WEEK_2:
  day_6-7:
    - Implement Agent routing_sync handler
    - getCurrentKernelRoutes() parser
    - calculateRouteDelta() logic

  day_8-9:
    - Implement Agent route application
    - addRoute/removeRoute/updateRoute with sudo
    - Error handling and logging

  day_10:
    - Integration testing
    - Manual Proxmox container restart testing
    - Performance testing (100+ routes)
```

### Phase 2: Frontend UI (Days 11-17)

```yaml
WEEK_3:
  day_11-12:
    - Create /connectivity route structure
    - Implement network catalog page
    - Network add/edit modals

  day_13-14:
    - Implement route templates page
    - Route template forms
    - Tag management

  day_15-16:
    - Implement agent groups page
    - Group member management
    - Bulk assignment interface

  day_17:
    - Implement route assignment page
    - Two-column selection interface
    - Override configuration forms
```

### Phase 3: Testing & Documentation (Days 18-20)

```yaml
WEEK_3_END:
  day_18:
    - Unit tests for delta calculation
    - Integration tests for WebSocket sync
    - API endpoint testing

  day_19:
    - Frontend component testing
    - E2E testing (create network → assign → verify on agent)
    - Performance testing

  day_20:
    - Documentation updates
    - User guide creation
    - API documentation
    - Release preparation
```

---

## TESTING REQUIREMENTS

### Unit Tests (Required 80%+ Coverage)

```yaml
BACKEND_TESTS:
  gateway:
    - GetRoutesForAgent() expansion logic
    - Route template CRUD operations
    - Assignment creation and validation
    - sendRoutingSyncToAgent() payload generation

  agent:
    - getCurrentKernelRoutes() parser
    - calculateRouteDelta() logic
    - Route application (mock exec.Command)
    - Error handling edge cases

FRONTEND_TESTS:
  components:
    - NetworkCatalog.vue rendering
    - RouteTemplateForm.vue validation
    - AgentGroupForm.vue member selection
    - RouteAssignment.vue override handling
```

### Integration Tests

```yaml
INTEGRATION_TEST_SCENARIOS:
  scenario_1_agent_connect:
    - Start Gateway
    - Agent connects via WebSocket
    - Verify routing_sync command sent
    - Verify agent applies routes correctly

  scenario_2_template_update:
    - Create route template
    - Assign to agent group (10 agents)
    - Update template gateway
    - Verify all agents receive updated route

  scenario_3_proxmox_restart:
    - Configure routes for agent
    - Stop agent container
    - Restart container (network config reset)
    - Verify agent reconnects and routes restored
```

### Manual Testing Checklist

```yaml
MANUAL_TEST_CASES:
  - [ ] Create network in catalog
  - [ ] Create route template referencing network
  - [ ] Create agent group with 3 agents
  - [ ] Assign route template to group
  - [ ] Verify routes on all 3 agents (ip route show)
  - [ ] Update network CIDR
  - [ ] Verify routes updated on all agents
  - [ ] Add override for 1 agent
  - [ ] Verify override applied correctly
  - [ ] Restart agent container
  - [ ] Verify routes restored automatically
  - [ ] Delete route assignment
  - [ ] Verify routes removed from agents
```

---

## BREAKING CHANGES

```yaml
BREAKING_CHANGES: "NONE"

BACKWARDS_COMPATIBILITY:
  existing_features:
    - All WireGuard interface management unchanged
    - Agent WebSocket protocol compatible
    - Database schema extends (no modifications)
    - Frontend routes unchanged (new routes added)

  migration_path:
    - v0.6.1.x → v0.6.2.x: Safe upgrade
    - Database migration runs automatically
    - No data loss
    - No downtime required
```

---

## KNOWN LIMITATIONS

```yaml
CURRENT_LIMITATIONS:
  policy_based_routing:
    status: "Not implemented in v0.6.2.x"
    planned: "v0.6.3.x"
    workaround: "Use direct route table specification"

  route_acls:
    status: "Not implemented in v0.6.2.x"
    planned: "v0.6.4.x"
    workaround: "Use iptables rules manually"

  health_checks:
    status: "Not implemented in v0.6.2.x"
    planned: "v0.6.5.x"
    workaround: "Monitor routes manually"

  failover:
    status: "Not implemented in v0.6.2.x"
    planned: "v0.6.5.x"
    workaround: "Manual failover required"
```

---

## PERFORMANCE TARGETS

```yaml
PERFORMANCE_REQUIREMENTS:
  route_sync_latency:
    target: "< 1 second for 100 routes"
    measurement: "Time from agent connect to routes applied"

  route_delta_calculation:
    target: "< 100ms for 500 routes"
    measurement: "Time to calculate desired vs current delta"

  database_query_performance:
    agent_routes_expanded: "< 50ms for single agent"
    network_catalog_list: "< 100ms for 1000 networks"
    route_template_list: "< 100ms for 1000 templates"

  api_response_times:
    GET_endpoints: "< 100ms P95"
    POST_endpoints: "< 200ms P95"
    assignment_creation: "< 300ms P95"

  concurrent_agents:
    target: "100 agents connecting simultaneously"
    route_sync_success: "> 99%"
```

---

## ROLLOUT PLAN

### Pre-Production Testing

```yaml
STAGING_ENVIRONMENT:
  duration: "3 days"
  test_scenarios:
    - 10 agents with 50 routes each
    - Container restarts every hour
    - Route template updates every 30 minutes
    - Network changes propagation testing

  success_criteria:
    - Zero route sync failures
    - 100% route restoration after restart
    - < 1 second sync latency
    - No memory leaks (24h soak test)
```

### Production Rollout

```yaml
ROLLOUT_STRATEGY:
  phase_1_limited:
    duration: "1 week"
    scope: "5% of production agents"
    monitoring: "Intensive (every 5 minutes)"

  phase_2_expanded:
    duration: "1 week"
    scope: "25% of production agents"
    monitoring: "Normal (every 15 minutes)"

  phase_3_full:
    duration: "Ongoing"
    scope: "100% of production agents"
    monitoring: "Standard (every hour)"
```

---

## MONITORING & METRICS

### Key Metrics to Track

```yaml
PROMETHEUS_METRICS:
  privycs_routing_sync_total:
    type: counter
    labels: [agent_id, success]
    description: "Total routing sync operations"

  privycs_routing_sync_duration_seconds:
    type: histogram
    labels: [agent_id]
    description: "Routing sync duration"

  privycs_routes_applied_total:
    type: counter
    labels: [agent_id, operation]
    description: "Routes added/removed/updated"

  privycs_route_templates_total:
    type: gauge
    description: "Total number of route templates"

  privycs_route_assignments_total:
    type: gauge
    labels: [target_type]
    description: "Total route assignments by type"
```

### Alerting Rules

```yaml
ALERT_RULES:
  RoutingSyncFailureRate:
    expr: "rate(privycs_routing_sync_total{success='false'}[5m]) > 0.1"
    severity: warning
    description: "Route sync failure rate above 10%"

  RoutingSyncLatencyHigh:
    expr: "histogram_quantile(0.95, privycs_routing_sync_duration_seconds) > 2"
    severity: warning
    description: "Route sync P95 latency above 2 seconds"

  NoRoutingSyncActivity:
    expr: "increase(privycs_routing_sync_total[1h]) == 0"
    severity: critical
    description: "No routing sync activity in last hour"
```

---

## DOCUMENTATION DELIVERABLES

```yaml
REQUIRED_DOCUMENTATION:
  technical:
    - ROUTING_ARCHITECTURE.md (completed)
    - VERSION_0.6.2.md (this document)
    - Database schema documentation
    - API endpoint specifications (OpenAPI)
    - Agent command protocol documentation

  user_guides:
    - "How to create a network catalog"
    - "How to create route templates"
    - "How to assign routes to agents"
    - "How to use agent groups for bulk operations"
    - "How to override route parameters per agent"

  operational:
    - Monitoring and alerting guide
    - Troubleshooting common issues
    - Performance tuning guide
    - Disaster recovery procedures
```

---

## COMPLIANCE CHECKLIST

### CLAUDE.md Compliance Verification

```yaml
COMPLIANCE_CHECKS:
  no_hardcoding:
    - [ ] All values from database or config
    - [ ] No hardcoded IPs, hostnames, paths
    - [ ] Dynamic system detection

  no_emojis:
    - [ ] Commit messages free of emojis
    - [ ] Log messages free of emojis
    - [ ] Code comments free of emojis

  clean_architecture:
    - [ ] Domain layer independent
    - [ ] Application layer orchestrates use cases
    - [ ] Infrastructure layer implements details
    - [ ] Presentation layer handles UI

  error_handling:
    - [ ] All errors wrapped with context
    - [ ] Comprehensive error logging
    - [ ] No silent error swallowing
    - [ ] User-friendly error messages

  testing:
    - [ ] 80%+ unit test coverage
    - [ ] Integration tests for critical paths
    - [ ] Manual testing checklist completed

  security:
    - [ ] Input validation on all APIs
    - [ ] SQL injection prevention
    - [ ] Authentication on all endpoints
    - [ ] Audit trail for all changes

  git_workflow:
    - [ ] No git restore usage
    - [ ] Proper commit message format
    - [ ] Pre-commit hooks pass
    - [ ] No --no-verify commits
```

---

## RELEASE CHECKLIST

### Pre-Release

```yaml
PRE_RELEASE_TASKS:
  - [ ] All Phase 1 tasks completed
  - [ ] All Phase 2 tasks completed
  - [ ] All Phase 3 tasks completed
  - [ ] Unit tests pass (80%+ coverage)
  - [ ] Integration tests pass
  - [ ] Manual testing checklist completed
  - [ ] Code review approved
  - [ ] Documentation completed
  - [ ] CLAUDE.md compliance verified
  - [ ] Performance targets met
  - [ ] Staging environment testing passed
```

### Release

```yaml
RELEASE_TASKS:
  - [ ] Create database backup
  - [ ] Run database migration
  - [ ] Deploy Gateway binary
  - [ ] Deploy Agent binary
  - [ ] Deploy Frontend build
  - [ ] Verify health checks
  - [ ] Monitor for 1 hour
  - [ ] Phase 1 rollout (5% agents)
  - [ ] Monitor for 24 hours
  - [ ] Phase 2 rollout (25% agents)
  - [ ] Monitor for 24 hours
  - [ ] Phase 3 rollout (100% agents)
```

### Post-Release

```yaml
POST_RELEASE_TASKS:
  - [ ] Monitor metrics for 7 days
  - [ ] Address any issues found
  - [ ] Gather user feedback
  - [ ] Update documentation based on feedback
  - [ ] Plan next version (v0.6.3.x)
```

---

## CHANGELOG

### v0.6.2.0 (Planned Release)

```
Added:
- Network catalog for centralized network definitions
- Route templates for reusable route configurations
- Agent groups for bulk route assignment
- Route assignments with override support
- Event-driven route synchronization on agent connect
- Materialized routes view for efficient query
- Tag system for networks, routes, and groups
- Complete audit trail for routing changes
- 19 new API endpoints for routing management
- Frontend /connectivity section with 4 subsections

Changed:
- Gateway WebSocket handler triggers route sync on connect
- Agent processes routing_sync command automatically
- Database schema extended with 5 new tables and 1 view

Fixed:
- (None - new feature)

Security:
- All routing APIs require authentication
- Complete audit trail for compliance
- Input validation on all endpoints
- sudo usage for agent route application
```

---

## NEXT VERSION PREVIEW

### v0.6.3.x (Planned)

```yaml
PLANNED_FEATURES:
  policy_based_routing:
    - Custom routing tables (100-252)
    - ip rule management
    - Source-based routing
    - FWMark-based routing

  routing_policies:
    - routing_policies table
    - Policy evaluation engine
    - Frontend policy editor

  estimated_timeline: "2-3 weeks after v0.6.2.x release"
```

---

## CONTACTS

```yaml
PROJECT_LEAD: "User (hoep)"
DEVELOPMENT_TEAM:
  - Gateway Development
  - Agent Development
  - Frontend Development
  - Database Administration
  - QA Testing
  - Documentation

COMMUNICATION_CHANNELS:
  - GitHub Issues: Technical bugs and feature requests
  - Internal Chat: Day-to-day development coordination
  - Weekly Meetings: Progress review and planning
```

---

**VERSION 0.6.2.x - ROUTING ARCHITECTURE**
**Status:** Ready for Phase 1 Implementation
**Next Step:** Database migration creation

---
