-- Migration 044: Device Posture SSH Bouncer Chain Check
-- Adds ssh_bouncer_active as a check_type so operators can verify that the
-- full CrowdSec SSH protection chain is active on each agent:
--   1. crowdsec-firewall-bouncer systemd service running
--   2. crowdsecurity/sshd collection installed (/etc/crowdsec/collections/sshd.yaml)
--   3. sshd-logs parser enabled (/etc/crowdsec/parsers/s01-parse/sshd-logs.yaml)
--
-- CrowdSec is already fully integrated in Privycs; this check gives the
-- posture system a way to report "yes, sshd brute-force protection is
-- actually wired up on this host", rather than leaving operators to verify
-- it manually by inspecting cscli state.

ALTER TABLE posture_policy_rules
    DROP CONSTRAINT IF EXISTS posture_policy_rules_check_type_check;

ALTER TABLE posture_policy_rules
    ADD CONSTRAINT posture_policy_rules_check_type_check
    CHECK (check_type IN (
        -- Existing (migration 039)
        'os_version', 'os_name', 'firewall_enabled', 'disk_encryption',
        'antivirus_active', 'kernel_version', 'client_version',
        'crowdsec_enabled', 'suricata_enabled', 'wireguard_installed',
        'openvpn_installed', 'strongswan_installed', 'auto_updates_enabled',
        -- Migration 043
        'security_updates_pending', 'reboot_required', 'mac_mode',
        'auditd_enabled', 'time_synced', 'disk_free_percent_root',
        'ip_forwarding_enabled', 'days_since_last_update',
        'ssh_root_login_disabled', 'crowdsec_decision_count',
        -- Migration 044
        'ssh_bouncer_active'           -- bool: full CrowdSec SSH chain active
    ));
