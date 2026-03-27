# LDAP and Active Directory Sync: Enterprise User Management for Your VPN Platform

Managing VPN access for 20 users is straightforward. Managing it for 200 or 2,000 is not -- unless your VPN platform can pull user accounts from the directory server your organization already runs.

Privycs now includes built-in LDAP synchronization. Connect it to Microsoft Active Directory, Univention Corporate Server, or any LDAP-compliant directory, and user accounts are imported automatically. No CSV exports, no manual account creation, no drift between your directory and your VPN access list.

---

## How the Sync Works

The sync engine runs inside the Privycs gateway. No external middleware, no LDAP proxy, no additional services to deploy.

1. The gateway connects to your directory server using a service account.
2. It performs a subtree search from a configured base DN, applying your search filter.
3. Each matching entry is upserted into the Privycs user database with `ldap_source = true`.
4. If group filtering is enabled, only members of a specific group are imported.
5. Role mapping assigns `admin` to members of a designated admin group and a configurable default role to everyone else.

The sync can run on demand or on a schedule (every 1, 3, 6, 12, or 24 hours). Status tracking shows the last sync time, result, and any errors directly in the UI.

### Authentication

LDAP-sourced users do not have a local password. When they log in, Privycs performs an LDAP bind against the directory with the submitted credentials. If the bind succeeds, a JWT is issued. If the directory is unreachable, only LDAP users are affected -- local and OAuth users continue to work normally.

---

## Example 1: Microsoft Active Directory

Active Directory is the most common enterprise directory. Here is how to connect Privycs to it.

### Step 1: Create a Service Account

In Active Directory Users and Computers:

1. Right-click your Service Accounts OU (or any appropriate OU) and select **New > User**.
2. Set the user logon name to `svc-vpnsync`.
3. Set a strong password.
4. Check **Password never expires** and **User cannot change password**. This is a machine account, not a human account.
5. Leave the account enabled.

The resulting DN will look like: `CN=svc-vpnsync,OU=Service Accounts,DC=corp,DC=contoso,DC=com`

This account only needs read access to the directory. Do not add it to Domain Admins or any privileged group.

### Step 2: Configure Connection Settings

| Setting | Value |
|---------|-------|
| **Server URL** | `ldaps://dc01.corp.contoso.com:636` |
| **Bind DN** | `CN=svc-vpnsync,OU=Service Accounts,DC=corp,DC=contoso,DC=com` |
| **Bind Password** | The service account password |
| **Use TLS** | Enabled (ldaps:// already implies TLS on port 636) |
| **Skip TLS Verify** | Disabled for production (enable only if using self-signed certs during testing) |

If your domain controller does not have a trusted TLS certificate, you can use `ldap://dc01.corp.contoso.com:389` with **Use TLS** enabled for StartTLS.

### Step 3: Configure Search Settings

| Setting | Value |
|---------|-------|
| **Base DN** | `DC=corp,DC=contoso,DC=com` |
| **Search Filter** | `(&(objectClass=user)(objectCategory=person)(!(userAccountControl:1.2.840.113556.1.4.803:=2)))` |
| **Username Attribute** | `sAMAccountName` |
| **Email Attribute** | `mail` |
| **First Name Attribute** | `givenName` |
| **Last Name Attribute** | `sn` |

The search filter deserves explanation. In Active Directory:

- `(objectClass=user)` matches user objects.
- `(objectCategory=person)` excludes computer accounts (which are also `objectClass=user` in AD).
- `(!(userAccountControl:1.2.840.113556.1.4.803:=2))` excludes disabled accounts. The `1.2.840.113556.1.4.803` OID is the AD bitwise AND matching rule. Bit 2 of `userAccountControl` is the `ACCOUNTDISABLE` flag. This filter says "the ACCOUNTDISABLE bit must NOT be set."

If you want a simpler filter that includes disabled accounts (and lets Privycs track their status), use `(&(objectClass=user)(objectCategory=person))` instead.

### Step 4: Configure Role Mapping

| Setting | Value |
|---------|-------|
| **Enable Group Filter** | Enabled (recommended) |
| **Group DN** | `CN=VPN-Users,OU=Security Groups,DC=corp,DC=contoso,DC=com` |
| **Admin Group DN** | `CN=VPN-Admins,OU=Security Groups,DC=corp,DC=contoso,DC=com` |
| **Default Role** | `user` |

Create these groups in AD if they do not exist. Add users who should have VPN access to `VPN-Users`, and users who should administer the VPN platform to `VPN-Admins`.

Group membership is resolved via the `memberOf` attribute on each user entry. Active Directory populates this attribute automatically when users are added to groups.

### Step 5: Test and Sync

1. Click **Test Connection**. You should see "Connection successful".
2. Click **Save Settings**.
3. Click **Sync Now**.
4. The synced users table at the bottom of the page will populate with imported accounts.

---

## Example 2: Univention Corporate Server (UCS)

Univention Corporate Server is a Linux-based enterprise server platform popular in German-speaking countries. It uses OpenLDAP as its directory backend, not Active Directory, so the configuration differs in several important ways.

### Step 1: Create a Service Account

On the UCS management console (or via `udm` CLI):

```
udm users/user create \
  --position "cn=users,dc=ucs,dc=example,dc=org" \
  --set username=privycs-sync \
  --set lastname=Sync \
  --set firstname=Privycs \
  --set password=YourSecurePassword
```

The resulting DN will be: `uid=privycs-sync,cn=users,dc=ucs,dc=example,dc=org`

Alternatively, you can use the built-in admin account for testing (e.g. `Administrator@ucs.example.org`), but a dedicated read-only service account is recommended for production.

### Step 2: Configure Connection Settings

UCS exposes two LDAP interfaces:

- **Port 389** -- Samba/AD compatibility layer. Use this when your UCS domain runs in Samba/AD mode. Requires **StartTLS** for encryption.
- **Port 7389** -- Native OpenLDAP backend. Use this for direct OpenLDAP access.

For most UCS deployments with Samba/AD enabled, port 389 with StartTLS is the correct choice:

| Setting | Value |
|---------|-------|
| **Server URL** | `ldap://ucs-master.example.org:389` |
| **Bind DN** | `Administrator@ucs.example.org` |
| **Bind Password** | The service account password |
| **Use TLS** | Enabled (StartTLS required on port 389) |
| **Skip TLS Verify** | Enabled if UCS uses a self-signed certificate; disabled if you have imported the UCS CA into your trust store |

For native OpenLDAP access, use `ldap://ucs-master.example.org:7389` with the `uid=` bind DN format instead.

Note: UCS uses `uid=` in its native DN format, not `CN=` like Active Directory. When using the Samba/AD compatibility layer on port 389, you can use the `user@domain` format for the bind DN.

### Step 3: Configure Search Settings

When using the Samba/AD compatibility layer (port 389), use AD-style filters:

| Setting | Value |
|---------|-------|
| **Base DN** | `DC=ucs,DC=example,DC=org` |
| **Search Filter** | `(&(objectClass=user)(objectCategory=person)(mail=*))` |
| **Username Attribute** | `uid` |
| **Email Attribute** | `mailPrimaryAddress` |
| **First Name Attribute** | `givenName` |
| **Last Name Attribute** | `sn` |

Key differences from Active Directory:

- **Username attribute**: UCS uses `uid` instead of `sAMAccountName` on the native OpenLDAP backend. On the Samba/AD layer (port 389), `sAMAccountName` is available.
- **Email attribute**: UCS stores the primary email in `mailPrimaryAddress` on the native backend. On the Samba/AD layer, the standard `mail` attribute works. Check your LDAP entries with `univention-ldapsearch uid=someuser mail mailPrimaryAddress` to see which is populated.
- **Search filter**: On the Samba/AD layer, use `(&(objectClass=user)(objectCategory=person)(mail=*))`. On the native OpenLDAP backend (port 7389), use `(&(objectClass=posixAccount)(uid=*)(!(shadowExpire=0)))` to match user objects and exclude locked accounts.
- **Object type**: UCS also defines `univentionObjectType=users/user` on user entries. You can use `(&(univentionObjectType=users/user)(uid=*))` as an alternative filter that is more specific to UCS user objects.

### Step 4: Configure Role Mapping

| Setting | Value |
|---------|-------|
| **Enable Group Filter** | Enabled (recommended) |
| **Group DN** | `cn=vpn-users,cn=groups,dc=ucs,dc=example,dc=org` |
| **Admin Group DN** | `cn=vpn-admins,cn=groups,dc=ucs,dc=example,dc=org` |
| **Default Role** | `user` |

Create these groups in UCS:

```
udm groups/group create \
  --position "cn=groups,dc=ucs,dc=example,dc=org" \
  --set name=vpn-users

udm groups/group create \
  --position "cn=groups,dc=ucs,dc=example,dc=org" \
  --set name=vpn-admins
```

UCS populates the `memberOf` attribute on user entries when they are added to groups, similar to Active Directory.

### Step 5: Test and Sync

The workflow is the same as with Active Directory: test the connection, save settings, and run a sync.

---

## Role Mapping in Detail

Role mapping determines which Privycs role each imported user receives.

- Every synced user gets the **default role** (typically `user`).
- If an **admin group DN** is configured, any user whose `memberOf` attribute includes that DN is assigned the `admin` role instead.
- Role assignments are re-evaluated on every sync. If a user is removed from the admin group in the directory, their Privycs role will be downgraded to the default on the next sync.
- Local users and OAuth users are never affected by LDAP sync. If a local user exists with the same email as a directory entry, the directory entry is skipped.

### Role Override

Sometimes you need to promote a synced user to admin without adding them to the LDAP admin group -- for example, a contractor who needs temporary admin access.

When an administrator manually changes a synced user's role through the Privycs UI, the system sets a `role_override` flag on that user record. Subsequent LDAP syncs will skip the role for that user, preserving the manual assignment. This prevents the sync from demoting a hand-picked admin back to `user` on the next cycle.

To re-enable LDAP-driven role assignment, change the user's role again through the UI or clear the override.

---

## LDAP as Additional Auth for Existing Users

When the LDAP sync finds a directory entry whose email matches an existing Privycs user (created via local registration or OAuth), it does not replace or convert that account. Instead, LDAP is added as an additional authentication method.

This means:
- An OAuth user who also exists in Active Directory can log in via either Google/GitHub/Microsoft or via LDAP bind.
- A locally-registered user who appears in the directory can use either their local password or their directory password.
- The user's existing role, MFA settings, and other profile data are preserved.

---

## Login Fallback Chain

The gateway uses a multi-step authentication chain for users with `ldap_source = true`:

1. **LDAP bind** -- The gateway connects to the configured directory server and attempts a bind with the user's DN and submitted password. If the bind succeeds, a JWT is issued.
2. **bcrypt fallback** -- If the LDAP server is unreachable (network issue, maintenance window), the gateway checks whether the user has a local password hash. If so, it verifies against the bcrypt hash. This ensures a temporary directory outage does not lock out users.
3. **OAuth check** -- If the user also has linked OAuth providers, those remain available as an independent login path.

For purely LDAP-sourced users who have never set a local password, only step 1 applies. The fallback is most useful for users who were originally local or OAuth accounts and later had LDAP added as an additional auth method.

---

## Operational Notes

**Encrypted credentials**: The bind password is encrypted at rest using AES-256-GCM. It is never returned in API responses.

**Sync frequency**: For most environments, syncing every 6 hours is sufficient. If you need faster propagation of directory changes, set the interval to 1 hour. Every sync performs a full directory search, so very large directories (50,000+ entries) may benefit from a longer interval or a more restrictive search filter.

**Disabled accounts**: The recommended search filters above exclude disabled accounts. If a user is disabled in the directory, they will not appear in the next sync and their Privycs account will be deactivated.

**Network requirements**: The Privycs gateway must be able to reach the LDAP server on the configured port (389 for LDAP, 636 for LDAPS). If the gateway and directory are in different networks, ensure the firewall rules allow this traffic.

**Fallback behavior**: If the LDAP server is unreachable during a scheduled sync, the sync fails gracefully and retries at the next interval. Existing synced users remain in the database and can continue to log in as long as the directory is reachable at login time.
