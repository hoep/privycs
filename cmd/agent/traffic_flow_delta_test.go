package main

import "testing"

// Cumulative conntrack counters become per-cycle deltas; a long connection
// is no longer counted again in every report.
func TestToByteDeltas(t *testing.T) {
	c := &TrafficFlowCollector{}
	conn := func(sport int, rx, tx int64) TrafficFlow {
		return TrafficFlow{Protocol: "tcp", SrcIP: "10.9.0.16", SrcPort: sport, DstIP: "192.168.40.5", DstPort: 443, RxBytes: rx, TxBytes: tx}
	}

	first := c.toByteDeltas([]TrafficFlow{conn(50000, 1000, 200)})
	if first[0].RxBytes != 1000 || first[0].TxBytes != 200 {
		t.Fatalf("first sight counts in full, got %+v", first[0])
	}

	second := c.toByteDeltas([]TrafficFlow{conn(50000, 1500, 260), conn(50001, 70, 7)})
	if second[0].RxBytes != 500 || second[0].TxBytes != 60 {
		t.Errorf("open connection must report only the increase, got %+v", second[0])
	}
	if second[1].RxBytes != 70 || second[1].TxBytes != 7 {
		t.Errorf("new connection on another source port counts in full, got %+v", second[1])
	}

	// Same tuple, counter went down: a new connection reusing the tuple.
	third := c.toByteDeltas([]TrafficFlow{conn(50000, 40, 4)})
	if third[0].RxBytes != 40 || third[0].TxBytes != 4 {
		t.Errorf("reset counter counts in full, got %+v", third[0])
	}
	if _, ok := c.lastCounters[connectionKey{"tcp", "10.9.0.16", 50001, "192.168.40.5", 443}]; ok {
		t.Error("closed connections must be forgotten")
	}
}

func TestParseConntrackLine_ReadsSourcePort(t *testing.T) {
	line := "ipv4 2 tcp 6 431999 ESTABLISHED src=10.9.0.16 dst=192.168.40.5 sport=50000 dport=443 packets=5 bytes=900 src=192.168.40.5 dst=10.9.0.16 sport=443 dport=50000 packets=4 bytes=3000 [ASSURED] mark=0 use=1"
	f := (&TrafficFlowCollector{}).parseConntrackLine(line)
	if f == nil || f.SrcPort != 50000 || f.DstPort != 443 {
		t.Fatalf("got %+v", f)
	}
}
