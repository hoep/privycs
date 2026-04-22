-- Migration 043: Device Posture Extended Check Types
-- Extends posture_policy_rules.check_type with ten additional criteria
-- covering patch compliance, mandatory access control, time sync, disk
-- pressure, network routing, SSH hardening, and CrowdSec load.
--
-- No rules are auto-created. Admins must opt-in by defining policies that
-- reference the new check_type values, per the activation policy agreed for
-- this feature.

ALTER TABLE posture_policy_rules
    DROP CONSTRAINT IF EXISTS posture_policy_rules_check_type_check;

ALTER TABLE posture_policy_rules
    ADD CONSTRAINT posture_policy_rules_check_type_check
    CHECK (check_type IN (
        -- Existing checks (migration 039)
        'os_version', 'os_name', 'firewall_enabled', 'disk_encryption',
        'antivirus_active', 'kernel_version', 'client_version',
        'crowdsec_enabled', 'suricata_enabled', 'wireguard_installed',
        'openvpn_installed', 'strongswan_installed', 'auto_updates_enabled',
        -- New in 043
        'security_updates_pending',    -- int: count of available security package updates
        'reboot_required',             -- bool: /var/run/reboot-required or distro equivalent
        'mac_mode',                    -- str: enforcing | complain | disabled | not_installed
        'auditd_enabled',              -- bool: auditd service active
        'time_synced',                 -- bool: NTP sync status
        'disk_free_percent_root',      -- int: percent free on root filesystem
        'ip_forwarding_enabled',       -- bool: net.ipv4.ip_forward sysctl
        'days_since_last_update',      -- int: days since last successful package cache refresh
        'ssh_root_login_disabled',     -- bool: sshd_config disallows root password login
        'crowdsec_decision_count'      -- int: active CrowdSec decisions (blocked IPs)
    ));
