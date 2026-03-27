# Users & Access Control

[Back to Index](README.md) | [Settings](settings.md) | [Device Posture](compliance.md)

---

## User Management

Navigate to **Users** in the sidebar.

### Users Tab

#### Adding a User

1. Click **Add User**
2. Fill in:

| Field | What to enter | Required |
|-------|--------------|----------|
| **Email** | User's email address | Yes |
| **Full Name** | Display name | Yes |
| **Password** | Initial password (can be auto-generated) | Yes |
| **Role** | Admin, User, or Viewer | Yes |
| **Department/Team** | Organizational unit | No |
| **Phone** | Phone number | No |
| **Enable MFA** | Require multi-factor authentication | No |

#### User Roles

| Role | Permissions |
|------|------------|
| **Admin** | Full access to all settings, configuration, and management |
| **User** | Access to assigned VPN resources and own profile |
| **Viewer** | Read-only access to dashboards and monitoring |

#### User Actions

For each user in the list:
- **Edit**: Change name, role, email
- **Reset Password**: Generate a new password
- **Suspend**: Disable the account (user can't log in)
- **Delete**: Permanently remove the account

### User Groups Tab

Groups let you organize users and assign permissions collectively.

#### Creating a Group

1. Click **Create Group**
2. Fill in:
   - **Group Name**: E.g., "Developers", "Operations"
   - **Description**: What this group is for
   - **Members**: Search and select users to add
   - **Permissions**: Assign role-based or granular permissions

Groups are used in:
- Access Control matrix (grant network access to a group)
- Web Access (restrict resources to specific groups)
- VPN peer assignment

### Devices Tab

Track devices associated with user accounts:

| Column | What it shows |
|--------|---------------|
| **Device Name** | Device identifier |
| **Device Type** | Mobile, Desktop, Tablet |
| **User** | Assigned user |
| **Last Seen** | Last activity timestamp |
| **OS/Version** | Operating system |
| **Status** | Online/Offline |

Actions: **Revoke** (remove device access) or **View Details**.

---

## Authentication Methods

### Password

Standard email/password authentication. Passwords should meet complexity requirements.

### OAuth (Social Login)

Configure in **Settings** > **OAuth**:
- **Google**: Sign in with Google account
- **GitHub**: Sign in with GitHub account
- **Microsoft**: Sign in with Microsoft/Azure AD account
- **Custom OIDC**: Any OpenID Connect provider

Users can link multiple OAuth providers to their account.

### WebAuthn / Passkeys

Hardware security key or biometric authentication:
- Users register passkeys from their profile settings
- Passkeys can be used as primary authentication (passwordless)
- Supports FIDO2 compliant keys (YubiKey, platform authenticators)

### TOTP MFA

Time-based One-Time Password as a second factor:
1. User enables TOTP from profile settings
2. Scans QR code with authenticator app (Google Authenticator, Authy, etc.)
3. Enters verification code
4. Backup codes are generated for recovery

When a resource or policy requires MFA, users must provide their TOTP code after password authentication.

---

## Access Control

Navigate to **Access Control** in the sidebar.

### Network Access Tab

The access control matrix shows which users/groups have access to which networks/services.

| Dimension | What it represents |
|-----------|-------------------|
| **Rows** | Users and user groups |
| **Columns** | Networks and services |
| **Green cell** | Access permitted |
| **Red cell** | Access denied |

Click a cell to toggle access permission.

### Firewall Rules Tab

Manage per-site firewall (iptables) rules.

#### Viewing Rules

Select an agent to see its current iptables rules:
- Chain (INPUT, FORWARD, OUTPUT)
- Source and destination
- Protocol and port
- Action (ACCEPT, DROP, REJECT)

#### Managing Rules

- **Add Rule**: Create new iptables rules
- **Delete Rule**: Remove specific rules
- **Refresh**: Reload current rules from the agent

### Access Topology Tab

A visual graph showing the access relationships:
- Users/Groups on the left
- Networks in the center
- Services on the right
- Lines show permitted access paths
- Color coding for security zones

### Device Posture Tab

See [Device Posture & Traffic Flows](compliance.md).

### Traffic Flows Tab

See [Device Posture & Traffic Flows](compliance.md#traffic-flow-logging).

---

## User Settings (Self-Service)

Users can manage their own profile at **User Settings**:

| Setting | What the user can do |
|---------|---------------------|
| **Profile** | Change name, email, avatar |
| **Password** | Change their password |
| **MFA** | Enable/disable TOTP, manage backup codes |
| **Passkeys** | Register/remove WebAuthn keys |
| **OAuth** | Link/unlink OAuth providers |
| **Sessions** | View and revoke active sessions |

---

## LDAP / Active Directory Sync

Navigate to **Users > AD/LDAP**.

### Overview

The AD/LDAP tab lets you connect Privycs to a Microsoft Active Directory or any LDAP-compliant directory server. Once configured, user accounts are imported automatically on a schedule. LDAP-sourced users authenticate directly against the directory -- no local password is stored.

### Setup Steps

1. Open **Users > AD/LDAP**
2. Enable LDAP Sync
3. Enter your directory server URL (e.g. `ldaps://dc.example.com:636`)
4. Enter the bind DN and password for a read-only service account
5. Configure the search base DN and filter for your environment
6. Optionally enable group filtering to restrict which users are imported
7. Set role mapping: choose a default role and an admin group DN
8. Click **Test Connection** to verify connectivity
9. Click **Save Settings** to persist the configuration
10. Click **Sync Now** to perform the first import

### Synced Users

The bottom section of the AD/LDAP tab shows a table of all users imported from the directory. Columns include name, email, assigned role, the LDAP distinguished name, account status, and last sync timestamp.

### Authentication

LDAP users authenticate via LDAP bind at login. Privycs connects to the directory server and verifies the submitted password directly. If the LDAP server is unreachable, the gateway falls back to bcrypt password verification (if a local hash exists), then to OAuth. This fallback chain ensures a temporary directory outage does not completely lock out users.

**LDAP as additional auth**: If a user already exists in Privycs (via local registration or OAuth) and the LDAP sync finds a matching email in the directory, LDAP is added as an additional authentication method. The existing account and its other auth methods are preserved.

### Role Override

When you manually change a synced user's role in the UI (e.g., promoting them to `admin`), the system sets `role_override = true`. Future LDAP syncs will not overwrite that user's role. This is useful for granting admin access to specific individuals without adding them to the LDAP admin group.

### Auto-Sync

When auto-sync is enabled, the gateway runs the import on a configurable schedule (1, 3, 6, 12, or 24 hours). New directory entries are created as users; removed entries are deactivated. The sync status panel shows the last run time and result.
