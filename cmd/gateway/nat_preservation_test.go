package main

import (
	"testing"

	"github.com/hoep/privycs/internal/vpn-service/domain/entities"
)

// TestDetectNATFromPostUp_IPv4Only tests IPv4-only NAT detection
func TestDetectNATFromPostUp_IPv4Only(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"sysctl -w net.ipv4.ip_forward=1",
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
		"iptables -A FORWARD -i wg0 -j ACCEPT",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if !detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT to be detected")
	}
	if detection.HasIPv6NAT {
		t.Error("Expected IPv6 NAT to NOT be detected")
	}
	if detection.ExternalInterface != "eth0" {
		t.Errorf("Expected external interface 'eth0', got '%s'", detection.ExternalInterface)
	}
	if len(detection.IPv4NATRules) != 1 {
		t.Errorf("Expected 1 IPv4 NAT rule, got %d", len(detection.IPv4NATRules))
	}
	if len(detection.IPv6NATRules) != 0 {
		t.Errorf("Expected 0 IPv6 NAT rules, got %d", len(detection.IPv6NATRules))
	}
}

// TestDetectNATFromPostUp_IPv6Only tests IPv6-only NAT detection
func TestDetectNATFromPostUp_IPv6Only(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"sysctl -w net.ipv6.conf.all.forwarding=1",
		"ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE",
		"ip6tables -A FORWARD -i wg0 -j ACCEPT",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT to NOT be detected")
	}
	if !detection.HasIPv6NAT {
		t.Error("Expected IPv6 NAT to be detected")
	}
	if detection.ExternalInterface != "eth0" {
		t.Errorf("Expected external interface 'eth0', got '%s'", detection.ExternalInterface)
	}
	if len(detection.IPv4NATRules) != 0 {
		t.Errorf("Expected 0 IPv4 NAT rules, got %d", len(detection.IPv4NATRules))
	}
	if len(detection.IPv6NATRules) != 1 {
		t.Errorf("Expected 1 IPv6 NAT rule, got %d", len(detection.IPv6NATRules))
	}
}

// TestDetectNATFromPostUp_DualStack tests dual-stack NAT detection
func TestDetectNATFromPostUp_DualStack(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"sysctl -w net.ipv4.ip_forward=1",
		"sysctl -w net.ipv6.conf.all.forwarding=1",
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
		"ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if !detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT to be detected")
	}
	if !detection.HasIPv6NAT {
		t.Error("Expected IPv6 NAT to be detected")
	}
	if detection.ExternalInterface != "eth0" {
		t.Errorf("Expected external interface 'eth0', got '%s'", detection.ExternalInterface)
	}
	if len(detection.IPv4NATRules) != 1 {
		t.Errorf("Expected 1 IPv4 NAT rule, got %d", len(detection.IPv4NATRules))
	}
	if len(detection.IPv6NATRules) != 1 {
		t.Errorf("Expected 1 IPv6 NAT rule, got %d", len(detection.IPv6NATRules))
	}
}

// TestDetectNATFromPostUp_NoNAT tests detection with no NAT configured
func TestDetectNATFromPostUp_NoNAT(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"sysctl -w net.ipv4.ip_forward=1",
		"iptables -A FORWARD -i wg0 -j ACCEPT",
		"iptables -A FORWARD -o wg0 -j ACCEPT",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT to NOT be detected")
	}
	if detection.HasIPv6NAT {
		t.Error("Expected IPv6 NAT to NOT be detected")
	}
	if detection.ExternalInterface != "" {
		t.Errorf("Expected empty external interface, got '%s'", detection.ExternalInterface)
	}
	if len(detection.IPv4NATRules) != 0 {
		t.Errorf("Expected 0 IPv4 NAT rules, got %d", len(detection.IPv4NATRules))
	}
	if len(detection.IPv6NATRules) != 0 {
		t.Errorf("Expected 0 IPv6 NAT rules, got %d", len(detection.IPv6NATRules))
	}
}

// TestDetectNATFromPostUp_SNAT tests SNAT rule detection
func TestDetectNATFromPostUp_SNAT(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j SNAT --to-source 203.0.113.5",
		"ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j SNAT --to-source 2001:db8::5",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if !detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT (SNAT) to be detected")
	}
	if !detection.HasIPv6NAT {
		t.Error("Expected IPv6 NAT (SNAT) to be detected")
	}
	if detection.ExternalInterface != "eth0" {
		t.Errorf("Expected external interface 'eth0', got '%s'", detection.ExternalInterface)
	}
}

// TestDetectNATFromPostUp_MultipleInterfaces tests detection with multiple interfaces
func TestDetectNATFromPostUp_MultipleInterfaces(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
		"iptables -t nat -A POSTROUTING -s 10.9.0.0/24 -o eth1 -j MASQUERADE",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if !detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT to be detected")
	}
	// First interface should be detected
	if detection.ExternalInterface != "eth0" {
		t.Errorf("Expected external interface 'eth0' (first detected), got '%s'", detection.ExternalInterface)
	}
	if len(detection.IPv4NATRules) != 2 {
		t.Errorf("Expected 2 IPv4 NAT rules, got %d", len(detection.IPv4NATRules))
	}
}

// TestDetectNATFromPostUp_CascadedNAT tests NAT detection with WireGuard interface
func TestDetectNATFromPostUp_CascadedNAT(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o wg1 -j MASQUERADE",
		"ip6tables -t nat -A POSTROUTING -s fd00::/64 -o wg1 -j MASQUERADE",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if !detection.HasIPv4NAT {
		t.Error("Expected IPv4 NAT to be detected")
	}
	if !detection.HasIPv6NAT {
		t.Error("Expected IPv6 NAT to be detected")
	}
	if detection.ExternalInterface != "wg1" {
		t.Errorf("Expected external interface 'wg1' (cascaded NAT), got '%s'", detection.ExternalInterface)
	}
}

// TestPreserveNATConfig_WithExplicitConfig tests preservation with user override
func TestPreserveNATConfig_WithExplicitConfig(t *testing.T) {
	service := NewNATPreservationService()
	existingPostUp := []string{
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
	}

	updateRequest := &InterfaceUpdateRequest{
		NATConfig: &NATConfigRequest{
			EnableIPv6NAT:     true,
			ExternalInterface: "eth1",
		},
	}

	preserved := service.PreserveNATConfig(existingPostUp, updateRequest)

	if preserved == nil {
		t.Fatal("Expected preserved config, got nil")
	}
	if !preserved.EnableIPv6NAT {
		t.Error("Expected IPv6 NAT to be enabled (user override)")
	}
	if preserved.ExternalInterface != "eth1" {
		t.Error("Expected external interface 'eth1' (user override)")
	}
}

// TestPreserveNATConfig_AutoDetection tests automatic NAT preservation
func TestPreserveNATConfig_AutoDetection(t *testing.T) {
	service := NewNATPreservationService()
	existingPostUp := []string{
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
		"ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE",
	}

	updateRequest := &InterfaceUpdateRequest{
		// No NAT config provided - should auto-detect
	}

	preserved := service.PreserveNATConfig(existingPostUp, updateRequest)

	if preserved == nil {
		t.Fatal("Expected preserved config from detection, got nil")
	}
	if !preserved.EnableIPv4NAT {
		t.Error("Expected IPv4 NAT to be detected and preserved")
	}
	if !preserved.EnableIPv6NAT {
		t.Error("Expected IPv6 NAT to be detected and preserved")
	}
	if preserved.ExternalInterface != "eth0" {
		t.Error("Expected external interface 'eth0' from detection")
	}
}

// TestPreserveNATConfig_NoNAT tests preservation when no NAT exists
func TestPreserveNATConfig_NoNAT(t *testing.T) {
	service := NewNATPreservationService()
	existingPostUp := []string{
		"sysctl -w net.ipv4.ip_forward=1",
		"iptables -A FORWARD -i wg0 -j ACCEPT",
	}

	updateRequest := &InterfaceUpdateRequest{}

	preserved := service.PreserveNATConfig(existingPostUp, updateRequest)

	if preserved != nil {
		t.Error("Expected nil preserved config when no NAT detected")
	}
}

// TestUpdateNATConfigFromDetection tests NAT config update
func TestUpdateNATConfigFromDetection(t *testing.T) {
	service := NewNATPreservationService()

	detection := &NATDetection{
		HasIPv4NAT:        true,
		HasIPv6NAT:        true,
		ExternalInterface: "eth0",
	}

	natConfig := service.UpdateNATConfigFromDetection(nil, detection)

	if natConfig == nil {
		t.Fatal("Expected natConfig to be created, got nil")
	}
	if !natConfig.EnableIPv4NAT {
		t.Error("Expected EnableIPv4NAT to be true")
	}
	if !natConfig.EnableIPv6NAT {
		t.Error("Expected EnableIPv6NAT to be true")
	}
	if natConfig.ExternalInterface != "eth0" {
		t.Errorf("Expected ExternalInterface 'eth0', got '%s'", natConfig.ExternalInterface)
	}
}

// TestUpdateNATConfigFromDetection_ExistingConfig tests updating existing config
func TestUpdateNATConfigFromDetection_ExistingConfig(t *testing.T) {
	service := NewNATPreservationService()

	existingConfig := &entities.NATConfig{
		EnableIPv4NAT:     true,
		EnableIPv6NAT:     false,
		ExternalInterface: "eth1",
	}

	detection := &NATDetection{
		HasIPv4NAT:        true,
		HasIPv6NAT:        true,
		ExternalInterface: "eth0",
	}

	updated := service.UpdateNATConfigFromDetection(existingConfig, detection)

	if updated != existingConfig {
		t.Error("Expected same config instance to be updated")
	}
	if !updated.EnableIPv6NAT {
		t.Error("Expected EnableIPv6NAT to be updated to true")
	}
	if updated.ExternalInterface != "eth0" {
		t.Errorf("Expected ExternalInterface to be updated to 'eth0', got '%s'", updated.ExternalInterface)
	}
}

// TestGetNATDetectionResponse tests API response generation
func TestGetNATDetectionResponse(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"iptables -t nat -A POSTROUTING -s 10.8.0.0/24 -o eth0 -j MASQUERADE",
		"ip6tables -t nat -A POSTROUTING -s fd00::/64 -o eth0 -j MASQUERADE",
	}

	response := service.GetNATDetectionResponse(postUp)

	if response["hasIPv4NAT"] != true {
		t.Error("Expected hasIPv4NAT to be true in response")
	}
	if response["hasIPv6NAT"] != true {
		t.Error("Expected hasIPv6NAT to be true in response")
	}
	if response["externalInterface"] != "eth0" {
		t.Errorf("Expected externalInterface 'eth0' in response, got '%v'", response["externalInterface"])
	}

	ipv4Rules, ok := response["ipv4NATRules"].([]string)
	if !ok || len(ipv4Rules) != 1 {
		t.Error("Expected 1 IPv4 NAT rule in response")
	}

	ipv6Rules, ok := response["ipv6NATRules"].([]string)
	if !ok || len(ipv6Rules) != 1 {
		t.Error("Expected 1 IPv6 NAT rule in response")
	}
}

// TestDetectNATFromPostUp_EmptyCommands tests detection with empty command list
func TestDetectNATFromPostUp_EmptyCommands(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{}

	detection := service.DetectNATFromPostUp(postUp)

	if detection.HasIPv4NAT || detection.HasIPv6NAT {
		t.Error("Expected no NAT detection for empty commands")
	}
	if len(detection.IPv4NATRules) != 0 || len(detection.IPv6NATRules) != 0 {
		t.Error("Expected empty NAT rules for empty commands")
	}
}

// TestDetectNATFromPostUp_WhitespaceOnly tests detection with whitespace commands
func TestDetectNATFromPostUp_WhitespaceOnly(t *testing.T) {
	service := NewNATPreservationService()
	postUp := []string{
		"   ",
		"\t",
		"",
	}

	detection := service.DetectNATFromPostUp(postUp)

	if detection.HasIPv4NAT || detection.HasIPv6NAT {
		t.Error("Expected no NAT detection for whitespace-only commands")
	}
}
