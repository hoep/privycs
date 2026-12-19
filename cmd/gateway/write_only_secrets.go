package main

import "strings"

// Write-only secrets
//
// A secret the gateway stores for its own use (DNS provider token, SMTP
// password, API keys, the JWT signing secret, ...) is never sent back to
// the browser. A response reports "<field>_set" and "<field>_hint" (the last
// four characters) instead, and a save with an empty value keeps the stored
// secret. Several settings pages used to return such secrets in clear text
// so their forms could prefill them; an XSS or a stolen admin session then
// exposed every one of them.

// secretHint is the last four characters of a secret, enough to recognise
// which one is stored; empty for secrets too short to hint at safely.
func secretHint(v string) string {
	if len(v) < 12 {
		return ""
	}
	return "..." + v[len(v)-4:]
}

// keepStoredSecret returns entered unless it is empty, in which case the
// stored secret is kept: the form never received it, so it sends the field
// empty unless the operator types a new one.
func keepStoredSecret(entered, stored string) string {
	if entered == "" {
		return stored
	}
	return entered
}

// redactSecretPaths replaces the string values at the given dotted paths
// (e.g. "database.password") of a decoded JSON object with
// "<key>_set" / "<key>_hint" next to them. Missing paths are ignored.
// The map is modified in place and also returned.
func redactSecretPaths(obj map[string]interface{}, paths ...string) map[string]interface{} {
	for _, p := range paths {
		parts := strings.Split(p, ".")
		parent := obj
		ok := true
		for _, k := range parts[:len(parts)-1] {
			next, isMap := parent[k].(map[string]interface{})
			if !isMap {
				ok = false
				break
			}
			parent = next
		}
		if !ok {
			continue
		}
		key := parts[len(parts)-1]
		raw, present := parent[key]
		if !present {
			continue
		}
		val, _ := raw.(string)
		delete(parent, key)
		parent[key+"_set"] = val != ""
		if h := secretHint(val); h != "" {
			parent[key+"_hint"] = h
		}
	}
	return obj
}

// isSecretConfigKey reports whether a configuration key holds a secret
// value. File paths and URLs that merely refer to secrets are not secrets.
func isSecretConfigKey(key string) bool {
	k := strings.ToLower(key)
	for _, suffix := range []string{"_file", "_path", "_url", "_set", "_hint"} {
		if strings.HasSuffix(k, suffix) {
			return false
		}
	}
	for _, word := range []string{"password", "passwd", "secret", "token", "private_key", "api_key", "license_key", "psk"} {
		if strings.Contains(k, word) {
			return true
		}
	}
	return false
}

// redactSecretConfig returns a copy of a decoded JSON configuration in which
// every secret value (see isSecretConfigKey) is replaced by "<key>_set" and
// "<key>_hint". The original is not modified.
func redactSecretConfig(v interface{}) interface{} {
	switch t := v.(type) {
	case map[string]interface{}:
		out := make(map[string]interface{}, len(t))
		for k, val := range t {
			if s, isStr := val.(string); isStr && isSecretConfigKey(k) {
				out[k+"_set"] = s != ""
				if h := secretHint(s); h != "" {
					out[k+"_hint"] = h
				}
				continue
			}
			out[k] = redactSecretConfig(val)
		}
		return out
	case []interface{}:
		out := make([]interface{}, len(t))
		for i, val := range t {
			out[i] = redactSecretConfig(val)
		}
		return out
	default:
		return v
	}
}

// mergeConfigSection merges an incoming configuration section into the
// stored one instead of replacing it. Replacing used to drop every key the
// form did not send, and the form no longer receives secrets. A secret that
// is missing or empty keeps its stored value; the "_set" / "_hint" keys of
// the redacted view are discarded. Non-map values replace the stored value.
func mergeConfigSection(stored, incoming interface{}) interface{} {
	in, inMap := incoming.(map[string]interface{})
	if !inMap {
		return incoming
	}
	st, stMap := stored.(map[string]interface{})
	if !stMap {
		st = map[string]interface{}{}
	}
	out := make(map[string]interface{}, len(st)+len(in))
	for k, v := range st {
		out[k] = v
	}
	for k, v := range in {
		lk := strings.ToLower(k)
		if strings.HasSuffix(lk, "_set") || strings.HasSuffix(lk, "_hint") {
			if _, exists := st[k]; !exists {
				continue
			}
		}
		if isSecretConfigKey(k) {
			if s, isStr := v.(string); !isStr || s == "" {
				continue
			}
		}
		out[k] = mergeConfigSection(st[k], v)
	}
	return out
}
