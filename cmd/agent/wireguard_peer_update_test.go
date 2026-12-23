package main

import (
	"os/exec"
	"reflect"
	"strings"
	"testing"
)

const (
	upPubA = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	upPubB = "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA="
	upConf = "[Interface]\nPrivateKey = x\nAddress = 10.9.0.1/24, fd09::1/64\n\n" +
		"[Peer]\nPublicKey = " + upPubA + "\nPresharedKey = KEEP\nAllowedIPs = 10.9.0.2/32\nAllowedIPs = 192.168.50.0/24\nEndpoint = 198.51.100.7:51820\nPersistentKeepalive = 25\n\n" +
		"[Peer]\nPublicKey = " + upPubB + "\nAllowedIPs = 10.9.0.3/32\n"
)

// upHost keeps one config in memory and records the ip commands. failOn makes
// the ip command containing it fail with the kernel's "File exists".
type upHost struct {
	conf    string
	cmds    []string
	failOn  string
	present string
}

func newUpHost(t *testing.T, conf string) *upHost {
	t.Helper()
	h := &upHost{conf: conf}
	orig := execCommand
	t.Cleanup(func() { execCommand = orig })
	file := t.TempDir() + "/conf"
	execCommand = func(name string, args ...string) *exec.Cmd {
		line := name + " " + strings.Join(args, " ")
		switch {
		case name == "cat":
			return exec.Command("printf", "%s", h.read(t, file))
		case name == "tee":
			return exec.Command("tee", file)
		case name == "ip":
			h.cmds = append(h.cmds, line)
			if h.failOn != "" && strings.Contains(line, h.failOn) {
				return exec.Command("sh", "-c", "echo 'RTNETLINK answers: File exists'; exit 2")
			}
			if h.present != "" && strings.Contains(line, "show") && strings.Contains(line, h.present) {
				return exec.Command("echo", h.present)
			}
		}
		return exec.Command("true")
	}
	return h
}

func (h *upHost) read(t *testing.T, file string) string {
	if out, err := exec.Command("cat", file).Output(); err == nil {
		return string(out)
	}
	return h.conf
}

func (h *upHost) config(t *testing.T) string {
	out, err := execCommand("cat", "x").Output()
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func (h *upHost) changes() []string {
	var out []string
	for _, c := range h.cmds {
		if !strings.Contains(c, " show ") {
			out = append(out, c)
		}
	}
	return out
}

func TestUpdateWireguardPeer_ChangesOnlyTheGivenValues(t *testing.T) {
	h := newUpHost(t, upConf)
	res := (&WebSocketAgent{}).updateWireguardPeer(map[string]interface{}{
		"interface": "wgT", "public_key": upPubA,
		"allowed_ips":          []interface{}{"10.9.0.9/32", "192.168.60.0/24"},
		"persistent_keepalive": float64(0),
	})
	if !res.Success {
		t.Fatalf("failed: %s", res.Error)
	}
	got := h.config(t)
	for _, want := range []string{"PresharedKey = KEEP", "Endpoint = 198.51.100.7:51820", "AllowedIPs = 10.9.0.9/32, 192.168.60.0/24", "AllowedIPs = 10.9.0.3/32"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	for _, gone := range []string{"10.9.0.2/32", "192.168.50.0/24", "PersistentKeepalive"} {
		if strings.Contains(got, gone) {
			t.Errorf("still contains %q:\n%s", gone, got)
		}
	}
	want := []string{"ip -4 route add 192.168.60.0/24 dev wgT", "ip -4 route del 192.168.50.0/24 dev wgT"}
	if !reflect.DeepEqual(h.changes(), want) {
		t.Errorf("routes %v, want %v", h.changes(), want)
	}
}

func TestUpdateWireguardPeer_RoutedElsewhereIsRefusedAndUndone(t *testing.T) {
	h := newUpHost(t, upConf)
	h.failOn = "add 192.168.70.0/24"
	res := (&WebSocketAgent{}).updateWireguardPeer(map[string]interface{}{
		"interface": "wgT", "public_key": upPubB,
		"allowed_ips": []interface{}{"10.9.0.3/32", "192.168.60.0/24", "192.168.70.0/24"},
	})
	if res.Success || !strings.Contains(res.Error, "192.168.70.0/24 is already routed elsewhere") {
		t.Fatalf("got %+v", res)
	}
	if h.config(t) != upConf {
		t.Errorf("config not restored:\n%s", h.config(t))
	}
	if last := h.cmds[len(h.cmds)-1]; last != "ip -4 route del 192.168.60.0/24 dev wgT" {
		t.Errorf("the route already added was left: %v", h.cmds)
	}
}

func TestUpdateWireguardPeer_RefusesBadInput(t *testing.T) {
	newUpHost(t, upConf)
	base := func(k string, v interface{}) map[string]interface{} {
		return map[string]interface{}{"interface": "wgT", "public_key": upPubA, k: v}
	}
	for name, args := range map[string]map[string]interface{}{
		"address":      base("allowed_ips", []interface{}{"10.9.0.9\nPostUp = x"}),
		"no addresses": base("allowed_ips", []interface{}{}),
		"keepalive":    base("persistent_keepalive", float64(70000)),
		"endpoint":     base("endpoint", "host\nPostUp = x:1"),
		"unknown peer": {"interface": "wgT", "public_key": "CCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCCA="},
		"interface":    {"interface": "../x", "public_key": upPubA},
	} {
		if res := (&WebSocketAgent{}).updateWireguardPeer(args); res.Success {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestPeerRoutes(t *testing.T) {
	var got []string
	for _, p := range peerRoutes(upConf + "AllowedIPs = 0.0.0.0/0, ::/0, fd77::/48, 192.168.50.0/24\n") {
		got = append(got, p.String())
	}
	if want := []string{"192.168.50.0/24", "fd77::/48"}; !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
	if r := peerRoutes("[Interface]\nTable = off\n" + upConf); r != nil {
		t.Errorf("Table = off must leave the routes alone, got %v", r)
	}
}

func TestSyncPeerRoutes_KeepsAnExistingRoute(t *testing.T) {
	h := newUpHost(t, upConf)
	h.present = "192.168.50.0/24"
	if err := syncPeerRoutes("wgT", "[Interface]\nAddress = 10.9.0.1/24\n", upConf); err != nil {
		t.Fatal(err)
	}
	if len(h.changes()) != 0 {
		t.Errorf("unexpected changes %v", h.changes())
	}
}
