package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// This file drives the shell-out / privileged-file branches of
// cmd/agent/ipsec_commands.go by swapping the package-level primitives
// (execCommand, writeFileWithSudo, readFileWithSudo, mkdirWithSudo) so the
// IPSec command handlers observe canned stdout / exit codes / file contents
// instead of touching the real strongSwan/swanctl system.
//
// NONE of these tests may call t.Parallel(): they mutate process-global vars.
// Every swap is restored via t.Cleanup. All top-level identifiers are prefixed
// with Uc5IpsecCmd for collision-free merge with sibling *_ultracov_test.go
// files.

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

// Uc5IpsecCmdAgent builds a zero-value WebSocketAgent; the IPSec command
// handlers exercised here never dereference agent state before delegating to
// the swapped primitives.
func Uc5IpsecCmdAgent() *WebSocketAgent { return &WebSocketAgent{} }

// Uc5IpsecCmdField extracts a field from a CommandResult's Result map.
func Uc5IpsecCmdField(res *CommandResult, key string) interface{} {
	m, _ := res.Result.(map[string]interface{})
	return m[key]
}

// Uc5IpsecCmdSwapExec swaps execCommand for the test and restores on cleanup.
func Uc5IpsecCmdSwapExec(t *testing.T, fn func(string, ...string) *exec.Cmd) {
	t.Helper()
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	execCommand = fn
}

// Uc5IpsecCmdOut returns a swap producing the given stdout with exit 0.
func Uc5IpsecCmdOut(stdout string) func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("printf", "%s", stdout)
	}
}

// Uc5IpsecCmdOK is a swap where every command succeeds with empty output.
func Uc5IpsecCmdOK() func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd { return exec.Command("true") }
}

// Uc5IpsecCmdFail is a swap where every command exits non-zero.
func Uc5IpsecCmdFail() func(string, ...string) *exec.Cmd {
	return func(_ string, _ ...string) *exec.Cmd { return exec.Command("false") }
}

// Uc5IpsecCmdSwapFiles swaps the privileged-file primitives to no-op/success
// implementations for the duration of the test.
func Uc5IpsecCmdSwapFiles(t *testing.T) {
	t.Helper()
	ow := writeFileWithSudo
	om := mkdirWithSudo
	or := readFileWithSudo
	t.Cleanup(func() {
		writeFileWithSudo = ow
		mkdirWithSudo = om
		readFileWithSudo = or
	})
	writeFileWithSudo = func(string, []byte, os.FileMode) error { return nil }
	mkdirWithSudo = func(string, os.FileMode) error { return nil }
	readFileWithSudo = func(string) ([]byte, error) { return []byte("# existing config\n"), nil }
}

// ===========================================================================
// argument helper functions
// ===========================================================================

func TestUc5IpsecCmdArgHelpers(t *testing.T) {
	args := map[string]interface{}{
		"s":     "hello",
		"f":     float64(7),
		"i":     int(9),
		"b":     true,
		"slice": []interface{}{"a", "b", float64(1)},
		"strs":  []string{"x", "y"},
	}

	if getStringArg(args, "s", "def") != "hello" {
		t.Error("getStringArg hit")
	}
	if getStringArg(args, "missing", "def") != "def" {
		t.Error("getStringArg default")
	}
	if getIntArg(args, "f", 0) != 7 {
		t.Error("getIntArg float64")
	}
	if getIntArg(args, "i", 0) != 9 {
		t.Error("getIntArg int")
	}
	if getIntArg(args, "missing", 42) != 42 {
		t.Error("getIntArg default")
	}
	if !getBoolArg(args, "b", false) {
		t.Error("getBoolArg hit")
	}
	if getBoolArg(args, "missing", true) != true {
		t.Error("getBoolArg default")
	}
	sl := getStringSliceArg(args, "slice", nil)
	if len(sl) != 2 || sl[0] != "a" || sl[1] != "b" {
		t.Errorf("getStringSliceArg []interface{} = %v", sl)
	}
	strs := getStringSliceArg(args, "strs", nil)
	if len(strs) != 2 || strs[0] != "x" {
		t.Errorf("getStringSliceArg []string = %v", strs)
	}
	if getStringSliceArg(args, "missing", []string{"d"})[0] != "d" {
		t.Error("getStringSliceArg default")
	}
}

// ===========================================================================
// small pure helpers
// ===========================================================================

func TestUc5IpsecCmdPublicCertSendCertReq(t *testing.T) {
	if publicCertSendCertReq("always") != "no" {
		t.Error("always -> no")
	}
	if publicCertSendCertReq("") != "" {
		t.Error("empty -> empty")
	}
	if publicCertSendCertReq("ifasked") != "" {
		t.Error("other -> empty")
	}
}

func TestUc5IpsecCmdSanitizeConnName(t *testing.T) {
	cases := map[string]string{
		"user@example.com": "user-example-com",
		"already-safe":     "already-safe",
		"a..b//c":          "a-b-c",
		"trailing!":        "trailing",
		"C=US, O=Acme":     "C-US-O-Acme",
	}
	for in, want := range cases {
		if got := sanitizeConnName(in); got != want {
			t.Errorf("sanitizeConnName(%q) = %q, want %q", in, got, want)
		}
	}
}

// ===========================================================================
// parseIPSecRequest
// ===========================================================================

func TestUc5IpsecCmdParseRequestSuccess(t *testing.T) {
	req, err := parseIPSecRequest(map[string]interface{}{
		"interface_name": "ipsec0",
		"version":        float64(2),
		"local_addrs":    []interface{}{"1.2.3.4"},
		"auth_method":    "psk",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if req.InterfaceName != "ipsec0" || req.Version != 2 || req.AuthMethod != "psk" {
		t.Errorf("parsed wrong: %+v", req)
	}
	if len(req.LocalAddrs) != 1 || req.LocalAddrs[0] != "1.2.3.4" {
		t.Errorf("local_addrs = %v", req.LocalAddrs)
	}
}

func TestUc5IpsecCmdParseRequestUnmarshalError(t *testing.T) {
	// version is typed int in the struct; a string value fails unmarshal.
	_, err := parseIPSecRequest(map[string]interface{}{
		"version": "not-a-number",
	})
	if err == nil {
		t.Fatal("expected unmarshal error")
	}
}

// ===========================================================================
// buildSwanctlConfigFromRequest
// ===========================================================================

func TestUc5IpsecCmdBuildDefaults(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{InterfaceName: "ipsec0"})
	conn, ok := cfg.Connections["ipsec0"]
	if !ok {
		t.Fatal("missing connection")
	}
	if conn.Version != 2 {
		t.Errorf("version default = %d", conn.Version)
	}
	if conn.Local == nil || conn.Local.Auth != "pubkey" {
		t.Errorf("auth default = %+v", conn.Local)
	}
	child, ok := conn.Children["ipsec0-child"]
	if !ok {
		t.Fatal("missing child")
	}
	if child.SetMarkIn != "0x1/0xffffffff" {
		t.Errorf("set_mark_in = %q", child.SetMarkIn)
	}
	// Default local_ts must include dual-stack catch-all.
	if len(child.LocalTS) != 2 {
		t.Errorf("local_ts default = %v", child.LocalTS)
	}
}

func TestUc5IpsecCmdBuildPoolPSKAndEAPRekey(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{
		InterfaceName: "ipsec0",
		AuthMethod:    "psk",
		LocalID:       "server.example.com",
		PSK:           "supersecret",
		PoolName:      "pool0",
		PoolAddrs:     "10.9.0.0/24",
		PoolAddrsIPv6: "fd00::/64",
		PoolDNS:       []string{"10.9.0.1"},
		EAPEnabled:    true, // forces child rekey_time = 0
	})
	conn := cfg.Connections["ipsec0"]
	if len(conn.Pools) != 2 {
		t.Errorf("expected dual-stack pools, got %v", conn.Pools)
	}
	if _, ok := cfg.Pools["pool0"]; !ok {
		t.Error("missing v4 pool")
	}
	if _, ok := cfg.Pools["pool0-v6"]; !ok {
		t.Error("missing v6 pool")
	}
	if len(cfg.Secrets) == 0 || cfg.Secrets[0].Type != "ike" {
		t.Errorf("psk secret missing: %+v", cfg.Secrets)
	}
	if conn.Children["ipsec0-child"].RekeyTime != "0" {
		t.Error("EAP should force child rekey_time = 0")
	}
}

func TestUc5IpsecCmdBuildPPKAndEAPCompanion(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{
		InterfaceName: "ipsec0",
		LocalID:       "srv",
		PPKRequired:   true,
		PPKs: []IPSecPPK{
			{ID: "ppk-0123456789abcdef01234567", Secret: strings.Repeat("ab", 32)}, // no 0x -> prefixed
		},
		EAPEnabled: true,
		EAPUsers:   []IPSecEAPUser{{Username: "bob", Password: "pw"}},
	})
	// EAP companion connection created, without a PPK requirement (Windows
	// EAP clients cannot do RFC 8784).
	eap, ok := cfg.Connections["ipsec0-eap"]
	if !ok {
		t.Fatal("missing EAP companion connection")
	}
	if eap.PPKRequired != "" {
		t.Errorf("EAP companion must not require a PPK, got %q", eap.PPKRequired)
	}
	// PPK secret prefixed and named after its id.
	var ppkFound bool
	for _, s := range cfg.Secrets {
		if s.Type == "ppk" {
			ppkFound = true
			if !strings.HasPrefix(s.Secret, "0x") || s.Name != "ppk-0123456789abcdef01234567" {
				t.Errorf("ppk secret = %+v", s)
			}
		}
	}
	if !ppkFound {
		t.Error("missing ppk secret")
	}
	if conn := cfg.Connections["ipsec0"]; conn.PPKRequired != "yes" {
		t.Errorf("ppk_required not set on the connection: %q", conn.PPKRequired)
	}
}

func TestUc5IpsecCmdBuildBypassOverrides(t *testing.T) {
	cfg := buildSwanctlConfigFromRequest(&IPSecCommandRequest{
		InterfaceName: "ipsec0",
		ConnectionOverrides: []IPSecConnectionOverride{
			{RemoteID: "user@example.com", LocalTS: []string{"10.0.0.0/8"}},
			{RemoteID: "", LocalTS: []string{"skip"}}, // skipped (empty id)
		},
	})
	name := "ipsec0-bypass-user-example-com"
	oc, ok := cfg.Connections[name]
	if !ok {
		t.Fatalf("missing override connection %q; have %v", name, keysOfUc5(cfg.Connections))
	}
	if oc.Remote.ID != "user@example.com" {
		t.Errorf("override remote id = %q", oc.Remote.ID)
	}
	// set_mark_in propagated from base child.
	child := oc.Children[name+"-child"]
	if child == nil || child.SetMarkIn != "0x1/0xffffffff" {
		t.Errorf("override child set_mark_in not propagated: %+v", child)
	}
}

func keysOfUc5(m map[string]*SwanctlConnection) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

// ===========================================================================
// output parsers
// ===========================================================================

func TestUc5IpsecCmdParseSAOutput(t *testing.T) {
	// The parser trims each line first, so only colon-bearing lines start a new
	// SA record; the property lines below contain no colon and are ignored.
	out := `ipsec0: #1, ESTABLISHED, IKEv2
  local  'server' @ 1.2.3.4 500
  remote 'client' @ 5.6.7.8 4500
`
	res := parseSwanctlSAOutput(out)
	if len(res) != 1 {
		t.Fatalf("expected 1 SA, got %d: %v", len(res), res)
	}
	if res[0]["name"] != "ipsec0" {
		t.Errorf("name = %v", res[0]["name"])
	}
	if res[0]["state"] != "#1, ESTABLISHED, IKEv2" {
		t.Errorf("state = %v", res[0]["state"])
	}
}

func TestUc5IpsecCmdParseSAOutputEmpty(t *testing.T) {
	if res := parseSwanctlSAOutput(""); len(res) != 0 {
		t.Errorf("empty output should yield no SAs, got %v", res)
	}
}

func TestUc5IpsecCmdParseStatsOutput(t *testing.T) {
	out := "uptime: 5 days\nworker threads: 16\nIKE_SAs: 3 total\n\nnot-a-kv-line\n"
	stats := parseSwanctlStatsOutput(out)
	if stats["uptime"] != "5 days" {
		t.Errorf("uptime = %v", stats["uptime"])
	}
	if stats["worker_threads"] != "16" {
		t.Errorf("worker_threads = %v", stats["worker_threads"])
	}
	if _, ok := stats["not-a-kv-line"]; ok {
		t.Error("non key-value line should be skipped")
	}
}

func TestUc5IpsecCmdParseConnsOutput(t *testing.T) {
	out := `ipsec0: IKEv2
  local_addrs: 1.2.3.4
  remote_addrs: %any
ipsec1: IKEv2
  local_addrs: 9.9.9.9
`
	conns := parseSwanctlConnsOutput(out)
	if len(conns) != 2 {
		t.Fatalf("expected 2 conns, got %d: %v", len(conns), conns)
	}
	if conns[0]["name"] != "ipsec0" || conns[0]["version"] != "IKEv2" {
		t.Errorf("conn0 = %v", conns[0])
	}
	if conns[0]["local_addrs"] != "1.2.3.4" {
		t.Errorf("conn0 local_addrs = %v", conns[0]["local_addrs"])
	}
}

// ===========================================================================
// low-level swanctl wrappers (execCommand-driven)
// ===========================================================================

func TestUc5IpsecCmdLoadConfigSuccessAndFail(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if err := loadSwanctlConfig(); err != nil {
		t.Errorf("expected success, got %v", err)
	}

	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if err := loadSwanctlConfig(); err == nil {
		t.Error("expected failure")
	}
}

func TestUc5IpsecCmdLoadSecretsSuccessAndFail(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if err := loadSwanctlSecrets(); err != nil {
		t.Errorf("expected success, got %v", err)
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if err := loadSwanctlSecrets(); err == nil {
		t.Error("expected failure")
	}
}

func TestUc5IpsecCmdUnloadConnection(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if err := unloadConnection("ipsec0"); err != nil {
		t.Errorf("expected success, got %v", err)
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if err := unloadConnection("ipsec0"); err == nil {
		t.Error("expected failure")
	}
}

func TestUc5IpsecCmdTerminateConnection(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if err := terminateConnection("ipsec0", "child0", true); err != nil {
		t.Errorf("expected success, got %v", err)
	}
	// terminateChildSA just delegates.
	if err := terminateChildSA("ipsec0", "child0", false); err != nil {
		t.Errorf("terminateChildSA expected success, got %v", err)
	}
}

func TestUc5IpsecCmdTerminateNoMatchingIsOK(t *testing.T) {
	// swanctl exit != 0 but stdout contains the harmless "no matching" phrase.
	Uc5IpsecCmdSwapExec(t, func(_ string, _ ...string) *exec.Cmd {
		return exec.Command("sh", "-c", "printf 'no matching SAs to terminate found'; exit 1")
	})
	if err := terminateConnection("ipsec0", "", false); err != nil {
		t.Errorf("no-matching output should be treated as success, got %v", err)
	}
}

func TestUc5IpsecCmdTerminateRealError(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if err := terminateConnection("ipsec0", "", false); err == nil {
		t.Error("expected real error to propagate")
	}
}

func TestUc5IpsecCmdInitiateConnection(t *testing.T) {
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if err := initiateConnection("ipsec0", "child0"); err != nil {
		t.Errorf("expected success, got %v", err)
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if err := initiateConnection("ipsec0", ""); err == nil {
		t.Error("expected failure")
	}
}

func TestUc5IpsecCmdEnsureSingleDaemon(t *testing.T) {
	// Best-effort: both exit codes are non-fatal; just exercise both branches.
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	ensureSingleStrongSwanDaemon()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	ensureSingleStrongSwanDaemon()
}

// ===========================================================================
// status / metrics command handlers
// ===========================================================================

func TestUc5IpsecCmdGetStatus(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOut("ipsec0: #1, ESTABLISHED, IKEv2\n"))
	res := w.ipsecGetStatusCommand(map[string]interface{}{"interface_name": "ipsec0"})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if Uc5IpsecCmdField(res, "connections") == nil {
		t.Error("missing connections")
	}

	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if w.ipsecGetStatusCommand(map[string]interface{}{}).Success {
		t.Error("expected failure on non-zero exit")
	}
}

func TestUc5IpsecCmdGetStats(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOut("uptime: 1 day\n"))
	res := w.ipsecGetStatsCommand(nil)
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if w.ipsecGetStatsCommand(nil).Success {
		t.Error("expected failure")
	}
}

func TestUc5IpsecCmdListSAs(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOut("ipsec0: #1, ESTABLISHED, IKEv2\n"))
	if !w.ipsecListSAsCommand(nil).Success {
		t.Error("expected success")
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if w.ipsecListSAsCommand(nil).Success {
		t.Error("expected failure")
	}
}

func TestUc5IpsecCmdListConns(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOut("ipsec0: IKEv2\n"))
	if !w.ipsecListConnsCommand(nil).Success {
		t.Error("expected success")
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if w.ipsecListConnsCommand(nil).Success {
		t.Error("expected failure")
	}
}

// ===========================================================================
// stop / initiate / terminate command handlers
// ===========================================================================

func TestUc5IpsecCmdStopInterface(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecStopInterfaceCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "ipsec0-child",
		"force":          true,
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	// Missing name -> error branch.
	if w.ipsecStopInterfaceCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing interface name")
	}
}

func TestUc5IpsecCmdStopInterfaceTerminateFails(t *testing.T) {
	// Terminate fails (no SA to end) but the reload that unloads the
	// interface works: Stop reports success.
	w := Uc5IpsecCmdAgent()
	fail, ok := Uc5IpsecCmdFail(), Uc5IpsecCmdOK()
	Uc5IpsecCmdSwapExec(t, func(name string, args ...string) *exec.Cmd {
		for _, a := range args {
			if a == "--terminate" {
				return fail(name, args...)
			}
		}
		return ok(name, args...)
	})
	res := w.ipsecStopInterfaceCommand(map[string]interface{}{"interface_name": "ipsec0"})
	if !res.Success {
		t.Errorf("stop should still succeed despite terminate error, err=%q", res.Error)
	}
}

func TestUc5IpsecCmdStopInterfaceReloadFails(t *testing.T) {
	// If strongSwan does not reload, the interface stays loaded: Stop must
	// not report success.
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	res := w.ipsecStopInterfaceCommand(map[string]interface{}{"interface_name": "ipsec0"})
	if res.Success || !strings.Contains(res.Error, "did not reload") {
		t.Errorf("want a reload error, got success=%v err=%q", res.Success, res.Error)
	}
}

func TestUc5IpsecCmdInitiate(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if !w.ipsecInitiateCommand(map[string]interface{}{"interface_name": "ipsec0", "child_name": "c"}).Success {
		t.Error("expected success")
	}
	if w.ipsecInitiateCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing name")
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if w.ipsecInitiateCommand(map[string]interface{}{"interface_name": "ipsec0"}).Success {
		t.Error("expected failure on non-zero exit")
	}
}

func TestUc5IpsecCmdTerminateHandler(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if !w.ipsecTerminateCommand(map[string]interface{}{"interface_name": "ipsec0", "child_name": "c"}).Success {
		t.Error("expected success")
	}
	if w.ipsecTerminateCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing name")
	}
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	if w.ipsecTerminateCommand(map[string]interface{}{"interface_name": "ipsec0"}).Success {
		t.Error("expected failure")
	}
}

// ===========================================================================
// certificate / key / secret command handlers
// ===========================================================================

func TestUc5IpsecCmdLoadCertFromData(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecLoadCertCommand(map[string]interface{}{
		"type": "x509ca",
		"data": "-----BEGIN CERTIFICATE-----\n...\n-----END CERTIFICATE-----",
		"name": "my-ca",
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if !strings.HasSuffix(Uc5IpsecCmdField(res, "file").(string), "my-ca.pem") {
		t.Errorf("unexpected target file %v", Uc5IpsecCmdField(res, "file"))
	}
}

func TestUc5IpsecCmdLoadCertFromFile(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecLoadCertCommand(map[string]interface{}{
		"file": "/etc/swanctl/x509/existing.pem",
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
}

func TestUc5IpsecCmdLoadCertMissingInput(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	res := w.ipsecLoadCertCommand(map[string]interface{}{})
	if res.Success {
		t.Error("expected error when neither file nor data provided")
	}
}

func TestUc5IpsecCmdLoadCertLoadCredsFails(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	res := w.ipsecLoadCertCommand(map[string]interface{}{"data": "x", "name": "c"})
	if res.Success {
		t.Error("expected failure when load-creds exits non-zero")
	}
}

func TestUc5IpsecCmdLoadKeyFromData(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecLoadKeyCommand(map[string]interface{}{
		"data": "-----BEGIN PRIVATE KEY-----\n...\n-----END PRIVATE KEY-----",
		"name": "my-key",
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if !strings.HasSuffix(Uc5IpsecCmdField(res, "file").(string), "my-key.pem") {
		t.Errorf("unexpected target file %v", Uc5IpsecCmdField(res, "file"))
	}
}

func TestUc5IpsecCmdLoadKeyFromFileAndMissing(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	if !w.ipsecLoadKeyCommand(map[string]interface{}{"file": "/etc/swanctl/private/k.pem"}).Success {
		t.Error("expected success loading from file")
	}
	if w.ipsecLoadKeyCommand(map[string]interface{}{}).Success {
		t.Error("expected error when neither file nor data provided")
	}
}

func TestUc5IpsecCmdLoadShared(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecLoadSharedCommand(map[string]interface{}{
		"id":     "peer1",
		"secret": "psk-value",
		"owners": []interface{}{"a@x.com", "b@x.com"},
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	// Missing required fields -> error.
	if w.ipsecLoadSharedCommand(map[string]interface{}{"id": "peer1"}).Success {
		t.Error("expected error on missing secret")
	}
}

func TestUc5IpsecCmdLoadSharedLoadCredsFails(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	res := w.ipsecLoadSharedCommand(map[string]interface{}{"id": "p", "secret": "s"})
	if res.Success {
		t.Error("expected failure when load-creds fails")
	}
}

// ===========================================================================
// add / remove child connection handlers
// ===========================================================================

// This test used to assert Success:true here -- and it passed, because the handler
// returned hardcoded success while writing NOTHING. Uc5IpsecCmdSwapFiles hands back
// "# existing config\n", which has no `connections { ipsec0 { ... } }` block, so
// there is nowhere to splice the child: the child SA cannot be created. The handler
// must now say so instead of claiming it worked.
//
// The happy path (config rewritten + swanctl --load-all executed) is owned by
// TestIpsecChildCfgAddWritesConfigAndReloads, which supplies a real config.
func TestUc5IpsecCmdAddConnection(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t) // readFileWithSudo returns canned config content
	res := w.ipsecAddConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "child-a",
		"local_ts":       []interface{}{"10.0.0.0/24"},
	})
	if res.Success {
		t.Fatal("a child SA that cannot be spliced into the config must be reported as FAILED, not as success")
	}
	if !strings.Contains(res.Error, "child-a") {
		t.Errorf("the failure must name the child it could not add, got %q", res.Error)
	}
	// Missing names -> error.
	if w.ipsecAddConnectionCommand(map[string]interface{}{"interface_name": "ipsec0"}).Success {
		t.Error("expected error on missing child_name")
	}
}

func TestUc5IpsecCmdAddConnectionReadFails(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	orig := readFileWithSudo
	t.Cleanup(func() { readFileWithSudo = orig })
	readFileWithSudo = func(string) ([]byte, error) { return nil, os.ErrNotExist }
	res := w.ipsecAddConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "child-a",
	})
	if res.Success {
		t.Error("expected failure when config read fails")
	}
}

func TestUc5IpsecCmdRemoveConnection(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecRemoveConnectionCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"child_name":     "child-a",
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if w.ipsecRemoveConnectionCommand(map[string]interface{}{"child_name": "x"}).Success {
		t.Error("expected error on missing interface_name")
	}
}

// ===========================================================================
// create / update / delete interface handlers
// ===========================================================================

func TestUc5IpsecCmdCreateInterface(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecCreateInterfaceCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"auth_method":    "psk",
		"local_id":       "srv",
		"psk":            "sekret",
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	// Missing name -> error.
	if w.ipsecCreateInterfaceCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing interface name")
	}
}

func TestUc5IpsecCmdCreateInterfaceLoadFails(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	// write/mkdir succeed (swapped files), but swanctl --load-all fails.
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	res := w.ipsecCreateInterfaceCommand(map[string]interface{}{"interface_name": "ipsec0"})
	if res.Success {
		t.Error("expected failure when load config fails")
	}
}

func TestUc5IpsecCmdUpdateInterfaceNoRestart(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecUpdateInterfaceCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"auth_method":    "pubkey",
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if w.ipsecUpdateInterfaceCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing name")
	}
}

func TestUc5IpsecCmdDeleteInterface(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecDeleteInterfaceCommand(map[string]interface{}{"interface_name": "ipsec0"})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	// alternate "name" field.
	if !w.ipsecDeleteInterfaceCommand(map[string]interface{}{"name": "ipsec1"}).Success {
		t.Error("expected success via alternate name field")
	}
	if w.ipsecDeleteInterfaceCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing name")
	}
}

func TestUc5IpsecCmdDeleteInterfaceRmFails(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdFail())
	res := w.ipsecDeleteInterfaceCommand(map[string]interface{}{"interface_name": "ipsec0"})
	if res.Success {
		t.Error("expected failure when rm of config file fails")
	}
}

// ===========================================================================
// start / restart interface handlers
// ===========================================================================

func TestUc5IpsecCmdStartServerInterface(t *testing.T) {
	// roadwarrior with no v6 pool and no pool_dns -> returns "listening"
	// after writing + loading config (config file absent on test host).
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecStartInterfaceCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"interface_type": "roadwarrior",
		"create_config":  true,
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if Uc5IpsecCmdField(res, "status") != "listening" {
		t.Errorf("status = %v, want listening", Uc5IpsecCmdField(res, "status"))
	}
	// Missing name -> error.
	if w.ipsecStartInterfaceCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing name")
	}
}

func TestUc5IpsecCmdStartClientInterface(t *testing.T) {
	// Non-server type -> initiate path via swanctl.
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecStartInterfaceCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"interface_type": "site_to_site",
		"create_config":  true,
		"child_name":     "ipsec0-child",
		"timeout":        float64(15),
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
}

func TestUc5IpsecCmdRestartInterface(t *testing.T) {
	w := Uc5IpsecCmdAgent()
	Uc5IpsecCmdSwapFiles(t)
	Uc5IpsecCmdSwapExec(t, Uc5IpsecCmdOK())
	res := w.ipsecRestartInterfaceCommand(map[string]interface{}{
		"interface_name": "ipsec0",
		"interface_type": "roadwarrior",
		"create_config":  true,
	})
	if !res.Success {
		t.Fatalf("expected success, err=%q", res.Error)
	}
	if w.ipsecRestartInterfaceCommand(map[string]interface{}{}).Success {
		t.Error("expected error on missing name")
	}
}
