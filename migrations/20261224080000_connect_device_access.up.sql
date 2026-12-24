-- A device enrolled with privycs-connect gets a WireGuard peer and, where the
-- site offers them, an OpenVPN client and an IPSec client of its own. They were
-- tied together by name only, and the device chooses that name. connect_peer_id
-- names the WireGuard peer they belong to.
ALTER TABLE public.openvpn_clients
    ADD COLUMN connect_peer_id integer REFERENCES public.wireguard_peers(id) ON DELETE SET NULL;
ALTER TABLE public.ipsec_connections
    ADD COLUMN connect_peer_id integer REFERENCES public.wireguard_peers(id) ON DELETE SET NULL;

CREATE INDEX idx_openvpn_clients_connect_peer
    ON public.openvpn_clients (connect_peer_id) WHERE connect_peer_id IS NOT NULL;
CREATE INDEX idx_ipsec_connections_connect_peer
    ON public.ipsec_connections (connect_peer_id) WHERE connect_peer_id IS NOT NULL;

-- A token that enrolled a device could not be deleted.
ALTER TABLE public.connect_client_credentials
    DROP CONSTRAINT connect_client_credentials_enrolled_via_fkey,
    ADD CONSTRAINT connect_client_credentials_enrolled_via_fkey
        FOREIGN KEY (enrolled_via) REFERENCES public.connect_enrollment_tokens(id) ON DELETE SET NULL;

-- OpenVPN client templates: networks that stay outside the tunnel.
ALTER TABLE public.openvpn_client_templates
    ADD COLUMN excluded_networks text[];
