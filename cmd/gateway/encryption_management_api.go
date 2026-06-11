package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hoep/privycs/pkg/logger"
)

// HandleGetEncryptionStatus returns current encryption key status (masked)
func (g *Gateway) HandleGetEncryptionStatus(w http.ResponseWriter, r *http.Request) {
	keyHex := hex.EncodeToString(g.agentKeyManager.masterKey)
	masked := ""
	if len(keyHex) > 8 {
		masked = keyHex[:4] + strings.Repeat("*", len(keyHex)-8) + keyHex[len(keyHex)-4:]
	} else {
		masked = strings.Repeat("*", len(keyHex))
	}

	// Count encrypted fields in DB
	db := g.connectionPool.GetDB()
	var pskCount, privKeyCount, agentKeyCount int
	_ = db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM wireguard_peers WHERE preshared_key_encrypted IS NOT NULL AND preshared_key_encrypted <> ''").Scan(&pskCount)
	_ = db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM wireguard_peers WHERE private_key_encrypted IS NOT NULL AND private_key_encrypted <> ''").Scan(&privKeyCount)
	_ = db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM agent_encryption_keys WHERE is_active = true").Scan(&agentKeyCount)

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":        true,
		"key_length":     len(keyHex),
		"key_masked":     masked,
		"key_source":     getKeySource(),
		"encrypted_psks": pskCount,
		"encrypted_keys": privKeyCount,
		"agent_keys":     agentKeyCount,
	})
}

func getKeySource() string {
	if os.Getenv("PRIVYCS_MASTER_KEY") != "" {
		if _, err := os.Stat("/etc/privycs/secrets.env"); err == nil {
			return "secrets.env (persistent)"
		}
		return "environment variable"
	}
	return "auto-generated (volatile - will change on restart!)"
}

// HandleGenerateKey generates a cryptographically secure master key
func (g *Gateway) HandleGenerateKey(w http.ResponseWriter, r *http.Request) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to generate key", nil)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"key":     hex.EncodeToString(b),
		"length":  64,
	})
}

// HandleChangeMasterKey changes the master key and re-encrypts all data
func (g *Gateway) HandleChangeMasterKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NewKey string `json:"new_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondWithError(w, http.StatusBadRequest, "Invalid request", nil)
		return
	}

	if len(req.NewKey) < 32 {
		respondWithError(w, http.StatusBadRequest, "Key must be at least 32 characters", nil)
		return
	}

	oldKey := g.agentKeyManager.masterKey
	newKey := req.NewKey

	logger.Info("[Encryption] Starting master key rotation (old=%d chars, new=%d chars)", len(oldKey), len(newKey))

	db := g.connectionPool.GetDB()
	tx, err := db.Begin()
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to start transaction", nil)
		return
	}

	errors := []string{}
	reencrypted := 0

	// Phase 1: Read all encrypted data into memory
	type encRow struct {
		id        int
		encrypted string
	}

	// Read private keys
	var privKeys []encRow
	privRows, err := db.QueryContext(r.Context(), "SELECT id, private_key_encrypted FROM wireguard_peers WHERE private_key_encrypted IS NOT NULL AND private_key_encrypted <> ''")
	if err == nil {
		for privRows.Next() {
			var r encRow
			_ = privRows.Scan(&r.id, &r.encrypted)
			privKeys = append(privKeys, r)
		}
		_ = privRows.Close()
	}

	// Read PSKs
	var pskKeys []encRow
	pskRows, err := db.QueryContext(r.Context(), "SELECT id, preshared_key_encrypted FROM wireguard_peers WHERE preshared_key_encrypted IS NOT NULL AND preshared_key_encrypted <> ''")
	if err == nil {
		for pskRows.Next() {
			var r encRow
			_ = pskRows.Scan(&r.id, &r.encrypted)
			pskKeys = append(pskKeys, r)
		}
		_ = pskRows.Close()
	}

	// Read agent keys
	var agentKeys []encRow
	agentRows, err := db.QueryContext(r.Context(), "SELECT id, encrypted_key FROM agent_encryption_keys WHERE is_active = true")
	if err == nil {
		for agentRows.Next() {
			var r encRow
			_ = agentRows.Scan(&r.id, &r.encrypted)
			agentKeys = append(agentKeys, r)
		}
		_ = agentRows.Close()
	}

	logger.Info("[Encryption] Read %d private keys, %d PSKs, %d agent keys for re-encryption",
		len(privKeys), len(pskKeys), len(agentKeys))

	// Phase 2: Decrypt with old key, re-encrypt with new key, update in transaction
	ctx := r.Context()
	for _, r := range privKeys {
		plain, decErr := g.agentKeyManager.decryptKey(r.encrypted)
		if decErr != nil {
			errors = append(errors, fmt.Sprintf("peer %d private_key: %v", r.id, decErr))
			continue
		}
		newEnc, encErr := encryptWithKey(newKey, plain)
		if encErr != nil {
			errors = append(errors, fmt.Sprintf("peer %d re-encrypt: %v", r.id, encErr))
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE wireguard_peers SET private_key_encrypted = $1 WHERE id = $2", newEnc, r.id); err != nil {
			errors = append(errors, fmt.Sprintf("peer %d update: %v", r.id, err))
			continue
		}
		reencrypted++
	}

	for _, r := range pskKeys {
		plain, decErr := g.agentKeyManager.decryptKey(r.encrypted)
		if decErr != nil {
			errors = append(errors, fmt.Sprintf("peer %d psk: decrypt failed (needs re-read)", r.id))
			continue
		}
		newEnc, encErr := encryptWithKey(newKey, plain)
		if encErr != nil {
			errors = append(errors, fmt.Sprintf("peer %d psk re-encrypt: %v", r.id, encErr))
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE wireguard_peers SET preshared_key_encrypted = $1 WHERE id = $2", newEnc, r.id); err != nil {
			errors = append(errors, fmt.Sprintf("peer %d psk update: %v", r.id, err))
			continue
		}
		reencrypted++
	}

	for _, r := range agentKeys {
		plain, decErr := g.agentKeyManager.decryptKey(r.encrypted)
		if decErr != nil {
			errors = append(errors, fmt.Sprintf("agent_key %d: %v", r.id, decErr))
			continue
		}
		newEnc, encErr := encryptWithKey(newKey, plain)
		if encErr != nil {
			errors = append(errors, fmt.Sprintf("agent_key %d re-encrypt: %v", r.id, encErr))
			continue
		}
		if _, err := tx.ExecContext(ctx, "UPDATE agent_encryption_keys SET encrypted_key = $1 WHERE id = $2", newEnc, r.id); err != nil {
			errors = append(errors, fmt.Sprintf("agent_key %d update: %v", r.id, err))
			continue
		}
		reencrypted++
	}

	if err := tx.Commit(); err != nil {
		_ = tx.Rollback()
		respondWithError(w, http.StatusInternalServerError, "Transaction failed", err)
		return
	}

	// Update in-memory key (derive SHA-256 hash, same as NewAgentKeyManager)
	newHash := sha256.Sum256([]byte(newKey))
	g.agentKeyManager.masterKey = newHash[:]

	// Save to secrets.env
	if err := saveMasterKeyToSecretsEnv(newKey); err != nil {
		logger.Info("[Encryption] WARNING: Key rotated in memory but failed to save to secrets.env: %v", err)
	}

	logger.Info("[Encryption] Master key rotated: %d fields re-encrypted, %d errors", reencrypted, len(errors))

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"reencrypted": reencrypted,
		"errors":      errors,
		"error_count": len(errors),
	})
}

// HandleReReadKeysFromAgents reads keys from WireGuard on agents and re-encrypts
func (g *Gateway) HandleReReadKeysFromAgents(w http.ResponseWriter, r *http.Request) {
	logger.Info("[Encryption] Starting re-read of all WireGuard keys from agents")

	db := g.connectionPool.GetDB()

	// Get all interfaces grouped by agent (exclude overlay providers -- no live peers)
	rows, err := db.QueryContext(r.Context(), `
		SELECT DISTINCT wi.interface_name, wi.agent_id
		FROM wireguard_interfaces wi
		JOIN wireguard_peers wp ON wp.interface_id = wi.id
		WHERE wp.preshared_key_encrypted IS NOT NULL AND wp.preshared_key_encrypted <> ''
		AND wi.interface_role NOT IN ('overlay_providers', 'overlay')`)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to query interfaces", nil)
		return
	}

	type ifaceInfo struct {
		Name    string
		AgentID string
	}
	var ifaces []ifaceInfo
	for rows.Next() {
		var info ifaceInfo
		_ = rows.Scan(&info.Name, &info.AgentID)
		ifaces = append(ifaces, info)
	}
	_ = rows.Close()

	updated := 0
	errors := []string{}

	for _, iface := range ifaces {
		// Send command to agent to read PSKs
		result, err := g.SendCommandAndWait(iface.AgentID, "read_wireguard_preshared_keys", map[string]interface{}{
			"interface": iface.Name,
		}, 30*time.Second)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s@%s: agent command failed: %v", iface.Name, iface.AgentID, err))
			continue
		}

		// Result is nested under "result" key from CommandResult
		resultData, ok := result["result"].(map[string]interface{})
		if !ok {
			errors = append(errors, fmt.Sprintf("%s@%s: no result data in response", iface.Name, iface.AgentID))
			continue
		}
		pskMap, ok := resultData["preshared_keys"].(map[string]interface{})
		if !ok {
			errors = append(errors, fmt.Sprintf("%s@%s: invalid response format", iface.Name, iface.AgentID))
			continue
		}

		for pubKey, pskVal := range pskMap {
			psk, ok := pskVal.(string)
			if !ok || psk == "" || psk == "(none)" {
				continue
			}

			// Encrypt with current master key
			encrypted, err := g.agentKeyManager.EncryptKey(psk)
			if err != nil {
				errors = append(errors, fmt.Sprintf("encrypt PSK for %s: %v", pubKey, err))
				continue
			}

			// Update DB
			result, err := db.ExecContext(r.Context(), `UPDATE wireguard_peers SET preshared_key_encrypted = $1
				WHERE public_key = $2 AND interface_id IN (
					SELECT id FROM wireguard_interfaces WHERE interface_name = $3 AND agent_id = $4
				)`, encrypted, pubKey, iface.Name, iface.AgentID)
			if err != nil {
				errors = append(errors, fmt.Sprintf("DB update for %s: %v", pubKey, err))
				continue
			}
			rowsAffected, _ := result.RowsAffected()
			updated += int(rowsAffected)
		}
	}

	logger.Info("[Encryption] Re-read complete: %d PSKs updated, %d errors", updated, len(errors))

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"success":     true,
		"updated":     updated,
		"errors":      errors,
		"error_count": len(errors),
	})
}

func saveMasterKeyToSecretsEnv(newKey string) error {
	// #nosec G101 -- filesystem path to the secrets file, not a credential value
	const secretsPath = "/etc/privycs/secrets.env"

	content, err := os.ReadFile(secretsPath)
	if err != nil {
		// Create new file
		content = []byte("# Privycs Secrets - DO NOT COMMIT TO GIT\n")
	}

	lines := strings.Split(string(content), "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(line, "PRIVYCS_MASTER_KEY=") {
			lines[i] = "PRIVYCS_MASTER_KEY=" + newKey
			found = true
			break
		}
	}
	if !found {
		lines = append(lines, "PRIVYCS_MASTER_KEY="+newKey)
	}

	return os.WriteFile(secretsPath, []byte(strings.Join(lines, "\n")), 0600)
}

// encryptWithKey encrypts plaintext using a specific key string (for key rotation)
// Derives the AES key via SHA-256 hash, same as NewAgentKeyManager
func encryptWithKey(keyStr, plaintext string) (string, error) {
	hash := sha256.Sum256([]byte(keyStr))
	km := &AgentKeyManager{masterKey: hash[:]}
	return km.EncryptKey(plaintext)
}
