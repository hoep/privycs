ALTER TABLE public.domain_routing_groups ADD COLUMN learned_ips jsonb DEFAULT '[]'::jsonb;

UPDATE public.domain_routing_groups g
SET learned_ips = l.ips
FROM (SELECT group_id, jsonb_agg(ip ORDER BY ip) AS ips FROM public.domain_routing_learned_ips GROUP BY group_id) l
WHERE l.group_id = g.id;

DROP TABLE public.domain_routing_learned_ips;
