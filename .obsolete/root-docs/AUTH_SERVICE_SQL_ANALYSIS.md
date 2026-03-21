# Auth Service SQL Query Analysis

## Complete Login Flow SQL Queries

### 1. GetUserByEmail (auth_database.go:15-20)
```sql
SELECT id, email, password_hash, role, first_name, last_name, avatar, is_active,
       mfa_enabled, totp_enabled, passkey_enabled, last_login_at, failed_attempts,
       locked_until, password_changed_at, created_at, updated_at
FROM users
WHERE email = $1
```
**Columns (17 total):**
- id, email, password_hash, role, first_name, last_name, avatar, is_active
- mfa_enabled, totp_enabled, passkey_enabled, last_login_at, failed_attempts
- locked_until, password_changed_at, created_at, updated_at

### 2. LogAuthEvent (auth_database.go:398-400)
```sql
INSERT INTO auth_audit_log (user_id, email, action, ip_address, user_agent, success, error_message)
VALUES ($1, $2, $3, $4, $5, $6, $7)
```
**Parameters (7 total):**
- $1: user_id (string, can be empty on failed login before user found)
- $2: email (string)
- $3: action (string: "login", "failed_login", "logout", "password_change", "token_refresh")
- $4: ip_address (string)
- $5: user_agent (string)
- $6: success (bool)
- $7: error_message (string, empty if success=true)

**Called multiple times in Login flow:**
- On user not found: LogAuthEvent("", email, "failed_login", ip, ua, false, "User not found")
- On account locked: LogAuthEvent(userID, email, "failed_login", ip, ua, false, "Account locked")
- On account inactive: LogAuthEvent(userID, email, "failed_login", ip, ua, false, "Account inactive")
- On invalid password: LogAuthEvent(userID, email, "failed_login", ip, ua, false, "Invalid password")
- On successful login: LogAuthEvent(userID, email, "login", ip, ua, true, "Successful login")

### 3. IncrementFailedAttempts (auth_database.go:163-171)
```sql
UPDATE users
SET failed_attempts = failed_attempts + 1,
    locked_until = CASE
        WHEN failed_attempts + 1 >= $1 THEN CURRENT_TIMESTAMP + INTERVAL '%d minutes'
        ELSE locked_until
    END,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $2
```
**Parameters (2 total):**
- $1: MaxFailedAttempts (int from config, default 5)
- $2: userID (string)

**Note:** The query uses fmt.Sprintf to inject lockoutMinutes into the INTERVAL string.

### 4. ResetFailedAttempts (auth_database.go:187-190)
```sql
UPDATE users
SET failed_attempts = 0, locked_until = NULL, updated_at = CURRENT_TIMESTAMP
WHERE id = $1
```
**Parameters (1 total):**
- $1: userID (string)

### 5. GenerateTokens - User Settings Query (auth_service.go:267-271)
```sql
SELECT us.session_timeout, COALESCE(us.session_timeout_is_custom, false)
FROM user_settings us
WHERE us.user_id = $1
```
**Parameters (1 total):**
- $1: userID (string)

**Returns:** session_timeout (int32), is_custom (bool)

**May also execute INSERT if settings don't exist:**
```sql
INSERT INTO user_settings (user_id, session_timeout, session_timeout_is_custom)
VALUES ($1, $2, false)
ON CONFLICT (user_id) DO UPDATE SET
    session_timeout = EXCLUDED.session_timeout,
    session_timeout_is_custom = EXCLUDED.session_timeout_is_custom
WHERE user_settings.session_timeout IS NULL
```
**Parameters (2 total):**
- $1: userID (string)
- $2: defaultTimeout (int32, role-based: user=5, admin=720, super_admin=240)

### 6. CreateSession - User Settings Query (auth_database.go:229-233)
```sql
SELECT us.session_timeout
FROM user_settings us
WHERE us.user_id = $1
```
**Parameters (1 total):**
- $1: userID (string)

**Note:** This is redundant with step 5, but the actual code does query it again.

**May also execute INSERT if settings don't exist:**
```sql
INSERT INTO user_settings (user_id, session_timeout)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE SET session_timeout = EXCLUDED.session_timeout
WHERE user_settings.session_timeout IS NULL
```
**Parameters (2 total):**
- $1: userID (string)
- $2: 30 (hardcoded fallback)

### 7. CreateSession - Insert Session (auth_database.go:221-224)
```sql
INSERT INTO user_sessions (user_id, session_token, refresh_token, ip_address, user_agent,
                          expires_at, refresh_expires_at, created_at, last_activity)
VALUES ($1, $2, $3, $4, $5, $6, $7, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
```
**Parameters (7 total):**
- $1: userID (string)
- $2: sessionToken (string, UUID or token)
- $3: refreshToken (string, secure random token)
- $4: ipAddress (string, cleaned via net.ParseIP)
- $5: userAgent (string)
- $6: expiresAt (time.Time, now + session_timeout)
- $7: refreshExpiresAt (time.Time, now + refresh_token_expiry)

### 8. UpdateLastLogin (auth_database.go:203-208)
```sql
UPDATE users
SET last_login_at = CURRENT_TIMESTAMP,
    login_count = COALESCE(login_count, 0) + 1,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
```
**Parameters (1 total):**
- $1: userID (string)

**Note:** This is a SINGLE query that updates both last_login_at and login_count, NOT two separate queries.

## Complete Test Mock Sequence for Successful Login (No MFA)

### Expected Mock Sequence:
1. GetUserByEmail query with email parameter
2. ResetFailedAttempts exec with userID parameter
3. User settings query (GenerateTokens) with userID parameter
4. Possible user settings insert (if no settings exist)
5. User settings query (CreateSession - redundant) with userID parameter
6. Possible user settings insert (if no settings exist - redundant)
7. CreateSession insert with 7 parameters
8. UpdateLastLogin exec with userID parameter (updates both last_login_at and login_count in ONE query)
9. LogAuthEvent insert with 7 parameters (action="login", success=true, error_message="")

## Test Issues Found:

### TestLogin_Success (line 246):
- GetUserByEmail mock missing 3 columns: avatar, last_login_at, password_changed_at
- UpdateLastLogin mocked as 2 separate queries (lines 287-295), should be 1 query
- LogAuthEvent mock has 5 parameters (line 300), should be 7 parameters

### TestLogin_MFARequired:
- Similar GetUserByEmail column issues
- No UpdateLastLogin mocked (MFA flow doesn't call it until MFA verified)
- No LogAuthEvent mocked (MFA flow doesn't log until MFA verified)

### TestLogin_FailedCases:
- Need to mock LogAuthEvent for every failed case
- Failed password needs IncrementFailedAttempts mock
- Account locked needs LogAuthEvent mock

## Fix Strategy:

1. Update GetUserByEmail mock to include all 17 columns
2. Combine UpdateLastLogin into a single mock expectation
3. Fix LogAuthEvent to expect 7 parameters
4. Add LogAuthEvent mocks for all failure paths
5. Add proper IncrementFailedAttempts mocks for password failures
