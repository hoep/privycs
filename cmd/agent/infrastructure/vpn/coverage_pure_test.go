package vpn

import (
	"testing"
)

// --- agent_vpn_manager_stats.go pure parsers ---

func TestIsHandshakeActive(t *testing.T) {
	avm := &AgentVPNManager{}

	cases := []struct {
		name string
		in   string
		want bool
	}{
		{"now", "now", true},
		{"seconds ago", "42 seconds ago", true},
		{"single second ago", "1 second ago", true},
		{"one minute ago active", "1 minute ago", true},
		{"five minutes ago active", "5 minutes ago", true},
		{"six minutes ago inactive", "6 minutes ago", false},
		{"hours ago inactive", "2 hours ago", false},
		{"days ago inactive", "3 days ago", false},
		{"empty inactive", "", false},
		{"unparseable minute count", "many minutes ago", false},
		{"mixed case still active", "10 Seconds Ago", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := avm.isHandshakeActive(c.in); got != c.want {
				t.Errorf("isHandshakeActive(%q) = %v, want %v", c.in, got, c.want)
			}
		})
	}
}

func TestParseDataSize(t *testing.T) {
	avm := &AgentVPNManager{}

	cases := []struct {
		name string
		in   string
		want int64
	}{
		{"bytes", "512 B received", 512},
		{"kib", "1 KiB sent", 1024},
		{"mib", "2 MiB received", 2 * 1024 * 1024},
		{"gib", "1 GiB sent", 1024 * 1024 * 1024},
		{"kb decimal", "1 kB received", 1000},
		{"mb decimal", "1 MB sent", 1000 * 1000},
		{"gb decimal", "1 GB received", 1000 * 1000 * 1000},
		{"fractional mib", "1.5 MiB received", int64(1.5 * float64(1024*1024))},
		{"unknown unit", "10 XiB received", 0},
		{"missing unit", "10 received", 0},
		{"non numeric", "abc MiB received", 0},
		{"empty", "", 0},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := avm.parseDataSize(c.in); got != c.want {
				t.Errorf("parseDataSize(%q) = %d, want %d", c.in, got, c.want)
			}
		})
	}
}

func TestParseTransferLine(t *testing.T) {
	avm := &AgentVPNManager{}

	t.Run("both received and sent", func(t *testing.T) {
		rx, tx := avm.parseTransferLine("1.47 MiB received, 1.34 MiB sent")
		mib := float64(1024 * 1024)
		rxVal := 1.47
		txVal := 1.34
		wantRx := int64(rxVal * mib)
		wantTx := int64(txVal * mib)
		if rx != wantRx {
			t.Errorf("rx = %d, want %d", rx, wantRx)
		}
		if tx != wantTx {
			t.Errorf("tx = %d, want %d", tx, wantTx)
		}
	})

	t.Run("only received", func(t *testing.T) {
		rx, tx := avm.parseTransferLine("100 B received")
		if rx != 100 {
			t.Errorf("rx = %d, want 100", rx)
		}
		if tx != 0 {
			t.Errorf("tx = %d, want 0", tx)
		}
	})

	t.Run("empty", func(t *testing.T) {
		rx, tx := avm.parseTransferLine("")
		if rx != 0 || tx != 0 {
			t.Errorf("expected 0,0 got %d,%d", rx, tx)
		}
	})
}
