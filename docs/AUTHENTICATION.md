# Privycs Authentication System Implementation Plan

**Version:** 1.0.0  
**Date:** September 22, 2025  
**Status:** Implementation Plan  
**Security Level:** Enterprise Grade A+  

---

## EXECUTIVE SUMMARY

This document outlines the implementation of enterprise-grade JWT authentication for the Privycs Gateway API system. The implementation follows Zero-Trust Architecture principles with multi-layered security controls.

**Critical Security Issue:** Currently ALL Gateway APIs are unprotected (config, SSL, admin endpoints). This represents a CRITICAL security vulnerability requiring immediate remediation.

---

## SECURITY REQUIREMENTS

### Compliance Standards
- **SOC 2 Type II** - Security Controls Implementation
- **ISO 27001** - Information Security Management  
- **GDPR** - Data Subject Rights and Privacy by Design
- **OWASP Top 10** - Complete vulnerability protection

### Performance Requirements
- **API Response Time:** <100ms P95 for authentication endpoints
- **Token Generation:** <50ms for JWT creation
- **Database Queries:** <50ms for user lookups
- **Concurrent Users:** Support 10,000+ simultaneous sessions

### Security Architecture
- **JWT + Bearer Token** for API authentication
- **bcrypt Password Hashing** with cost factor 12
- **Role-Based Access Control (RBAC)** for authorization
- **Token Expiration + Refresh** pattern
- **Audit Logging** for all authentication events

---

## DATABASE SCHEMA

### Enhanced Users Table
```sql
-- Extend existing users table with authentication fields
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash VARCHAR(255);
ALTER TABLE users ADD COLUMN IF NOT EXISTS role VARCHAR(50) DEFAULT 'user';
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_active BOOLEAN DEFAULT true;
ALTER TABLE users ADD COLUMN IF NOT EXISTS last_login TIMESTAMP;
ALTER TABLE users ADD COLUMN IF NOT EXISTS failed_attempts INTEGER DEFAULT 0;
ALTER TABLE users ADD COLUMN IF NOT EXISTS locked_until TIMESTAMP;

-- Multi-Factor Authentication fields
ALTER TABLE users ADD COLUMN IF NOT EXISTS mfa_enabled BOOLEAN DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS totp_enabled BOOLEAN DEFAULT false;
ALTER TABLE users ADD COLUMN IF NOT EXISTS passkey_enabled BOOLEAN DEFAULT false;

-- Performance and security indexes
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users(email);
CREATE INDEX IF NOT EXISTS idx_users_role ON users(role);
CREATE INDEX IF NOT EXISTS idx_users_active ON users(is_active);
CREATE INDEX IF NOT EXISTS idx_users_mfa ON users(mfa_enabled);
```

### TOTP Secrets Table
```sql
CREATE TABLE IF NOT EXISTS user_totp_secrets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    secret_key VARCHAR(255) NOT NULL,
    backup_codes TEXT[], -- Encrypted backup codes
    verified BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used TIMESTAMP,
    
    UNIQUE(user_id)
);

CREATE INDEX idx_totp_user_id ON user_totp_secrets(user_id);
```

### Passkey Credentials Table  
```sql
CREATE TABLE IF NOT EXISTS user_passkeys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    credential_id TEXT NOT NULL,
    public_key BYTEA NOT NULL,
    name VARCHAR(255) NOT NULL, -- "YubiKey 5", "iPhone TouchID", "Windows Hello"
    aaguid UUID, -- Authenticator AAGUID
    sign_count BIGINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used TIMESTAMP,
    
    UNIQUE(credential_id)
);

CREATE INDEX idx_passkey_user_id ON user_passkeys(user_id);
CREATE INDEX idx_passkey_credential_id ON user_passkeys(credential_id);
```

### Audit Log Table
```sql
CREATE TABLE IF NOT EXISTS auth_audit_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255),
    email VARCHAR(255),
    action VARCHAR(100) NOT NULL, -- 'login', 'logout', 'failed_login', 'token_refresh'
    ip_address INET,
    user_agent TEXT,
    success BOOLEAN NOT NULL,
    error_message TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_auth_audit_user_id ON auth_audit_log(user_id);
CREATE INDEX idx_auth_audit_created_at ON auth_audit_log(created_at);
```

---

## AUTHENTICATION ARCHITECTURE

### JWT Claims Structure
```go
type JWTClaims struct {
    UserID        string    `json:"user_id"`
    Email         string    `json:"email"`
    Role          string    `json:"role"`
    SessionID     string    `json:"session_id"`
    
    // Multi-Factor Authentication claims
    MFAVerified   bool      `json:"mfa_verified"`
    MFAMethods    []string  `json:"mfa_methods"`     // ["totp", "passkey"]
    PasskeyUsed   bool      `json:"passkey_used"`
    SecurityLevel string    `json:"security_level"`  // "basic", "mfa", "passkey"
    
    // Security metadata
    IPAddress     string    `json:"ip_address"`
    UserAgent     string    `json:"user_agent"`
    
    // Standard JWT claims
    jwt.StandardClaims
}
```

### Security Middleware Layers
```go
// Layer 1: Rate Limiting (per IP/user)
func RateLimitMiddleware() middleware

// Layer 2: JWT Token Validation  
func JWTAuthMiddleware() middleware

// Layer 3: Multi-Factor Authentication
func RequireMFA() middleware
func RequirePasskey() middleware
func RequireSecurityLevel(level string) middleware

// Layer 4: Role-Based Authorization
func RequireRole(roles ...string) middleware

// Layer 5: Audit Logging
func AuditLogMiddleware() middleware
```

### Multi-Factor Authentication Flow
```go
// Step 1: Primary Authentication (Username/Password)
POST /api/v1/auth/login -> Intermediate Token (mfa_verified: false)

// Step 2a: TOTP Challenge (Google Authenticator)
POST /api/v1/auth/mfa/totp -> Full Token (mfa_verified: true)

// Step 2b: Passkey Challenge (WebAuthn)
POST /api/v1/auth/mfa/passkey -> Full Token (mfa_verified: true, passkey_used: true)

// Step 3: API Access with appropriate security level
GET /api/v1/protected -> Requires mfa_verified: true
```

---

## API ENDPOINT SECURITY CLASSIFICATION

### Critical Admin Endpoints (Admin Role + MFA Required)
```
POST   /api/v1/config/privycs/system        // System configuration changes
POST   /api/v1/config/privycs/security      // Security policy changes  
POST   /api/v1/admin/reload-certs           // Certificate management
POST   /api/v1/server/settings/security     // Security settings
```

### Admin Endpoints (Admin Role + JWT Required)
```
GET    /api/v1/config/privycs               // Read configuration
POST   /api/v1/config/privycs/network       // Network configuration
POST   /api/v1/config/privycs/database      // Database configuration
POST   /api/v1/ssl/certificate/*/generate   // SSL certificate generation
POST   /api/v1/ssl/certificate/*/renew      // SSL certificate renewal
GET    /api/v1/admin/cert-status            // Certificate status
POST   /api/v1/server/settings/*            // Server settings
```

### Passkey-Only Endpoints (Passkey Authentication Required)
```
POST   /api/v1/admin/system/reset           // System reset operations
DELETE /api/v1/admin/emergency/disable      // Emergency system disable
POST   /api/v1/admin/factory/reset          // Factory reset
```

### User Endpoints (Valid JWT Required)
```
GET    /api/v1/user/avatar                  // User avatar operations
POST   /api/v1/user/avatar
DELETE /api/v1/user/avatar
GET    /api/v1/metrics                      // Basic metrics access
GET    /api/v1/dashboard/stats              // Dashboard statistics
```

### MFA Management Endpoints (Valid JWT Required)
```
POST   /api/v1/user/mfa/totp/setup          // TOTP setup
POST   /api/v1/user/mfa/totp/verify         // TOTP verification
POST   /api/v1/user/mfa/totp/disable        // TOTP disable
POST   /api/v1/user/mfa/passkey/register    // Passkey registration
POST   /api/v1/user/mfa/passkey/verify      // Passkey authentication
DELETE /api/v1/user/mfa/passkey/{id}        // Passkey removal
GET    /api/v1/user/mfa/status              // MFA status
```

### Authentication Endpoints (Public Access)
```
POST   /api/v1/auth/login                   // Initial login
POST   /api/v1/auth/mfa/totp                // TOTP challenge
POST   /api/v1/auth/mfa/passkey             // Passkey challenge
POST   /api/v1/auth/refresh                 // Token refresh
POST   /api/v1/auth/logout                  // Logout
```

### Public Endpoints (No Authentication)
```
GET    /api/v1/latency                      // Latency measurements
GET    /health                              // Health check
```

---

## IMPLEMENTATION PHASES

### Phase 1: Core Authentication Infrastructure (1-2 hours) - CRITICAL
1. **Database Migration**
   - Extend users table with auth fields
   - Create audit log table
   - Add performance indexes

2. **JWT Authentication Service**
   - JWT token generation and validation
   - bcrypt password hashing
   - Session management with MFA claims

3. **Admin User Seeding**
   - Create admin@privycs.com with password "admin123"
   - Bcrypt hash with cost factor 12
   - Assign admin role

### Phase 2: API Security Implementation (1-2 hours) - CRITICAL
1. **Authentication Middleware**
   - JWT token validation middleware
   - Role-based authorization middleware
   - Rate limiting middleware

2. **Login/Logout APIs**
   - POST /api/v1/auth/login
   - POST /api/v1/auth/logout
   - POST /api/v1/auth/refresh
   - Token refresh mechanism

3. **API Protection**
   - Apply middleware to all protected endpoints
   - Implement graduated security levels
   - MFA requirement enforcement

### Phase 3: TOTP Multi-Factor Authentication (2-3 hours) - HIGH
1. **TOTP Implementation**
   - Create user_totp_secrets table
   - TOTP secret generation and QR codes
   - Google Authenticator compatibility

2. **MFA Challenge APIs**
   - POST /api/v1/user/mfa/totp/setup
   - POST /api/v1/auth/mfa/totp
   - GET /api/v1/user/mfa/status

3. **MFA Middleware**
   - RequireMFA() middleware
   - MFA-verified token validation
   - Backup code system

### Phase 4: Passkey WebAuthn Authentication (3-4 hours) - HIGH
1. **WebAuthn Infrastructure**
   - Create user_passkeys table
   - WebAuthn server-side implementation
   - FIDO2/WebAuthn protocol support

2. **Passkey Registration Flow**
   - POST /api/v1/user/mfa/passkey/register
   - Credential storage and verification
   - Multiple device support

3. **Passkey Authentication**
   - POST /api/v1/auth/mfa/passkey
   - RequirePasskey() middleware
   - Highest security level endpoints

### Phase 5: Security Hardening (1 hour) - HIGH
1. **Audit Logging**
   - Log all authentication events
   - MFA setup/usage tracking
   - Failed attempt monitoring

2. **Security Headers**
   - OWASP security headers
   - CSRF protection
   - Input validation

3. **Performance Optimization**
   - Database query optimization
   - Token caching strategies
   - Connection pooling

### Phase 6: Frontend Integration (2-3 hours) - MEDIUM
1. **Auth Store Updates**
   - JWT token management with MFA claims
   - Multi-step authentication flows
   - Automatic token refresh

2. **MFA User Interface**
   - TOTP setup wizard with QR codes
   - Passkey registration flow
   - Authentication challenges

3. **Security Management UI**
   - MFA settings page
   - Device management
   - Security audit log viewer

---

## SECURITY CONTROLS

### Password Security
- **bcrypt hashing** with cost factor 12
- **Minimum password length:** 8 characters
- **Account lockout:** 5 failed attempts, 30-minute lockout
- **Password rotation:** Recommended every 90 days

### Token Security
- **JWT expiration:** 24 hours
- **Refresh token expiration:** 7 days
- **Token rotation:** New token on each refresh
- **Secure storage:** httpOnly cookies + localStorage fallback

### API Security
- **Rate limiting:** 100 requests/minute per user
- **IP-based limiting:** 500 requests/minute per IP
- **CORS protection:** Strict origin validation
- **Input validation:** All parameters sanitized

### Audit Requirements
- **Authentication events:** All login/logout attempts
- **API access:** All protected endpoint access
- **Security events:** Failed authentication, lockouts
- **Data retention:** 90 days for compliance

---

## TESTING STRATEGY

### Unit Tests (90%+ Coverage Required)
- JWT token generation/validation
- Password hashing/verification  
- Role authorization logic
- Rate limiting functions

### Integration Tests
- Database authentication flow
- API endpoint protection
- Middleware chain execution
- Error handling scenarios

### Security Tests
- SQL injection prevention
- XSS protection validation
- CSRF token verification
- Brute force protection

### Performance Tests
- Authentication latency benchmarks
- Concurrent user load testing
- Database query performance
- Memory usage optimization

---

## MONITORING AND ALERTING

### Security Metrics
- Failed authentication attempts
- Account lockout events
- Suspicious IP patterns
- Token expiration events

### Performance Metrics
- Authentication response times
- Database query latency
- Memory usage patterns
- Active session counts

### Alert Thresholds
- **High:** >10 failed logins/minute from single IP
- **Critical:** >50 failed logins/minute system-wide
- **Warning:** Authentication latency >200ms
- **Info:** New admin user creation

---

## ROLLBACK STRATEGY

### Database Rollback
- All schema changes use IF NOT EXISTS
- Original table structure preserved
- Migration scripts reversible
- Data backup before changes

### Code Rollback
- Feature flags for authentication
- Graceful degradation to no-auth mode
- API versioning for compatibility
- Blue-green deployment support

### Emergency Bypass
- Emergency admin token generation
- Direct database user creation
- Bypass authentication for critical operations
- Audit trail for all bypass usage

---

## COMPLIANCE VERIFICATION

### GDPR Requirements
- ✅ Data subject rights (user data export/deletion)
- ✅ Consent management (user registration)
- ✅ Data breach notification (audit logging)
- ✅ Privacy by design (minimal data collection)

### SOC 2 Requirements
- ✅ Access controls (RBAC implementation)
- ✅ Security monitoring (audit logs)
- ✅ Data encryption (JWT + bcrypt)
- ✅ Incident response (alerting system)

### ISO 27001 Requirements
- ✅ Risk assessment (threat modeling)
- ✅ Security policies (authentication requirements)
- ✅ Access management (user lifecycle)
- ✅ Continuous monitoring (metrics)

---

## POST-IMPLEMENTATION VALIDATION

### Security Validation
1. Penetration testing of authentication endpoints
2. JWT token security analysis
3. Session management validation
4. Access control verification

### Performance Validation  
1. Load testing with 1000+ concurrent users
2. Authentication latency measurement
3. Database performance optimization
4. Memory leak detection

### Compliance Validation
1. GDPR compliance audit
2. SOC 2 control testing
3. ISO 27001 requirement verification
4. OWASP Top 10 validation

---

## SUCCESS CRITERIA

### Security Objectives
- ✅ Zero unauthorized API access
- ✅ <100ms authentication latency (P95)
- ✅ 100% audit trail coverage
- ✅ OWASP Top 10 compliance

### Functional Objectives
- ✅ Admin user can login with admin123
- ✅ All protected APIs require valid JWT
- ✅ Role-based access control functional
- ✅ Frontend integration complete

### Performance Objectives
- ✅ Support 10,000+ concurrent sessions
- ✅ <50ms JWT token generation
- ✅ <50ms database user lookup
- ✅ <200ms end-to-end login flow

---

## IMPLEMENTATION TIMELINE

### Immediate Implementation (Phase 1-2)
**Duration:** 2-4 hours  
**Priority:** CRITICAL - Security vulnerability remediation  
**Goal:** Eliminate unauthorized API access

### Complete MFA Implementation (Phase 1-6)
**Duration:** 8-12 hours (1.5-2 days)  
**Priority:** HIGH - Enterprise security compliance  
**Goal:** Full multi-factor authentication with TOTP and Passkey support

### Dependencies
- PostgreSQL database with existing users table
- Go JWT library (github.com/golang-jwt/jwt)
- TOTP library (github.com/pquerna/otp)
- WebAuthn library (github.com/go-webauthn/webauthn)
- Frontend crypto API support for Passkeys

### Risk Assessment
**Risk Level:** LOW
- Additive database changes only (no breaking modifications)
- Backward compatible API design
- Graceful degradation for unsupported browsers
- Emergency admin bypass mechanisms

### Success Metrics
- ✅ Zero unauthorized API access within 4 hours
- ✅ TOTP MFA operational within 8 hours  
- ✅ Passkey authentication within 12 hours
- ✅ Full enterprise compliance within 2 days

This phased implementation eliminates the critical security vulnerability immediately while providing a clear path to enterprise-grade multi-factor authentication with modern Passkey support.