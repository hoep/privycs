package main

import (
	"encoding/base64"
	"fmt"
	"strings"
	"sync"
	"testing"
)

// Commands run at the same time. None may undo the change of another.
func TestSimultaneousPeerChangesAreAllKept(t *testing.T) {
	h := newUpHost(t, upConf)
	w := &WebSocketAgent{}
	const n = 12
	key := func(i int) string {
		return base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%032d", i)))
	}
	var wg sync.WaitGroup
	fail := make(chan string, 2*n)
	for i := 0; i < n; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if r := w.addPeerToInterface(map[string]interface{}{"interface_name": "wgLock", "public_key": key(i),
				"wg_interface_ip": fmt.Sprintf("10.9.0.%d", 10+i), "allowed_ips": []interface{}{fmt.Sprintf("10.9.0.%d/32", 10+i)}}); !r.Success {
				fail <- r.Error
			}
		}()
		go func() {
			defer wg.Done()
			if r := w.updateWireguardPeer(map[string]interface{}{"interface": "wgLock", "public_key": upPubA,
				"allowed_ips": []interface{}{"10.9.0.2/32"}, "persistent_keepalive": float64(30 + i)}); !r.Success {
				fail <- r.Error
			}
		}()
	}
	wg.Wait()
	close(fail)
	for e := range fail {
		t.Error("command failed:", e)
	}
	conf := h.config(t)
	for i := 0; i < n; i++ {
		if !strings.Contains(conf, key(i)) {
			t.Errorf("peer %d is missing in the config", i)
		}
	}
	if got := strings.Count(conf, "[Peer]"); got != n+2 {
		t.Errorf("%d peers in the config, want %d", got, n+2)
	}
}
