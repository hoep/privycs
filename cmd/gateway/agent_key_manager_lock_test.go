package main

import (
	"bytes"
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
