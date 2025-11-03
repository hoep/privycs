package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// CROWDSEC STATUS REQUEST TESTS
// ============================================================================

func TestCrowdSecStatusRequest_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    CrowdSecStatusRequest
		expected string
	}{
		{
			name: "all fields populated",
			input: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "iptables",
				ServiceRunning: true,
				IPSetSizeV4:    150,
				IPSetSizeV6:    75,
			},
			expected: `{"installed":true,"bouncer_mode":"iptables","service_running":true,"ipset_size_v4":150,"ipset_size_v6":75}`,
		},
		{
			name: "service not installed",
			input: CrowdSecStatusRequest{
				Installed:      false,
				BouncerMode:    "",
				ServiceRunning: false,
				IPSetSizeV4:    0,
				IPSetSizeV6:    0,
			},
			expected: `{"installed":false,"bouncer_mode":"","service_running":false,"ipset_size_v4":0,"ipset_size_v6":0}`,
		},
		{
			name: "ipset mode",
			input: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "ipset",
				ServiceRunning: true,
				IPSetSizeV4:    500,
				IPSetSizeV6:    250,
			},
			expected: `{"installed":true,"bouncer_mode":"ipset","service_running":true,"ipset_size_v4":500,"ipset_size_v6":250}`,
		},
		{
			name: "nftables mode",
			input: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "nftables",
				ServiceRunning: true,
				IPSetSizeV4:    1000,
				IPSetSizeV6:    500,
			},
			expected: `{"installed":true,"bouncer_mode":"nftables","service_running":true,"ipset_size_v4":1000,"ipset_size_v6":500}`,
		},
		{
			name: "service installed but not running",
			input: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "iptables",
				ServiceRunning: false,
				IPSetSizeV4:    0,
				IPSetSizeV6:    0,
			},
			expected: `{"installed":true,"bouncer_mode":"iptables","service_running":false,"ipset_size_v4":0,"ipset_size_v6":0}`,
		},
		{
			name: "zero values",
			input: CrowdSecStatusRequest{
				Installed:      false,
				BouncerMode:    "",
				ServiceRunning: false,
				IPSetSizeV4:    0,
				IPSetSizeV6:    0,
			},
			expected: `{"installed":false,"bouncer_mode":"","service_running":false,"ipset_size_v4":0,"ipset_size_v6":0}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := json.Marshal(tt.input)
			require.NoError(t, err)
			assert.JSONEq(t, tt.expected, string(result))
		})
	}
}

func TestCrowdSecStatusRequest_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected CrowdSecStatusRequest
		wantErr  bool
	}{
		{
			name:  "valid full JSON",
			input: `{"installed":true,"bouncer_mode":"iptables","service_running":true,"ipset_size_v4":150,"ipset_size_v6":75}`,
			expected: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "iptables",
				ServiceRunning: true,
				IPSetSizeV4:    150,
				IPSetSizeV6:    75,
			},
			wantErr: false,
		},
		{
			name:  "valid ipset mode",
			input: `{"installed":true,"bouncer_mode":"ipset","service_running":true,"ipset_size_v4":500,"ipset_size_v6":250}`,
			expected: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "ipset",
				ServiceRunning: true,
				IPSetSizeV4:    500,
				IPSetSizeV6:    250,
			},
			wantErr: false,
		},
		{
			name:  "valid nftables mode",
			input: `{"installed":true,"bouncer_mode":"nftables","service_running":true,"ipset_size_v4":1000,"ipset_size_v6":500}`,
			expected: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "nftables",
				ServiceRunning: true,
				IPSetSizeV4:    1000,
				IPSetSizeV6:    500,
			},
			wantErr: false,
		},
		{
			name:  "not installed",
			input: `{"installed":false,"bouncer_mode":"","service_running":false,"ipset_size_v4":0,"ipset_size_v6":0}`,
			expected: CrowdSecStatusRequest{
				Installed:      false,
				BouncerMode:    "",
				ServiceRunning: false,
				IPSetSizeV4:    0,
				IPSetSizeV6:    0,
			},
			wantErr: false,
		},
		{
			name:     "invalid JSON",
			input:    `{"installed":true,"bouncer_mode":`,
			expected: CrowdSecStatusRequest{},
			wantErr:  true,
		},
		{
			name:     "empty JSON",
			input:    ``,
			expected: CrowdSecStatusRequest{},
			wantErr:  true,
		},
		{
			name:  "partial JSON with defaults",
			input: `{"installed":true}`,
			expected: CrowdSecStatusRequest{
				Installed:      true,
				BouncerMode:    "",
				ServiceRunning: false,
				IPSetSizeV4:    0,
				IPSetSizeV6:    0,
			},
			wantErr: false,
		},
		{
			name:  "wrong types coerced",
			input: `{"installed":"true","bouncer_mode":"iptables","service_running":"true","ipset_size_v4":"150","ipset_size_v6":"75"}`,
			expected: CrowdSecStatusRequest{
				Installed:      false,
				BouncerMode:    "iptables",
				ServiceRunning: false,
				IPSetSizeV4:    0,
				IPSetSizeV6:    0,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result CrowdSecStatusRequest
			err := json.Unmarshal([]byte(tt.input), &result)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected, result)
			}
		})
	}
}

// ============================================================================
// CROWDSEC DECISION REQUEST TESTS
// ============================================================================

func TestCrowdSecDecisionRequest_MarshalJSON(t *testing.T) {
	duration := "4h"
	reason := "brute force attack detected"

	tests := []struct {
		name     string
		input    CrowdSecDecisionRequest
		expected string
	}{
		{
			name: "ban with duration and reason",
			input: CrowdSecDecisionRequest{
				IPAddress:    "192.168.1.100",
				DecisionType: "ban",
				Duration:     &duration,
				Reason:       &reason,
			},
			expected: `{"ip_address":"192.168.1.100","decision_type":"ban","duration":"4h","reason":"brute force attack detected"}`,
		},
		{
			name: "ban without optional fields",
			input: CrowdSecDecisionRequest{
				IPAddress:    "10.0.0.50",
				DecisionType: "ban",
				Duration:     nil,
				Reason:       nil,
			},
			expected: `{"ip_address":"10.0.0.50","decision_type":"ban"}`,
		},
		{
			name: "captcha decision",
			input: CrowdSecDecisionRequest{
				IPAddress:    "172.16.0.10",
				DecisionType: "captcha",
				Duration:     &duration,
				Reason:       nil,
			},
			expected: `{"ip_address":"172.16.0.10","decision_type":"captcha","duration":"4h"}`,
		},
		{
			name: "throttle decision",
			input: CrowdSecDecisionRequest{
				IPAddress:    "203.0.113.42",
				DecisionType: "throttle",
				Duration:     nil,
				Reason:       &reason,
			},
			expected: `{"ip_address":"203.0.113.42","decision_type":"throttle","reason":"brute force attack detected"}`,
		},
		{
			name: "IPv6 address",
			input: CrowdSecDecisionRequest{
				IPAddress:    "2001:db8::1",
				DecisionType: "ban",
				Duration:     &duration,
				Reason:       &reason,
			},
			expected: `{"ip_address":"2001:db8::1","decision_type":"ban","duration":"4h","reason":"brute force attack detected"}`,
		},
		{
			name: "empty strings",
			input: CrowdSecDecisionRequest{
				IPAddress:    "",
				DecisionType: "",
				Duration:     nil,
				Reason:       nil,
			},
			expected: `{"ip_address":"","decision_type":""}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := json.Marshal(tt.input)
			require.NoError(t, err)
			assert.JSONEq(t, tt.expected, string(result))
		})
	}
}

func TestCrowdSecDecisionRequest_UnmarshalJSON(t *testing.T) {
	duration := "4h"
	reason := "brute force attack detected"

	tests := []struct {
		name     string
		input    string
		expected CrowdSecDecisionRequest
		wantErr  bool
	}{
		{
			name:  "valid ban with all fields",
			input: `{"ip_address":"192.168.1.100","decision_type":"ban","duration":"4h","reason":"brute force attack detected"}`,
			expected: CrowdSecDecisionRequest{
				IPAddress:    "192.168.1.100",
				DecisionType: "ban",
				Duration:     &duration,
				Reason:       &reason,
			},
			wantErr: false,
		},
		{
			name:  "valid ban without optional fields",
			input: `{"ip_address":"10.0.0.50","decision_type":"ban"}`,
			expected: CrowdSecDecisionRequest{
				IPAddress:    "10.0.0.50",
				DecisionType: "ban",
				Duration:     nil,
				Reason:       nil,
			},
			wantErr: false,
		},
		{
			name:  "valid captcha",
			input: `{"ip_address":"172.16.0.10","decision_type":"captcha","duration":"2h"}`,
			expected: CrowdSecDecisionRequest{
				IPAddress:    "172.16.0.10",
				DecisionType: "captcha",
				Duration:     stringPtr("2h"),
				Reason:       nil,
			},
			wantErr: false,
		},
		{
			name:  "valid throttle",
			input: `{"ip_address":"203.0.113.42","decision_type":"throttle","reason":"rate limit exceeded"}`,
			expected: CrowdSecDecisionRequest{
				IPAddress:    "203.0.113.42",
				DecisionType: "throttle",
				Duration:     nil,
				Reason:       stringPtr("rate limit exceeded"),
			},
			wantErr: false,
		},
		{
			name:  "IPv6 address",
			input: `{"ip_address":"2001:db8::1","decision_type":"ban","duration":"24h"}`,
			expected: CrowdSecDecisionRequest{
				IPAddress:    "2001:db8::1",
				DecisionType: "ban",
				Duration:     stringPtr("24h"),
				Reason:       nil,
			},
			wantErr: false,
		},
		{
			name:     "invalid JSON",
			input:    `{"ip_address":"192.168.1.100",`,
			expected: CrowdSecDecisionRequest{},
			wantErr:  true,
		},
		{
			name:     "empty JSON",
			input:    ``,
			expected: CrowdSecDecisionRequest{},
			wantErr:  true,
		},
		{
			name:  "null optional fields",
			input: `{"ip_address":"10.0.0.1","decision_type":"ban","duration":null,"reason":null}`,
			expected: CrowdSecDecisionRequest{
				IPAddress:    "10.0.0.1",
				DecisionType: "ban",
				Duration:     nil,
				Reason:       nil,
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result CrowdSecDecisionRequest
			err := json.Unmarshal([]byte(tt.input), &result)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tt.expected.IPAddress, result.IPAddress)
				assert.Equal(t, tt.expected.DecisionType, result.DecisionType)
				if tt.expected.Duration != nil {
					require.NotNil(t, result.Duration)
					assert.Equal(t, *tt.expected.Duration, *result.Duration)
				} else {
					assert.Nil(t, result.Duration)
				}
				if tt.expected.Reason != nil {
					require.NotNil(t, result.Reason)
					assert.Equal(t, *tt.expected.Reason, *result.Reason)
				} else {
					assert.Nil(t, result.Reason)
				}
			}
		})
	}
}

// ============================================================================
// HELPER FUNCTIONS
// ============================================================================

// stringPtr is defined in crowdsec_whitelist_websocket.go
