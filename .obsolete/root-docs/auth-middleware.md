# Authentication Middleware

This document provides a concise overview of the authentication middleware in the gateway.

## Overview

The authentication middleware is responsible for protecting API endpoints by verifying JSON Web Tokens (JWTs). It also handles role-based access control (RBAC) and other security-related tasks.

## Middleware

### `RequireAuthentication`

- **Purpose:** Enforces that a valid JWT is present in the `Authorization` header.
- **Logic:**
    1. Checks for the `Authorization` header with a `Bearer` token.
    2. Validates the token using the `gateway.ValidateAuthToken` service.
    3. If the token is valid, it adds the user claims to the request context.
    4. Updates the user's session activity to prevent timeouts.

### `RequireRole(allowedRoles ...string)`

- **Purpose:** Restricts access to users with specific roles.
- **Logic:**
    1. First, it calls `RequireAuthentication`.
    2. It then checks if the user's role (from the JWT claims) is in the list of `allowedRoles`.

### `RequireAdmin`

- **Purpose:** A convenience middleware that restricts access to admin users only.
- **Logic:** It's an alias for `RequireRole("admin")`.

### `RequireSystemOrAdmin`

- **Purpose:** A convenience middleware that allows access for `system` and `admin` users.
- **Logic:** It's an alias for `RequireRole("admin", "system")`.

### `RequireMFA`

- **Purpose:** Enforces that the user has completed Multi-Factor Authentication (MFA).
- **Logic:**
    1. Calls `RequireAuthentication`.
    2. Checks the `MFAVerified` claim in the JWT.

### `OptionalAuthentication`

- **Purpose:** Attaches user claims to the request if a valid token is provided, but does not fail if the token is missing or invalid.
- **Logic:**
    1. Checks for a `Bearer` token in the `Authorization` header or an `auth-token` cookie.
    2. If a token is found, it attempts to validate it.
    3. If valid, the user claims are added to the request context.
    4. The request proceeds regardless of token validity.

### Other Middleware

- **`SecurityHeadersMiddleware`:** Adds security headers like `X-Frame-Options` and `Content-Security-Policy` to every response.
- **`LoggingMiddleware`:** Logs every API request with user information for auditing purposes.
- **`RateLimitMiddleware`:** (Placeholder) Intended for IP-based rate limiting.
- **`CORSMiddleware`:** (Disabled) CORS is handled by the Nginx gateway.

## Helper Functions

- **`GetUserClaims(r *http.Request)`:** Extracts user claims from the request context.
- **`IsAuthenticated(r *http.Request)`:** Checks if a user is authenticated.
- **`HasRole(r *http.Request, role string)`:** Checks if the authenticated user has a specific role.
- **`sendUnauthorized(w, message)`:** Sends a `401 Unauthorized` error response.
- **`sendForbidden(w, message)`:** Sends a `403 Forbidden` error response.
- **`sendMFARequired(w, message)`:** Sends a `403 Forbidden` error with an `mfa_required` error type.
