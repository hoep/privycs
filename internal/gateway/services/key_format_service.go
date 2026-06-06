package services

import "strings"

// Key-material format detection extracted from cmd/gateway. Pure, stdlib-only.

// LooksLikePEM reports whether s, ignoring leading/trailing whitespace, begins
// with the "-----BEGIN" PEM armor marker. It is used by the tolerant key-decrypt
// accessors to pass un-encrypted plaintext PEM through unchanged: a value that
// looks like PEM can never be a valid AES-GCM agent-key / master-key envelope,
// so it must NOT be fed to the decrypter. The check is case-sensitive (only
// uppercase "-----BEGIN") and prefix-anchored after trimming, matching the two
// byte-identical originals it replaces (key_material.go's looksLikePlaintextPEM
// and ipsec_key_crypto.go's ipsecLooksLikePEM).
func LooksLikePEM(s string) bool {
	return strings.HasPrefix(strings.TrimSpace(s), "-----BEGIN")
}
