# User Self-Service: Give Your Team VPN Access Without Giving Them the Admin Dashboard

Your VPN platform has 200 users. Three of them are network admins. The other 197 just want to connect, download their config, and get on with their day.

So why does every VPN management tool give everyone the same interface? Either you hand out admin credentials (and hope nobody clicks the wrong button), or you become the bottleneck -- fielding "can you resend my config?" requests every time someone gets a new laptop.

Privycs solves this with a proper role system and a self-service portal that gives users exactly what they need and nothing they do not.

---

## Three Roles, Three Experiences

### Admin

Full access to everything. The dashboard, site management, interface configuration, security policies, user management, monitoring, data retention. This is the network operations view. Nothing changes from what you already know.

### User

A dedicated self-service portal. No sidebar. No admin navigation. Just a clean top bar with three sections: Dashboard, My Devices, and Security. Users see their own data and nothing else. They cannot see other users, other sites, or any infrastructure details.

### API

A single page showing the Bearer token. No web interface at all. This role exists for machine-to-machine integrations -- monitoring systems that poll metrics, automation scripts that manage peers, or home automation platforms that need API access without a human behind the browser.

---

## What Users Can Do in the Portal

### See Their Devices

The portal shows every VPN peer assigned to the logged-in user. WireGuard peers, IPSec connections -- listed with their connection status, interface name, assigned IP, and the site they belong to.

This is read-only visibility. Users cannot create new peers or modify interface settings. But they can see whether their devices are connected, when the last handshake happened, and which network they are on.

### Download Their Config

This was the number one support request before the portal existed: "I need my WireGuard config for my new laptop."

Now users click the download button next to their device and get a complete `.conf` file. The server decrypts the stored private key, assembles the config with the correct DNS, endpoint, AllowedIPs, and PresharedKey, and delivers it as a file download.

No admin involvement. No copying text from a chat message. No emailing private keys.

### Change Their Password

A straightforward password change form. Current password required, minimum 8 characters for the new one, confirmation field. The hash is updated server-side with the same Argon2id algorithm used for all Privycs accounts.

### Manage Their Sessions

Users can see every active session: IP address, browser/device, last activity timestamp. And they can revoke any session with one click. If someone logged in from a shared computer and forgot to log out, they can kill that session remotely.

### Remove a Device

If a user loses a device or retires a laptop, they can remove the VPN peer themselves. The peer is deleted from the database and the WireGuard interface. No need to file a ticket with the network team.

---

## How the Routing Works

The role enforcement happens at two levels.

### Frontend: Navigation Guards

The Vue Router checks the user's role on every navigation. Admin users go to `/dashboard`. User-role accounts are redirected to `/portal`. API-role accounts land on `/api-access`. Try to navigate to an admin route as a user? The guard redirects you back to the portal before the page even starts loading.

There is no hidden admin interface waiting to be discovered. The routes physically do not render for non-admin roles.

### Backend: Middleware Enforcement

Every API endpoint is wrapped in role-checking middleware:

- `RequireAdmin` -- full dashboard endpoints (sites, interfaces, monitoring, user management)
- `RequireUserOrAdmin` -- self-service endpoints (own profile, own devices, own sessions)
- `RequireAnyRole` -- authentication endpoints (login, token refresh)

A user-role account calling `/api/v1/admin/agent/...` gets a 403 Forbidden. The middleware checks the JWT claims before the handler function even runs.

### Session Timeouts

Each role has a different session lifetime:

- Admin: 12 hours (long enough for a workday of network management)
- User: 8 hours (enough to download a config and check device status)
- API: 30 days (machine-to-machine tokens should not expire during a weekend)

---

## The Admin Perspective

### Creating User Accounts

Admins create accounts from the Users page. Pick a role (admin, user, or api), set an email and password, done. The role dropdown shows three options with clear descriptions.

### Assigning Devices

When creating a WireGuard peer, admins can assign it to a specific user. That user then sees the peer in their portal. Multiple peers can be assigned to the same user -- one for the laptop, one for the phone, one for the tablet.

### Changing Roles

Need to promote a user to admin? Or downgrade an admin to user-only access? Change the role directly from the user list. The change takes effect on their next login.

### Auditing

Every login, password change, and session revocation is logged with timestamp, IP address, and user agent. Admins can see who logged in, from where, and when. The audit trail does not depend on the user's cooperation -- it is recorded server-side.

---

## Why Not Just Use LDAP or SAML?

You can. Privycs supports OAuth providers for SSO integration. But LDAP/SAML give you authentication (who is this person?), not authorization (what can this person see?).

The self-service portal provides authorization. Even if you authenticate through Azure AD, the Privycs role system determines whether that authenticated user sees the admin dashboard or the self-service portal.

They are complementary, not competing.

---

## Practical Example

A 50-person company deploys Privycs:

- The IT team (3 people) gets admin accounts. They configure sites, manage interfaces, set up overlay routing, monitor security alerts.
- All employees get user accounts. They log in, see their assigned devices, download configs for new machines, change their passwords when prompted.
- The monitoring system (Zabbix) gets an API account. It polls `/metrics` for Prometheus data and `/api/v1/agents/status` for site health. No browser session needed.

The IT team handles infrastructure. Users handle their own devices. Machines handle their own integrations. Nobody is waiting on anyone else.

---

## The Bottom Line

Self-service is not a feature. It is the absence of friction.

Every "can you resend my config?" message is a failure of the system, not the user. Every "I need my password reset" ticket is a workflow that should not require a human admin.

Privycs gives users what they need, protects what they should not touch, and gets out of the way for everything else.
