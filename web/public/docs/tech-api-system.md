# System & Settings API

## System
GET /health, /api/health - Health check
GET /metrics - Prometheus exposition format
GET /api/v1/agent/version-check - Agent version check (public)
GET /downloads/privycs-agent-{arch} - Agent binary download

## Metrics History (RequireAdmin)
GET /api/v1/admin/agent/{id}/metrics/system|vpn|network|security|latency

## Data Retention
GET/PUT /api/v1/settings/data-retention
GET /api/v1/settings/data-retention/presets|storage|storage/history|tables
PUT /api/v1/settings/data-retention/tables/{name}
POST /api/v1/settings/data-retention/cleanup|aggregate

## DNS Settings
GET/PUT /api/v1/settings/dns

## Email/SMTP
GET/PUT /api/v1/settings/email
POST /api/v1/settings/email/test

## Notifications
GET/PUT /api/v1/settings/notifications/thresholds
GET/PUT /api/v1/settings/notifications/pushover

## Threat Intelligence
GET/PUT /api/v1/settings/threat-intel

## Agent Operations
POST /api/v1/admin/agent/{id}/update - Push binary update
POST /api/v1/admin/agent/{id}/backup - Trigger backup
GET /api/v1/admin/agent/{id}/backups
POST /api/v1/admin/agent/{id}/backup/{bid}/restore

## Connect Enrollment
POST /api/v1/connect/enroll - Enroll device (token auth)
GET /api/v1/connect/refresh - Refresh NAT credentials (JWT auth)
GET/POST/DELETE /api/v1/connect/enrollment-tokens
GET /api/v1/connect/download/{os}/{arch} - Binary download
GET /install.sh - Install script
