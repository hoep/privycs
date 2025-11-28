package entities

import (
	"encoding/json"
	"net"
	"testing"
)

// Test edge cases and complex scenarios
func TestSecurityEvent_ComplexScenarios(t *testing.T) {
	source := EventSource{
		Type:       "network",
		Identifier: "fw-001",
		Name:       "Main Firewall",
		IPAddress:  net.IPv4(127, 0, 0, 1).String(),
		Location:   "datacenter-1",
	}

	// Create a complex security event with all features
	event, _ := NewSecurityEvent(EventTypeIntrusion, SeverityCritical,
		"Advanced Persistent Threat Detected",
		"Sophisticated attack campaign detected with multiple indicators of compromise including known threat actor TTPs and malware signatures",
		source)

	// Set complex target
	target := EventTarget{
		Type:       "database",
		Identifier: "prod-db-001",
		Name:       "Production Database",
		Path:       "/var/lib/mysql",
		Attributes: map[string]string{
			"classification": "confidential",
			"backup_status":  "enabled",
		},
	}
	_ = event.SetTarget(target)

	// Set rich context
	context := EventContext{
		SessionID:     "sess_abc123def456",
		RequestID:     "req_789ghi012jkl",
		UserID:        "compromised_user_001",
		DeviceID:      "device_malicious_001",
		Application:   "web-portal",
		Environment:   "production",
		GeolocationIP: net.IPv4(127, 0, 0, 100).String(),
		CustomData: map[string]interface{}{
			"attack_vector":    "sql_injection",
			"payload_size":     1024,
			"detection_method": "behavioral_analysis",
			"confidence_score": 0.95,
		},
	}
	event.SetContext(context)

	// Set comprehensive threat indicators
	indicators := ThreatIndicators{
		IOCs:         []string{"malicious.example.com", net.IPv4(127, 0, 0, 199).String(), "bad-file.exe"},
		TTPs:         []string{"T1190", "T1055", "T1059", "T1083"},
		CVEs:         []string{"CVE-2021-44228", "CVE-2021-45046", "CVE-2022-22965"},
		MITRE_ATT_CK: []string{"T1566.001", "T1105", "T1027", "T1036"},
		ThreatActors: []string{"APT29", "Lazarus", "FIN7"},
		Signatures: map[string]string{
			"yara_rule":   "APT_Malware_Generic",
			"snort_rule":  "sid:1000001",
			"sigma_rule":  "proc_creation_susp_powershell",
			"custom_rule": "behavioral_anomaly_detected",
		},
	}
	event.SetThreatIndicators(indicators)

	// Process the event through its lifecycle
	_ = event.Acknowledge("soc_analyst_001")
	_ = event.Assign("incident_responder_001", "soc_manager_001")

	// Add multiple response actions
	responseActions := []string{
		"Isolated affected systems from network",
		"Blocked malicious IP addresses at firewall",
		"Disabled compromised user accounts",
		"Initiated forensic data collection",
		"Notified CISO and executive team",
		"Engaged external incident response team",
	}
	for _, action := range responseActions {
		event.AddResponseAction(action)
	}

	// Add remediation steps
	remediationSteps := []string{
		"Applied security patches for identified CVEs",
		"Updated firewall rules to prevent similar attacks",
		"Enhanced monitoring for IOCs and TTPs",
		"Conducted threat hunt across environment",
		"Updated incident response procedures",
		"Scheduled security awareness training",
	}
	for _, step := range remediationSteps {
		event.AddRemediationStep(step)
	}

	// Add tags and labels
	tags := []string{
		"apt-campaign",
		"critical-infrastructure",
		"data-exfiltration",
		"lateral-movement",
		"persistence-established",
		"regulatory-notification-required",
	}
	for _, tag := range tags {
		event.AddTag(tag)
	}

	labels := map[string]string{
		"attack_campaign":     "operation_ghost_writer",
		"affected_systems":    "15",
		"data_classification": "confidential",
		"regulatory_impact":   "gdpr_breach",
		"business_impact":     "high",
		"estimated_cost":      "500000",
	}
	for key, value := range labels {
		event.SetLabel(key, value)
	}

	// Add correlation and child events
	event.CorrelateWith("related-event-001")
	event.CorrelateWith("related-event-002")
	event.AddChildEvent("child-event-001")
	event.AddChildEvent("child-event-002")
	event.AddChildEvent("child-event-003")

	// Add external references
	references := []struct {
		system, id, url, refType string
	}{
		{"SIEM", "incident-12345", "https://siem.company.com/incidents/12345", "incident"},
		{"Ticketing", "TICKET-67890", "https://tickets.company.com/67890", "ticket"},
		{"ThreatIntel", "IOC-54321", "https://threatelintel.company.com/iocs/54321", "ioc"},
		{"MITRE", "T1190", "https://attack.mitre.org/techniques/T1190/", "technique"},
	}
	for _, ref := range references {
		event.AddExternalReference(ref.system, ref.id, ref.url, ref.refType)
	}

	// Log notifications
	notifications := []struct {
		channel, recipient, status string
	}{
		{"email", "soc@company.com", "sent"},
		{"email", "ciso@company.com", "sent"},
		{"sms", "+1234567890", "sent"},
		{"webhook", "https://alerts.company.com/webhook", "delivered"},
		{"slack", "#security-alerts", "sent"},
	}
	for _, notif := range notifications {
		event.LogNotification(notif.channel, notif.recipient, notif.status)
	}

	// Finally resolve the event
	resolution := "Advanced persistent threat successfully contained and eradicated. All affected systems cleaned and patched. Enhanced monitoring implemented to detect similar threats. Post-incident review completed with lessons learned documented."
	_ = event.Resolve("incident_commander_001", resolution)

	// Comprehensive validation
	err := event.Validate()
	if err != nil {
		t.Errorf("Complex event validation failed: %v", err)
		return
	}

	// Verify all components were set correctly
	if event.Threat.Level < ThreatLevelHigh {
		t.Errorf("Complex event should have high threat level, got %v", event.Threat.Level)
	}

	if len(event.Response.Actions) != len(responseActions) {
		t.Errorf("Response actions count = %v, want %v", len(event.Response.Actions), len(responseActions))
	}

	if len(event.Response.RemediationSteps) != len(remediationSteps) {
		t.Errorf("Remediation steps count = %v, want %v", len(event.Response.RemediationSteps), len(remediationSteps))
	}

	if len(event.Metadata.Tags) != len(tags) {
		t.Errorf("Tags count = %v, want %v", len(event.Metadata.Tags), len(tags))
	}

	if len(event.Metadata.Labels) != len(labels) {
		t.Errorf("Labels count = %v, want %v", len(event.Metadata.Labels), len(labels))
	}

	if len(event.Integration.ExternalReferences) != len(references) {
		t.Errorf("External references count = %v, want %v", len(event.Integration.ExternalReferences), len(references))
	}

	if len(event.Integration.NotificationsSent) != len(notifications) {
		t.Errorf("Notifications count = %v, want %v", len(event.Integration.NotificationsSent), len(notifications))
	}

	if event.Lifecycle.Status != EventStatusResolved {
		t.Errorf("Event should be resolved, got %v", event.Lifecycle.Status)
	}

	if len(event.Compliance.AuditTrail) < 10 { // Should have many audit entries
		t.Errorf("Audit trail too short: %v entries", len(event.Compliance.AuditTrail))
	}

	// Test JSON serialization of complex event
	jsonStr, err := event.ToJSON()
	if err != nil {
		t.Errorf("Complex event JSON serialization failed: %v", err)
		return
	}

	if len(jsonStr) < 1000 { // Should be a large JSON document
		t.Errorf("Complex event JSON too small: %v characters", len(jsonStr))
	}

	// Test JSON deserialization
	var unmarshalled SecurityEvent
	err = json.Unmarshal([]byte(jsonStr), &unmarshalled)
	if err != nil {
		t.Errorf("Complex event JSON deserialization failed: %v", err)
		return
	}

	// Verify key fields after round-trip
	if unmarshalled.ID != event.ID {
		t.Errorf("JSON round-trip ID mismatch")
	}
	if unmarshalled.Type != event.Type {
		t.Errorf("JSON round-trip Type mismatch")
	}
	if len(unmarshalled.Threat.Indicators.ThreatActors) != len(event.Threat.Indicators.ThreatActors) {
		t.Errorf("JSON round-trip ThreatActors mismatch")
	}
}
