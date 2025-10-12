package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// ============================================================================
// CROWDSEC COMMAND REQUEST TESTS
// ============================================================================

func TestCrowdSecCommandRequest_MarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    CrowdSecCommandRequest
		expected string
	}{
		{
			name: "block_ip command with arguments",
			input: CrowdSecCommandRequest{
				Command: "block_ip",
				Arguments: map[string]interface{}{
					"ip":       "192.168.1.100",
					"duration": "4h",
					"reason":   "malicious activity",
				},
			},
			expected: `{"command":"block_ip","arguments":{"ip":"192.168.1.100","duration":"4h","reason":"malicious activity"}}`,
		},
		{
			name: "unblock_ip command",
			input: CrowdSecCommandRequest{
				Command: "unblock_ip",
				Arguments: map[string]interface{}{
					"ip": "10.0.0.50",
				},
			},
			expected: `{"command":"unblock_ip","arguments":{"ip":"10.0.0.50"}}`,
		},
		{
			name: "get_decisions command without arguments",
			input: CrowdSecCommandRequest{
				Command:   "get_decisions",
				Arguments: nil,
			},
			expected: `{"command":"get_decisions"}`,
		},
		{
			name: "get_alerts command with limit",
			input: CrowdSecCommandRequest{
				Command: "get_alerts",
				Arguments: map[string]interface{}{
					"limit":  100,
					"offset": 0,
				},
			},
			expected: `{"command":"get_alerts","arguments":{"limit":100,"offset":0}}`,
		},
		{
			name: "command with complex arguments",
			input: CrowdSecCommandRequest{
				Command: "custom_command",
				Arguments: map[string]interface{}{
					"string":  "value",
					"number":  42,
					"boolean": true,
					"nested": map[string]interface{}{
						"key": "value",
					},
					"array": []string{"item1", "item2"},
				},
			},
			expected: `{"command":"custom_command","arguments":{"string":"value","number":42,"boolean":true,"nested":{"key":"value"},"array":["item1","item2"]}}`,
		},
		{
			name: "empty command",
			input: CrowdSecCommandRequest{
				Command:   "",
				Arguments: nil,
			},
			expected: `{"command":""}`,
		},
		{
			name: "command with empty arguments map",
			input: CrowdSecCommandRequest{
				Command:   "test_command",
				Arguments: map[string]interface{}{},
			},
			expected: `{"command":"test_command"}`,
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

func TestCrowdSecCommandRequest_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(t *testing.T, result CrowdSecCommandRequest)
		wantErr  bool
	}{
		{
			name:  "valid block_ip command",
			input: `{"command":"block_ip","arguments":{"ip":"192.168.1.100","duration":"4h","reason":"malicious activity"}}`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {
				assert.Equal(t, "block_ip", result.Command)
				require.NotNil(t, result.Arguments)
				assert.Equal(t, "192.168.1.100", result.Arguments["ip"])
				assert.Equal(t, "4h", result.Arguments["duration"])
				assert.Equal(t, "malicious activity", result.Arguments["reason"])
			},
			wantErr: false,
		},
		{
			name:  "valid unblock_ip command",
			input: `{"command":"unblock_ip","arguments":{"ip":"10.0.0.50"}}`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {
				assert.Equal(t, "unblock_ip", result.Command)
				require.NotNil(t, result.Arguments)
				assert.Equal(t, "10.0.0.50", result.Arguments["ip"])
			},
			wantErr: false,
		},
		{
			name:  "get_decisions without arguments",
			input: `{"command":"get_decisions"}`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {
				assert.Equal(t, "get_decisions", result.Command)
				assert.Nil(t, result.Arguments)
			},
			wantErr: false,
		},
		{
			name:  "get_alerts with pagination",
			input: `{"command":"get_alerts","arguments":{"limit":100,"offset":0}}`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {
				assert.Equal(t, "get_alerts", result.Command)
				require.NotNil(t, result.Arguments)
				assert.Equal(t, float64(100), result.Arguments["limit"])
				assert.Equal(t, float64(0), result.Arguments["offset"])
			},
			wantErr: false,
		},
		{
			name:  "complex arguments",
			input: `{"command":"custom_command","arguments":{"string":"value","number":42,"boolean":true,"nested":{"key":"value"},"array":["item1","item2"]}}`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {
				assert.Equal(t, "custom_command", result.Command)
				require.NotNil(t, result.Arguments)
				assert.Equal(t, "value", result.Arguments["string"])
				assert.Equal(t, float64(42), result.Arguments["number"])
				assert.Equal(t, true, result.Arguments["boolean"])
				nested, ok := result.Arguments["nested"].(map[string]interface{})
				require.True(t, ok)
				assert.Equal(t, "value", nested["key"])
			},
			wantErr: false,
		},
		{
			name:     "invalid JSON",
			input:    `{"command":"block_ip",`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {},
			wantErr:  true,
		},
		{
			name:     "empty JSON",
			input:    ``,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {},
			wantErr:  true,
		},
		{
			name:  "null arguments",
			input: `{"command":"test","arguments":null}`,
			validate: func(t *testing.T, result CrowdSecCommandRequest) {
				assert.Equal(t, "test", result.Command)
				assert.Nil(t, result.Arguments)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result CrowdSecCommandRequest
			err := json.Unmarshal([]byte(tt.input), &result)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.validate(t, result)
			}
		})
	}
}

// ============================================================================
// CROWDSEC COMMAND RESPONSE TESTS
// ============================================================================

func TestCrowdSecCommandResponse_MarshalJSON(t *testing.T) {
	errorMsg := "command execution failed"

	tests := []struct {
		name     string
		input    CrowdSecCommandResponse
		expected string
	}{
		{
			name: "success with data",
			input: CrowdSecCommandResponse{
				Success: true,
				Message: "IP blocked successfully",
				Data: map[string]interface{}{
					"ip":       "192.168.1.100",
					"duration": "4h",
					"id":       "decision_123",
				},
				Error: nil,
			},
			expected: `{"success":true,"message":"IP blocked successfully","data":{"ip":"192.168.1.100","duration":"4h","id":"decision_123"}}`,
		},
		{
			name: "success without data",
			input: CrowdSecCommandResponse{
				Success: true,
				Message: "Operation completed",
				Data:    nil,
				Error:   nil,
			},
			expected: `{"success":true,"message":"Operation completed"}`,
		},
		{
			name: "failure with error",
			input: CrowdSecCommandResponse{
				Success: false,
				Message: "Failed to block IP",
				Data:    nil,
				Error:   &errorMsg,
			},
			expected: `{"success":false,"message":"Failed to block IP","error":"command execution failed"}`,
		},
		{
			name: "success with complex data",
			input: CrowdSecCommandResponse{
				Success: true,
				Message: "Decisions retrieved",
				Data: map[string]interface{}{
					"count": 3,
					"decisions": []map[string]interface{}{
						{
							"ip":       "192.168.1.100",
							"type":     "ban",
							"duration": "4h",
						},
						{
							"ip":       "10.0.0.50",
							"type":     "captcha",
							"duration": "1h",
						},
					},
				},
				Error: nil,
			},
			expected: `{"success":true,"message":"Decisions retrieved","data":{"count":3,"decisions":[{"ip":"192.168.1.100","type":"ban","duration":"4h"},{"ip":"10.0.0.50","type":"captcha","duration":"1h"}]}}`,
		},
		{
			name: "failure with data and error",
			input: CrowdSecCommandResponse{
				Success: false,
				Message: "Partial failure",
				Data: map[string]interface{}{
					"processed": 5,
					"failed":    2,
				},
				Error: &errorMsg,
			},
			expected: `{"success":false,"message":"Partial failure","data":{"processed":5,"failed":2},"error":"command execution failed"}`,
		},
		{
			name: "empty message",
			input: CrowdSecCommandResponse{
				Success: true,
				Message: "",
				Data:    nil,
				Error:   nil,
			},
			expected: `{"success":true,"message":""}`,
		},
		{
			name: "empty data map",
			input: CrowdSecCommandResponse{
				Success: true,
				Message: "Success",
				Data:    map[string]interface{}{},
				Error:   nil,
			},
			expected: `{"success":true,"message":"Success"}`,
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

func TestCrowdSecCommandResponse_UnmarshalJSON(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		validate func(t *testing.T, result CrowdSecCommandResponse)
		wantErr  bool
	}{
		{
			name:  "valid success with data",
			input: `{"success":true,"message":"IP blocked successfully","data":{"ip":"192.168.1.100","duration":"4h","id":"decision_123"}}`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {
				assert.True(t, result.Success)
				assert.Equal(t, "IP blocked successfully", result.Message)
				require.NotNil(t, result.Data)
				assert.Equal(t, "192.168.1.100", result.Data["ip"])
				assert.Equal(t, "4h", result.Data["duration"])
				assert.Equal(t, "decision_123", result.Data["id"])
				assert.Nil(t, result.Error)
			},
			wantErr: false,
		},
		{
			name:  "valid success without data",
			input: `{"success":true,"message":"Operation completed"}`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {
				assert.True(t, result.Success)
				assert.Equal(t, "Operation completed", result.Message)
				assert.Nil(t, result.Data)
				assert.Nil(t, result.Error)
			},
			wantErr: false,
		},
		{
			name:  "valid failure with error",
			input: `{"success":false,"message":"Failed to block IP","error":"command execution failed"}`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {
				assert.False(t, result.Success)
				assert.Equal(t, "Failed to block IP", result.Message)
				assert.Nil(t, result.Data)
				require.NotNil(t, result.Error)
				assert.Equal(t, "command execution failed", *result.Error)
			},
			wantErr: false,
		},
		{
			name:  "valid complex data",
			input: `{"success":true,"message":"Decisions retrieved","data":{"count":3,"decisions":[{"ip":"192.168.1.100","type":"ban","duration":"4h"},{"ip":"10.0.0.50","type":"captcha","duration":"1h"}]}}`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {
				assert.True(t, result.Success)
				assert.Equal(t, "Decisions retrieved", result.Message)
				require.NotNil(t, result.Data)
				assert.Equal(t, float64(3), result.Data["count"])
				decisions, ok := result.Data["decisions"].([]interface{})
				require.True(t, ok)
				assert.Len(t, decisions, 2)
			},
			wantErr: false,
		},
		{
			name:  "null data and error",
			input: `{"success":true,"message":"Test","data":null,"error":null}`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {
				assert.True(t, result.Success)
				assert.Equal(t, "Test", result.Message)
				assert.Nil(t, result.Data)
				assert.Nil(t, result.Error)
			},
			wantErr: false,
		},
		{
			name:     "invalid JSON",
			input:    `{"success":true,"message":`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {},
			wantErr:  true,
		},
		{
			name:     "empty JSON",
			input:    ``,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {},
			wantErr:  true,
		},
		{
			name:  "empty data map",
			input: `{"success":true,"message":"Success","data":{}}`,
			validate: func(t *testing.T, result CrowdSecCommandResponse) {
				assert.True(t, result.Success)
				assert.Equal(t, "Success", result.Message)
				require.NotNil(t, result.Data)
				assert.Empty(t, result.Data)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var result CrowdSecCommandResponse
			err := json.Unmarshal([]byte(tt.input), &result)
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				tt.validate(t, result)
			}
		})
	}
}

// ============================================================================
// EDGE CASES AND INTEGRATION TESTS
// ============================================================================

func TestCrowdSecTypes_RoundTrip(t *testing.T) {
	t.Run("CrowdSecStatusRequest roundtrip", func(t *testing.T) {
		original := CrowdSecStatusRequest{
			Installed:      true,
			BouncerMode:    "iptables",
			ServiceRunning: true,
			IPSetSizeV4:    150,
			IPSetSizeV6:    75,
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded CrowdSecStatusRequest
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original, decoded)
	})

	t.Run("CrowdSecDecisionRequest roundtrip", func(t *testing.T) {
		duration := "4h"
		reason := "test reason"
		original := CrowdSecDecisionRequest{
			IPAddress:    "192.168.1.100",
			DecisionType: "ban",
			Duration:     &duration,
			Reason:       &reason,
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded CrowdSecDecisionRequest
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.IPAddress, decoded.IPAddress)
		assert.Equal(t, original.DecisionType, decoded.DecisionType)
		require.NotNil(t, decoded.Duration)
		assert.Equal(t, *original.Duration, *decoded.Duration)
		require.NotNil(t, decoded.Reason)
		assert.Equal(t, *original.Reason, *decoded.Reason)
	})

	t.Run("CrowdSecCommandRequest roundtrip", func(t *testing.T) {
		original := CrowdSecCommandRequest{
			Command: "block_ip",
			Arguments: map[string]interface{}{
				"ip":       "192.168.1.100",
				"duration": "4h",
			},
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded CrowdSecCommandRequest
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.Command, decoded.Command)
		assert.Equal(t, original.Arguments["ip"], decoded.Arguments["ip"])
		assert.Equal(t, original.Arguments["duration"], decoded.Arguments["duration"])
	})

	t.Run("CrowdSecCommandResponse roundtrip", func(t *testing.T) {
		errorMsg := "test error"
		original := CrowdSecCommandResponse{
			Success: true,
			Message: "success",
			Data: map[string]interface{}{
				"key": "value",
			},
			Error: &errorMsg,
		}

		data, err := json.Marshal(original)
		require.NoError(t, err)

		var decoded CrowdSecCommandResponse
		err = json.Unmarshal(data, &decoded)
		require.NoError(t, err)

		assert.Equal(t, original.Success, decoded.Success)
		assert.Equal(t, original.Message, decoded.Message)
		assert.Equal(t, original.Data["key"], decoded.Data["key"])
		require.NotNil(t, decoded.Error)
		assert.Equal(t, *original.Error, *decoded.Error)
	})
}

func TestCrowdSecTypes_NilPointerSafety(t *testing.T) {
	t.Run("CrowdSecDecisionRequest with nil pointers", func(t *testing.T) {
		req := CrowdSecDecisionRequest{
			IPAddress:    "192.168.1.100",
			DecisionType: "ban",
			Duration:     nil,
			Reason:       nil,
		}

		data, err := json.Marshal(req)
		require.NoError(t, err)
		assert.NotContains(t, string(data), "duration")
		assert.NotContains(t, string(data), "reason")
	})

	t.Run("CrowdSecCommandResponse with nil error", func(t *testing.T) {
		resp := CrowdSecCommandResponse{
			Success: true,
			Message: "success",
			Data:    nil,
			Error:   nil,
		}

		data, err := json.Marshal(resp)
		require.NoError(t, err)
		assert.NotContains(t, string(data), "error")
	})
}
