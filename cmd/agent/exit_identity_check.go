package main

import (
	"fmt"
	"net"
	"net/url"
	"time"
)

// ============================================================================
// EXIT IDENTITY CHECK (command "exit_identity_check")
// ============================================================================
//
// The gateway names a provider's "where do I leave from" URL (Mullvad:
// https://am.i.mullvad.net/json) and a list of overlay exits. The agent fetches
// the URL THROUGH every exit's namespace and returns the raw answers; the
// gateway interprets them per provider (expected server, blocklisted IP). The
// agent stays provider-agnostic.
//
// Args:   {"url": "https://host/path", "exits": ["EXIT-NAME", ...]}
// Result: {"results": {"EXIT-NAME": {"status": 200, "body": "..."} |
//                                    {"error": "reason"}}}

const (
	exitIdentityTimeout  = 8 * time.Second
	exitIdentityMaxExits = 500
)

// exitIdentityResolve resolves the check host outside the namespaces; a seam
// for tests.
var exitIdentityResolve = func(host string) (string, error) {
	ips, err := net.LookupIP(host)
	if err != nil {
		return "", err
	}
	for _, ip := range ips {
		if v4 := ip.To4(); v4 != nil {
			return v4.String(), nil
		}
	}
	return "", fmt.Errorf("no IPv4 address for %s", host)
}

// exitIdentityFetch runs the batch through the ns-checker; a seam for tests.
var exitIdentityFetch = func(namespaces []string, addr, host, path string) (map[string]nsHTTPResult, error) {
	return GetNSChecker().HTTPBatch(namespaces, addr, host, path, exitIdentityTimeout)
}

// exitIdentityNamespaceExists reports whether an exit's namespace is present;
// a seam for tests.
var exitIdentityNamespaceExists = IsNamespaceRunning

func (w *WebSocketAgent) exitIdentityCheckCommand(args map[string]interface{}) *CommandResult {
	rawURL, _ := args["url"].(string)
	u, err := url.Parse(rawURL)
	if err != nil || u.Scheme != "https" || !nsHTTPHostRe.MatchString(u.Hostname()) || u.Port() != "" || u.User != nil {
		return &CommandResult{Success: false, Error: "url must be https://host/path"}
	}
	path := u.RequestURI()
	if !nsHTTPPathRe.MatchString(path) {
		return &CommandResult{Success: false, Error: "unsupported url path"}
	}
	names, ok := args["exits"].([]interface{})
	if !ok || len(names) == 0 || len(names) > exitIdentityMaxExits {
		return &CommandResult{Success: false, Error: "exits must be a non-empty list"}
	}

	results := map[string]interface{}{}
	nsToExit := map[string]string{}
	var namespaces []string
	for _, v := range names {
		name, _ := v.(string)
		if validateShellIdentifier(name) != nil {
			continue
		}
		if !exitIdentityNamespaceExists(name) {
			results[name] = map[string]interface{}{"error": "namespace_down"}
			continue
		}
		ns := namespacePrefix + name
		nsToExit[ns] = name
		namespaces = append(namespaces, ns)
	}
	if len(namespaces) > 0 {
		ip, err := exitIdentityResolve(u.Hostname())
		if err != nil {
			return &CommandResult{Success: false, Error: "cannot resolve " + u.Hostname()}
		}
		fetched, err := exitIdentityFetch(namespaces, net.JoinHostPort(ip, "443"), u.Hostname(), path)
		if err != nil {
			return &CommandResult{Success: false, Error: err.Error()}
		}
		for _, ns := range namespaces {
			r, ok := fetched[ns]
			switch {
			case !ok:
				results[nsToExit[ns]] = map[string]interface{}{"error": "no_result"}
			case r.Err != "":
				results[nsToExit[ns]] = map[string]interface{}{"error": r.Err}
			default:
				results[nsToExit[ns]] = map[string]interface{}{"status": r.Status, "body": string(r.Body)}
			}
		}
	}
	return &CommandResult{Success: true, Result: map[string]interface{}{"results": results}}
}
