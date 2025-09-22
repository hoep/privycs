# Secure QR Code Generation Architecture

## CRITICAL: Private Keys NEVER Leave Backend

### Architecture Overview

```
Frontend                    Backend                     Agent
--------                    -------                     -----
                                                    
[Generate QR]  ------>   /api/v1/peers/{id}/qr    
                         1. Decrypt private key
                         2. Generate config
                         3. Create QR image
[Display QR]   <------   Return QR PNG image
                         (NOT the private key!)

                                                    [Read /etc/wireguard/*.conf]
                                                            |
                         /api/v1/agent/sync  <-------------'
                         1. Receive encrypted keys
                         2. Store in database
```

## 1. Agent: Read and Encrypt WireGuard Configs

```go
// agent/wireguard_sync.go
package agent

func SyncWireGuardConfigs() error {
    configs, err := ReadWireGuardConfigs("/etc/wireguard")
    if err != nil {
        return err
    }
    
    for _, config := range configs {
        // Extract private key from [Interface] section
        privateKey := config.Interface.PrivateKey
        
        // Encrypt using agent's encryption key
        encryptedKey, err := encryption.EncryptWithAgentKey(privateKey)
        if err != nil {
            return err
        }
        
        // Send to backend
        payload := PeerSyncPayload{
            InterfaceName:       config.Name,
            PublicKey:          config.Interface.PublicKey,
            PrivateKeyEncrypted: encryptedKey,
            Address:            config.Interface.Address,
            Peers:              config.Peers,
        }
        
        err = SendToBackend("/api/v1/agent/sync", payload)
        if err != nil {
            return err
        }
    }
    
    return nil
}

func ReadWireGuardConfigs(dir string) ([]WgConfig, error) {
    files, err := ioutil.ReadDir(dir)
    if err != nil {
        return nil, err
    }
    
    var configs []WgConfig
    for _, file := range files {
        if strings.HasSuffix(file.Name(), ".conf") {
            config, err := ParseWireGuardConfig(filepath.Join(dir, file.Name()))
            if err != nil {
                continue // Log error but continue
            }
            configs = append(configs, config)
        }
    }
    
    return configs, nil
}
```

## 2. Backend: QR Code Generation (Server-Side Only!)

```go
// backend/api/qr_handler.go
package api

func GenerateQRCodeHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Authentication & Authorization
    if !isAdmin(r) {
        http.Error(w, "Unauthorized", 401)
        return
    }
    
    peerID := mux.Vars(r)["id"]
    
    // 2. Get peer from database
    peer := db.GetPeer(peerID)
    
    // 3. Decrypt private key ON SERVER ONLY
    masterKey := os.Getenv("PRIVYCS_MASTER_KEY")
    privateKey, err := encryption.Decrypt(peer.PrivateKeyEncrypted, masterKey)
    if err != nil {
        // Log security event
        security.LogDecryptionAttempt(r.RemoteAddr, peerID, false)
        http.Error(w, "Decryption failed", 500)
        return
    }
    
    // Log successful decryption for audit
    security.LogDecryptionAttempt(r.RemoteAddr, peerID, true)
    
    // 4. Generate WireGuard config
    config := generateWireGuardConfig(peer, privateKey)
    
    // 5. Clear private key from memory immediately
    clearString(privateKey)
    
    // 6. Generate QR code as PNG image
    qrPNG, err := qrcode.Encode(config, qrcode.Medium, 256)
    if err != nil {
        http.Error(w, "QR generation failed", 500)
        return
    }
    
    // 7. Return PNG image (NOT the config text!)
    w.Header().Set("Content-Type", "image/png")
    w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
    w.Write(qrPNG)
}

// Config file download endpoint (also server-side only)
func DownloadConfigHandler(w http.ResponseWriter, r *http.Request) {
    // 1. Authentication & Authorization
    if !isAdmin(r) {
        http.Error(w, "Unauthorized", 401)
        return
    }
    
    peerID := mux.Vars(r)["id"]
    
    // 2. Get peer from database
    peer := db.GetPeer(peerID)
    
    // 3. Decrypt private key ON SERVER ONLY
    masterKey := os.Getenv("PRIVYCS_MASTER_KEY")
    privateKey, err := encryption.Decrypt(peer.PrivateKeyEncrypted, masterKey)
    if err != nil {
        security.LogDecryptionAttempt(r.RemoteAddr, peerID, false)
        http.Error(w, "Decryption failed", 500)
        return
    }
    
    // Log successful decryption for audit
    security.LogDecryptionAttempt(r.RemoteAddr, peerID, true)
    
    // 4. Generate WireGuard config
    config := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s
DNS = %s

[Peer]
PublicKey = %s
PresharedKey = %s
Endpoint = %s
AllowedIPs = %s
PersistentKeepalive = %d

# Generated: %s
# User: %s
# Expires: Never (revoke in admin panel if needed)`,
        privateKey,
        peer.Address,
        server.DNS,
        server.PublicKey,
        peer.PresharedKey,
        server.Endpoint,
        peer.AllowedIPs,
        peer.PersistentKeepalive,
        time.Now().Format(time.RFC3339),
        peer.Name,
    )
    
    // 5. Clear private key from memory immediately
    clearString(privateKey)
    
    // 6. Return as downloadable .conf file
    filename := fmt.Sprintf("wg-client-%s.conf", peer.Name)
    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
    w.Header().Set("Cache-Control", "no-store, no-cache, must-revalidate, private")
    w.Header().Set("X-Content-Type-Options", "nosniff")
    
    w.Write([]byte(config))
}
```

## 3. Frontend: Display QR Without Seeing Keys

```typescript
// frontend/src/components/PeerQRCode.vue
<template>
  <div v-if="showQR" class="qr-modal">
    <div class="qr-container">
      <h3>Scan QR Code with WireGuard App</h3>
      
      <!-- QR Code as image from backend -->
      <img :src="qrImageUrl" alt="WireGuard Config QR" />
      
      <!-- Security notice -->
      <p class="security-notice">
        🔒 This QR code contains sensitive credentials. 
        Do not share or screenshot.
      </p>
      
      <!-- Auto-close timer -->
      <p>Auto-closing in {{ countdown }} seconds...</p>
      
      <!-- Alternative download option -->
      <button @click="downloadConfig">
        Download .conf file instead
      </button>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted } from 'vue'

const props = defineProps({
  peerId: Number
})

const qrImageUrl = ref('')
const showQR = ref(false)
const countdown = ref(60)
let timer = null

async function generateQR() {
  try {
    // Backend generates QR and returns PNG image
    const response = await fetch(`/api/v1/peers/${props.peerId}/qr`, {
      headers: {
        'Authorization': `Bearer ${token}`,
      }
    })
    
    if (!response.ok) {
      throw new Error('Failed to generate QR code')
    }
    
    // Create blob URL for the image
    const blob = await response.blob()
    qrImageUrl.value = URL.createObjectURL(blob)
    showQR.value = true
    
    // Auto-close after 60 seconds for security
    startCountdown()
    
  } catch (error) {
    console.error('QR generation failed:', error)
  }
}

async function downloadConfig() {
  try {
    // Backend generates complete .conf file with private key
    const response = await fetch(`/api/v1/peers/${props.peerId}/config`, {
      headers: {
        'Authorization': `Bearer ${token}`,
      }
    })
    
    if (!response.ok) {
      throw new Error('Failed to generate config file')
    }
    
    // Get the .conf file as blob
    const blob = await response.blob()
    
    // Extract filename from Content-Disposition header if available
    const contentDisposition = response.headers.get('Content-Disposition')
    let filename = `peer-${props.peerId}.conf`
    if (contentDisposition) {
      const match = contentDisposition.match(/filename="(.+)"/)
      if (match) {
        filename = match[1]
      }
    }
    
    // Create download link
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = filename
    a.click()
    
    // Clean up
    URL.revokeObjectURL(url)
    
    // Log download for user feedback
    console.log(`Config file downloaded: ${filename}`)
    
    // Optional: Show success notification
    showNotification('Config file downloaded successfully', 'success')
    
  } catch (error) {
    console.error('Config download failed:', error)
    showNotification('Failed to download config file', 'error')
  }
}

function startCountdown() {
  timer = setInterval(() => {
    countdown.value--
    if (countdown.value <= 0) {
      closeModal()
    }
  }, 1000)
}

function closeModal() {
  showQR.value = false
  URL.revokeObjectURL(qrImageUrl.value)
  if (timer) {
    clearInterval(timer)
  }
}

onUnmounted(() => {
  closeModal()
})
</script>
```

## 4. Security Features

### Rate Limiting
```go
// Max 5 QR generations per peer per hour
rateLimiter.Limit("qr:" + peerID, 5, time.Hour)
```

### Audit Logging
```sql
CREATE TABLE security_audit_log (
  id SERIAL PRIMARY KEY,
  timestamp TIMESTAMPTZ DEFAULT NOW(),
  user_id INTEGER,
  action VARCHAR(100),
  resource_type VARCHAR(50),
  resource_id INTEGER,
  ip_address INET,
  user_agent TEXT,
  success BOOLEAN,
  details JSONB
);

-- Log every QR/config generation
INSERT INTO security_audit_log 
(user_id, action, resource_type, resource_id, ip_address, success)
VALUES 
(?, 'generate_qr_code', 'peer', ?, ?, true);
```

### Session Security
```go
// Require recent authentication for sensitive operations
func RequireRecentAuth(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        session := GetSession(r)
        
        // Require auth within last 15 minutes for QR generation
        if time.Since(session.LastAuth) > 15*time.Minute {
            http.Error(w, "Please re-authenticate", 401)
            return
        }
        
        next(w, r)
    }
}
```

## 5. Agent Config Sync Implementation

```go
// Agent reads configs every 5 minutes
func (a *Agent) StartConfigSync() {
    ticker := time.NewTicker(5 * time.Minute)
    
    for range ticker.C {
        configs := ReadWireGuardConfigs("/etc/wireguard")
        
        for _, config := range configs {
            // Only sync if changed
            hash := HashConfig(config)
            if a.configHashes[config.Name] != hash {
                a.SyncConfig(config)
                a.configHashes[config.Name] = hash
            }
        }
    }
}
```

## Summary

✅ **DO:**
- Generate QR codes server-side only
- Return PNG images, not config text
- Decrypt keys only in backend memory
- Clear keys from memory immediately
- Log all key operations
- Use time-limited QR display

❌ **DON'T:**
- Send private keys to frontend
- Store master key in frontend
- Generate QR codes in browser
- Cache sensitive data
- Allow unlimited QR generation

This architecture ensures private keys NEVER reach the browser while still providing a smooth UX for QR code configuration!