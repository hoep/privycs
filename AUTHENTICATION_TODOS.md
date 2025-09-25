# Privycs 2FA Authentication Implementation TODOs

**Version:** 1.0.0  
**Date:** September 25, 2025  
**Status:** Implementation Plan  
**Security Level:** Enterprise Grade  
**Implementation Mode**: Zero-Downtime Migration  

---

## EXECUTIVE SUMMARY

Comprehensive Multi-Factor Authentication implementation building on existing JWT architecture. Implements TOTP with QR codes and Passkey authentication with hybrid security models supporting both 2FA and passwordless authentication.

**Key Security Enhancement**: Implements modern authentication standards with backward compatibility and graceful degradation.

---

## PHASE 1: CORE MFA INFRASTRUCTURE PREPARATION

### DATABASE_001: Verify and Extend MFA Database Schema
**Priority**: CRITICAL  
**Duration**: 30 minutes  
**Dependencies**: Existing users table

**Tasks:**
- [ ] Verify existing MFA columns in users table (mfa_enabled, totp_enabled, passkey_enabled)
- [ ] Create user_totp_secrets table if not exists
- [ ] Create user_passkeys table if not exists
- [ ] Add performance indexes for MFA queries
- [ ] Create database migration scripts with rollback capability
- [ ] Test database schema with sample MFA data

**SQL Schema Verification:**
```sql
-- Verify MFA columns exist
\d users;

-- Create TOTP secrets table
CREATE TABLE IF NOT EXISTS user_totp_secrets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    secret_key VARCHAR(255) NOT NULL,
    backup_codes TEXT[],
    verified BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used TIMESTAMP,
    UNIQUE(user_id)
);

-- Create Passkey credentials table
CREATE TABLE IF NOT EXISTS user_passkeys (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id VARCHAR(255) REFERENCES users(id) ON DELETE CASCADE,
    credential_id TEXT NOT NULL,
    public_key BYTEA NOT NULL,
    name VARCHAR(255) NOT NULL,
    aaguid UUID,
    sign_count BIGINT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    last_used TIMESTAMP,
    UNIQUE(credential_id)
);
```

### BACKEND_001: MFA Service Architecture
**Priority**: CRITICAL  
**Duration**: 2 hours  
**Dependencies**: DATABASE_001

**Tasks:**
- [ ] Create MFA service package structure (/cmd/gateway/mfa/)
- [ ] Implement TOTP service with QR code generation
- [ ] Implement Passkey/WebAuthn service 
- [ ] Create MFA middleware for JWT validation
- [ ] Add MFA claims to JWT token structure
- [ ] Implement backup code generation and validation
- [ ] Create MFA status API endpoint

**Go Package Structure:**
```
cmd/gateway/mfa/
├── totp_service.go      // TOTP generation, validation, QR codes
├── passkey_service.go   // WebAuthn server implementation
├── backup_codes.go      // Recovery code generation
├── mfa_middleware.go    // JWT MFA validation
└── mfa_api.go          // MFA management endpoints
```

### BACKEND_002: Enhanced JWT Claims with MFA Support
**Priority**: CRITICAL  
**Duration**: 1 hour  
**Dependencies**: BACKEND_001

**Tasks:**
- [ ] Extend JWT claims structure with MFA fields
- [ ] Implement MFA-verified token generation
- [ ] Add security level validation to middleware
- [ ] Create MFA challenge token (intermediate authentication)
- [ ] Implement token refresh with MFA validation
- [ ] Add audit logging for MFA events

**JWT Claims Extension:**
```go
type JWTClaims struct {
    UserID        string    `json:"user_id"`
    Email         string    `json:"email"`
    Role          string    `json:"role"`
    SessionID     string    `json:"session_id"`
    
    // MFA Enhancement
    MFAVerified   bool      `json:"mfa_verified"`
    MFAMethods    []string  `json:"mfa_methods"`     // ["totp", "passkey"]
    PasskeyUsed   bool      `json:"passkey_used"`
    SecurityLevel string    `json:"security_level"`  // "basic", "enhanced", "advanced", "maximum"
    
    jwt.StandardClaims
}
```

---

## PHASE 2: TOTP IMPLEMENTATION WITH QR CODES

### TOTP_001: TOTP Secret Generation and Management
**Priority**: HIGH  
**Duration**: 2 hours  
**Dependencies**: BACKEND_001

**Tasks:**
- [ ] Install and configure TOTP library (github.com/pquerna/otp)
- [ ] Implement TOTP secret generation (32-byte random)
- [ ] Create QR code generation with proper TOTP URI format
- [ ] Implement TOTP validation with time window tolerance
- [ ] Add TOTP secret storage encryption
- [ ] Create TOTP backup code generation (10 codes)

**Implementation Details:**
```go
// TOTP URI Format: otpauth://totp/Privycs:user@example.com?secret=BASE32SECRET&issuer=Privycs
func GenerateTOTPQR(userID, email string) (secretKey, qrCodeURL string, error)
func ValidateTOTP(secretKey, code string) bool
func GenerateBackupCodes() []string
```

### TOTP_002: TOTP API Endpoints
**Priority**: HIGH  
**Duration**: 1.5 hours  
**Dependencies**: TOTP_001

**Tasks:**
- [ ] POST /api/v1/user/mfa/totp/setup - Generate QR code
- [ ] POST /api/v1/user/mfa/totp/verify - Verify setup code
- [ ] POST /api/v1/user/mfa/totp/enable - Enable TOTP for user
- [ ] POST /api/v1/user/mfa/totp/disable - Disable TOTP
- [ ] POST /api/v1/auth/mfa/totp - TOTP challenge during login
- [ ] GET /api/v1/user/mfa/backup-codes - Show backup codes
- [ ] POST /api/v1/auth/mfa/backup-code - Use backup code

**API Responses:**
```go
// TOTP Setup Response
{
    "success": true,
    "qr_code_url": "data:image/png;base64,iVBORw0KGgoAAAANSUhEUgAA...",
    "manual_entry_key": "JBSWY3DPEHPK3PXP",
    "backup_codes": ["12345678", "87654321", ...]
}
```

### TOTP_003: TOTP User Interface
**Priority**: HIGH  
**Duration**: 3 hours  
**Dependencies**: TOTP_002

**Tasks:**
- [ ] Create TOTP setup wizard component
- [ ] Implement QR code display with fallback manual entry
- [ ] Create TOTP verification form
- [ ] Add backup codes display and download
- [ ] Implement TOTP settings management
- [ ] Create TOTP login challenge component
- [ ] Add TOTP status indicators in user settings

**UI Components:**
```vue
// Components to create:
TOTPSetupWizard.vue      // Step-by-step TOTP setup
TOTPQRCode.vue           // QR code display with manual key
TOTPVerification.vue     // 6-digit code input
BackupCodes.vue          // Backup codes display/download
TOTPLogin.vue            // Login challenge component
```

---

## PHASE 3: PASSKEY/WEBAUTHN IMPLEMENTATION

### PASSKEY_001: WebAuthn Server Implementation
**Priority**: HIGH  
**Duration**: 3 hours  
**Dependencies**: BACKEND_001

**Tasks:**
- [ ] Install WebAuthn library (github.com/go-webauthn/webauthn)
- [ ] Configure WebAuthn server with proper origins
- [ ] Implement credential registration flow
- [ ] Implement authentication assertion flow
- [ ] Add support for multiple authenticators per user
- [ ] Implement credential management (rename, delete)
- [ ] Add counter-based replay protection

**WebAuthn Configuration:**
```go
// WebAuthn Config
&webauthn.Config{
    RPDisplayName: "Privycs VPN Management",
    RPID:          "privycs.com",
    RPOrigin:      "https://app.privycs.com",
    RPIcon:        "https://app.privycs.com/icon.png",
}
```

### PASSKEY_002: Passkey API Endpoints
**Priority**: HIGH  
**Duration**: 2 hours  
**Dependencies**: PASSKEY_001

**Tasks:**
- [ ] POST /api/v1/user/passkey/register/begin - Start registration
- [ ] POST /api/v1/user/passkey/register/finish - Complete registration
- [ ] POST /api/v1/auth/passkey/login/begin - Start authentication
- [ ] POST /api/v1/auth/passkey/login/finish - Complete authentication
- [ ] GET /api/v1/user/passkey/list - List user's passkeys
- [ ] DELETE /api/v1/user/passkey/{id} - Remove passkey
- [ ] PUT /api/v1/user/passkey/{id}/rename - Rename passkey

**API Flow Example:**
```go
// Registration Flow
POST /api/v1/user/passkey/register/begin
-> {challenge: "base64...", user: {...}, pubKeyCredParams: [...]}

POST /api/v1/user/passkey/register/finish  
-> {id: "credential-id", rawId: "base64...", response: {...}}
```

### PASSKEY_003: Passkey User Interface
**Priority**: HIGH  
**Duration**: 4 hours  
**Dependencies**: PASSKEY_002

**Tasks:**
- [ ] Create Passkey registration component with WebAuthn API
- [ ] Implement Passkey authentication flow
- [ ] Add device type detection and icons (YubiKey, TouchID, etc.)
- [ ] Create Passkey management interface
- [ ] Implement passwordless login flow
- [ ] Add browser compatibility detection
- [ ] Create fallback UI for unsupported browsers

**Frontend WebAuthn Integration:**
```javascript
// Registration
const credential = await navigator.credentials.create({
    publicKey: credentialCreationOptions
});

// Authentication  
const assertion = await navigator.credentials.get({
    publicKey: credentialRequestOptions
});
```

---

## PHASE 4: SECURITY LEVEL ENFORCEMENT

### SECURITY_001: Multi-Level Authentication Middleware
**Priority**: HIGH  
**Duration**: 2 hours  
**Dependencies**: TOTP_002, PASSKEY_002

**Tasks:**
- [ ] Implement RequireSecurityLevel middleware
- [ ] Create security level validation logic
- [ ] Add automatic security level upgrade prompts
- [ ] Implement session security level tracking
- [ ] Create admin security policy configuration
- [ ] Add security level audit logging

**Security Level Definitions:**
```go
const (
    SecurityLevelBasic    = "basic"     // Password only
    SecurityLevelEnhanced = "enhanced"  // Password + TOTP
    SecurityLevelAdvanced = "advanced"  // Password + Passkey
    SecurityLevelMaximum  = "maximum"   // Passkey only (passwordless)
)
```

### SECURITY_002: API Endpoint Security Classification
**Priority**: HIGH  
**Duration**: 1 hour  
**Dependencies**: SECURITY_001

**Tasks:**
- [ ] Classify all existing API endpoints by required security level
- [ ] Apply appropriate middleware to critical admin endpoints
- [ ] Implement graduated access for sensitive operations
- [ ] Add MFA requirement for password changes
- [ ] Create emergency admin bypass mechanism
- [ ] Document security requirements for each endpoint

**Endpoint Classification:**
```go
// Maximum Security (Passkey Required)
POST /api/v1/admin/factory-reset
POST /api/v1/admin/emergency/disable

// Advanced Security (MFA Required)
POST /api/v1/server/settings/security
POST /api/v1/user/change-password

// Enhanced Security (TOTP/Passkey Recommended)
GET /api/v1/admin/*
POST /api/v1/config/*
```

---

## PHASE 5: USER EXPERIENCE INTEGRATION

### UX_001: Enhanced Authentication Flow
**Priority**: MEDIUM  
**Duration**: 3 hours  
**Dependencies**: TOTP_003, PASSKEY_003

**Tasks:**
- [ ] Create unified login component with multiple auth options
- [ ] Implement "Remember this device" functionality
- [ ] Add progressive enhancement for MFA setup
- [ ] Create security dashboard with MFA status
- [ ] Implement authentication method switching
- [ ] Add security recommendations based on user behavior

**Login Flow Options:**
```vue
<!-- Login methods -->
<LoginOptions>
  <PasswordLogin />
  <PasskeyLogin />
  <QRCodeLogin />  // Future: Mobile app integration
</LoginOptions>
```

### UX_002: Security Management Dashboard
**Priority**: MEDIUM  
**Duration**: 2 hours  
**Dependencies**: UX_001

**Tasks:**
- [ ] Create comprehensive security settings page
- [ ] Add device management for all registered authenticators
- [ ] Implement security audit log viewer
- [ ] Create authentication history timeline
- [ ] Add security score calculation
- [ ] Implement security recommendations system

---

## PHASE 6: TESTING AND VALIDATION

### TEST_001: Comprehensive MFA Testing
**Priority**: HIGH  
**Duration**: 3 hours  
**Dependencies**: All previous phases

**Tasks:**
- [ ] Unit tests for TOTP generation and validation
- [ ] Integration tests for WebAuthn registration/authentication
- [ ] API endpoint security testing
- [ ] Frontend WebAuthn API compatibility testing
- [ ] Cross-browser passkey testing
- [ ] Mobile device compatibility testing
- [ ] Load testing with MFA enabled

### TEST_002: Security Penetration Testing
**Priority**: HIGH  
**Duration**: 2 hours  
**Dependencies**: TEST_001

**Tasks:**
- [ ] TOTP timing attack protection testing
- [ ] Passkey replay attack testing
- [ ] JWT token security validation
- [ ] Session fixation attack testing
- [ ] Man-in-the-middle attack simulation
- [ ] Social engineering attack scenarios

---

## PHASE 7: DEPLOYMENT AND MONITORING

### DEPLOY_001: Production Deployment Strategy
**Priority**: MEDIUM  
**Duration**: 1 hour  
**Dependencies**: TEST_002

**Tasks:**
- [ ] Create feature flags for gradual MFA rollout
- [ ] Implement database migration with zero downtime
- [ ] Create rollback procedures for each component
- [ ] Add MFA metrics and monitoring
- [ ] Create deployment documentation
- [ ] Setup alerts for MFA failures

### MONITOR_001: Security Monitoring and Alerting
**Priority**: MEDIUM  
**Duration**: 1 hour  
**Dependencies**: DEPLOY_001

**Tasks:**
- [ ] MFA setup/usage metrics tracking
- [ ] Failed authentication attempt monitoring
- [ ] Suspicious authentication pattern detection
- [ ] Passkey usage analytics
- [ ] Security level compliance reporting
- [ ] Automated security incident response

---

## IMPLEMENTATION TIMELINE

### Critical Path (Core MFA Functionality)
**Duration**: 8-10 hours  
**Components**: DATABASE_001 → BACKEND_001,002 → TOTP_001,002 → PASSKEY_001,002

### Complete Implementation (All Features)
**Duration**: 20-25 hours  
**Includes**: Full UI/UX, testing, monitoring, deployment

### Minimum Viable Product (MVP)
**Duration**: 6-8 hours  
**Features**: Basic TOTP with QR codes, simple Passkey registration

---

## DEPENDENCIES AND PREREQUISITES

### Go Dependencies
```go
// Required packages
github.com/pquerna/otp         // TOTP implementation
github.com/go-webauthn/webauthn // WebAuthn/FIDO2 support
github.com/skip2/go-qrcode     // QR code generation
github.com/golang-jwt/jwt      // JWT with MFA claims
```

### Frontend Dependencies
```javascript
// WebAuthn API (native browser support)
navigator.credentials.create()
navigator.credentials.get()

// QR Code display (existing HTML5 support)
// No additional dependencies required
```

### Infrastructure Requirements
- HTTPS required for WebAuthn (already available)
- Modern browser support (Chrome 67+, Firefox 60+, Safari 14+)
- Mobile device compatibility (iOS 14+, Android 9+)

---

## RISK ASSESSMENT AND MITIGATION

### High Risks
1. **Browser Compatibility**: Passkey support varies
   - **Mitigation**: Progressive enhancement with fallback to TOTP

2. **User Device Loss**: Loss of authenticator device
   - **Mitigation**: Backup codes and multiple device support

3. **Implementation Complexity**: WebAuthn is complex
   - **Mitigation**: Use proven libraries and extensive testing

### Medium Risks
1. **User Adoption**: Resistance to additional security steps
   - **Mitigation**: Optional setup with clear benefits communication

2. **Performance Impact**: Additional database queries for MFA
   - **Mitigation**: Efficient caching and optimized queries

### Low Risks
1. **Rollback Complexity**: Reverting MFA changes
   - **Mitigation**: Feature flags and graceful degradation

---

## SUCCESS METRICS

### Security Metrics
- [ ] Zero unauthorized access to protected endpoints
- [ ] 95%+ MFA adoption rate within 30 days
- [ ] <5% false positive rate for MFA challenges
- [ ] 100% audit trail coverage for authentication events

### Performance Metrics
- [ ] <200ms additional latency for MFA-protected endpoints
- [ ] <100ms TOTP validation time
- [ ] <500ms Passkey authentication time
- [ ] 99.9% uptime for authentication services

### User Experience Metrics
- [ ] <30 seconds TOTP setup time
- [ ] <10 seconds Passkey registration time
- [ ] <5% user support requests related to MFA
- [ ] 90%+ user satisfaction with authentication flow

---

## COMPLIANCE AND AUDIT REQUIREMENTS

### SOC 2 Type II
- [ ] Multi-factor authentication controls implemented
- [ ] Access control matrix documentation
- [ ] Audit logging for all authentication events
- [ ] Regular security control testing

### ISO 27001
- [ ] Information security risk assessment updated
- [ ] Authentication policy documentation
- [ ] User access management procedures
- [ ] Incident response procedures for authentication failures

### GDPR
- [ ] User consent for biometric data (Passkeys)
- [ ] Data subject rights for authentication data
- [ ] Data retention policies for MFA records
- [ ] Privacy impact assessment for authentication changes

---

This comprehensive implementation plan provides enterprise-grade multi-factor authentication with modern security standards while maintaining backward compatibility and user experience excellence.