-- Addresses learned for domain routing, with the time each was last in use.
-- They used to be a plain list on the group that only ever grew; now those not
-- seen for a month are forgotten. The existing ones count as seen today.
CREATE TABLE public.domain_routing_learned_ips (
    group_id  integer     NOT NULL REFERENCES public.domain_routing_groups(id) ON DELETE CASCADE,
    ip        text        NOT NULL,
    last_seen timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (group_id, ip)
);
CREATE INDEX idx_domain_routing_learned_ips_last_seen ON public.domain_routing_learned_ips (last_seen);

INSERT INTO public.domain_routing_learned_ips (group_id, ip)
SELECT DISTINCT g.id, v.ip
FROM public.domain_routing_groups g, jsonb_array_elements_text(COALESCE(g.learned_ips, '[]'::jsonb)) AS v(ip);

ALTER TABLE public.domain_routing_groups DROP COLUMN learned_ips;
