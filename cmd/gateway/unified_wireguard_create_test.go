package main

import (
	"reflect"
	"testing"
)

func TestWireGuardCreateFromUnified_MapsFields(t *testing.T) {
	got, err := wireGuardCreateFromUnified(CreateUnifiedInterfaceRequest{
		Protocol:      "wireguard",
		AgentID:       "site-1",
		InterfaceName: "wg-a",
		InterfaceRole: "server",
		InterfaceMode: "server",
		ListenPort:    51900,
		Autostart:     true,
		ProtocolConfig: map[string]interface{}{
			"address":        "10.70.0.1/24",
			"dns":            []interface{}{"10.70.0.1"},
			"mtu":            float64(1380),
			"interface_name": "ignored",
			"listen_port":    float64(1),
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.AgentID != "site-1" || got.InterfaceName != "wg-a" || got.ListenPort != 51900 ||
		got.InterfaceRole != "server" || got.InterfaceMode != "server" || !got.Autostart {
		t.Fatalf("top-level fields not taken: %+v", got)
	}
	if !reflect.DeepEqual(got.Address, []string{"10.70.0.1/24"}) {
		t.Fatalf("single address not turned into a list: %v", got.Address)
	}
	if !reflect.DeepEqual(got.DNS, []string{"10.70.0.1"}) || got.MTU != 1380 {
		t.Fatalf("protocol_config fields lost: dns=%v mtu=%d", got.DNS, got.MTU)
	}
}

func TestWireGuardCreateFromUnified_AddressList(t *testing.T) {
	got, err := wireGuardCreateFromUnified(CreateUnifiedInterfaceRequest{
		AgentID: "a", InterfaceName: "wg-b",
		ProtocolConfig: map[string]interface{}{"address": []interface{}{"10.71.0.1/24", "fd71::1/64"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Address) != 2 {
		t.Fatalf("want two addresses, got %v", got.Address)
	}
}

func TestWireGuardCreateFromUnified_RejectsWrongTypes(t *testing.T) {
	_, err := wireGuardCreateFromUnified(CreateUnifiedInterfaceRequest{
		AgentID: "a", InterfaceName: "wg-c",
		ProtocolConfig: map[string]interface{}{"mtu": "large"},
	})
	if err == nil {
		t.Fatal("want an error for a string mtu")
	}
}
