package system

import (
	"context"
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
	"github.com/hoep/privycs/internal/vpn-service/test_helpers"
)

func TestFirewallManager(t *testing.T) {
	manager := NewFirewallManager()
	ctx := context.Background()

	_ = ctx // Use context variable to avoid unused variable warning

	t.Run("FirewallManagerCreation", func(t *testing.T) {
		if manager == nil {
			t.Error("Expected non-nil firewall manager")
		}
	})
}

func TestFirewallRuleCreation(t *testing.T) {
	// Load test IPs dynamically
	testIPs, err := test_helpers.LoadTestIPs()
	if err != nil {
		t.Fatalf("Failed to load test IPs: %v", err)
	}

	// Create test firewall rule
	sourceIP, _ := testIPs.GetPeerIP("peer_1")
	destIP, _ := testIPs.GetPeerIP("peer_2")

	rule := &entities.FirewallRule{
		ID:              "test-rule",
		Name:            "Test Rule",
		Enabled:         true,
		Action:          entities.ActionAccept,
		Direction:       entities.DirectionInbound,
		Protocol:        entities.ProtocolTCP,
		SourceIP:        sourceIP.IP,
		DestinationIP:   destIP.IP,
		DestinationPort: 80,
		Priority:        100,
	}

	t.Run("FirewallRuleCreation", func(t *testing.T) {
		if rule == nil {
			t.Error("Expected non-nil firewall rule")
		}

		if rule.Name != "Test Rule" {
			t.Errorf("Expected rule name 'Test Rule', got '%s'", rule.Name)
		}

		if rule.Protocol != entities.ProtocolTCP {
			t.Errorf("Expected protocol TCP, got %s", rule.Protocol)
		}
	})
}

func TestSecurityPolicyCreation(t *testing.T) {
	// Create test security policy
	policy := &entities.SecurityPolicy{
		ID:                    "test-policy",
		Name:                  "Test Policy",
		InterfaceID:           "test-wg0",
		DefaultInboundAction:  entities.ActionDrop,
		DefaultOutboundAction: entities.ActionAccept,
	}

	t.Run("SecurityPolicyCreation", func(t *testing.T) {
		if policy == nil {
			t.Error("Expected non-nil security policy")
		}

		if policy.Name != "Test Policy" {
			t.Errorf("Expected policy name 'Test Policy', got '%s'", policy.Name)
		}

		if policy.DefaultInboundAction != entities.ActionDrop {
			t.Errorf("Expected default inbound action Drop, got %s", policy.DefaultInboundAction)
		}
	})
}
