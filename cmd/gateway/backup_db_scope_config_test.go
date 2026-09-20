package main

import "testing"

// The config backup scope is decided by name, and names lie. On 2026-09-20 an
// earlier cut of this classifier used suffix rules (_events, _history, _log,
// _status) and silently dropped auth_audit_log, audit_events, crowdsec_whitelist
// and crowdsec_taxonomy_mapping from the snapshot -- the authentication audit
// trail and the managed whitelist naming every trusted network. They were caught
// only by dumping the result and grepping for tables that should have been there.
//
// So the classifier is pinned against the REAL schema, not against the patterns.
// Both fixtures below are the actual table names of a production installation
// (244 tables, 2026-09-20), split at 50 MB. Nothing in this test restates a
// pattern; it states an outcome.

// configScopeBulkFixture: every table over 50 MB in production. Together they hold
// 87 GB of 87 GB, and every one is regenerable telemetry. The config scope must
// exclude all of them, or a 15-minute snapshot is not a 15-minute snapshot.
var configScopeBulkFixture = []string{
	"agent_health_status",
	"agent_logs_2026_08",
	"agent_logs_2026_09",
	"crowdsec_alerts",
	"crowdsec_decisions",
	"crowdsec_decisions_churn_backup",
	"crowdsec_metrics",
	"crowdsec_metrics_1min",
	"crowdsec_metrics_5min",
	"crowdsec_metrics_hourly",
	"dns_metrics",
	"fragmentation_metrics_1min",
	"fragmentation_metrics_5min",
	"network_metrics_1min",
	"network_metrics_5min",
	"network_metrics_hourly",
	"network_metrics_timeseries",
	"overlay_endpoint_history",
	"peer_traffic_metrics",
	"peer_traffic_metrics_1min",
	"peer_traffic_metrics_5min",
	"peer_traffic_metrics_hourly",
	"routing_sync_log",
	"security_metrics_common",
	"security_metrics_common_1min",
	"security_metrics_common_5min",
	"security_metrics_source_specific",
	"security_metrics_source_specific_1min",
	"security_metrics_source_specific_5min",
	"server_metrics_1min",
	"server_metrics_timeseries",
	"service_health_history",
	"site_gateway_latency",
	"site_gateway_latency_1min",
	"site_gateway_latency_5min",
	"suricata_alerts",
	"suricata_auto_bans",
	"suricata_status",
	"system_activity_events",
	"system_metrics_5min",
	"system_metrics_timeseries",
	"traffic_flows_1min",
	"traffic_flows_5min",
	"traffic_flows_hourly",
	"traffic_flows_timeseries",
	"web_access_health_history",
	"wireguard_metrics_1min",
	"wireguard_metrics_5min",
	"wireguard_metrics_hourly",
	"wireguard_metrics_timeseries"}

// configScopeKeepFixture: production tables at or under 50 MB whose names carry a
// suffix that a careless rule would catch (_events, _history, _log, _status,
// decision, alert, mapping, audit, whitelist, taxonomy), plus the core
// configuration tables. Every one must survive into the snapshot.
//
// agent_logs and its current-month partition are deliberately NOT here although
// they are under the size cut: a partition is small only until the month fills
// it, and the two finished ones are 10 GB and 7.6 GB. Classification follows what
// a table IS, not how big it happens to be today -- which is the same reason the
// classifier does not use a size threshold.
var configScopeKeepFixture = []string{
	"agent_config_history",
	"agent_configurations",
	"agent_encryption_key_audit",
	"audit_events",
	"auth_audit_log",
	"blocklist_taxonomy_mapping",
	"connect_enrollment_tokens",
	"crowdsec_taxonomy_mapping",
	"crowdsec_whitelist",
	"crowdsec_whitelist_sync",
	"data_retention_job_log",
	"data_retention_storage_history",
	"dns_config_audit",
	"interface_control_events",
	"ipsec_connection_events",
	"ipsec_connections",
	"ipsec_control_events",
	"network_access_audit_log",
	"networks",
	"notification_event_history",
	"notification_logs",
	"openvpn_client_events",
	"openvpn_clients",
	"openvpn_control_events",
	"peer_activity_events",
	"posture_report_history",
	"route_assignment_history",
	"routing_events",
	"server_settings",
	"sla_alerts",
	"sla_notification_log",
	"ssl_configurations",
	"suricata_taxonomy_mapping",
	"system_alerts_history",
	"unified_threat_taxonomy",
	"user_passkeys",
	"users",
	"wireguard_interfaces",
	"wireguard_peer_events",
	"wireguard_peers"}

func TestConfigScopeExcludesEveryBulkTable(t *testing.T) {
	t.Parallel()
	var missed []string
	for _, name := range configScopeBulkFixture {
		if !configScopeExcludesTableData(name) {
			missed = append(missed, name)
		}
	}
	if len(missed) > 0 {
		t.Errorf("%d bulk table(s) would be dumped in full by the config scope, "+
			"which defeats a 15-minute snapshot: %v", len(missed), missed)
	}
}

func TestConfigScopeKeepsConfigurationAndAudit(t *testing.T) {
	t.Parallel()
	var dropped []string
	for _, name := range configScopeKeepFixture {
		if configScopeExcludesTableData(name) {
			dropped = append(dropped, name)
		}
	}
	if len(dropped) > 0 {
		t.Errorf("%d table(s) that carry configuration or the audit trail would be "+
			"dropped from the snapshot: %v", len(dropped), dropped)
	}
}

// TestConfigScopeProtectionBeatsBulkMatch pins the precedence: a protected name
// wins even when it also looks like bulk. crowdsec_whitelist is the live example --
// gateway-managed configuration sitting under a prefix whose siblings are all
// telemetry.
func TestConfigScopeProtectionBeatsBulkMatch(t *testing.T) {
	t.Parallel()
	for _, name := range []string{
		"crowdsec_whitelist",
		"crowdsec_taxonomy_mapping",
		"auth_audit_log",
		"dns_config_audit",
		"agent_encryption_key_audit",
		"network_access_audit_log",
	} {
		if configScopeExcludesTableData(name) {
			t.Errorf("%s was classified as bulk; protection must win over any other match", name)
		}
	}
}

// TestConfigScopeIsAValidScope pins that the scope is accepted by the settings
// path, so it can actually be selected and persisted.
func TestConfigScopeIsAValidScope(t *testing.T) {
	t.Parallel()
	if !isValidBackupScope(backupScopeConfig) {
		t.Error("the config scope is not accepted by isValidBackupScope")
	}
}
