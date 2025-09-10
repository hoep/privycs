package main

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGatewayMessage(t *testing.T) {
	msg := GatewayMessage{
		Type:      MessageTypeMetrics,
		AgentID:   "test-agent",
		Timestamp: time.Now(),
		Data: map[string]interface{}{
			"metric_type": "system",
			"cpu_usage":   45.6,
		},
		RequestID: "req-123",
	}

	// Test JSON marshaling
	data, err := json.Marshal(msg)
	require.NoError(t, err)

	// Test JSON unmarshaling
	var decoded GatewayMessage
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, msg.Type, decoded.Type)
	assert.Equal(t, msg.AgentID, decoded.AgentID)
	assert.Equal(t, msg.RequestID, decoded.RequestID)
	assert.Equal(t, msg.Data["metric_type"], decoded.Data["metric_type"])
}

func TestAuthMessage(t *testing.T) {
	auth := AuthMessage{
		AgentID:     "agent-001",
		Location:    "server-room",
		Token:       "jwt-token-here",
		Certificate: "cert-data",
	}

	data, err := json.Marshal(auth)
	require.NoError(t, err)

	var decoded AuthMessage
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, auth.AgentID, decoded.AgentID)
	assert.Equal(t, auth.Location, decoded.Location)
	assert.Equal(t, auth.Token, decoded.Token)
	assert.Equal(t, auth.Certificate, decoded.Certificate)
}

func TestMetricsMessage(t *testing.T) {
	metrics := MetricsMessage{
		MetricType: "network",
		Data: map[string]interface{}{
			"interface_name":    "eth0",
			"bytes_received":    1024000,
			"bytes_sent":        512000,
			"packets_received":  1500,
			"packets_sent":      800,
		},
	}

	data, err := json.Marshal(metrics)
	require.NoError(t, err)

	var decoded MetricsMessage
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, metrics.MetricType, decoded.MetricType)
	assert.Equal(t, metrics.Data["interface_name"], decoded.Data["interface_name"])
	assert.Equal(t, float64(1024000), decoded.Data["bytes_received"])
}

func TestCommandMessage(t *testing.T) {
	cmd := CommandMessage{
		Command: "restart_service",
		Arguments: map[string]interface{}{
			"service_name": "wireguard",
			"wait_time":    30,
		},
		Timeout: 60,
	}

	data, err := json.Marshal(cmd)
	require.NoError(t, err)

	var decoded CommandMessage
	err = json.Unmarshal(data, &decoded)
	require.NoError(t, err)

	assert.Equal(t, cmd.Command, decoded.Command)
	assert.Equal(t, cmd.Timeout, decoded.Timeout)
	assert.Equal(t, cmd.Arguments["service_name"], decoded.Arguments["service_name"])
}