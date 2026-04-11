# Web Access API

Manage zero-trust web access resources, proxy domains, and SSL certificates. All endpoints require authentication. Endpoints marked **(Admin)** require an administrative role.

---

## List Resources

Returns all web access resources with health status.

**`GET /api/v1/web-access/resources`** -- Requires Authentication

```bash
curl -s -X GET "YOUR_API_URL/api/v1/web-access/resources" \
  -H "Authorization: Bearer YOUR_TOKEN"
```

**Response:**

```json
{
  "resources": [
    {
      "id": 1,
      "name": "Internal Wiki",
      "url": "http://10.10.10.50:8080",
      "description": "Company knowledge base",
      "health_status": "healthy",
      "last_health_check": "2026-04-11T10:00:00Z",
      "health_check_interval": 60
    }
  ],
  "count": 1
}
```

---

## Create Resource

**`POST /api/v1/web-access/resources`** -- Admin

| Field | Type | Description |
|-------|------|-------------|
| name | string | Display name for the resource |
| url | string | Internal URL to proxy |
| description | string | Optional description |
| health_check_interval | int | Health check interval in seconds (default: 60) |

```bash
curl -s -X POST "YOUR_API_URL/api/v1/web-access/resources" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name": "Internal Wiki", "url": "http://10.10.10.50:8080", "health_check_interval": 60}'
```

---

## Update / Delete Resource

**`PUT /api/v1/web-access/resources/{id}`** -- Admin (same fields as Create)

**`DELETE /api/v1/web-access/resources/{id}`** -- Admin

---

## Health Check

**`POST /api/v1/web-access/resources/{id}/health-check`** -- Admin. Runs immediate health check.

**`GET /api/v1/web-access/resources/{id}/health-history`** -- Returns last 100 health check results.

---

## List Domains

**`GET /api/v1/web-access/domains`** -- Requires Authentication

```json
{
  "domains": [
    {"id": 1, "domain_name": "wiki.company.com", "cert_status": "valid", "cert_expires": "2026-07-10T00:00:00Z", "dns_configured": true}
  ]
}
```

---

## Create / Update / Delete Domain

**`POST /api/v1/web-access/domains`** -- Admin. Fields: `domain_name`, `wildcard_domain` (optional).

**`PUT /api/v1/web-access/domains/{id}`** -- Admin

**`DELETE /api/v1/web-access/domains/{id}`** -- Admin

---

## SSL Certificate Management

**`POST /api/v1/web-access/domains/{id}/generate-cert`** -- Admin. Triggers Let's Encrypt certificate generation.

**`GET /api/v1/web-access/domains/{id}/cert-status`** -- Returns certificate validity, expiry, issuer.

---

## DNS Management (Cloudflare)

**`POST /api/v1/web-access/domains/{id}/setup-dns`** -- Admin. Creates CNAME record via Cloudflare API.

**`GET /api/v1/web-access/domains/{id}/dns-status`** -- Checks DNS configuration.

**`DELETE /api/v1/web-access/domains/{id}/remove-dns`** -- Admin. Removes DNS record.

---

## Stats

**`GET /api/v1/web-access/stats`** -- Aggregate statistics: resource count, health status, domain count, certificate validity.
