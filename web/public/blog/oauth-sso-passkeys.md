# Passwordless VPN Access: OAuth SSO and Passkeys for Enterprise Authentication

Your VPN platform is only as secure as its weakest authentication method. If your team still logs in with username and password -- even with TOTP -- you are leaving the door open to phishing, credential stuffing, and password reuse attacks.

Privycs supports five OAuth providers and WebAuthn passkeys as a second factor. This means your team can authenticate against their existing identity provider and confirm with a hardware key or biometric -- no passwords to phish, no TOTP codes to intercept.

---

## The Problem With Passwords

Passwords fail in predictable ways:

- **Reuse**: Your admin uses the same password for the VPN dashboard and their personal email. One breach compromises both.
- **Phishing**: A convincing login page collects credentials. TOTP codes can be relayed in real time by sophisticated attackers.
- **Rotation fatigue**: Forced password changes lead to `Summer2026!` → `Autumn2026!` patterns that satisfy policy but not security.
- **Onboarding friction**: Every new employee needs a unique credential created, distributed securely, and remembered correctly.

SSO eliminates most of these problems by delegating authentication to an identity provider that already manages your users. Passkeys eliminate the rest by replacing the shared secret entirely.

---

## OAuth Providers in Privycs

Privycs integrates with five OAuth providers out of the box:

| Provider | Use Case | Protocol |
|----------|----------|----------|
| **Google Workspace** | Organizations using Google for email and collaboration | OAuth 2.0 / OIDC |
| **Microsoft Azure AD** | Enterprise environments with Microsoft 365 | OAuth 2.0 / OIDC |
| **GitHub** | Development teams managing infrastructure access | OAuth 2.0 |
| **GitLab** | Self-hosted GitLab instances as identity source | OAuth 2.0 |
| **Generic OIDC** | Any OpenID Connect compliant provider (Keycloak, Okta, Auth0) | OIDC |

### Setting Up an OAuth Provider

1. Navigate to **Settings** > **Authentication** > **OAuth Providers**
2. Click **Add Provider** and select your identity platform
3. Enter the **Client ID** and **Client Secret** from your provider's developer console
4. Configure the **Redirect URI** (Privycs provides this automatically)
5. Set **User Mapping Rules** to control which OAuth users get access

### User Mapping

When a user authenticates via OAuth for the first time, Privycs needs to decide what to do with them:

- **Auto-create**: New users are automatically created with a default role. Useful for small teams where everyone should have access.
- **Pre-provisioned only**: Only users who already exist in Privycs (matched by email) can log in via OAuth. The OAuth provider handles authentication, but Privycs controls authorization.
- **Group mapping**: OAuth groups or claims map to Privycs roles. Members of `vpn-admins` in Azure AD become administrators in Privycs. Members of `vpn-users` become standard users.

### What Happens During Login

```
User clicks "Sign in with Google"
    → Redirect to Google OAuth consent screen
    → User authenticates with Google (password + 2FA if configured)
    → Google returns authorization code to Privycs
    → Privycs exchanges code for user profile (email, name, groups)
    → Privycs matches email to existing user or creates new account
    → JWT session token issued
    → User is logged in
```

The user never enters a Privycs password. Their Google password, Microsoft password, or GitHub credentials are verified by the provider. Privycs only receives a token confirming the identity.

---

## WebAuthn Passkeys: Beyond TOTP

TOTP (Time-based One-Time Password) is better than no second factor, but it has real weaknesses:

- **Phishable**: Attackers can proxy TOTP codes in real time through a fake login page
- **Device-dependent**: Lose your authenticator app and you lose access
- **UX friction**: Switching between apps, typing six digits, racing the 30-second timer

WebAuthn passkeys solve all three problems:

### How Passkeys Work

A passkey is a cryptographic key pair stored on a hardware device (YubiKey, Touch ID, Windows Hello, Android biometric). The private key never leaves the device. Authentication happens through a challenge-response protocol:

```
Privycs sends challenge → Device signs challenge with private key
    → Privycs verifies signature with stored public key
    → Authentication complete
```

There is no shared secret. There is nothing to phish. Even if an attacker creates a perfect replica of the Privycs login page, the passkey will not authenticate because the origin domain does not match.

### Setting Up Passkeys

1. Log into Privycs with your existing credentials
2. Navigate to **User Settings** > **Security** > **Passkeys**
3. Click **Register Passkey**
4. Your browser prompts for the authenticator (Touch ID, YubiKey, Windows Hello)
5. Confirm the registration
6. The passkey is now registered as a second factor

Users can register multiple passkeys (recommended: one primary, one backup). If all passkeys are lost, administrators can reset the requirement and allow re-enrollment.

### Passkeys as MFA

Privycs supports passkeys as a second factor alongside the primary authentication method:

- **Password + Passkey**: Traditional password with phishing-resistant second factor
- **OAuth + Passkey**: SSO login confirmed with a hardware key -- the strongest combination
- **Passkey only**: For environments where passwordless is the policy (requires admin configuration)

---

## Combining OAuth and Passkeys

The most secure configuration combines both:

1. **Primary authentication**: OAuth via your identity provider (Google, Azure AD)
2. **Second factor**: WebAuthn passkey (YubiKey, Touch ID)

This gives you:

- **Centralized identity management** through your existing directory
- **Phishing-resistant authentication** through hardware-bound keys
- **Zero password management** for the VPN platform
- **Automatic deprovisioning** when a user is removed from the OAuth provider

### Enforcement Policies

Administrators can enforce MFA requirements per role:

- **Admins**: Must use passkey (TOTP not accepted)
- **Users**: Must use any second factor (passkey or TOTP)
- **API accounts**: Exempt from MFA (use long-lived API keys with IP restrictions)

---

## LDAP vs OAuth: When to Use Which

Privycs supports both LDAP/AD sync and OAuth SSO. They serve different purposes:

| Feature | LDAP Sync | OAuth SSO |
|---------|-----------|-----------|
| **User source** | Active Directory / LDAP | Cloud identity provider |
| **Authentication** | LDAP bind (password verified against directory) | OAuth token (password verified by provider) |
| **MFA** | Handled by Privycs (TOTP/Passkey) | Can be handled by provider + Privycs |
| **Offline access** | Works if LDAP server is reachable | Requires internet for initial auth |
| **Best for** | On-premises environments | Cloud-first organizations |

You can use both simultaneously. LDAP syncs user accounts from your directory. OAuth provides the authentication mechanism. Passkeys add the second factor.

---

## Migration Path

Moving from password-based authentication to SSO + passkeys does not have to happen overnight:

1. **Week 1**: Configure OAuth provider, enable alongside password login
2. **Week 2**: Encourage users to register passkeys, provide YubiKeys to admins
3. **Week 3**: Require MFA for admin accounts (passkey preferred, TOTP accepted)
4. **Week 4**: Require MFA for all accounts
5. **Month 2**: Disable password login for users who have OAuth configured
6. **Month 3**: Audit remaining password-only accounts, assist with migration

At each step, the old method still works. Nobody gets locked out. The security posture improves incrementally.

---

## What This Means in Practice

A new employee joins your team:

1. IT creates their Google Workspace account (they already do this)
2. Employee opens `https://app.privycs.com` and clicks **Sign in with Google**
3. They authenticate with their Google account
4. Privycs auto-creates their user account based on Google group membership
5. They register a passkey on their laptop (Touch ID prompt, 10 seconds)
6. They download their VPN configuration and connect

No VPN password was created. No TOTP secret was shared. No credential was transmitted that could be phished. The entire onboarding took less time than reading this paragraph.

When the employee leaves, IT disables their Google account. The next time Privycs checks the OAuth token, it fails. Access is revoked automatically. No separate VPN deprovisioning step required.

That is what passwordless VPN access looks like.
