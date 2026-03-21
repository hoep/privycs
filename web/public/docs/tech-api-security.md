# Security & Compliance API

## CrowdSec (RequireAdmin, per-agent)
GET /api/v1/admin/agent/{id}/crowdsec/status
POST /api/v1/admin/agent/{id}/crowdsec/install|start|stop|restart
GET /api/v1/admin/agent/{id}/crowdsec/alerts|decisions|statistics
POST /api/v1/admin/agent/{id}/crowdsec/whitelist
GET /api/v1/admin/crowdsec/decisions/history - Query params: from, to, interval (1h/1d/1W/1M/1Y), origin, agent_id
GET /api/v1/admin/crowdsec/stream/{session_id} - Deploy progress SSE stream

## Suricata (RequireAdmin, per-agent)
GET /api/v1/admin/agent/{id}/suricata/status
POST install|start|stop|restart
GET /api/v1/admin/suricata/alerts - All agents
POST update-rules|reload-rules|home-net

## Device Posture (RequireAdmin)
CRUD: GET/POST/PUT/DELETE /api/v1/posture/policies
GET/POST/DELETE /api/v1/posture/policies/{id}/rules
GET /api/v1/posture/reports - All agents
GET /api/v1/posture/reports/{agent_id}
GET /api/v1/posture/compliance/summary
POST /api/v1/posture/check/{agent_id} - Trigger manual check
PUT /api/v1/posture/config/interval

## Traffic Flows (RequireAdmin)
GET /api/v1/traffic-flows - Paginated, filtered. Query params: agent_id, protocol, since, until, dst_ip, dst_port, limit, offset
GET /api/v1/traffic-flows/top-destinations|top-sources|summary|protocols
GET /api/v1/traffic-flows/by-agent/{agent_id}
Adaptive table: <=2h raw, <=7d 5min, >7d hourly. Raw columns: rx_bytes/tx_bytes. Aggregated: rx_bytes_sum/tx_bytes_sum.

## Access Control
GET/POST/PUT/DELETE /api/v1/access-control/rules
GET /api/v1/firewall/rules/{agent_id}
DELETE /api/v1/firewall/rules/{agent_id}/{rule_id}
