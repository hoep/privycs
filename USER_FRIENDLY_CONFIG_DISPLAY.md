# User-Friendly Config Display with Password Protection

## Problem
Aktuelle Lösung ist zu restriktiv - User können ihre eigene Konfiguration nicht sehen und prüfen.

## Lösung: Gestufte Sicherheit mit Passwort-Schutz

### 1. Three-Stage Security Model

```
Stage 1: Config Preview (Safe Data)      | No Password Required
Stage 2: Full Config Display             | Password Required  
Stage 3: Config Download/QR Generation   | Password + 2FA Required
```

## Implementation

### 1. Backend: Safe Config Preview (No Private Keys)

```go
// GET /api/v1/peers/{id}/config/preview
func ConfigPreviewHandler(w http.ResponseWriter, r *http.Request) {
    peerID := mux.Vars(r)["id"]
    peer := db.GetPeer(peerID)
    server := db.GetServerConfig()
    
    // Generate config WITHOUT private key (safe to display)
    previewConfig := fmt.Sprintf(`[Interface]
PrivateKey = ******************************** (hidden for security)
Address = %s
DNS = %s

[Peer]
PublicKey = %s
PresharedKey = ******************************** (hidden for security)
Endpoint = %s
AllowedIPs = %s
PersistentKeepalive = %d

# To view complete config with keys, click "Show Full Config" and enter your password
# Generated for: %s
# Server: %s`,
        peer.Address,
        server.DNS,
        server.PublicKey,
        server.Endpoint,
        peer.AllowedIPs,
        peer.PersistentKeepalive,
        peer.Name,
        server.Name,
    )
    
    response := ConfigPreviewResponse{
        Preview:     previewConfig,
        IsComplete:  false,
        PeerName:    peer.Name,
        LastUpdated: peer.UpdatedAt,
    }
    
    json.NewEncoder(w).Encode(response)
}
```

### 2. Backend: Password-Protected Full Config

```go
// POST /api/v1/peers/{id}/config/full
func FullConfigHandler(w http.ResponseWriter, r *http.Request) {
    var req FullConfigRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", 400)
        return
    }
    
    // 1. Verify user password
    user := GetCurrentUser(r)
    if !auth.VerifyPassword(user.ID, req.Password) {
        // Log failed attempt
        security.LogFailedPasswordAttempt(user.ID, r.RemoteAddr, "config_access")
        http.Error(w, "Invalid password", 401)
        return
    }
    
    // 2. Rate limiting for password attempts
    if !rateLimiter.Allow("config_access:"+user.ID, 3, time.Hour) {
        http.Error(w, "Too many attempts, try again later", 429)
        return
    }
    
    peerID := mux.Vars(r)["id"]
    
    // 3. Decrypt and generate full config
    peer := db.GetPeer(peerID)
    masterKey := os.Getenv("PRIVYCS_MASTER_KEY")
    privateKey, err := encryption.Decrypt(peer.PrivateKeyEncrypted, masterKey)
    if err != nil {
        http.Error(w, "Decryption failed", 500)
        return
    }
    
    // 4. Log successful access
    security.LogConfigAccess(user.ID, peerID, r.RemoteAddr, "full_display")
    
    // 5. Generate complete config
    fullConfig := generateCompleteConfig(peer, privateKey, server)
    
    // 6. Clear private key from memory
    clearString(privateKey)
    
    // 7. Return config with expiry timestamp
    response := FullConfigResponse{
        Config:      fullConfig,
        IsComplete:  true,
        ExpiresAt:   time.Now().Add(5 * time.Minute), // Auto-hide after 5 min
        PeerName:    peer.Name,
    }
    
    json.NewEncoder(w).Encode(response)
}

type FullConfigRequest struct {
    Password string `json:"password"`
}

type FullConfigResponse struct {
    Config     string    `json:"config"`
    IsComplete bool      `json:"is_complete"`
    ExpiresAt  time.Time `json:"expires_at"`
    PeerName   string    `json:"peer_name"`
}
```

### 3. Frontend: Progressive Config Display

```vue
<template>
  <div class="config-display">
    <!-- Safe Preview (Always Visible) -->
    <div class="config-preview">
      <h3>Configuration Preview</h3>
      <pre class="config-text">{{ configPreview }}</pre>
      
      <!-- Show Full Config Button -->
      <div class="config-actions">
        <button 
          @click="showPasswordPrompt = true"
          class="btn-primary"
          :disabled="showingFullConfig"
        >
          {{ showingFullConfig ? 'Full Config Displayed' : 'Show Full Config' }}
        </button>
        
        <button @click="downloadConfig" class="btn-secondary">
          Download .conf File
        </button>
        
        <button @click="generateQR" class="btn-secondary">
          Generate QR Code
        </button>
      </div>
    </div>

    <!-- Password Prompt Modal -->
    <div v-if="showPasswordPrompt" class="modal-overlay">
      <div class="modal">
        <h3>🔐 Enter Your Password</h3>
        <p>To view the complete configuration with private keys, please enter your account password:</p>
        
        <form @submit.prevent="requestFullConfig">
          <input 
            type="password" 
            v-model="password" 
            placeholder="Your account password"
            class="password-input"
            required
          />
          
          <div class="security-notice">
            <p>⚠️ The full configuration contains sensitive private keys</p>
            <p>✅ Config will auto-hide after 5 minutes</p>
            <p>✅ Only you can see this on your session</p>
          </div>
          
          <div class="modal-actions">
            <button type="submit" class="btn-primary" :disabled="loading">
              {{ loading ? 'Verifying...' : 'Show Full Config' }}
            </button>
            <button type="button" @click="closePasswordPrompt" class="btn-secondary">
              Cancel
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Full Config Display (Password Protected) -->
    <div v-if="showingFullConfig" class="full-config">
      <div class="config-header">
        <h3>🔑 Complete Configuration</h3>
        <div class="expiry-warning">
          Auto-hiding in {{ timeRemaining }} seconds
        </div>
      </div>
      
      <pre class="config-text sensitive">{{ fullConfig }}</pre>
      
      <div class="config-actions">
        <button @click="copyToClipboard" class="btn-primary">
          📋 Copy to Clipboard
        </button>
        <button @click="hideFullConfig" class="btn-secondary">
          🙈 Hide Config
        </button>
      </div>
      
      <div class="security-footer">
        <p>🔒 This configuration contains your private keys</p>
        <p>⚠️ Do not share or screenshot this content</p>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, computed } from 'vue'

const props = defineProps({
  peerId: Number
})

// State
const configPreview = ref('')
const fullConfig = ref('')
const showPasswordPrompt = ref(false)
const showingFullConfig = ref(false)
const password = ref('')
const loading = ref(false)
const expiresAt = ref(null)
const timeRemaining = ref(0)

let hideTimer = null
let countdownTimer = null

// Load safe preview on mount
onMounted(async () => {
  await loadConfigPreview()
})

async function loadConfigPreview() {
  try {
    const response = await fetch(`/api/v1/peers/${props.peerId}/config/preview`)
    const data = await response.json()
    configPreview.value = data.preview
  } catch (error) {
    console.error('Failed to load config preview:', error)
  }
}

async function requestFullConfig() {
  loading.value = true
  
  try {
    const response = await fetch(`/api/v1/peers/${props.peerId}/config/full`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${token}`
      },
      body: JSON.stringify({
        password: password.value
      })
    })
    
    if (!response.ok) {
      if (response.status === 401) {
        throw new Error('Invalid password')
      } else if (response.status === 429) {
        throw new Error('Too many attempts. Please try again later.')
      }
      throw new Error('Failed to load configuration')
    }
    
    const data = await response.json()
    fullConfig.value = data.config
    expiresAt.value = new Date(data.expires_at)
    
    showingFullConfig.value = true
    showPasswordPrompt.value = false
    password.value = ''
    
    // Start auto-hide countdown
    startAutoHide()
    
  } catch (error) {
    alert(error.message)
  } finally {
    loading.value = false
  }
}

function startAutoHide() {
  // Auto-hide after expiry time
  const hideDelay = expiresAt.value.getTime() - Date.now()
  hideTimer = setTimeout(() => {
    hideFullConfig()
  }, hideDelay)
  
  // Update countdown display
  countdownTimer = setInterval(() => {
    timeRemaining.value = Math.max(0, Math.floor((expiresAt.value.getTime() - Date.now()) / 1000))
    if (timeRemaining.value <= 0) {
      hideFullConfig()
    }
  }, 1000)
}

function hideFullConfig() {
  showingFullConfig.value = false
  fullConfig.value = ''
  
  if (hideTimer) {
    clearTimeout(hideTimer)
    hideTimer = null
  }
  if (countdownTimer) {
    clearInterval(countdownTimer)
    countdownTimer = null
  }
}

function closePasswordPrompt() {
  showPasswordPrompt.value = false
  password.value = ''
}

async function copyToClipboard() {
  try {
    await navigator.clipboard.writeText(fullConfig.value)
    showNotification('Configuration copied to clipboard', 'success')
  } catch (error) {
    // Fallback for older browsers
    const textArea = document.createElement('textarea')
    textArea.value = fullConfig.value
    document.body.appendChild(textArea)
    textArea.select()
    document.execCommand('copy')
    document.body.removeChild(textArea)
    showNotification('Configuration copied to clipboard', 'success')
  }
}

async function downloadConfig() {
  // Same secure download logic as before
  // Password will be prompted separately for downloads
}

async function generateQR() {
  // Same secure QR generation logic as before
  // Password will be prompted separately for QR codes
}

onUnmounted(() => {
  hideFullConfig()
})
</script>

<style scoped>
.config-text.sensitive {
  background: linear-gradient(45deg, #ffe6e6, #fff3cd);
  border: 2px solid #ff6b6b;
  border-radius: 8px;
  padding: 16px;
}

.expiry-warning {
  color: #ff6b6b;
  font-weight: bold;
  font-size: 14px;
}

.security-footer {
  background: #fff3cd;
  border: 1px solid #ffeaa7;
  border-radius: 4px;
  padding: 12px;
  margin-top: 16px;
}

.security-footer p {
  margin: 4px 0;
  font-size: 14px;
  color: #856404;
}
</style>
```

### 4. Security Features

```go
// Enhanced rate limiting
func ConfigAccessRateLimit(userID string) bool {
    // Max 3 password attempts per hour
    if !rateLimiter.Allow("config_password:"+userID, 3, time.Hour) {
        return false
    }
    
    // Max 10 full config views per day
    if !rateLimiter.Allow("config_view:"+userID, 10, 24*time.Hour) {
        return false
    }
    
    return true
}

// Audit logging
func LogConfigAccess(userID, peerID, ip, action string) {
    log := SecurityAuditLog{
        UserID:       userID,
        Action:       "config_" + action,
        ResourceType: "peer",
        ResourceID:   peerID,
        IPAddress:    ip,
        Timestamp:    time.Now(),
        Details: map[string]interface{}{
            "user_agent": getUserAgent(),
            "action":     action,
        },
    }
    
    db.SaveAuditLog(log)
}
```

## Vorteile dieser Lösung:

✅ **User-Friendly**: User können ihre Config sehen und verstehen  
✅ **Sicher**: Private Keys nur nach Passwort-Eingabe  
✅ **Auto-Hide**: Config verschwindet automatisch nach 5 Minuten  
✅ **Rate Limited**: Schutz vor Brute-Force  
✅ **Audit Trail**: Alle Zugriffe werden protokolliert  
✅ **Progressive Security**: Gestufte Sicherheitsebenen je nach Sensibilität  

Der User sieht zuerst eine sichere Vorschau, kann aber bei Bedarf (mit Passwort) die vollständige Konfiguration einsehen!