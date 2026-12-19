package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"

	"github.com/hoep/privycs/internal/gateway/repository"
)

// dnsSecretKeys are the DNS provider credential fields that grant access to
// the DNS zone (a Cloudflare token can rewrite privycs.com's records). They
// are write-only: the settings API used to return them decrypted so the form
// could prefill its field, which handed the token to every browser session.
var dnsSecretKeys = []string{"apiToken", "token", "secretAccessKey", "accessKeyId"}

// redactDNSCredentials returns creds for an API response: each secret field
// is replaced by "<key>Set": true and "<key>Hint" with its last four
// characters; other fields (accountId) are kept.
func redactDNSCredentials(creds dnsCredentialValues) map[string]interface{} {
	out := make(map[string]interface{}, len(creds))
	for k, v := range creds {
		out[k] = v
	}
	for _, k := range dnsSecretKeys {
		v, ok := creds[k]
		if !ok {
			continue
		}
		delete(out, k)
		if v != "" {
			out[k+"Set"] = true
			out[k+"Hint"] = secretHint(v)
		}
	}
	return out
}

// secretHint is the last four characters of a secret, enough to recognise
// which token is stored; empty for secrets too short to hint at safely.
func secretHint(v string) string {
	if len(v) < 12 {
		return ""
	}
	return "..." + v[len(v)-4:]
}

// storedDNSCredentials returns the decoded credentials saved for domain, or
// empty values when the domain has no configuration.
func storedDNSCredentials(ctx context.Context, db *sql.DB, domain string) (dnsCredentialValues, error) {
	var email, provider, stored string
	err := repository.NewSSLConfigSQL(db).GetSSLDNSConfigByDomainRow(ctx, domain).Scan(&email, &provider, &stored)
	if errors.Is(err, sql.ErrNoRows) {
		return dnsCredentialValues{}, nil
	}
	if err != nil {
		return nil, err
	}
	return decodeDNSCredentials(stored)
}

// keepStoredSecrets fills every empty secret field of creds from stored, so
// the form can leave a write-only field blank to keep the saved value.
func keepStoredSecrets(creds, stored dnsCredentialValues) {
	for _, k := range dnsSecretKeys {
		if creds[k] == "" && stored[k] != "" {
			creds[k] = stored[k]
		}
	}
}

// fillStoredSecretsJSON applies keepStoredSecrets to a JSON credentials
// object (the test endpoint receives them as raw JSON).
func fillStoredSecretsJSON(raw json.RawMessage, stored dnsCredentialValues) (json.RawMessage, error) {
	creds := dnsCredentialValues{}
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &creds); err != nil {
			return nil, err
		}
	}
	keepStoredSecrets(creds, stored)
	return json.Marshal(creds)
}
