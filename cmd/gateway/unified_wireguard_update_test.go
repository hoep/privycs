package main

import (
	"reflect"
	"testing"
)

func TestWireGuardUpdateBody_PortOnlyKeepsTheRest(t *testing.T) {
	port := 51895
	got := wireGuardUpdateBody(UpdateUnifiedInterfaceRequest{ListenPort: &port}, true, "office")
	want := map[string]interface{}{"listen_port": 51895, "autostart": true, "description": "office"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("a port change must send only the port plus the stored autostart and description:\n got %v\nwant %v", got, want)
	}
}

func TestWireGuardUpdateBody_SentValuesWin(t *testing.T) {
	off, name := false, "wg-new"
	got := wireGuardUpdateBody(UpdateUnifiedInterfaceRequest{
		Autostart:     &off,
		InterfaceName: &name,
		ProtocolConfig: map[string]interface{}{
			"address":     "10.80.0.1/24",
			"mtu":         float64(1380),
			"description": "new text",
		},
	}, true, "old text")
	if got["autostart"] != false || got["interface_name"] != "wg-new" || got["description"] != "new text" || got["mtu"] != float64(1380) {
		t.Fatalf("sent values must be used: %v", got)
	}
	if !reflect.DeepEqual(got["address"], []string{"10.80.0.1/24"}) {
		t.Fatalf("a single address must become a list: %v", got["address"])
	}
	if _, ok := got["listen_port"]; ok {
		t.Fatal("a port that was not sent must not be sent")
	}
}
