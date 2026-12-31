package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const (
	pskTestPubA = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	pskTestPubB = "BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBA="
	pskTestKey  = "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE="
)

const pskTestConf = "[Interface]\nPrivateKey = x\nPostUp = ip route replace 10.1.0.0/24 dev %i\n\n" +
	"[Peer]\nPublicKey = " + pskTestPubA + "\nPresharedKey = OLD\nAllowedIPs = 10.0.0.1/32\n\n" +
	"[Peer]\nPublicKey = " + pskTestPubB + "\nAllowedIPs = 10.0.0.2/32\nEndpoint = 198.51.100.1:51830\n"

// GUARANTEE: only the target peer's PresharedKey changes; an old key is
// replaced (never duplicated), every other line stays as it was.
func TestSetPeerPresharedKeyInConf(t *testing.T) {
	got, err := setPeerPresharedKeyInConf(pskTestConf, pskTestPubB, pskTestKey)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(pskTestConf, "PublicKey = "+pskTestPubB+"\n", "PublicKey = "+pskTestPubB+"\nPresharedKey = "+pskTestKey+"\n", 1)
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	replaced, _ := setPeerPresharedKeyInConf(pskTestConf, pskTestPubA, pskTestKey)
	if strings.Contains(replaced, "OLD") || strings.Count(replaced, "PresharedKey") != 1 {
		t.Fatalf("old key not replaced:\n%s", replaced)
	}

	removed, _ := setPeerPresharedKeyInConf(pskTestConf, pskTestPubA, "")
	if strings.Contains(removed, "PresharedKey") {
		t.Fatalf("key not removed:\n%s", removed)
	}

	if _, err := setPeerPresharedKeyInConf(pskTestConf, pskTestKey, pskTestKey); err == nil {
		t.Fatal("unknown peer must be an error")
	}
}

// GUARANTEE: the peer is matched as a whole section: a PresharedKey line
// BEFORE the PublicKey line is replaced/removed too, CRLF files work, and a
// PublicKey line outside a [Peer] section never matches.
func TestSetPeerPresharedKeyInConf_SectionEdgeCases(t *testing.T) {
	before := "[Interface]\nPrivateKey = x\n\n[Peer]\nPresharedKey = OLD\nPublicKey = " + pskTestPubA + "\nAllowedIPs = 10.0.0.1/32\n"
	got, err := setPeerPresharedKeyInConf(before, pskTestPubA, "")
	if err != nil || strings.Contains(got, "PresharedKey") {
		t.Fatalf("leading key not removed: %q, %v", got, err)
	}
	got, _ = setPeerPresharedKeyInConf(before, pskTestPubA, pskTestKey)
	if strings.Contains(got, "OLD") || strings.Count(got, "PresharedKey") != 1 {
		t.Fatalf("leading key not replaced: %q", got)
	}

	crlf := strings.ReplaceAll(pskTestConf, "\n", "\r\n")
	got, err = setPeerPresharedKeyInConf(crlf, pskTestPubB, pskTestKey)
	if err != nil || !strings.Contains(got, "PresharedKey = "+pskTestKey) {
		t.Fatalf("CRLF: %q, %v", got, err)
	}

	inIface := "[Interface]\nPublicKey = " + pskTestPubA + "\n"
	if _, err := setPeerPresharedKeyInConf(inIface, pskTestPubA, pskTestKey); err == nil {
		t.Fatal("PublicKey in [Interface] must not match")
	}
}

// GUARANTEE: malformed input is refused before anything is read or written.
func TestValidatePeerPSKArgs(t *testing.T) {
	for _, tc := range []struct{ iface, pub, psk string }{
		{"wg;rm", pskTestPubA, pskTestKey},
		{"wg_DC1_US", "short", pskTestKey},
		{"wg_DC1_US", pskTestPubA, "not-base64!"},
	} {
		if validatePeerPSKArgs(tc.iface, tc.pub, tc.psk) == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
	if err := validatePeerPSKArgs("wg_DC1_US", pskTestPubA, ""); err != nil {
		t.Errorf("empty key (removal) refused: %v", err)
	}
}

// GUARANTEE: the command writes the edited .conf and applies it with
// syncconf (no interface restart); when syncconf fails the original file is
// written back.
func TestSetWireguardPeerPSK_WritesAndSyncs(t *testing.T) {
	for _, failSync := range []bool{false, true} {
		var calls []string
		var written []string
		dir := t.TempDir()
		uc3WgHandlersSwapExec(t, func(name string, args ...string) *exec.Cmd {
			c := name + " " + strings.Join(args, " ")
			calls = append(calls, c)
			switch {
			case name == "cat":
				return exec.Command("printf", "%s", pskTestConf)
			case name == "tee":
				written = append(written, c)
				return exec.Command("sh", "-c", `cat > "$0"`, filepath.Join(dir, fmt.Sprintf("w%d", len(written))))
			case name == "wg" && args[0] == "syncconf" && failSync:
				return uc3WgHandlersFalse()
			}
			return uc3WgHandlersTrue()
		})
		res := (&WebSocketAgent{}).setWireguardPeerPSK(map[string]interface{}{
			"interface": "wg_DC1_US", "public_key": pskTestPubB, "preshared_key": pskTestKey,
		})
		joined := strings.Join(calls, "|")
		if !strings.Contains(joined, "tee /etc/wireguard/.wg_DC1_US.conf.privycs-new") || !strings.Contains(joined, "wg syncconf wg_DC1_US /dev/stdin") {
			t.Fatalf("calls = %q", calls)
		}
		if strings.Contains(joined, " down ") || strings.Contains(joined, "wg-quick up") {
			t.Fatalf("interface restarted: %q", calls)
		}
		first, _ := os.ReadFile(filepath.Join(dir, "w1"))
		if !strings.Contains(string(first), "PresharedKey = "+pskTestKey) {
			t.Fatalf("first write lacks the key:\n%s", first)
		}
		if failSync {
			if res.Success || len(written) != 2 {
				t.Fatalf("sync failure: success=%v writes=%d", res.Success, len(written))
			}
			if second, _ := os.ReadFile(filepath.Join(dir, "w2")); string(second) != pskTestConf {
				t.Fatalf("rollback did not restore the original:\n%s", second)
			}
		} else if !res.Success || len(written) != 1 {
			t.Fatalf("success=%v writes=%d err=%s", res.Success, len(written), res.Error)
		}
	}
}
