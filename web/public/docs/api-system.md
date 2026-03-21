# System & Settings API

## Health & Metrics
`GET /health` (Public) - Basic health check
`GET /api/health` (Public) - API health check
`GET /metrics` (Public) - Prometheus exposition format
`GET /api/v1/latency` (Optional Auth) - Latency API

## Agent Binary
`GET /downloads/privycs-agent-{arch}` (Public) - Download agent binary. arch: amd64, arm64
`GET /api/v1/agent/version-check` (Public) - Check for updates

## Dashboard
`GET /api/dashboard/stats` (Auth) - Aggregated dashboard statistics
`GET /api/v1/activity` (Auth) - Activity log

## Metrics History (Admin)
`GET /api/v1/admin/agent/{id}/metrics/system` - System metrics
`GET /api/v1/admin/agent/{id}/metrics/vpn` - VPN metrics
`GET /api/v1/admin/agent/{id}/metrics/network` - Network metrics
`GET /api/v1/admin/agent/{id}/metrics/security` - Security metrics
`GET /api/v1/admin/agent/{id}/metrics/latency` - Latency

## Data Retention
`GET /api/v1/data-retention/policy` (Auth) - Current policy
`POST /api/v1/data-retention/policy` (Admin) - Update policy
`POST /api/v1/data-retention/cleanup` (Admin) - Execute cleanup

## SSL Certificates
`GET /api/v1/ssl/config` (Auth) - Default config
`GET /api/v1/ssl/config/{domain}` (Auth) - Domain config
`POST /api/v1/ssl/config` (Admin) - Save: {"domain": "string", "dns_provider": "cloudflare|route53|digitalocean", "dns_credentials": {...}}
`PUT /api/v1/ssl/config/{domain}` (Admin)
`POST /api/v1/ssl/config/test` (Admin) - Test DNS config
`GET /api/v1/ssl/certificate/{domain}/status` - Cert status
`POST /api/v1/ssl/certificate/{domain}/generate` - Generate: {"force": bool, "dryRun": bool}
`POST /api/v1/ssl/certificate/{domain}/renew` - Renew
`POST /api/v1/ssl/certificate/{domain}/deploy` - Deploy
`GET /api/v1/ssl/certificate/{domain}/export` - Export
`GET /api/v1/ssl/auto-renewal/{domain}/status` - Renewal status
`POST /api/v1/ssl/auto-renewal/configure` - Configure
`GET /api/v1/ssl/services/{domain}/status` - Service status
`POST /api/v1/ssl/services/reload` - Reload services
`GET /api/v1/ssl/logs/{domain}` - Get logs
`GET /api/v1/ssl/logs/{domain}/stream` - Stream logs
`DELETE /api/v1/ssl/logs/{domain}` - Clear logs
`GET /api/v1/ssl/health/dashboard` - Health dashboard
`POST /api/v1/ssl/health/{domain}/check` - Run check

## Email / SMTP
`GET /api/v1/email/configs` (Admin) - List configs
`GET /api/v1/email/configs/{id}` (Admin)
`POST /api/v1/email/configs` (Admin) - Create: {"name": "string", "smtp_host": "string", "smtp_port": int, "from_email": "string", "username": "string", "password": "string", "use_tls": bool}
`PUT /api/v1/email/configs/{id}` (Admin)
`POST /api/v1/email/test` (Admin) - Test email

## Notifications
`GET /api/v1/user/notifications/thresholds` (Auth) - cpu/memory/disk/network thresholds
`PUT /api/v1/user/notifications/thresholds` (Auth) - Update
`GET /api/v1/user/notifications/thresholds/presets` (Auth) - Available presets
`POST /api/v1/user/notifications/thresholds/apply-preset` (Auth) - {"preset_name": "string"}
`POST /api/v1/user/notifications/thresholds/reset` (Auth) - Reset defaults

## Pushover
`GET /api/v1/notification/pushover/config` (Auth)
`POST /api/v1/notification/pushover/config` (Admin)
`POST /api/v1/notification/pushover/test` (Admin)

## Server Settings
`GET /api/v1/server/settings` (Auth)
`POST /api/v1/server/settings` (Admin) - Save all
`POST /api/v1/server/settings/system` (Admin) - System settings
`POST /api/v1/server/settings/network` (Admin) - Network settings
`POST /api/v1/server/settings/security` (Admin) - Security settings

## System Config
`GET /api/v1/config/privycs` (Auth) - Platform config
`POST /api/v1/config/privycs/system` (Admin) - Update system
`POST /api/v1/config/privycs/database` (Admin) - Update database

## System Updates
`GET /api/v1/admin/system/updates/check` (Admin) - Check for updates. Returns packages[] with name, current_version, new_version, arch.
`POST /api/v1/admin/system/updates/upgrade` (Admin) - Streaming NDJSON: {type: "progress|completed|error", message, progress}

## Agent Operations
`POST /api/v1/admin/agent/{id}/update` (Admin) - Push binary update
`POST /api/v1/admin/agent/{id}/backup` (Admin) - Trigger backup
`GET /api/v1/admin/agent/{id}/backups` (Admin) - List backups
`POST /api/v1/admin/agent/{id}/backup/{bid}/restore` (Admin) - Restore

## TLS Certificate Management
`POST /api/v1/admin/reload-certs` (Admin) - Reload TLS certs
`GET /api/v1/admin/cert-status` (Admin) - Certificate status

## Overlay Exit Pools
CRUD at /api/v1/exit-pools and /api/v1/exit-pools/{id}/members
`GET /api/v1/exit-pools/{id}/stats` - Pool statistics
`GET /api/v1/exit-pools/visualization/{interfaceId}/{vpnType}` - Visualization

## Security Rotation
`POST /api/v1/security/rotate-secrets` (Admin) - Rotate secrets
`GET /api/v1/security/rotation-status` (Admin)

## Kill Switch
`GET /api/v1/killswitch/status` (Auth)
`POST /api/v1/killswitch/enable|disable` (Admin)

## MTU / Fragmentation
`GET /api/v1/mtu/fragmentation/warnings` (Auth)
`GET /api/v1/mtu/fragmentation/analytics` (Auth)

## WebSocket Endpoints
`WS /ws/agent` - Agent real-time connection (67+ message types)
`WS /ws/metrics` - Browser metrics streaming

## Geolocation
`GET /api/v1/geolocation/lookup` (Auth) - IP geolocation lookup
`GET /api/v1/geolocation/map` (Auth) - Location map data
