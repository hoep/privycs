/**
 * Words that are no texts in the source, but shown all the same.
 */

/** States and kinds as the server sends them. Templates translate them where a field is named like one. */
export const WORDS = new Set([
  'online', 'offline', 'healthy', 'unhealthy', 'degraded', 'unreachable', 'unknown', 'optimal', 'good', 'poor', 'warning',
  'critical', 'high', 'medium', 'low', 'info', 'error', 'success', 'debug',
  'active', 'inactive', 'enabled', 'disabled', 'connected', 'disconnected', 'reconnected', 'running', 'stopped', 'starting', 'stopping',
  'loaded', 'pending', 'failed', 'succeeded', 'completed', 'in_progress', 'in progress', 'deploying', 'deployed', 'cancelled', 'rolled_back',
  'sent', 'delivered', 'expired', 'expiring', 'revoked', 'valid', 'acknowledged', 'resolved', 'suppressed', 'suspended', 'maintenance',
  'compliant', 'non_compliant', 'allowed', 'denied', 'blocked', 'block', 'warn', 'quarantine', 'allow', 'deny', 'drop',
  'added', 'removed', 'modified', 'changed', 'created', 'deleted', 'updated', 'missing', 'extra',
  'server', 'client', 'gateway', 'router', 'routing', 'overlay', 'overlay_clients', 'overlay_providers', 'standard', 'hybrid', 'mobile',
  'admin', 'user', 'viewer', 'operator', 'manual', 'automatic', 'auto', 'none', 'all', 'any', 'custom', 'full', 'split', 'internal',
  'agent', 'interface', 'peer', 'system', 'service', 'certificate', 'config', 'cleanup', 'aggregation', 'snapshot', 'verification',
  'datacenter', 'office', 'remote_office', 'cloud_vpc', 'vpn_subnet', 'management', 'customer_network', 'partner_network', 'other',
  'site_to_site', 'roadwarrior', 'clone', 'move', 'local', 'live', 'up', 'down', 'api',
  'peer status', 'server status', 'vpn changes', 'health alerts', 'security alerts', 'certificate expiry',
  'connectivity', 'database', 'infrastructure'
])

/** The path of a page, as the line above it shows it. */
export const TITLES = [
  'Api Keys', 'Connect', 'Database', 'Exitpoints', 'List', 'Live Attacks', 'Live Traffic', 'Migration Jobs', 'Network Access', 'Pki',
  'Access', 'Access Control', 'Active Shields', 'Add', 'Alerts', 'Analytics', 'Api Access', 'Assignments', 'Audit Log', 'Branding',
  'Certificates', 'Clients', 'Compliance', 'Config', 'Connect Clients', 'Connections', 'Connectivity', 'Data Retention', 'Devices',
  'Digital Twin', 'Disk Cleanup', 'Documentation', 'Domain Routing', 'Drift', 'Email', 'Encryption', 'Endpoints', 'Enrollment', 'Exits',
  'Firewall', 'Groups', 'Health', 'History', 'Interfaces', 'Ldap Sync', 'Link', 'Log Rotation', 'Logging', 'Logs', 'Maintenance',
  'Monitoring', 'Nat Traversal', 'Network Groups', 'Networks', 'Notifications', 'Overlay', 'Overview', 'Peers', 'Port Forwards', 'Portal',
  'Providers', 'Routing', 'Security', 'Services', 'Settings', 'Site Health', 'Site To Site', 'Sites', 'System', 'Templates', 'Threat Intel',
  'Tools', 'Unified', 'Updates', 'User Settings', 'Users', 'Vpn', 'Vpn Software', 'Web Access'
]
