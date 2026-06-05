package services

import (
	"reflect"
	"testing"
)

func TestMergeWGInterfaceUpdate_AllKeptFromExisting(t *testing.T) {
	// Empty request -> every field falls back to the existing DB value.
	ex := WGInterfaceExistingValues{
		ListenPort:             51820,
		MTU:                    1380,
		Address:                "10.0.0.1/24, fd00::1/64",
		DNS:                    "10.0.0.53, 10.0.0.54",
		InterfaceRole:          "overlay_clients",
		InterfaceMode:          "server",
		PreUp:                  "echo preup",
		PostUp:                 "iptables -A ...",
		PreDown:                "echo predown",
		PostDown:               "iptables -D ...",
		OverlayRoutingPolicy:   "strict",
		OverlayProviderIDValid: true,
		OverlayProviderID:      4242,
	}
	got := MergeWGInterfaceUpdate(WGInterfaceUpdateFields{}, ex)

	if got.ListenPort != 51820 || got.MTU != 1380 {
		t.Errorf("ints not kept: %+v", got)
	}
	// split-trim KEEPS empties; here both CSVs trim to clean elements.
	if !reflect.DeepEqual(got.Address, []string{"10.0.0.1/24", "fd00::1/64"}) {
		t.Errorf("Address = %#v", got.Address)
	}
	if !reflect.DeepEqual(got.DNS, []string{"10.0.0.53", "10.0.0.54"}) {
		t.Errorf("DNS = %#v", got.DNS)
	}
	if got.InterfaceRole != "overlay_clients" || got.InterfaceMode != "server" {
		t.Errorf("role/mode not kept: %+v", got)
	}
	if got.PreUp != "echo preup" || got.PostUp != "iptables -A ..." ||
		got.PreDown != "echo predown" || got.PostDown != "iptables -D ..." {
		t.Errorf("hooks not kept: %+v", got)
	}
	if got.OverlayRoutingPolicy != "strict" {
		t.Errorf("routing policy not kept: %q", got.OverlayRoutingPolicy)
	}
	if got.OverlayProviderInterfaceID == nil || *got.OverlayProviderInterfaceID != 4242 {
		t.Errorf("provider id not kept: %v", got.OverlayProviderInterfaceID)
	}
}

func TestMergeWGInterfaceUpdate_RequestValuesWin(t *testing.T) {
	// Fully-populated request -> nothing is overwritten by the existing values.
	pid := 7
	in := WGInterfaceUpdateFields{
		ListenPort: 12345, MTU: 1500,
		Address: []string{"192.168.1.1/24"}, DNS: []string{"1.1.1.1"},
		InterfaceRole: "routing", InterfaceMode: "client",
		PreUp: "a", PostUp: "b", PreDown: "c", PostDown: "d",
		OverlayRoutingPolicy: "loose", OverlayProviderInterfaceID: &pid,
	}
	ex := WGInterfaceExistingValues{
		ListenPort: 51820, MTU: 1380, Address: "10.0.0.1/24", DNS: "10.0.0.53",
		InterfaceRole: "server", InterfaceMode: "server", PreUp: "x", PostUp: "y",
		PreDown: "z", PostDown: "w", OverlayRoutingPolicy: "strict",
		OverlayProviderIDValid: true, OverlayProviderID: 4242,
	}
	got := MergeWGInterfaceUpdate(in, ex)
	if !reflect.DeepEqual(got, in) {
		t.Errorf("request values should win unchanged:\n got %+v\n want %+v", got, in)
	}
}

func TestMergeWGInterfaceUpdate_Quirks(t *testing.T) {
	t.Run("empty existing CSV -> request slice stays empty (guard is ex != \"\")", func(t *testing.T) {
		got := MergeWGInterfaceUpdate(WGInterfaceUpdateFields{}, WGInterfaceExistingValues{Address: "", DNS: ""})
		if got.Address != nil || got.DNS != nil {
			t.Errorf("empty existing CSV must not populate slices: %#v / %#v", got.Address, got.DNS)
		}
	})
	t.Run("split-trim PRESERVES empty elements (a,,b -> a,'',b)", func(t *testing.T) {
		got := MergeWGInterfaceUpdate(WGInterfaceUpdateFields{}, WGInterfaceExistingValues{Address: "a, ,b"})
		if !reflect.DeepEqual(got.Address, []string{"a", "", "b"}) {
			t.Errorf("Address = %#v, want [a  b] with empty middle", got.Address)
		}
	})
	t.Run("provider id invalid -> stays nil", func(t *testing.T) {
		got := MergeWGInterfaceUpdate(WGInterfaceUpdateFields{}, WGInterfaceExistingValues{OverlayProviderIDValid: false, OverlayProviderID: 99})
		if got.OverlayProviderInterfaceID != nil {
			t.Errorf("invalid provider id must stay nil, got %v", *got.OverlayProviderInterfaceID)
		}
	})
	t.Run("request slice non-empty -> existing CSV ignored", func(t *testing.T) {
		got := MergeWGInterfaceUpdate(WGInterfaceUpdateFields{Address: []string{"x"}}, WGInterfaceExistingValues{Address: "a,b"})
		if !reflect.DeepEqual(got.Address, []string{"x"}) {
			t.Errorf("Address = %#v, want [x]", got.Address)
		}
	})
}
