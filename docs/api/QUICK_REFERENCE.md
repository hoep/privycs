# Privycs API Gateway - Quick Reference

**Version:** v2.0.1  
**Generated:** 2025-09-03T19:58:10Z  

## Essential Endpoints

| Endpoint | Method | Purpose | Auth Required |
|----------|--------|---------|---------------|
| `/api/v1/health` | GET | System health check | No |
| `/api/v1/auth/login` | POST | User authentication | No |
| `/api/v1/auth/token/refresh` | POST | Token refresh | Yes |
| `/api/v1/auth/logout` | POST | User logout | Yes |
| `/api/v1/admin/users` | GET | List users | Admin |
| `/api/v1/admin/system/stats` | GET | System statistics | Admin |
| `/api/docs/openapi.yaml` | GET | OpenAPI specification | No |

## Authentication

```bash
# Login and get JWT token
curl -X POST /api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"secure123"}'

# Use token in subsequent requests
curl -H "Authorization: Bearer <jwt_token>" /api/v1/admin/users
```

## Common Error Codes

| Status | Code | Description |
|--------|------|-------------|
| 400 | Bad Request | Invalid request data |
| 401 | Unauthorized | Authentication required |
| 403 | Forbidden | Insufficient permissions |
| 429 | Too Many Requests | Rate limit exceeded |
| 500 | Internal Server Error | Server error |

