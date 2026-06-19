package main

import (
	"encoding/json"
	"testing"
)

// TestApplySecurityMetricsConfig exercises the pure validation/mapping logic of
// applySecurityMetricsConfig: it parses the desired-state JSON, enforces the
// documented 5-300 second interval range, and returns a changesApplied map that
// echoes interval_sec and enabled. The securityMetricsCollector is left nil,
// which makes UpdateSecurityMetricsInterval a safe no-op, so no system side
// effects occur during the test.
func TestApplySecurityMetricsConfig(t *testing.T) {
	tests := []struct {
		name        string
		desired     string
		wantErr     bool
		wantChanges map[string]interface{}
	}{
		{
			name:    "valid mid-range interval enabled",
			desired: `{"enabled":true,"interval_sec":60}`,
			wantErr: false,
			wantChanges: map[string]interface{}{
				"interval_sec": 60,
				"enabled":      true,
			},
		},
		{
			name:    "valid lower boundary 5 disabled",
			desired: `{"enabled":false,"interval_sec":5}`,
			wantErr: false,
			wantChanges: map[string]interface{}{
				"interval_sec": 5,
				"enabled":      false,
			},
		},
		{
			name:    "valid upper boundary 300",
			desired: `{"enabled":true,"interval_sec":300}`,
			wantErr: false,
			wantChanges: map[string]interface{}{
				"interval_sec": 300,
				"enabled":      true,
			},
		},
		{
			name:    "interval below minimum 4 rejected",
			desired: `{"enabled":true,"interval_sec":4}`,
			wantErr: true,
		},
		{
			name:    "interval above maximum 301 rejected",
			desired: `{"enabled":true,"interval_sec":301}`,
			wantErr: true,
		},
		{
			name:    "missing interval_sec defaults to zero and is rejected",
			desired: `{"enabled":true}`,
			wantErr: true,
		},
		{
			name:    "malformed json rejected",
			desired: `{"enabled":true,"interval_sec":}`,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// config is non-nil so the nil-collector branch of
			// UpdateSecurityMetricsInterval (which reads w.config.AgentID) is safe.
			w := &WebSocketAgent{config: &GatewayClientConfig{}}
			changes, err := w.applySecurityMetricsConfig(json.RawMessage(tt.desired))

			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (changes=%v)", changes)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			gotInterval, ok := changes["interval_sec"].(int)
			if !ok {
				t.Fatalf("interval_sec missing or not int: %#v", changes["interval_sec"])
			}
			wantInterval := tt.wantChanges["interval_sec"].(int)
			if gotInterval != wantInterval {
				t.Errorf("interval_sec = %d, want %d", gotInterval, wantInterval)
			}

			gotEnabled, ok := changes["enabled"].(bool)
			if !ok {
				t.Fatalf("enabled missing or not bool: %#v", changes["enabled"])
			}
			wantEnabled := tt.wantChanges["enabled"].(bool)
			if gotEnabled != wantEnabled {
				t.Errorf("enabled = %v, want %v", gotEnabled, wantEnabled)
			}
		})
	}
}

// TestHandleConfigAppliedFirewallBaseline verifies that handleConfigApplied
// stores the firewall baseline into lastFirewallAppliedState for the
// firewall_config module, accepting the applied_config in any of the three
// supported wire forms (map, raw string, json.RawMessage). The stored bytes
// must be valid JSON equal to the input payload.
func TestHandleConfigAppliedFirewallBaseline(t *testing.T) {
	const payload = `{"rules":["-A INPUT -j ACCEPT"]}`

	tests := []struct {
		name    string
		applied interface{}
	}{
		{
			name:    "applied_config as map",
			applied: map[string]interface{}{"rules": []interface{}{"-A INPUT -j ACCEPT"}},
		},
		{
			name:    "applied_config as string",
			applied: payload,
		},
		{
			name:    "applied_config as json.RawMessage",
			applied: json.RawMessage(payload),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &WebSocketAgent{config: &GatewayClientConfig{}}
			msg := GatewayMessage{
				Data: map[string]interface{}{
					"module_name":    "firewall_config",
					"applied_config": tt.applied,
				},
			}
			w.handleConfigApplied(msg)

			if w.lastFirewallAppliedState == nil {
				t.Fatal("expected lastFirewallAppliedState to be set, got nil")
			}

			// Stored bytes must be valid JSON describing the same payload.
			var got map[string]interface{}
			if err := json.Unmarshal(w.lastFirewallAppliedState, &got); err != nil {
				t.Fatalf("stored baseline is not valid JSON: %v (raw=%q)", err, string(w.lastFirewallAppliedState))
			}
			rules, ok := got["rules"].([]interface{})
			if !ok || len(rules) != 1 || rules[0] != "-A INPUT -j ACCEPT" {
				t.Errorf("unexpected stored baseline content: %#v", got)
			}
		})
	}
}

// TestHandleConfigAppliedNonFirewall verifies that non-firewall modules do NOT
// populate lastFirewallAppliedState (it is reserved for firewall drift
// detection), and that the handler does not panic. security_metrics_config with
// a positive interval is exercised with a nil collector so the interval-update
// path runs as a safe no-op.
func TestHandleConfigAppliedNonFirewall(t *testing.T) {
	tests := []struct {
		name       string
		moduleName string
		applied    interface{}
	}{
		{
			name:       "system_config does not touch firewall baseline",
			moduleName: "system_config",
			applied:    map[string]interface{}{"sysctl": map[string]interface{}{"fs.file-max": 100000}},
		},
		{
			name:       "security_metrics_config with positive interval",
			moduleName: "security_metrics_config",
			applied:    map[string]interface{}{"enabled": true, "interval_sec": 30},
		},
		{
			name:       "security_metrics_config with zero interval is ignored",
			moduleName: "security_metrics_config",
			applied:    map[string]interface{}{"enabled": true, "interval_sec": 0},
		},
		{
			name:       "unknown module logs but stores nothing",
			moduleName: "some_future_module",
			applied:    map[string]interface{}{"foo": "bar"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &WebSocketAgent{config: &GatewayClientConfig{}}
			msg := GatewayMessage{
				Data: map[string]interface{}{
					"module_name":    tt.moduleName,
					"applied_config": tt.applied,
				},
			}
			w.handleConfigApplied(msg)

			if w.lastFirewallAppliedState != nil {
				t.Errorf("non-firewall module %q must not set lastFirewallAppliedState, got %q",
					tt.moduleName, string(w.lastFirewallAppliedState))
			}
		})
	}
}

// TestHandleConfigAppliedMissingFields verifies the early-return guards:
// missing module_name, missing applied_config, or an unsupported applied_config
// type must all be handled without panicking and without mutating state.
func TestHandleConfigAppliedMissingFields(t *testing.T) {
	tests := []struct {
		name string
		data map[string]interface{}
	}{
		{
			name: "missing module_name",
			data: map[string]interface{}{
				"applied_config": map[string]interface{}{"rules": []interface{}{}},
			},
		},
		{
			name: "module_name wrong type",
			data: map[string]interface{}{
				"module_name":    123,
				"applied_config": map[string]interface{}{"rules": []interface{}{}},
			},
		},
		{
			name: "missing applied_config",
			data: map[string]interface{}{
				"module_name": "firewall_config",
			},
		},
		{
			name: "unsupported applied_config type",
			data: map[string]interface{}{
				"module_name":    "firewall_config",
				"applied_config": 42, // int -> falls through to default branch
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &WebSocketAgent{}
			// Must not panic.
			w.handleConfigApplied(GatewayMessage{Data: tt.data})

			if w.lastFirewallAppliedState != nil {
				t.Errorf("expected no baseline stored on guard path, got %q", string(w.lastFirewallAppliedState))
			}
		})
	}
}
