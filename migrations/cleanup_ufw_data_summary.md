# Database Cleanup: UFW Data Removal

## Date: 2025-10-08

## Summary
Removed all UFW-related data from the database following the migration to iptables-only firewall management.

## Changes Applied

### 1. agent_config_modules
- **Records Updated:** 1
- **Action:** Removed `ufw` key from `desired_state` and `applied_state` JSONB columns
- **Result:** Mode set to `iptables`, UFW configuration removed

### 2. agent_config_history
- **Records Updated:** 3
- **Action:** Removed `ufw` key from `desired_state` and `applied_state` JSONB columns
- **Result:** Historical records cleaned, only iptables configuration retained

### 3. agent_config_drift
- **Records Found:** 0
- **Action:** No cleanup needed

### 4. agent_apply_actions
- **Records Found:** 0
- **Action:** No cleanup needed

## Verification

All JSONB columns in the following tables were verified to be free of UFW references:
- ✅ agent_config_modules: 0 UFW references
- ✅ agent_config_history: 0 UFW references
- ✅ agent_apply_actions: 0 UFW references

## Final State

**agent_config_modules (firewall_config):**
```json
{
  "mode": "iptables",
  "iptables": {
    "ipv4_rules": [],
    "ipv6_rules": []
  }
}
```

## Rollback

If rollback is needed, restore from backup:
```bash
# Restore from backup file
psql -h localhost -U privycs -d privycs < backup_before_ufw_cleanup.sql
```

**Note:** Backup was not created automatically. Manual backup recommended before running migrations.

## Related Changes

This database cleanup is part of the complete UFW removal:
1. ✅ Frontend: Removed UFW mode selector and configuration UI
2. ✅ Backend: Removed UFW functions and types (471 lines)
3. ✅ Database: Cleaned all UFW data from JSONB columns
4. ✅ Testing: Verified iptables-only approach works

## Migration Script

Location: `/home/privycs/projects/privycs/migrations/cleanup_ufw_data.sql`

To apply manually:
```bash
PGPASSWORD='***' psql -h localhost -U privycs -d privycs -f migrations/cleanup_ufw_data.sql
```
