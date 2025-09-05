# Agent Registry Service Database Migrations

This directory contains database migrations for the Agent Registry Service.

## Migration Files

### 001_create_agent_registry_tables.sql
**Purpose**: Initial database schema creation for the Agent Registry Service

**Creates**:
- Custom PostgreSQL types for enums (agent_type, agent_status, etc.)
- Core tables: agents, agent_groups, certificates, heartbeat_records, versions, audit_logs
- Indexes for performance optimization
- Triggers for automatic timestamp updates
- Functions for common operations (health scoring, expiry checks)
- Row Level Security (RLS) policies for multi-tenant support
- Default roles and permissions

**Tables Created**:
1. **agents** - Main registry of all agents
2. **agent_groups** - Logical groupings for agent management
3. **agent_group_memberships** - Many-to-many relationship table
4. **certificates** - X.509 certificates for agent authentication
5. **heartbeat_records** - Health and status reports from agents
6. **versions** - Version management for agent software
7. **audit_logs** - Complete audit trail for compliance
8. **cache_entries** - Application-level caching

**Key Features**:
- Comprehensive indexing strategy for query performance
- Partitioning support for large datasets (heartbeats, audit logs)
- Built-in functions for health scoring and monitoring
- Multi-tenant support with Row Level Security
- GDPR/SOC2/ISO27001 compliance features
- Automatic cleanup functions for maintenance

### 001_create_agent_registry_tables_rollback.sql
**Purpose**: Complete rollback of the initial migration

**Removes**:
- All tables, types, functions, triggers, and policies
- Permissions and roles (with safety checks)
- All indexes and constraints

## Usage

### Applying Migrations
```bash
# Apply migration
psql -d privycs_agent_registry -f 001_create_agent_registry_tables.sql

# Verify migration
psql -d privycs_agent_registry -c "\dt"
```

### Rolling Back Migrations
```bash
# Rollback migration (DESTRUCTIVE - will lose all data)
psql -d privycs_agent_registry -f 001_create_agent_registry_tables_rollback.sql
```

### Verifying Schema
```bash
# Check tables
psql -d privycs_agent_registry -c "SELECT table_name FROM information_schema.tables WHERE table_schema = 'public';"

# Check custom types
psql -d privycs_agent_registry -c "SELECT typname FROM pg_type WHERE typnamespace = (SELECT oid FROM pg_namespace WHERE nspname = 'public');"

# Check functions
psql -d privycs_agent_registry -c "\df"
```

## Performance Considerations

### Indexing Strategy
- **agents**: Optimized for type, status, platform, and version queries
- **heartbeat_records**: Time-series optimized with agent_id + timestamp composite index
- **certificates**: Expiry monitoring with specialized indexes
- **audit_logs**: Compliance-optimized with action and resource indexing

### Partitioning
The schema includes partitioning support for:
- **heartbeat_records**: Monthly partitions for time-series data
- **audit_logs**: Monthly partitions for compliance retention

### Maintenance Functions
- `cleanup_expired_cache()`: Automatic cache cleanup
- `calculate_agent_health_score(UUID)`: Efficient health scoring
- `get_expiring_certificates(INTEGER)`: Certificate monitoring
- `get_inactive_agents(INTEGER)`: Agent health monitoring

## Security Features

### Row Level Security (RLS)
All tables have RLS enabled for multi-tenant support. Policies should be created based on your tenant isolation strategy.

### Roles
- `agent_registry_service`: Full access for the application
- `agent_registry_readonly`: Read-only access for reporting/monitoring

### Audit Compliance
- Complete audit trail in `audit_logs` table
- User tracking and IP address logging
- Request ID correlation for troubleshooting

## Data Types and Enums

### agent_type
- `vpn_client`: VPN client agents
- `vpn_server`: VPN server agents
- `monitoring`: Monitoring agents
- `security`: Security scanning agents
- `analytics`: Analytics processing agents
- `gateway`: Gateway/proxy agents

### agent_status
- `pending`: Newly registered, awaiting activation
- `active`: Fully operational
- `inactive`: Temporarily disabled
- `offline`: Not responding to health checks
- `suspended`: Administratively suspended
- `decommissioned`: Permanently removed

### health_status
- `healthy`: All systems operational
- `degraded`: Some issues but functional
- `unhealthy`: Significant issues
- `unknown`: Status cannot be determined

### certificate_status
- `active`: Valid and in use
- `expired`: Past expiration date
- `revoked`: Administratively revoked
- `superseded`: Replaced by newer certificate
- `pending`: Not yet active

## Monitoring and Alerts

### Key Metrics to Monitor
1. **Agent Health**:
   ```sql
   SELECT status, COUNT(*) FROM agents GROUP BY status;
   ```

2. **Certificate Expiry**:
   ```sql
   SELECT * FROM get_expiring_certificates(30);
   ```

3. **Inactive Agents**:
   ```sql
   SELECT * FROM get_inactive_agents(60);
   ```

4. **Heartbeat Frequency**:
   ```sql
   SELECT agent_id, COUNT(*), MAX(timestamp) 
   FROM heartbeat_records 
   WHERE timestamp > NOW() - INTERVAL '1 hour' 
   GROUP BY agent_id;
   ```

### Automated Maintenance
Set up cron jobs or scheduled tasks for:
- Cache cleanup: `SELECT cleanup_expired_cache();`
- Partition maintenance for large tables
- Statistics updates for query optimization

## Troubleshooting

### Common Issues
1. **Permission Errors**: Ensure proper role assignments
2. **Performance**: Check index usage with EXPLAIN ANALYZE
3. **Disk Space**: Monitor partition sizes for heartbeats/audit logs
4. **Connection Limits**: Monitor concurrent connections

### Diagnostic Queries
```sql
-- Check table sizes
SELECT schemaname, tablename, pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size 
FROM pg_tables WHERE schemaname = 'public' ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Check index usage
SELECT schemaname, tablename, indexname, idx_scan, idx_tup_read, idx_tup_fetch 
FROM pg_stat_user_indexes ORDER BY idx_scan DESC;

-- Check slow queries
SELECT query, calls, total_time, mean_time 
FROM pg_stat_statements ORDER BY mean_time DESC LIMIT 10;
```

## Migration History

| Version | Date | Description | Author |
|---------|------|-------------|---------|
| 001 | 2025-01-01 | Initial schema creation | Privycs System |

## Next Steps

After applying this migration:
1. Configure connection pooling (PgBouncer recommended)
2. Set up monitoring and alerting
3. Configure backup and recovery procedures
4. Implement partition maintenance scripts
5. Create application-specific RLS policies
6. Set up read replicas if needed