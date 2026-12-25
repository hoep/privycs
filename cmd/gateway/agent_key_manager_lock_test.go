package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// A rotation swaps the key while requests encrypt; run with -race.
func TestAgentKeyManager_SetKeyDuringEncrypt(t *testing.T) {
	km := &AgentKeyManager{masterKey: bytes.Repeat([]byte{1}, 32)}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				if _, err := km.EncryptKey("value"); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	for j := 0; j < 50; j++ {
		km.setKey(bytes.Repeat([]byte{byte(j)}, 32))
	}
	wg.Wait()
}

func TestAgentKeyManager_EncryptAfterSetKeyUsesNewKey(t *testing.T) {
	km := &AgentKeyManager{masterKey: bytes.Repeat([]byte{1}, 32)}
	newKey := bytes.Repeat([]byte{2}, 32)
	km.setKey(newKey)
	enc, err := km.EncryptKey("value")
	if err != nil {
		t.Fatal(err)
	}
	other := &AgentKeyManager{masterKey: newKey}
	if got, err := other.decryptKey(enc); err != nil || got != "value" {
		t.Fatalf("not sealed with the new key: %q %v", got, err)
	}
}

func TestAgentKeyManager_FingerprintRevealsNoKeyBytes(t *testing.T) {
	km := &AgentKeyManager{masterKey: bytes.Repeat([]byte{0xab}, 32)}
	fp := km.keyFingerprint()
	if len(fp) != 16 {
		t.Fatalf("fingerprint length %d", len(fp))
	}
	if bytes.Contains([]byte(fp), []byte("abab")) {
		t.Error("fingerprint contains key bytes")
	}
	km2 := &AgentKeyManager{masterKey: bytes.Repeat([]byte{0xac}, 32)}
	if km2.keyFingerprint() == fp {
		t.Error("different keys, same fingerprint")
	}
}

func TestSaveMasterKey_RefusesInstalledPathUnderTest(t *testing.T) {
	orig := agentSecretsFile
	agentSecretsFile = "/etc/privycs/secrets.env"
	t.Cleanup(func() { agentSecretsFile = orig })
	t.Setenv("PRIVYCS_MASTER_KEY", "")
	if err := saveMasterKeyToSecretsEnv("k"); err == nil {
		t.Fatal("must refuse to write the installed secrets.env under go test")
	}
	if os.Getenv("PRIVYCS_MASTER_KEY") != "" {
		t.Error("environment changed although nothing was written")
	}
}

func TestSaveMasterKey_SetsEnvAndSourceLabel(t *testing.T) {
	orig := agentSecretsFile
	agentSecretsFile = filepath.Join(t.TempDir(), "secrets.env")
	t.Cleanup(func() { agentSecretsFile = orig })
	t.Setenv("PRIVYCS_MASTER_KEY", "")
	if got := getKeySource(); !strings.HasPrefix(got, "derived from") {
		t.Errorf("without a stored key the source must say derived, got %q", got)
	}
	// Stored for the backup, but still a key that every local user can derive.
	derived, _ := derivedMasterKey()
	if err := storeDerivedMasterKey(derived); err == nil {
		t.Error("a missing secrets.env must be reported")
	}
	if err := os.WriteFile(agentSecretsFile, []byte("PRIVYCS_JWT_SECRET=x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := storeDerivedMasterKey(derived); err != nil {
		t.Fatal(err)
	}
	if got := getKeySource(); !strings.HasPrefix(got, "derived from") {
		t.Errorf("source of the stored derived key = %q", got)
	}
	if err := saveMasterKeyToSecretsEnv(strings.Repeat("a", 64)); err != nil {
		t.Fatal(err)
	}
	if os.Getenv("PRIVYCS_MASTER_KEY") == "" {
		t.Error("process environment not updated")
	}
	if got := getKeySource(); got != "secrets.env (persistent)" {
		t.Errorf("source after save = %q", got)
	}
	if err := storeDerivedMasterKey(derived); err == nil {
		t.Error("a stored key must never be replaced by the derived one")
	}
	if content, _ := os.ReadFile(agentSecretsFile); !strings.Contains(string(content), strings.Repeat("a", 64)) {
		t.Error("the stored key is gone")
	}
}
