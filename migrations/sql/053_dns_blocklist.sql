-- 053_dns_blocklist.sql
-- Per-agent DNS blocklist (ad / tracker / malware blocking) via dnsmasq.
--   enabled          - when true the agent downloads the selected blocklists and
--                      writes /etc/dnsmasq.d/privycs-blocklist.conf (NXDOMAIN entries)
--   sources          - comma-separated curated source keys (e.g. hagezi-light,oisd-small)
--   update_frequency - human duration, units m/h/d/w/M/Y (case-sensitive: m=minutes,
--                      M=months); parsed agent-side, min 1m, default 1d. Mirrors the
--                      Suricata auto-update cadence semantics.
CREATE TABLE IF NOT EXISTS dns_blocklist_config (
  agent_id         TEXT PRIMARY KEY,
  enabled          BOOLEAN NOT NULL DEFAULT false,
  sources          TEXT    NOT NULL DEFAULT '',
  update_frequency TEXT    NOT NULL DEFAULT '1d',
  updated_at       TIMESTAMP
);
