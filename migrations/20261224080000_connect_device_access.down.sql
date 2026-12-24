ALTER TABLE public.openvpn_client_templates DROP COLUMN IF EXISTS excluded_networks;

ALTER TABLE public.connect_client_credentials
    DROP CONSTRAINT connect_client_credentials_enrolled_via_fkey,
    ADD CONSTRAINT connect_client_credentials_enrolled_via_fkey
        FOREIGN KEY (enrolled_via) REFERENCES public.connect_enrollment_tokens(id);

DROP INDEX IF EXISTS public.idx_ipsec_connections_connect_peer;
DROP INDEX IF EXISTS public.idx_openvpn_clients_connect_peer;
ALTER TABLE public.ipsec_connections DROP COLUMN IF EXISTS connect_peer_id;
ALTER TABLE public.openvpn_clients DROP COLUMN IF EXISTS connect_peer_id;
