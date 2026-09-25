-- The SSL subsystem's missing half.
--
-- The code reads seven SSL database objects and only ssl_configurations existed. The
-- six created here were referenced by working Go code that had nowhere to write to or
-- read from:
--
--   ssl_events               9 call sites write it, errors discarded
--   ssl_deployment_logs     26 call sites write it, errors discarded
--   ssl_health_metrics       written by storeHealthMetric, read by /ssl/health/{domain}/metrics
--   ssl_certificates         read by the service-status join and the dashboard
--   ssl_service_deployments  read by /ssl/services/{domain}/status
--   ssl_dashboard (view)     read by /ssl/health/dashboard
--
-- So every certificate operation on this platform logged its events and deployment
-- progress into tables that did not exist, and threw the result away -- 35 write sites
-- using `_, _ = ExecContext(...)`, which discards the "relation does not exist" error.
-- Three endpoints answered 500 for the same reason. Fourteen certificate lineages are
-- managed here and none of their renewal or deployment history was kept.
--
-- Every column below is taken from the SQL that already reads or writes it. Nothing is
-- invented: the INSERT statements name their columns, and the SELECT lists fix the
-- rest. Where the code JOINs (ssl_service_deployments to ssl_certificates by
-- certificate_id, ssl_events to ssl_configurations by configuration_id) the foreign
-- keys follow.
--
-- WHY ssl_certificates MATTERS BEYOND THE DASHBOARD. Certificate expiry monitoring is
-- currently wrong, and this table is what fixes it. checkCertificates in
-- notification_health_monitor.go runs
--
--     SELECT domain, updated_at FROM ssl_configurations WHERE is_active = true
--
-- and scans updated_at into its expiryDate variable -- the row's last-modified
-- timestamp treated as the certificate's expiry. Its own comment admits why: "The
-- table has no ssl_expiry_date column". Measured on this installation: updated_at is
-- 2026-08-04 while the certificate actually expires 2026-11-02, so the monitor
-- believes a live certificate expired 52 days ago and has no idea one expires in 38.
-- With a real expiry recorded here, that check can compare the right thing.
--
-- Foreign keys cascade on delete: these are records ABOUT a configuration or a
-- certificate, worthless once it is gone.

-- ---------------------------------------------------------------------------
-- Certificate inventory
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS ssl_certificates (
    id                 SERIAL PRIMARY KEY,
    configuration_id   INTEGER REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    -- domain is duplicated from the configuration on purpose: the service-status
    -- query filters on c.domain directly, and a certificate can outlive the
    -- configuration row that requested it.
    domain             VARCHAR(253) NOT NULL,
    is_valid           BOOLEAN      NOT NULL DEFAULT false,
    issuer             TEXT,
    subject            TEXT,
    serial_number      TEXT,
    is_wildcard        BOOLEAN      NOT NULL DEFAULT false,
    certificate_path   TEXT,
    issued_at          TIMESTAMPTZ,
    expires_at         TIMESTAMPTZ,
    -- The certbot lineage name, which is NOT always the domain: a subdomain is served
    -- by the "*.example.com" certificate whose lineage is named "example.com". The
    -- status handler already resolves this; recording it keeps the two consistent.
    lineage            VARCHAR(253),
    last_validated     TIMESTAMPTZ,
    created_at         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT ssl_certificates_domain_unique UNIQUE (domain)
);

CREATE INDEX IF NOT EXISTS idx_ssl_certificates_config ON ssl_certificates (configuration_id);
CREATE INDEX IF NOT EXISTS idx_ssl_certificates_expires ON ssl_certificates (expires_at);

COMMENT ON TABLE ssl_certificates IS
'What is actually installed for a domain, recorded from the certificate on disk. The only place in the database holding a real expiry date.';

-- ---------------------------------------------------------------------------
-- Event history
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS ssl_events (
    id                SERIAL PRIMARY KEY,
    configuration_id  INTEGER NOT NULL REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    event_type        VARCHAR(64)  NOT NULL,
    event_level       VARCHAR(16)  NOT NULL DEFAULT 'info',
    event_message     TEXT,
    event_data        JSONB,
    source            VARCHAR(32)  NOT NULL DEFAULT 'api',
    notification_sent BOOLEAN      NOT NULL DEFAULT false,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ssl_events_config_created
    ON ssl_events (configuration_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_ssl_events_type ON ssl_events (event_type);

COMMENT ON TABLE ssl_events IS
'Certificate lifecycle events. Nine call sites write it; before this table existed they discarded the error and the history was lost.';

-- ---------------------------------------------------------------------------
-- Deployment logs
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS ssl_deployment_logs (
    id                  SERIAL PRIMARY KEY,
    configuration_id    INTEGER NOT NULL REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    operation_type      VARCHAR(64) NOT NULL,
    operation_status    VARCHAR(32) NOT NULL,
    log_level           VARCHAR(16) NOT NULL DEFAULT 'info',
    message             TEXT,
    progress_percentage INTEGER     NOT NULL DEFAULT 0,
    started_at          TIMESTAMPTZ,
    completed_at        TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_ssl_deployment_logs_config_created
    ON ssl_deployment_logs (configuration_id, created_at DESC);

COMMENT ON TABLE ssl_deployment_logs IS
'Progress of certificate generation, renewal and deployment. Twenty-six call sites write it.';

-- ---------------------------------------------------------------------------
-- Health metrics
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS ssl_health_metrics (
    id               SERIAL PRIMARY KEY,
    configuration_id INTEGER NOT NULL REFERENCES ssl_configurations(id) ON DELETE CASCADE,
    metric_name      VARCHAR(64) NOT NULL,
    metric_value     DOUBLE PRECISION,
    metric_unit      VARCHAR(32),
    metric_status    VARCHAR(32),
    check_timestamp  TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- The read filters on configuration_id and a check_timestamp window, in that order.
CREATE INDEX IF NOT EXISTS idx_ssl_health_metrics_config_time
    ON ssl_health_metrics (configuration_id, check_timestamp DESC);

COMMENT ON TABLE ssl_health_metrics IS
'Time series behind /api/v1/ssl/health/{domain}/metrics.';

-- ---------------------------------------------------------------------------
-- Service deployments
-- ---------------------------------------------------------------------------

CREATE TABLE IF NOT EXISTS ssl_service_deployments (
    id                SERIAL PRIMARY KEY,
    certificate_id    INTEGER NOT NULL REFERENCES ssl_certificates(id) ON DELETE CASCADE,
    service_name      VARCHAR(128) NOT NULL,
    service_type      VARCHAR(64),
    deployment_status VARCHAR(32)  NOT NULL DEFAULT 'pending',
    health_status     VARCHAR(32),
    last_deployed     TIMESTAMPTZ,
    last_reloaded     TIMESTAMPTZ,
    health_checked_at TIMESTAMPTZ,
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT ssl_service_deployments_unique UNIQUE (certificate_id, service_name)
);

CREATE INDEX IF NOT EXISTS idx_ssl_service_deployments_cert
    ON ssl_service_deployments (certificate_id);

COMMENT ON TABLE ssl_service_deployments IS
'Which services a certificate was deployed to, behind /api/v1/ssl/services/{domain}/status. Has no writer yet: the endpoint returns an empty list rather than an error.';

-- ---------------------------------------------------------------------------
-- Dashboard
-- ---------------------------------------------------------------------------
--
-- Column order and names are fixed by ListSSLDashboardRows, which selects
--   domain, auto_renewal, renewal_threshold, certificate_id, is_valid,
--   days_until_expiry, expires_at, issuer, certificate_status, deployed_services,
--   renewals_last_30_days, last_config_update, last_validated
-- and scans certificate_id, is_valid, days_until_expiry, expires_at, issuer and
-- last_validated into pointers, so a configuration with no certificate recorded yet
-- reads as NULL rather than as a zero.

CREATE OR REPLACE VIEW ssl_dashboard AS
SELECT
    c.domain,
    COALESCE(c.auto_renewal, false)                          AS auto_renewal,
    COALESCE(c.renewal_threshold, 30)                        AS renewal_threshold,
    cert.id                                                  AS certificate_id,
    cert.is_valid,
    CASE WHEN cert.expires_at IS NULL THEN NULL
         ELSE EXTRACT(DAY FROM (cert.expires_at - NOW()))::integer
    END                                                      AS days_until_expiry,
    cert.expires_at,
    cert.issuer,
    CASE
        WHEN cert.id IS NULL                       THEN 'unknown'
        WHEN cert.is_valid IS NOT TRUE             THEN 'invalid'
        WHEN cert.expires_at < NOW()               THEN 'expired'
        WHEN cert.expires_at < NOW() + (COALESCE(c.renewal_threshold, 30) || ' days')::interval
                                                   THEN 'expiring'
        ELSE 'valid'
    END                                                      AS certificate_status,
    (SELECT count(*) FROM ssl_service_deployments sd
      WHERE sd.certificate_id = cert.id)::integer            AS deployed_services,
    (SELECT count(*) FROM ssl_events e
      WHERE e.configuration_id = c.id
        AND e.event_type IN ('certificate_renewed', 'certificate_generated')
        AND e.created_at > NOW() - INTERVAL '30 days')::integer AS renewals_last_30_days,
    c.updated_at                                             AS last_config_update,
    cert.last_validated
FROM ssl_configurations c
LEFT JOIN ssl_certificates cert ON cert.domain = c.domain
WHERE c.is_active = true;

COMMENT ON VIEW ssl_dashboard IS
'One row per active SSL configuration for /api/v1/ssl/health/dashboard. LEFT JOIN on purpose: a configuration with no certificate recorded reads as NULL, which the handler represents with pointers.';
