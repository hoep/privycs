package main

import (
	"testing"
)

// ucagipsecroute_ultracov_test.go -- coverage for ipsec_overlay_client_routing.go.
//
// This file exercises only the cleanly-reachable, side-effect-free code paths of
// the IPSec overlay client routing command handlers:
//
//   - The argument-validation early returns of the four *Command handlers. Each
//     handler validates its required args and returns a failing CommandResult
//     BEFORE it touches the system (no execCommand, no namespace manager, no
//     filesystem), so these paths are safe to drive with an empty
//     &WebSocketAgent{}.
//   - removeMarkRulesFromOutput, which takes the iptables `-S` output as a plain
//     string parameter and only shells out for lines that actually contain a
//     matching MARK rule. Feeding it non-matching output makes it a pure parser.
//   - The ipsecOverlayClientTableBase constant.
//
// Deliberately SKIPPED (would require root, real `ip`/`iptables`, a live
// namespace manager, or an un-injectable global execCommand):
//   setup/remove happy paths, removeAllMarkRulesForMark, removeIPRulesForTable,
//   removeIPv6RulesForTable, getVethGatewayIPForIPSecExit, and the status command
//   success path -- all of these invoke the global execCommand() directly, which
//   cannot be mocked without modifying non-test source.
//
// All top-level identifiers are prefixed UcAgIpsecRoute to avoid collisions.

// --- setupIPSecOverlayClientRoutingCommand validation -------------------------

func TestUcAgIpsecRouteSetupValidation(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name    string
		args    map[string]interface{}
		wantErr string
	}{
		{
			name:    "missing connection_id",
			args:    map[string]interface{}{},
			wantErr: "connection_id required",
		},
		{
			name:    "zero connection_id",
			args:    map[string]interface{}{"connection_id": float64(0)},
			wantErr: "connection_id required",
		},
		{
			name: "missing client_virtual_ip",
			args: map[string]interface{}{
				"connection_id": float64(5),
			},
			wantErr: "client_virtual_ip required",
		},
		{
			name: "missing exit_namespace",
			args: map[string]interface{}{
				"connection_id":     float64(5),
				"client_virtual_ip": "10.100.126.2",
			},
			wantErr: "exit_namespace required",
		},
		{
			name: "missing exit_id",
			args: map[string]interface{}{
				"connection_id":     float64(5),
				"client_virtual_ip": "10.100.126.2",
				"exit_namespace":    "DE-FRA-MV",
			},
			wantErr: "exit_id required",
		},
		{
			name: "pushed_dns present does not crash validation path",
			args: map[string]interface{}{
				"pushed_dns": []interface{}{"10.0.0.53/32", "1.1.1.1"},
			},
			wantErr: "connection_id required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := w.setupIPSecOverlayClientRoutingCommand(tt.args)
			if res == nil {
				t.Fatalf("nil CommandResult")
			}
			if res.Success {
				t.Fatalf("expected failure, got success: %+v", res)
			}
			if res.Error != tt.wantErr {
				t.Fatalf("Error=%q want %q", res.Error, tt.wantErr)
			}
		})
	}
}

// --- removeIPSecOverlayClientRoutingCommand validation ------------------------

func TestUcAgIpsecRouteRemoveValidation(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name string
		args map[string]interface{}
	}{
		{"empty args", map[string]interface{}{}},
		{"zero connection_id", map[string]interface{}{"connection_id": float64(0)}},
		{
			name: "zero connection_id with vips",
			args: map[string]interface{}{
				"connection_id":          float64(0),
				"client_virtual_ip":      "10.100.126.2",
				"client_virtual_ip_ipv6": "fd00::2",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := w.removeIPSecOverlayClientRoutingCommand(tt.args)
			if res == nil {
				t.Fatalf("nil CommandResult")
			}
			if res.Success {
				t.Fatalf("expected failure, got success: %+v", res)
			}
			if res.Error != "connection_id required" {
				t.Fatalf("Error=%q want %q", res.Error, "connection_id required")
			}
		})
	}
}

// --- updateIPSecBypassNetworksCommand validation ------------------------------

func TestUcAgIpsecRouteBypassValidation(t *testing.T) {
	w := &WebSocketAgent{}

	tests := []struct {
		name    string
		args    map[string]interface{}
		wantErr string
	}{
		{
			name:    "missing connection_id",
			args:    map[string]interface{}{},
			wantErr: "connection_id required",
		},
		{
			name: "missing client_virtual_ip",
			args: map[string]interface{}{
				"connection_id": float64(7),
			},
			wantErr: "client_virtual_ip required",
		},
		{
			name: "networks present but no vip still fails on vip",
			args: map[string]interface{}{
				"connection_id": float64(7),
				"networks":      []interface{}{"192.168.0.0/16", "2001:db8::/32"},
			},
			wantErr: "client_virtual_ip required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := w.updateIPSecBypassNetworksCommand(tt.args)
			if res == nil {
				t.Fatalf("nil CommandResult")
			}
			if res.Success {
				t.Fatalf("expected failure, got success: %+v", res)
			}
			if res.Error != tt.wantErr {
				t.Fatalf("Error=%q want %q", res.Error, tt.wantErr)
			}
		})
	}
}

// --- getIPSecOverlayClientRoutingStatusCommand validation ---------------------

func TestUcAgIpsecRouteStatusValidation(t *testing.T) {
	w := &WebSocketAgent{}

	for _, args := range []map[string]interface{}{
		{},
		{"connection_id": float64(0)},
	} {
		res := w.getIPSecOverlayClientRoutingStatusCommand(args)
		if res == nil {
			t.Fatalf("nil CommandResult")
		}
		if res.Success {
			t.Fatalf("expected failure, got success: %+v", res)
		}
		if res.Error != "connection_id required" {
			t.Fatalf("Error=%q want %q", res.Error, "connection_id required")
		}
	}
}

// --- removeMarkRulesFromOutput (pure when output has no matching MARK rules) ---

func TestUcAgIpsecRouteRemoveMarkRulesFromOutputNoMatch(t *testing.T) {
	w := &WebSocketAgent{}

	// None of these lines contain both the mark and the literal "MARK", so the
	// parser must skip every one of them and never shell out.
	output := `-P PREROUTING ACCEPT
-A PREROUTING -s 10.100.126.9 -j ACCEPT
-A PREROUTING -j CONNMARK --restore-mark
-A PREROUTING -m comment --comment "unrelated"`

	// mark that does not appear in the output above -> no line matches.
	w.removeMarkRulesFromOutput(output, "0x12f", "iptables")

	// Empty output is a no-op as well.
	w.removeMarkRulesFromOutput("", "0x12f", "ip6tables")
}

func TestUcAgIpsecRouteRemoveMarkRulesMarkPresentButNoMARKKeyword(t *testing.T) {
	w := &WebSocketAgent{}

	// Line contains the mark string but not the "MARK" target keyword, so it is
	// skipped by the `!strings.Contains(line, "MARK")` guard -> no exec.
	output := "-A PREROUTING -s 10.0.0.1 -m comment --comment 0x12f -j ACCEPT"
	w.removeMarkRulesFromOutput(output, "0x12f", "iptables")
}

// --- constant sanity ----------------------------------------------------------

func TestUcAgIpsecRouteTableBaseConstant(t *testing.T) {
	if ipsecOverlayClientTableBase != 300 {
		t.Fatalf("ipsecOverlayClientTableBase=%d want 300", ipsecOverlayClientTableBase)
	}
}
