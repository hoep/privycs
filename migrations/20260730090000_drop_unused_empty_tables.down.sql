-- Rollback for 20260730090000_drop_unused_empty_tables.
-- Recreates the three tables exactly as they were in the production schema
-- (columns, defaults, checks, sequences, primary/unique keys, indexes and the
-- outgoing foreign keys). The tables were empty when dropped, so there is no
-- data to restore.

CREATE TABLE public.openvpn_connections (
    id integer NOT NULL,
    server_id integer,
    client_name character varying(255),
    client_real_ip character varying(50),
    client_vpn_ip character varying(50),
    connected_at timestamp without time zone DEFAULT now(),
    disconnected_at timestamp without time zone,
    bytes_received bigint,
    bytes_sent bigint
);
COMMENT ON TABLE public.openvpn_connections IS 'OpenVPN connection history and statistics';

CREATE SEQUENCE public.openvpn_connections_id_seq
    AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.openvpn_connections_id_seq OWNED BY public.openvpn_connections.id;
ALTER TABLE ONLY public.openvpn_connections
    ALTER COLUMN id SET DEFAULT nextval('public.openvpn_connections_id_seq'::regclass);
ALTER TABLE ONLY public.openvpn_connections
    ADD CONSTRAINT openvpn_connections_pkey PRIMARY KEY (id);
CREATE INDEX idx_ovpn_connections_client ON public.openvpn_connections USING btree (client_name);
CREATE INDEX idx_ovpn_connections_server ON public.openvpn_connections USING btree (server_id, connected_at DESC);
ALTER TABLE ONLY public.openvpn_connections
    ADD CONSTRAINT openvpn_connections_server_id_fkey FOREIGN KEY (server_id)
    REFERENCES public.openvpn_servers(id) ON DELETE CASCADE;

CREATE TABLE public.overlay_import_jobs (
    id integer NOT NULL,
    job_id uuid DEFAULT gen_random_uuid(),
    agent_id character varying(255) NOT NULL,
    provider_type character varying(50) NOT NULL,
    provider_name character varying(255) NOT NULL,
    status character varying(50) DEFAULT 'pending'::character varying,
    total_files integer DEFAULT 0,
    processed_files integer DEFAULT 0,
    successful_imports integer DEFAULT 0,
    failed_imports integer DEFAULT 0,
    skipped_duplicates integer DEFAULT 0,
    errors jsonb DEFAULT '[]'::jsonb,
    warnings jsonb DEFAULT '[]'::jsonb,
    provider_id integer,
    exit_ids integer[] DEFAULT '{}'::integer[],
    started_at timestamp with time zone,
    completed_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now(),
    created_by character varying(255),
    CONSTRAINT overlay_import_jobs_status_check CHECK (((status)::text = ANY ((ARRAY['pending'::character varying, 'processing'::character varying, 'completed'::character varying, 'failed'::character varying, 'cancelled'::character varying])::text[])))
);
COMMENT ON TABLE public.overlay_import_jobs IS 'Tracks .ovpn file import operations for bulk provider setup';

CREATE SEQUENCE public.overlay_import_jobs_id_seq
    AS integer START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.overlay_import_jobs_id_seq OWNED BY public.overlay_import_jobs.id;
ALTER TABLE ONLY public.overlay_import_jobs
    ALTER COLUMN id SET DEFAULT nextval('public.overlay_import_jobs_id_seq'::regclass);
ALTER TABLE ONLY public.overlay_import_jobs
    ADD CONSTRAINT overlay_import_jobs_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.overlay_import_jobs
    ADD CONSTRAINT overlay_import_jobs_job_id_key UNIQUE (job_id);
CREATE INDEX idx_overlay_import_jobs_agent ON public.overlay_import_jobs USING btree (agent_id);
CREATE INDEX idx_overlay_import_jobs_created ON public.overlay_import_jobs USING btree (created_at DESC);
CREATE INDEX idx_overlay_import_jobs_status ON public.overlay_import_jobs USING btree (status);
ALTER TABLE ONLY public.overlay_import_jobs
    ADD CONSTRAINT overlay_import_jobs_provider_id_fkey FOREIGN KEY (provider_id)
    REFERENCES public.openvpn_overlay_providers(id) ON DELETE SET NULL;

CREATE TABLE public.suricata_rules (
    id bigint NOT NULL,
    agent_id character varying(255) NOT NULL,
    rule_source character varying(100) NOT NULL,
    rule_content text NOT NULL,
    signature_id integer,
    enabled boolean DEFAULT true,
    last_updated timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.suricata_rules_id_seq
    START WITH 1 INCREMENT BY 1 NO MINVALUE NO MAXVALUE CACHE 1;
ALTER SEQUENCE public.suricata_rules_id_seq OWNED BY public.suricata_rules.id;
ALTER TABLE ONLY public.suricata_rules
    ALTER COLUMN id SET DEFAULT nextval('public.suricata_rules_id_seq'::regclass);
ALTER TABLE ONLY public.suricata_rules
    ADD CONSTRAINT suricata_rules_pkey PRIMARY KEY (id);
CREATE INDEX idx_suricata_rules_agent ON public.suricata_rules USING btree (agent_id);
CREATE INDEX idx_suricata_rules_enabled ON public.suricata_rules USING btree (enabled);
CREATE INDEX idx_suricata_rules_signature ON public.suricata_rules USING btree (signature_id);
ALTER TABLE ONLY public.suricata_rules
    ADD CONSTRAINT fk_suricata_rules_agent FOREIGN KEY (agent_id)
    REFERENCES public.agent_configurations(agent_id) ON DELETE CASCADE;
