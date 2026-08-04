package main

import (
	"encoding/json"
	"fmt"
)

// DNS provider credentials at rest.
//
// ssl_configurations.dns_credentials holds, for Cloudflare, an API token with
// Zone:Read + DNS:Edit on every zone -- DNS control of the whole account. It was
// the only credential of that weight kept in clear text while 45 other columns
// in this schema follow the *_encrypted convention.
//
// The reason was structural rather than an oversight: the convention is
// per-scalar-column, this value is a JSON object, and two queries read INTO the
// JSON from SQL (a COALESCE(...->>'apiToken') projection and a
// length(...->>'apiToken') >= 30 filter). Both only work on plaintext, so the
// clear text was load-bearing. Those queries are gone; selection now happens
// here, after decryption.
//
// These are package-level functions rather than Gateway methods because
// SSLAPIHandler needs them too and holds no Gateway. They use
// fieldEncryptionManager, the master-key manager wired once at startup by
// InitFieldEncryption -- the same accessor EncryptedString uses.

// dnsCredentialValues is the decoded credential map. Keys vary per provider
// (Cloudflare: apiToken/accountId, Route53: accessKeyId/secretAccessKey,
// DigitalOcean: token), so it stays a plain map rather than a typed struct.
type dnsCredentialValues map[string]string

// encodeDNSCredentials seals the credential JSON for dns_credentials_encrypted.
// raw is the JSON exactly as the API received it.
//
// Unlike EncryptedString this does NOT pass the value through when encryption
// is uninitialised. Silently degrading to plaintext is what this change exists
// to prevent, and a credential that is written unencrypted cannot be un-written.
func encodeDNSCredentials(raw json.RawMessage) (string, error) {
	if len(raw) == 0 {
		return "", nil
	}
	// Normalise through a map so a malformed body is rejected here rather than
	// stored and discovered at certificate-issuance time.
	var probe map[string]interface{}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return "", fmt.Errorf("dns credentials are not a JSON object: %w", err)
	}
	if fieldEncryptionManager == nil {
		return "", fmt.Errorf("field encryption not initialised; refusing to store DNS credentials in clear text")
	}
	envelope, err := fieldEncryptionManager.EncryptKey(string(raw))
	if err != nil {
		return "", fmt.Errorf("encrypt dns credentials: %w", err)
	}
	return envelope, nil
}

// decodeDNSCredentials resolves a stored value into its credential map.
//
// stored is whatever the row yielded: the ciphertext from
// dns_credentials_encrypted when present, otherwise the legacy plaintext JSON
// from dns_credentials. Both are accepted, in that order.
//
// The plaintext fallback is deliberate and not laziness: between applying the
// migration and running the backfill, every row is still plaintext. A reader
// that failed closed there would take certificate issuance down for exactly as
// long as that window lasts.
func decodeDNSCredentials(stored string) (dnsCredentialValues, error) {
	if stored == "" {
		return dnsCredentialValues{}, nil
	}

	if fieldEncryptionManager != nil {
		if plain, err := fieldEncryptionManager.decryptKey(stored); err == nil {
			var v dnsCredentialValues
			if uerr := json.Unmarshal([]byte(plain), &v); uerr != nil {
				return nil, fmt.Errorf("decrypted dns credentials are not a JSON object: %w", uerr)
			}
			return v, nil
		}
	}

	// Legacy plaintext JSON. Also the path taken when the master key changed --
	// the parse then fails and the caller gets a clear error rather than an
	// empty token and a confusing certbot failure much later.
	var v dnsCredentialValues
	if err := json.Unmarshal([]byte(stored), &v); err != nil {
		return nil, fmt.Errorf("dns credentials could not be decrypted and are not plaintext JSON: %w", err)
	}
	return v, nil
}

// dnsAPIToken returns the provider API token from a stored value, or "" if it
// cannot be resolved. For callers that only need the token and treat every
// failure the same way.
func dnsAPIToken(stored string) string {
	v, err := decodeDNSCredentials(stored)
	if err != nil {
		return ""
	}
	return v["apiToken"]
}
