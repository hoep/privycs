# WireGuard Peer Key Encryption Strategy

## Problem
Für QR-Code basierte Client-Konfiguration müssen wir den Private Key des Peers speichern können, um vollständige Konfigurationsdateien zu generieren.

## Lösung: Verschlüsselte Speicherung

### 1. Datenbank-Schema (IMPLEMENTED)
```sql
ALTER TABLE wireguard_peers ADD COLUMN private_key_encrypted TEXT;
ALTER TABLE wireguard_peers ADD COLUMN encryption_method VARCHAR(50) DEFAULT 'aes-256-gcm';
```

### 2. Encryption Strategy (AES-256-GCM)

```go
package encryption

import (
    "crypto/aes"
    "crypto/cipher"
    "crypto/rand"
    "encoding/base64"
    "io"
)

// EncryptPrivateKey encrypts a WireGuard private key using AES-256-GCM
func EncryptPrivateKey(privateKey string, masterKey []byte) (string, error) {
    block, err := aes.NewCipher(masterKey)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonce := make([]byte, gcm.NonceSize())
    if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
        return "", err
    }

    ciphertext := gcm.Seal(nonce, nonce, []byte(privateKey), nil)
    return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// DecryptPrivateKey decrypts a WireGuard private key
func DecryptPrivateKey(encryptedKey string, masterKey []byte) (string, error) {
    ciphertext, err := base64.StdEncoding.DecodeString(encryptedKey)
    if err != nil {
        return "", err
    }

    block, err := aes.NewCipher(masterKey)
    if err != nil {
        return "", err
    }

    gcm, err := cipher.NewGCM(block)
    if err != nil {
        return "", err
    }

    nonceSize := gcm.NonceSize()
    if len(ciphertext) < nonceSize {
        return "", errors.New("ciphertext too short")
    }

    nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
    plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
    if err != nil {
        return "", err
    }

    return string(plaintext), nil
}
```

### 3. Master Key Management

**Option 1: Environment Variable (RECOMMENDED)**
```bash
export PRIVYCS_ENCRYPTION_KEY="base64-encoded-32-byte-key"
```

**Option 2: Hardware Security Module (HSM)**
- Use PKCS#11 interface for key storage
- Keys never exist in plaintext in memory

**Option 3: Key Management Service (KMS)**
- AWS KMS, Azure Key Vault, or HashiCorp Vault
- Audit trail for all key operations

### 4. Peer Creation Workflow

```go
// When creating a new peer
func CreatePeerWithEncryption(peerName string) (*Peer, error) {
    // 1. Generate WireGuard keys
    privateKey, publicKey := GenerateWireGuardKeys()
    
    // 2. Encrypt private key before storage
    masterKey := GetMasterKeyFromEnv()
    encryptedPrivateKey, err := EncryptPrivateKey(privateKey, masterKey)
    if err != nil {
        return nil, err
    }
    
    // 3. Store in database
    peer := &Peer{
        PublicKey:           publicKey,
        PrivateKeyEncrypted: encryptedPrivateKey,
        EncryptionMethod:    "aes-256-gcm",
    }
    
    // 4. Save to database
    db.Save(peer)
    
    return peer, nil
}
```

### 5. QR Code Generation

```go
func GenerateQRCode(peerID int) ([]byte, error) {
    // 1. Fetch peer from database
    peer := db.GetPeer(peerID)
    
    // 2. Decrypt private key
    masterKey := GetMasterKeyFromEnv()
    privateKey, err := DecryptPrivateKey(peer.PrivateKeyEncrypted, masterKey)
    if err != nil {
        return nil, err
    }
    
    // 3. Generate config
    config := fmt.Sprintf(`[Interface]
PrivateKey = %s
Address = %s
DNS = %s

[Peer]
PublicKey = %s
PresharedKey = %s
Endpoint = %s
AllowedIPs = %s
PersistentKeepalive = %d`,
        privateKey,
        peer.AllowedIPs,
        server.DNS,
        server.PublicKey,
        peer.PresharedKey,
        server.Endpoint,
        "0.0.0.0/0",
        peer.PersistentKeepalive,
    )
    
    // 4. Generate QR code
    qr, err := qrcode.Encode(config, qrcode.Medium, 256)
    return qr, err
}
```

### 6. Security Considerations

1. **Key Rotation**: Rotate master encryption key quarterly
2. **Audit Logging**: Log all private key decryption operations
3. **Access Control**: Limit who can decrypt keys (admin only)
4. **Memory Protection**: Clear private keys from memory after use
5. **Backup Strategy**: Encrypted backups of the master key

### 7. Migration for Existing Peers

```sql
-- For existing peers without private keys
UPDATE wireguard_peers 
SET private_key_encrypted = NULL,
    encryption_method = 'not-available'
WHERE private_key_encrypted IS NULL;
```

### 8. Frontend Implementation

```typescript
// Generate QR Code button
async function generatePeerQRCode(peerId: number) {
    try {
        const response = await fetch(`/api/v1/peers/${peerId}/qrcode`, {
            headers: {
                'Authorization': `Bearer ${token}`,
                'X-Admin-Action': 'generate-qr-code'
            }
        });
        
        if (!response.ok) {
            throw new Error('Insufficient privileges');
        }
        
        const blob = await response.blob();
        const url = URL.createObjectURL(blob);
        
        // Display QR code
        showQRCodeModal(url);
    } catch (error) {
        console.error('Failed to generate QR code:', error);
    }
}
```

## Implementation Priority

1. **Phase 1**: Add encryption columns to database ✅
2. **Phase 2**: Implement encryption/decryption functions
3. **Phase 3**: Update peer creation to store encrypted keys
4. **Phase 4**: Add QR code generation API endpoint
5. **Phase 5**: Frontend QR code display component

## Compliance Notes

- **GDPR**: Private keys are personal data - must be encrypted
- **PCI DSS**: If handling payment data, use HSM/KMS
- **SOC 2**: Audit trail required for all key operations