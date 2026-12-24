package main

import (
	"reflect"
	"strings"
	"testing"
)

// A client on an interface that hands out addresses must never get a catch-all
// remote selector: the site would send all its own traffic to that client.
func TestIPSecClientNeverGetsCatchAll(t *testing.T) {
	withPool := strings.Replace(IpsecChildCfgBase, "        version = 2\n", "        version = 2\n        pools = p\n", 1)
	for name, args := range map[string]map[string]interface{}{
		"nothing sent":   {},
		"null sent":      {"local_ts": nil, "remote_ts": nil},
		"empty list":     {"remote_ts": []interface{}{}},
		"catch-all sent": {"remote_ts": []interface{}{"0.0.0.0/0", "::/0"}},
	} {
		for _, base := range []string{IpsecChildCfgBase, withPool} {
			h := &IpsecChildCfgHarness{Read: base, Exists: true}
			IpsecChildCfgInstall(t, h)
			args["interface_name"], args["child_name"] = "ipsec0", "client-a"
			if res := (&WebSocketAgent{}).ipsecAddConnectionCommand(args); !res.Success {
				t.Fatalf("%s: %s", name, res.Error)
			}
			if strings.Contains(h.LastWritten, "remote_ts = 0.0.0.0/0") || strings.Count(h.LastWritten, "remote_ts = dynamic\n") != 2 {
				t.Errorf("%s:\n%s", name, h.LastWritten)
			}
			// the interface's IPv6 selector is kept for the client
			if strings.Count(h.LastWritten, "local_ts = 0.0.0.0/0, ::/0") != 2 {
				t.Errorf("%s: local selectors not taken from the interface:\n%s", name, h.LastWritten)
			}
		}
	}
}

func TestClientRemoteTS(t *testing.T) {
	for _, c := range []struct {
		requested, iface []string
		pool             bool
		want             []string
	}{
		{nil, nil, false, []string{"dynamic"}},
		{nil, []string{"10.5.0.0/24"}, false, []string{"10.5.0.0/24"}},
		{[]string{"0.0.0.0/0"}, []string{"10.5.0.0/24"}, false, []string{"0.0.0.0/0"}}, // site-to-site, asked for
		{[]string{"0.0.0.0/0", " ::/0", "192.168.5.0/24"}, nil, true, []string{"dynamic", "192.168.5.0/24"}},
		{[]string{"192.168.5.0/24"}, []string{"dynamic"}, true, []string{"192.168.5.0/24"}},
	} {
		if got := clientRemoteTS(c.requested, c.iface, c.pool); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v %v %v: %v, want %v", c.requested, c.iface, c.pool, got, c.want)
		}
	}
}

func TestReplaceCatchAllSelectors(t *testing.T) {
	const cfg = `connections {
    office {
        pools = office-pool
        children {
            office-child {
                remote_ts = dynamic
            }
            laptop {
                local_ts = 0.0.0.0/0
                remote_ts = 0.0.0.0/0, ::/0
            }
        }
    }
    branch {
        children {
            branch-child {
                remote_ts = 0.0.0.0/0
            }
        }
    }
}
pools {
    office-pool {
        addrs = 10.12.0.0/24
    }
}
`
	got, n := replaceCatchAllSelectors(cfg)
	want := strings.Replace(cfg, "remote_ts = 0.0.0.0/0, ::/0", "remote_ts = dynamic", 1)
	if n != 1 || got != want {
		t.Errorf("%d changed:\n%s", n, got)
	}
	if again, n := replaceCatchAllSelectors(got); n != 0 || again != got {
		t.Errorf("second pass changed %d", n)
	}
	if _, n := replaceCatchAllSelectors("# empty"); n != 0 {
		t.Error("file without connections changed")
	}
}
