package main

import (
	"errors"
	"testing"
)

func stubExitIdentity(t *testing.T, resolveErr error, fetch func([]string, string, string, string) (map[string]nsHTTPResult, error)) {
	t.Helper()
	origR, origF, origN := exitIdentityResolve, exitIdentityFetch, exitIdentityNamespaceExists
	t.Cleanup(func() { exitIdentityResolve, exitIdentityFetch, exitIdentityNamespaceExists = origR, origF, origN })
	exitIdentityResolve = func(host string) (string, error) {
		if host != "am.i.example.net" {
			t.Errorf("resolved %q", host)
		}
		return "1.2.3.4", resolveErr
	}
	exitIdentityFetch = fetch
	exitIdentityNamespaceExists = func(name string) bool { return name != "DOWN" }
}

func identityArgs(exits ...interface{}) map[string]interface{} {
	return map[string]interface{}{"url": "https://am.i.example.net/json", "exits": exits}
}

func TestExitIdentityCheckCommand(t *testing.T) {
	stubExitIdentity(t, nil, func(ns []string, addr, host, path string) (map[string]nsHTTPResult, error) {
		if addr != "1.2.3.4:443" || host != "am.i.example.net" || path != "/json" || len(ns) != 3 {
			t.Errorf("fetch %v %s %s %s", ns, addr, host, path)
		}
		return map[string]nsHTTPResult{
			"ns-A": {Status: 200, Body: []byte(`{"ok":1}`)},
			"ns-B": {Err: "tls_failed"},
		}, nil
	})
	w := &WebSocketAgent{}
	r := w.exitIdentityCheckCommand(identityArgs("A", "B", "C", "DOWN", "bad name", 7))
	if !r.Success {
		t.Fatalf("result %+v", r)
	}
	res := r.Result.(map[string]interface{})["results"].(map[string]interface{})
	if a := res["A"].(map[string]interface{}); a["status"] != 200 || a["body"] != `{"ok":1}` {
		t.Errorf("A = %v", a)
	}
	if res["B"].(map[string]interface{})["error"] != "tls_failed" || res["C"].(map[string]interface{})["error"] != "no_result" ||
		res["DOWN"].(map[string]interface{})["error"] != "namespace_down" {
		t.Errorf("results %v", res)
	}
	if _, ok := res["bad name"]; ok {
		t.Error("invalid exit names must be skipped")
	}
}

func TestExitIdentityCheckCommand_Errors(t *testing.T) {
	w := &WebSocketAgent{}
	for _, args := range []map[string]interface{}{
		{"url": "http://am.i.example.net/json", "exits": []interface{}{"A"}},
		{"url": "https://am.i.example.net:8443/json", "exits": []interface{}{"A"}},
		{"url": "https://user@am.i.example.net/json", "exits": []interface{}{"A"}},
		{"url": "https://am.i.example.net/a(b)", "exits": []interface{}{"A"}},
		{"url": "https://am.i.example.net/json"},
		{"url": "::bad", "exits": []interface{}{"A"}},
	} {
		if r := w.exitIdentityCheckCommand(args); r.Success {
			t.Errorf("args %v must fail", args)
		}
	}
	stubExitIdentity(t, errors.New("nxdomain"), nil)
	if r := w.exitIdentityCheckCommand(identityArgs("A")); r.Success {
		t.Error("resolve error must fail")
	}
	stubExitIdentity(t, nil, func([]string, string, string, string) (map[string]nsHTTPResult, error) {
		return nil, errors.New("ns-checker not running")
	})
	if r := w.exitIdentityCheckCommand(identityArgs("A")); r.Success || r.Error != "ns-checker not running" {
		t.Errorf("fetch error: %+v", r)
	}
	// Only down namespaces: no resolve, no fetch, success.
	stubExitIdentity(t, errors.New("must not resolve"), nil)
	if r := w.exitIdentityCheckCommand(identityArgs("DOWN")); !r.Success {
		t.Errorf("all down: %+v", r)
	}
}
