-- Migration 045: Web Access reverse-proxy advanced per-resource options (Nginx-Proxy-Manager parity)
-- Extends web_access_resources with the configuration knobs a real reverse proxy needs.
-- Before this, only target host/port/protocol/path + a single preserve_host bool + custom
-- request headers existed, which broke any sub-path app (assets/links/cookies/redirects
-- pointed at the wrong place) and offered no TLS/WebSocket/timeout/security control.
--
-- All columns are additive with safe defaults that reproduce the previous behaviour for
-- existing rows, EXCEPT the response-rewrite + path-mode defaults which are chosen to FIX
-- the common sub-path breakage (rewrite mount + cookie/redirect rewriting on by default).
-- Idempotent: ADD COLUMN IF NOT EXISTS.

BEGIN;

ALTER TABLE public.web_access_resources
  -- Routing / path
  ADD COLUMN IF NOT EXISTS path_mode               varchar(16)  NOT NULL DEFAULT 'redirect',  -- redirect (compatible default) | rewrite (sub-path mount) | none
  ADD COLUMN IF NOT EXISTS custom_locations        jsonb        NOT NULL DEFAULT '[]'::jsonb,  -- [{path_prefix,target_host,target_port,target_protocol,target_path}]
  -- Host & request headers
  ADD COLUMN IF NOT EXISTS host_mode               varchar(16)  NOT NULL DEFAULT 'incoming',   -- incoming | target | custom
  ADD COLUMN IF NOT EXISTS custom_host             varchar(255) NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS forwarded_proto         varchar(8)   NOT NULL DEFAULT 'auto',       -- auto | http | https
  -- Response rewriting
  ADD COLUMN IF NOT EXISTS rewrite_redirects       boolean      NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS rewrite_cookies         boolean      NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS rewrite_body            boolean      NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS response_headers        jsonb        NOT NULL DEFAULT '{}'::jsonb,
  -- TLS to target (for https backends with private/self-signed certs)
  ADD COLUMN IF NOT EXISTS insecure_skip_verify    boolean      NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS target_ca_cert          text         NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS tls_servername          varchar(255) NOT NULL DEFAULT '',
  -- WebSocket & streaming
  ADD COLUMN IF NOT EXISTS websocket_enabled       boolean      NOT NULL DEFAULT true,
  ADD COLUMN IF NOT EXISTS stream_responses        boolean      NOT NULL DEFAULT false,
  -- Timeouts (seconds; 0 = library default)
  ADD COLUMN IF NOT EXISTS connect_timeout_seconds integer      NOT NULL DEFAULT 10,
  ADD COLUMN IF NOT EXISTS read_timeout_seconds    integer      NOT NULL DEFAULT 60,
  ADD COLUMN IF NOT EXISTS idle_timeout_seconds    integer      NOT NULL DEFAULT 90,
  -- Security
  ADD COLUMN IF NOT EXISTS block_common_exploits   boolean      NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS rate_limit_rpm          integer      NOT NULL DEFAULT 0,             -- 0 = unlimited
  ADD COLUMN IF NOT EXISTS basic_auth_user         varchar(255) NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS basic_auth_password_encrypted text   NOT NULL DEFAULT '',            -- AES-256-GCM at rest
  ADD COLUMN IF NOT EXISTS hsts_enabled            boolean      NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS hsts_max_age            integer      NOT NULL DEFAULT 31536000,
  ADD COLUMN IF NOT EXISTS hsts_subdomains         boolean      NOT NULL DEFAULT false,
  -- Caching
  ADD COLUMN IF NOT EXISTS cache_assets            boolean      NOT NULL DEFAULT false;

COMMIT;

-- Rollback (manual):
-- ALTER TABLE public.web_access_resources
--   DROP COLUMN IF EXISTS path_mode, DROP COLUMN IF EXISTS custom_locations,
--   DROP COLUMN IF EXISTS host_mode, DROP COLUMN IF EXISTS custom_host,
--   DROP COLUMN IF EXISTS forwarded_proto, DROP COLUMN IF EXISTS rewrite_redirects,
--   DROP COLUMN IF EXISTS rewrite_cookies, DROP COLUMN IF EXISTS rewrite_body,
--   DROP COLUMN IF EXISTS response_headers, DROP COLUMN IF EXISTS insecure_skip_verify,
--   DROP COLUMN IF EXISTS target_ca_cert, DROP COLUMN IF EXISTS tls_servername,
--   DROP COLUMN IF EXISTS websocket_enabled, DROP COLUMN IF EXISTS stream_responses,
--   DROP COLUMN IF EXISTS connect_timeout_seconds, DROP COLUMN IF EXISTS read_timeout_seconds,
--   DROP COLUMN IF EXISTS idle_timeout_seconds, DROP COLUMN IF EXISTS block_common_exploits,
--   DROP COLUMN IF EXISTS rate_limit_rpm, DROP COLUMN IF EXISTS basic_auth_user,
--   DROP COLUMN IF EXISTS basic_auth_password_encrypted, DROP COLUMN IF EXISTS hsts_enabled,
--   DROP COLUMN IF EXISTS hsts_max_age, DROP COLUMN IF EXISTS hsts_subdomains,
--   DROP COLUMN IF EXISTS cache_assets;
