-- 006_ipsec_public_server_cert.up.sql
--
-- Public (ACME / Let's Encrypt) IKEv2 SERVER certificate per IPSec interface.
--
-- Apple's native IKEv2 client (iOS/macOS Personal VPN, NEVPNManager) validates
-- the server certificate against the SYSTEM trust store and offers NO way to
-- pin a private root. A self-signed Privycs CA therefore fails IKE_AUTH on
-- Apple devices ("certificate untrusted"). Android/strongSwan and the desktop
-- swanctl path validate the shipped CA chain themselves and are unaffected.
--
-- Fix: the server side of the IKE_AUTH presents a publicly-trusted RSA cert
-- (Apple's native client rejects ECDSA server certs) whose SAN exactly matches
-- the apex hostname the client uses as remote.addr AND remote.id. CLIENT auth
-- stays on the self-signed Privycs client CA (split auth: local.cacerts = the
-- public chain, remote.cacerts = the Privycs CA). This column records the apex
-- domain whose public cert an interface presents; NULL keeps the legacy
-- self-signed server cert (byte-identical behaviour).
--
-- The public cert/key/chain are obtained, deployed and renewed automatically by
-- the gateway IPSec public-cert provisioner via the configured ACME DNS-01
-- challenge; this column is the only persisted state it needs on the interface.

BEGIN;

ALTER TABLE ipsec_interfaces
    ADD COLUMN IF NOT EXISTS public_cert_domain TEXT NULL;

COMMENT ON COLUMN ipsec_interfaces.public_cert_domain IS
    'Apex hostname whose publicly-trusted (ACME/LE) RSA cert this interface presents as its IKEv2 server identity (= local_id, = client remote.addr/remote.id). NULL = legacy self-signed Privycs server cert. Managed automatically by the IPSec public-cert provisioner.';

COMMIT;
