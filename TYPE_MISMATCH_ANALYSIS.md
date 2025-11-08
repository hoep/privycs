# TYPE MISMATCH ANALYSIS - Peer Creation API

## PROBLEM ZUSAMMENFASSUNG

**Error:** `HTTP 400: invalid request body: json: cannot unmarshal number into Go struct field AddPeerRequest.user_id of type string`

## VOLLSTÄNDIGE TYPE CHAIN ANALYSE

### 1. DATABASE SCHEMA

```sql
-- users table
id                     | character varying(255)  -- VARCHAR = STRING TYPE
-- Beispiele: "923ced11-a920-44f7-93bd-28188608d205" (UUID strings)

-- wireguard_peers table
user_id                | text                     -- TEXT = STRING TYPE
-- Foreign Key: REFERENCES users(id) ON DELETE SET NULL
```

**Database Expectation:** user_id MUSS ein STRING (UUID) sein

---

### 2. BACKEND API (Go)

**File:** `/home/privycs/projects/privycs/cmd/gateway/interfaces_peers_api.go`

#### Current Implementation (Build #432 - BUGGY):

```go
// Line 48 - FIXED in code but NOT COMPILED
type AddPeerRequest struct {
    UserID               *string  `json:"user_id"`  // Expects STRING
}

// Line 235-241 - NULL Handling
var userIDValue interface{}
if req.UserID != nil && *req.UserID != "" {
    userIDValue = *req.UserID  // Expects STRING, inserts STRING to database
} else {
    userIDValue = nil
}
```

**Backend Expectation:** user_id should be STRING (UUID format)

#### Additional Bug (Still Present):

```go
// Line 127 - WRONG: passes createdByUserID that doesn't exist
peerID, err := g.insertPeerToDB(ctx, interfaceID, &req, allowedIPs,
    privateKeyEncrypted, presharedKeyEncrypted)

// Line 213 - Function signature STILL HAS created_by parameter
func (g *Gateway) insertPeerToDB(ctx context.Context, interfaceID int,
    req *AddPeerRequest, allowedIPs []string, privateKeyEncrypted,
    presharedKeyEncrypted string) (int, error) {
```

**Error in Gateway Log:**
```
2025/11/08 01:04:13 [ERROR] Database insert failed: pq: column "created_by" of relation "wireguard_peers" does not exist
```

This means Build #433 changes were NOT compiled/deployed!

---

### 3. FRONTEND (Vue/TypeScript)

**File:** `/home/privycs/projects/privycs/frontend/src/views/PeersView.vue`

#### Type Definitions:

```typescript
// Line 1085 - Peer interface
interface Peer {
    user_id?: string        // Type: STRING
    interface_id: number    // Type: NUMBER
}

// Line 1631 - Users array
const users = ref<Array<{id: string, email: string, full_name: string}>>([])
// users.id is STRING (UUID: "923ced11-a920-44f7-93bd-28188608d205")

// Line 1147 - Form data initialization
const formData = reactive({
    user_id: '',           // Type: STRING (empty string initial value)
    interface_id: ''       // Type: STRING (for form compatibility)
})
```

#### User Assignment:

```typescript
// Line 628 - User selection sets STRING value
@click="formData.user_id = user.id"
// user.id is STRING UUID from API

// Line 616 - Clear user sets empty STRING
@click="formData.user_id = ''"
```

#### THE BUG - savePeer Function:

```typescript
// Line 1519-1589 - savePeer function
const savePeer = async () => {
    // ...

    // Line 1561 - THE BUG!!!
    const peerData = {
        // ... other fields
        user_id: formData.value.user_id ? parseInt(formData.value.user_id) : null,
        // ^^^^ CONVERTS STRING UUID TO NUMBER!!!
        // parseInt("923ced11-a920-44f7-93bd-28188608d205") = NaN → 0
        // But typeof(0) === "number" so JSON sends it as NUMBER
    }

    // Line 1567-1571 - API call
    const interfaceId = parseInt(formData.value.interface_id)  // Correct: ID is number
    await apiRequest(`/api/interfaces/${interfaceId}/peers`, {
        method: 'POST',
        body: JSON.stringify(peerData)  // Sends user_id as NUMBER (0 or NaN)
    })
}
```

**Frontend Behavior:**
1. User selects "admin@example.org" → `formData.user_id = "923ced11..."`
2. `parseInt("923ced11...")` returns `NaN`
3. JavaScript `NaN` often gets serialized as `0` or `null` in some environments
4. But when sent via JSON, it might be sent as `0` (number type)
5. Backend receives `user_id: 0` as NUMBER type
6. Go JSON unmarshaling fails: "cannot unmarshal number into...type string"

---

## ROOT CAUSES

### PRIMARY ROOT CAUSE:
**Frontend Line 1561:** `parseInt(formData.value.user_id)` - WRONG!
- Attempts to parse UUID string as integer
- Returns NaN for UUID strings
- Sends as number type to backend
- Backend expects string type

### SECONDARY ROOT CAUSE (Why it ever worked before):
- Someone probably thought interface_id pattern should apply to user_id
- But user_id is UUID string, not database integer ID
- This was a copy-paste error from interface_id handling

---

## DATA TYPE FLOW COMPARISON

### CORRECT: interface_id
```
Database: integer PRIMARY KEY
Frontend FormData: string (for v-model compatibility)
Frontend API Call: parseInt(formData.interface_id) → number
Backend: int
✅ WORKS: String → Number conversion is correct
```

### BROKEN: user_id
```
Database: VARCHAR(255) UUID string
Frontend FormData: string (UUID)
Frontend API Call: parseInt(formData.user_id) → NaN → 0 (number)  ❌ WRONG!
Backend: *string (expects UUID string)
❌ FAILS: String UUID → parseInt → number type mismatch
```

### CORRECT PATTERN: user_id SHOULD BE
```
Database: VARCHAR(255) UUID string
Frontend FormData: string (UUID)
Frontend API Call: formData.user_id || null → string or null  ✅ CORRECT
Backend: *string (expects UUID string)
✅ SHOULD WORK: String → String (no conversion needed)
```

---

## FIXES REQUIRED

### FIX 1: Frontend - Remove parseInt for user_id

**File:** `/home/privycs/projects/privycs/frontend/src/views/PeersView.vue`
**Line:** 1561

```typescript
// BEFORE (WRONG):
user_id: formData.value.user_id ? parseInt(formData.value.user_id) : null,

// AFTER (CORRECT):
user_id: formData.value.user_id || null,
```

**Rationale:**
- user_id is UUID string, not integer
- No conversion needed - send as-is
- Empty string '' becomes null (falsy value)

---

### FIX 2: Backend - Remove created_by (ALREADY IN CODE BUT NOT DEPLOYED)

**File:** `/home/privycs/projects/privycs/cmd/gateway/interfaces_peers_api.go`

#### Fix 2a: Line 127 - Remove createdByUserID parameter
```go
// BEFORE:
peerID, err := g.insertPeerToDB(ctx, interfaceID, &req, allowedIPs,
    privateKeyEncrypted, presharedKeyEncrypted, createdByUserID)

// AFTER:
peerID, err := g.insertPeerToDB(ctx, interfaceID, &req, allowedIPs,
    privateKeyEncrypted, presharedKeyEncrypted)
```

#### Fix 2b: Line 213 - Remove created_by from function signature
```go
// BEFORE:
func (g *Gateway) insertPeerToDB(ctx context.Context, interfaceID int,
    req *AddPeerRequest, allowedIPs []string,
    privateKeyEncrypted, presharedKeyEncrypted string,
    createdBy int) (int, error) {

// AFTER:
func (g *Gateway) insertPeerToDB(ctx context.Context, interfaceID int,
    req *AddPeerRequest, allowedIPs []string,
    privateKeyEncrypted, presharedKeyEncrypted string) (int, error) {
```

#### Fix 2c: Verify UserID type is *string (Line 48)
```go
type AddPeerRequest struct {
    // ...
    UserID *string `json:"user_id"`  // Must be *string, NOT *int
}
```

#### Fix 2d: Verify NULL handling (Lines 235-241)
```go
var userIDValue interface{}
if req.UserID != nil && *req.UserID != "" {
    userIDValue = *req.UserID
} else {
    userIDValue = nil
}
```

---

## VERIFICATION CHECKLIST

### Before Deployment:
- [ ] Frontend: user_id sent as string (no parseInt)
- [ ] Backend: UserID field is *string type
- [ ] Backend: created_by removed from function calls
- [ ] Backend: Gateway compiled with all fixes
- [ ] Gateway restarted with new build

### After Deployment:
- [ ] Create peer with user assignment
- [ ] Verify HTTP 200 response (not 400)
- [ ] Check database: peer exists with correct user_id (UUID string)
- [ ] Check WireGuard config: peer written to .conf file
- [ ] Frontend: peer shows assigned user (not ORPHANED)
- [ ] No errors in gateway.log

---

## EXPECTED API REQUEST/RESPONSE

### Request (Frontend → Backend):
```json
POST /api/interfaces/85/peers
Content-Type: application/json
Authorization: Bearer <token>

{
  "peer_name": "Laptop Acme",
  "peer_type": "other",
  "public_key": "AumujXJpq2f7...",
  "wg_interface_ip": "10.100.110.5/32",
  "wg_interface_ipv6": "fd42:42:42::5/128",
  "tunnel_type": "full",
  "peer_networks": "10.100.110.5/32,fd42:42:42::5/128",
  "server_networks": null,
  "endpoint": null,
  "persistent_keepalive": 0,
  "preshared_key": null,
  "user_id": "1189c835-2f2d-4830-9552-2c85cb3e92c8",  // STRING UUID ✅
  "private_key": null,
  "allowed_ips": ["10.100.110.5/32", "fd42:42:42::5/128"]
}
```

### Response (Backend → Frontend):
```json
HTTP 200 OK
Content-Type: application/json

{
  "id": 123,
  "peer_name": "Laptop Acme",
  "interface_id": 85,
  "public_key": "AumujXJpq2f7...",
  "user_id": "1189c835-2f2d-4830-9552-2c85cb3e92c8",
  "wg_interface_ip": "10.100.110.5/32",
  "is_connected": false,
  "in_config_file": true,
  "created_at": "2025-11-08T01:04:13Z"
}
```

---

## DEPLOYMENT PLAN

1. **Fix Frontend** - Edit PeersView.vue Line 1561
2. **Verify Backend** - Ensure interfaces_peers_api.go has all fixes
3. **Build Gateway** - `make gateway` (should be Build #434)
4. **Deploy Frontend** - `./deploy-frontend.sh`
5. **Restart Services** - `./privycs-stop.sh && ./privycs-start.sh`
6. **Test** - Create peer "Alice Laptop Acme" with user "admin@example.org"
7. **Verify** - Check database, config file, frontend display

---

## LESSONS LEARNED

1. **Never blindly copy patterns** - interface_id (number) ≠ user_id (string UUID)
2. **Type consistency matters** - Database STRING → Backend STRING → Frontend STRING
3. **parseInt is not universal** - Only use for actual integer conversions
4. **Test data types** - UUID strings cannot be parsed as integers
5. **Verify builds** - Code changes don't count until compiled and deployed
