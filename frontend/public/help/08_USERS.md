# User Management

## Users in Privycs

Privycs distinguishes between:
- **Admins**: Full access to everything
- **Operators**: Can manage servers and VPN
- **Viewers**: Read-only access

**Where to find it:** Users (user group icon) in the sidebar

---

## User List

```
┌──────────────────────────────────────────────────────────────┐
│ Users                                          [Add User]    │
├──────────────────────────────────────────────────────────────┤
│ Name              Email                Role     Status       │
├──────────────────────────────────────────────────────────────┤
│ Admin User        admin@example.com    Admin    ● Active    │
│ Max Mustermann    max@example.com      Operator ● Active    │
│ Sarah Schmidt     sarah@example.com    Viewer   ● Active    │
│ Tom Weber         tom@example.com      Operator ○ Disabled  │
└──────────────────────────────────────────────────────────────┘
```

---

## Creating a New User

### Step 1: Add User

1. Users → "Add User" button

### Step 2: User Information

```
┌────────────────────────────────────────┐
│ Create User                            │
├────────────────────────────────────────┤
│ First Name: Max                        │
│ Last Name: Mustermann                  │
│ Email: max@example.com                 │
│ Password: **********                   │
│ Confirm Password: **********           │
│                                        │
│ Role:                                  │
│ ○ Admin (Full Access)                  │
│ ● Operator (Server/VPN Management)     │
│ ○ Viewer (Read Only)                   │
│                                        │
│ [✓] Require password change on login   │
│ [✓] Send welcome email                 │
│                                        │
│ [Cancel]              [Create User]    │
└────────────────────────────────────────┘
```

### Step 3: Permissions (Optional)

**Fine-Grained Permissions:**
- Which servers are visible
- Which actions are allowed
- Which areas are accessible

---

## Roles and Permissions

### Admin

**Can do everything:**
- ✓ Add and delete servers
- ✓ Manage users
- ✓ Change system settings
- ✓ View all logs
- ✓ Security settings

**Number:** Minimal (1-2 people)

### Operator

**Can:**
- ✓ Manage servers
- ✓ Create interfaces
- ✓ Add peers
- ✓ View alerts
- ✗ No user management
- ✗ No system settings

**Number:** Normal team size

### Viewer

**Can only read:**
- ✓ View dashboard
- ✓ See server status
- ✓ Browse alerts
- ✗ Cannot change or create anything

**Number:** Management, stakeholders

---

## Password Reset

### User self-service (Forgot Password)

1. Login page → "Forgot Password"
2. Enter email address
3. Receive email with reset link
4. Set new password

### Admin reset

1. Users → [Select user] → "Reset Password"
2. Generate new temporary password
3. Notify user
4. Enable "Require change on login"

---

## Setting Up OAuth Provider

**Supported:**
- Google
- GitHub
- Microsoft/Azure AD
- GitLab
- Generic OIDC

**Advantages:**
- Single Sign-On (SSO)
- No password management
- Centralized user control

### Configure Google OAuth

1. Settings → OAuth Providers
2. "Add Provider" → Google
3. Enter Client ID (from Google Cloud)
4. Enter Client Secret
5. Redirect URI: `https://privycs.example.com/oauth/callback`
6. "Test Connection"
7. "Save"

**Users can now log in with their Google account.**

---

## Multi-Factor Authentication (MFA)

### TOTP (Recommended)

**Setup:**
1. User Settings → Security → "Enable MFA"
2. Scan QR code with authenticator app (Google Authenticator, Authy, etc.)
3. Enter code for confirmation
4. Save recovery codes

**At each login:**
- Enter email and password
- Enter TOTP code from app

### WebAuthn (Hardware Key)

**Setup:**
1. User Settings → Security → "Add Security Key"
2. Insert USB key (YubiKey, etc.)
3. Follow browser dialog
4. Key registered

**At login:**
- Email and password
- Insert key and press button

---

## Best Practices

### 1. Principle of Least Privilege

**Only Admins:**
- CTO, Head of IT

**Operators:**
- IT team, DevOps

**Viewers:**
- Management, Compliance

### 2. MFA for All Admins

**Mandatory:**
- All admin accounts MUST have MFA enabled
- No exceptions

### 3. Regular Reviews

**Quarterly checks:**
- Which users are still active?
- Which roles are still appropriate?
- Delete former employees

### 4. Audit Logging

**Always enabled:**
- Who changed what?
- When was a server deleted?
- From which IP address?

Settings → System → "Enable Audit Log"

---

**Next step:** 09_SETTINGS.md for system settings

**Version:** 1.0
**Date:** October 2025
