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
2. Set the user logon name to `svc-privycs`.
3. Set a strong password.
4. Check **Password never expires** and **User cannot change password**. This is a machine account, not a human account.
5. Leave the account enabled.

The resulting DN will look like: `CN=svc-privycs,OU=Service Accounts,DC=corp,DC=example,DC=com`

This account only needs read access to the directory. Do not add it to Domain Admins or any privileged group.

### Step 2: Configure Connection Settings

| Setting | Value |
|---------|-------|
| **Server URL** | `ldaps://dc01.corp.example.com:636` |
| **Bind DN** | `CN=svc-privycs,OU=Service Accounts,DC=corp,DC=example,DC=com` |
| **Bind Password** | The service account password |
| **Use TLS** | Enabled (ldaps:// already implies TLS on port 636) |
| **Skip TLS Verify** | Disabled for production (enable only if using self-signed certs during testing) |

If your domain controller does not have a trusted TLS certificate, you can use `ldap://dc01.corp.example.com:389` with **Use TLS** enabled for StartTLS.

### Step 3: Configure Search Settings

| Setting | Value |
|---------|-------|
| **Base DN** | `DC=corp,DC=example,DC=com` |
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
| **Group DN** | `CN=VPN-Users,OU=Security Groups,DC=corp,DC=example,DC=com` |
| **Admin Group DN** | `CN=VPN-Admins,OU=Security Groups,DC=corp,DC=example,DC=com` |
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
  --position "cn=users,dc=ucs,dc=example,dc=com" \
  --set username=privycs-sync \
  --set lastname=Sync \
  --set firstname=Privycs \
  --set password=YourSecurePassword
```

The resulting DN will be: `uid=privycs-sync,cn=users,dc=ucs,dc=example,dc=com`

Alternatively, you can use the built-in admin account (`cn=admin,dc=ucs,dc=example,dc=com`) for testing, but a dedicated read-only service account is recommended for production.

### Step 2: Configure Connection Settings

| Setting | Value |
|---------|-------|
| **Server URL** | `ldaps://master.ucs.example.com:636` |
| **Bind DN** | `uid=privycs-sync,cn=users,dc=ucs,dc=example,dc=com` |
| **Bind Password** | The service account password |
| **Use TLS** | Enabled |
| **Skip TLS Verify** | Disabled (UCS generates its own CA; import it to your trust store, or enable this for testing) |

Note: UCS uses `uid=` in its DN format, not `CN=` like Active Directory.

### Step 3: Configure Search Settings

| Setting | Value |
|---------|-------|
| **Base DN** | `dc=ucs,dc=example,dc=com` |
| **Search Filter** | `(&(objectClass=posixAccount)(uid=*)(!(shadowExpire=0)))` |
| **Username Attribute** | `uid` |
| **Email Attribute** | `mailPrimaryAddress` |
| **First Name Attribute** | `givenName` |
| **Last Name Attribute** | `sn` |

Key differences from Active Directory:

- **Username attribute**: UCS uses `uid` instead of `sAMAccountName`. The `sAMAccountName` attribute does not exist in standard OpenLDAP.
- **Email attribute**: UCS stores the primary email in `mailPrimaryAddress`. The standard `mail` attribute may also work depending on your UCS configuration. Check your LDAP entries with `univention-ldapsearch uid=someuser mail mailPrimaryAddress` to see which is populated.
- **Search filter**: `(objectClass=posixAccount)` matches UCS user objects. Adding `(uid=*)` ensures only entries with a username are returned. `(!(shadowExpire=0))` excludes locked accounts (UCS uses the POSIX shadow expiry mechanism instead of AD's `userAccountControl`).
- **Object type**: UCS also defines `univentionObjectType=users/user` on user entries. You can use `(&(univentionObjectType=users/user)(uid=*))` as an alternative filter that is more specific to UCS user objects.

### Step 4: Configure Role Mapping

| Setting | Value |
|---------|-------|
| **Enable Group Filter** | Enabled (recommended) |
| **Group DN** | `cn=vpn-users,cn=groups,dc=ucs,dc=example,dc=com` |
| **Admin Group DN** | `cn=vpn-admins,cn=groups,dc=ucs,dc=example,dc=com` |
| **Default Role** | `user` |

Create these groups in UCS:

```
udm groups/group create \
  --position "cn=groups,dc=ucs,dc=example,dc=com" \
  --set name=vpn-users

udm groups/group create \
  --position "cn=groups,dc=ucs,dc=example,dc=com" \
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

---

## Operational Notes

**Encrypted credentials**: The bind password is encrypted at rest using AES-256-GCM. It is never returned in API responses.

**Sync frequency**: For most environments, syncing every 6 hours is sufficient. If you need faster propagation of directory changes, set the interval to 1 hour. Every sync performs a full directory search, so very large directories (50,000+ entries) may benefit from a longer interval or a more restrictive search filter.

**Disabled accounts**: The recommended search filters above exclude disabled accounts. If a user is disabled in the directory, they will not appear in the next sync and their Privycs account will be deactivated.

**Network requirements**: The Privycs gateway must be able to reach the LDAP server on the configured port (389 for LDAP, 636 for LDAPS). If the gateway and directory are in different networks, ensure the firewall rules allow this traffic.

**Fallback behavior**: If the LDAP server is unreachable during a scheduled sync, the sync fails gracefully and retries at the next interval. Existing synced users remain in the database and can continue to log in as long as the directory is reachable at login time.
