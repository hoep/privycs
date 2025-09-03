# Privycs API Gateway API Documentation

**Version:** v2.0.1  
**Generated:** 2025-09-03T19:58:10Z  
**Architecture:** Enterprise-grade with bare metal optimizations  

## Overview

The Privycs API Gateway provides secure, high-performance access to all enterprise VPN management services. Built with Clean Architecture principles and optimized for bare metal deployment.

## Table of Contents

- [Authentication](#authentication)
- [Endpoints](#endpoints)
  - [Authentication & Authorization](#auth-endpoints)
  - [User Management](#user-endpoints)
  - [System Administration](#admin-endpoints)
- [Error Handling](#error-handling)
- [Rate Limiting](#rate-limiting)
- [Security](#security)

## Authentication

The API uses JWT (JSON Web Tokens) for authentication with RSA-4096 signing.

### Login Flow

1. **POST** `/api/v1/auth/login` with credentials
2. Receive JWT token in response
3. Include token in `Authorization: Bearer <token>` header
4. Refresh token before expiration using `/api/v1/auth/token/refresh`

### Security Features

- RSA-4096 token signing
- Configurable token expiration
- Role-based access control (RBAC)
- Multi-factor authentication (MFA) support
- Rate limiting per endpoint

## Endpoints

### Authentication & Authorization {#auth-endpoints}

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| POST | `/api/v1/auth/login` | User login | None |
| POST | `/api/v1/auth/token/refresh` | Refresh JWT token | JWT |
| POST | `/api/v1/auth/logout` | User logout | JWT |
| POST | `/api/v1/auth/token/validate` | Validate token | JWT |

### User Management {#user-endpoints}

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| GET | `/api/v1/admin/users` | List all users | Admin |
| POST | `/api/v1/admin/users` | Create new user | Admin |
| GET | `/api/v1/admin/users/{id}` | Get user details | Admin |
| PUT | `/api/v1/admin/users/{id}` | Update user | Admin |
| DELETE | `/api/v1/admin/users/{id}` | Delete user | Admin |

### System Administration {#admin-endpoints}

| Method | Endpoint | Description | Auth |
|--------|----------|-------------|------|
| GET | `/api/v1/health` | System health check | None |
| GET | `/api/v1/admin/system/stats` | System statistics | Admin |
| GET | `/api/v1/admin/system/logs` | System logs | Admin |
| GET | `/api/docs` | API documentation index | None |
| GET | `/api/docs/openapi.yaml` | OpenAPI specification | None |

## Error Handling

All API errors follow a consistent JSON structure:

```json
{
  "error": "Error type",
  "message": "Human-readable error message",
  "status": 400,
  "timestamp": "2025-09-03T10:30:00Z",
  "request_id": "req_abc123def456",
  "path": "/api/v1/endpoint"
}
```

### HTTP Status Codes

- **200** - Success
- **201** - Created
- **400** - Bad Request (validation errors)
- **401** - Unauthorized (authentication required)
- **403** - Forbidden (insufficient permissions)
- **404** - Not Found
- **409** - Conflict (resource already exists)
- **429** - Too Many Requests (rate limit exceeded)
- **500** - Internal Server Error

## Security

- All endpoints use HTTPS in production
- CSRF protection enabled
- XSS protection headers
- HSTS enabled
- Rate limiting on all endpoints
- Input validation and sanitization

## Support

- **Documentation:** `/api/docs`
- **OpenAPI Spec:** `/api/docs/openapi.yaml`
- **Health Check:** `/api/v1/health`

---

*Generated on 2025-09-03 at 19:58:10 UTC by Privycs API Documentation Generator*

