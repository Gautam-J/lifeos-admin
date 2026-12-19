-- Schema of the live public.areas, projects, todos (pg_dump -s, Postgres 17.6)
-- as of 2026-11-29, and of public.habits and habit_logs (added 2026-12-19,
-- as they were before migration 00017). Test databases start from it, then
-- every migration runs.
-- Removed from the dump: \restrict lines, OWNER TO, and grants to roles that
-- do not exist on the test server (postgres, service_role, grafana_reader).

-- Roles are shared by the whole server and tests run in parallel: create
-- them only if missing, and ignore the race of two creators.
DO $$
DECLARE r text;
BEGIN
  FOREACH r IN ARRAY ARRAY['anon', 'authenticated', 'lifeos_admin'] LOOP
    BEGIN
      EXECUTE format('CREATE ROLE %I NOLOGIN', r);
    EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
    END;
  END LOOP;
END $$;

-- On the live server `postgres` is not a superuser but bypasses row security
-- (it is the role of Claude's SQL connector). Created if missing; an existing
-- one on the test server is left as it is.
DO $$
BEGIN
  CREATE ROLE postgres NOLOGIN BYPASSRLS;
EXCEPTION WHEN duplicate_object OR unique_violation THEN NULL;
END $$;

-- Supabase gives anon and authenticated every right on each new table, sequence
-- and function in schema public (default privileges of supabase_admin and
-- postgres on the live server). Emulate that for the role that runs the
-- migrations here, so a migration must revoke what it does not want to expose.
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO anon, authenticated;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO anon, authenticated;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON FUNCTIONS TO anon, authenticated;

SET client_min_messages = warning;

CREATE OR REPLACE FUNCTION public.touch_updated_at()
 RETURNS trigger
 LANGUAGE plpgsql
AS $function$
begin new.updated_at := now(); return new; end $function$;

--
-- Name: areas; Type: TABLE; Schema: public; Owner: supabase_admin
--

CREATE TABLE public.areas (
    id bigint NOT NULL,
    name text NOT NULL,
    emoji text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source text DEFAULT 'shortcut'::text NOT NULL,
    source_key text DEFAULT (gen_random_uuid())::text NOT NULL,
    attrs jsonb DEFAULT '{}'::jsonb NOT NULL
);

--
-- Name: areas_id_seq; Type: SEQUENCE; Schema: public; Owner: supabase_admin
--

ALTER TABLE public.areas ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.areas_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

--
-- Name: projects; Type: TABLE; Schema: public; Owner: supabase_admin
--

CREATE TABLE public.projects (
    id bigint NOT NULL,
    name text NOT NULL,
    area_id bigint,
    status text,
    notes text,
    started_on date,
    completed_on date,
    outline_url text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source text DEFAULT 'shortcut'::text NOT NULL,
    source_key text DEFAULT (gen_random_uuid())::text NOT NULL,
    attrs jsonb DEFAULT '{}'::jsonb NOT NULL
);

--
-- Name: projects_id_seq; Type: SEQUENCE; Schema: public; Owner: supabase_admin
--

ALTER TABLE public.projects ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.projects_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

--
-- Name: todos; Type: TABLE; Schema: public; Owner: supabase_admin
--

CREATE TABLE public.todos (
    id bigint NOT NULL,
    title text NOT NULL,
    notes text,
    status text DEFAULT 'open'::text NOT NULL,
    area_id bigint,
    project_id bigint,
    heading text,
    tags text[] DEFAULT '{}'::text[] NOT NULL,
    start_on date,
    due_on date,
    done_at timestamp with time zone,
    checklist jsonb DEFAULT '[]'::jsonb NOT NULL,
    repeat_rule jsonb,
    trashed boolean DEFAULT false NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source text DEFAULT 'shortcut'::text NOT NULL,
    source_key text DEFAULT (gen_random_uuid())::text NOT NULL,
    attrs jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT todos_status_check CHECK ((status = ANY (ARRAY['open'::text, 'done'::text, 'canceled'::text])))
);

--
-- Name: todos_id_seq; Type: SEQUENCE; Schema: public; Owner: supabase_admin
--

ALTER TABLE public.todos ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.todos_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

--
-- Name: areas areas_pkey; Type: CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.areas
    ADD CONSTRAINT areas_pkey PRIMARY KEY (id);

--
-- Name: areas areas_source_source_key_key; Type: CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.areas
    ADD CONSTRAINT areas_source_source_key_key UNIQUE (source, source_key);

--
-- Name: projects projects_pkey; Type: CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_pkey PRIMARY KEY (id);

--
-- Name: projects projects_source_source_key_key; Type: CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_source_source_key_key UNIQUE (source, source_key);

--
-- Name: todos todos_pkey; Type: CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.todos
    ADD CONSTRAINT todos_pkey PRIMARY KEY (id);

--
-- Name: todos todos_source_source_key_key; Type: CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.todos
    ADD CONSTRAINT todos_source_source_key_key UNIQUE (source, source_key);

--
-- Name: todos_status_done_at_idx; Type: INDEX; Schema: public; Owner: supabase_admin
--

CREATE INDEX todos_status_done_at_idx ON public.todos USING btree (status, done_at);

--
-- Name: areas touch; Type: TRIGGER; Schema: public; Owner: supabase_admin
--

CREATE TRIGGER touch BEFORE UPDATE ON public.areas FOR EACH ROW EXECUTE FUNCTION public.touch_updated_at();

--
-- Name: projects touch; Type: TRIGGER; Schema: public; Owner: supabase_admin
--

CREATE TRIGGER touch BEFORE UPDATE ON public.projects FOR EACH ROW EXECUTE FUNCTION public.touch_updated_at();

--
-- Name: todos touch; Type: TRIGGER; Schema: public; Owner: supabase_admin
--

CREATE TRIGGER touch BEFORE UPDATE ON public.todos FOR EACH ROW EXECUTE FUNCTION public.touch_updated_at();

--
-- Name: projects projects_area_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.projects
    ADD CONSTRAINT projects_area_id_fkey FOREIGN KEY (area_id) REFERENCES public.areas(id) ON DELETE SET NULL;

--
-- Name: todos todos_area_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.todos
    ADD CONSTRAINT todos_area_id_fkey FOREIGN KEY (area_id) REFERENCES public.areas(id) ON DELETE SET NULL;

--
-- Name: todos todos_project_id_fkey; Type: FK CONSTRAINT; Schema: public; Owner: supabase_admin
--

ALTER TABLE ONLY public.todos
    ADD CONSTRAINT todos_project_id_fkey FOREIGN KEY (project_id) REFERENCES public.projects(id) ON DELETE SET NULL;

--
-- Name: areas; Type: ROW SECURITY; Schema: public; Owner: supabase_admin
--

ALTER TABLE public.areas ENABLE ROW LEVEL SECURITY;

--
-- Name: todos phone_insert; Type: POLICY; Schema: public; Owner: supabase_admin
--

CREATE POLICY phone_insert ON public.todos FOR INSERT TO anon WITH CHECK (true);

--
-- Name: projects; Type: ROW SECURITY; Schema: public; Owner: supabase_admin
--

ALTER TABLE public.projects ENABLE ROW LEVEL SECURITY;

--
-- Name: todos; Type: ROW SECURITY; Schema: public; Owner: supabase_admin
--

ALTER TABLE public.todos ENABLE ROW LEVEL SECURITY;

--
-- Name: TABLE areas; Type: ACL; Schema: public; Owner: supabase_admin
--

GRANT ALL ON TABLE public.areas TO anon;
GRANT ALL ON TABLE public.areas TO authenticated;

--
-- Name: SEQUENCE areas_id_seq; Type: ACL; Schema: public; Owner: supabase_admin
--

GRANT ALL ON SEQUENCE public.areas_id_seq TO anon;
GRANT ALL ON SEQUENCE public.areas_id_seq TO authenticated;

--
-- Name: TABLE projects; Type: ACL; Schema: public; Owner: supabase_admin
--

GRANT ALL ON TABLE public.projects TO anon;
GRANT ALL ON TABLE public.projects TO authenticated;

--
-- Name: SEQUENCE projects_id_seq; Type: ACL; Schema: public; Owner: supabase_admin
--

GRANT ALL ON SEQUENCE public.projects_id_seq TO anon;
GRANT ALL ON SEQUENCE public.projects_id_seq TO authenticated;

--
-- Name: TABLE todos; Type: ACL; Schema: public; Owner: supabase_admin
--

GRANT ALL ON TABLE public.todos TO anon;
GRANT ALL ON TABLE public.todos TO authenticated;

--
-- Name: SEQUENCE todos_id_seq; Type: ACL; Schema: public; Owner: supabase_admin
--

GRANT ALL ON SEQUENCE public.todos_id_seq TO anon;
GRANT ALL ON SEQUENCE public.todos_id_seq TO authenticated;

--
-- public.habits and public.habit_logs: one row per habit, one log per habit
-- and day. The app had no rights on them before migration 00018.
--

CREATE TABLE public.habits (
    id bigint NOT NULL,
    name text NOT NULL,
    active boolean DEFAULT true NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source text DEFAULT 'shortcut'::text NOT NULL,
    source_key text DEFAULT (gen_random_uuid())::text NOT NULL,
    attrs jsonb DEFAULT '{}'::jsonb NOT NULL
);

ALTER TABLE public.habits ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.habits_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.habit_logs (
    id bigint NOT NULL,
    habit_id bigint NOT NULL,
    logged_on date DEFAULT ((now() AT TIME ZONE 'Asia/Kolkata'::text))::date NOT NULL,
    status text DEFAULT 'done'::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    source text DEFAULT 'shortcut'::text NOT NULL,
    source_key text DEFAULT (gen_random_uuid())::text NOT NULL,
    attrs jsonb DEFAULT '{}'::jsonb NOT NULL,
    CONSTRAINT habit_logs_status_check CHECK ((status = ANY (ARRAY['done'::text, 'skipped'::text])))
);

ALTER TABLE public.habit_logs ALTER COLUMN id ADD GENERATED ALWAYS AS IDENTITY (
    SEQUENCE NAME public.habit_logs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

ALTER TABLE ONLY public.habits
    ADD CONSTRAINT habits_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.habits
    ADD CONSTRAINT habits_name_key UNIQUE (name);
ALTER TABLE ONLY public.habits
    ADD CONSTRAINT habits_source_source_key_key UNIQUE (source, source_key);
ALTER TABLE ONLY public.habit_logs
    ADD CONSTRAINT habit_logs_pkey PRIMARY KEY (id);
ALTER TABLE ONLY public.habit_logs
    ADD CONSTRAINT habit_logs_source_source_key_key UNIQUE (source, source_key);
ALTER TABLE ONLY public.habit_logs
    ADD CONSTRAINT habit_logs_habit_id_logged_on_key UNIQUE (habit_id, logged_on);
ALTER TABLE ONLY public.habit_logs
    ADD CONSTRAINT habit_logs_habit_id_fkey FOREIGN KEY (habit_id) REFERENCES public.habits(id) ON DELETE CASCADE;

ALTER TABLE public.habits ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.habit_logs ENABLE ROW LEVEL SECURITY;

CREATE POLICY phone_insert ON public.habit_logs FOR INSERT TO anon WITH CHECK (true);

GRANT ALL ON TABLE public.habits TO anon;
GRANT ALL ON TABLE public.habits TO authenticated;
GRANT ALL ON SEQUENCE public.habits_id_seq TO anon;
GRANT ALL ON SEQUENCE public.habits_id_seq TO authenticated;
GRANT ALL ON TABLE public.habit_logs TO anon;
GRANT ALL ON TABLE public.habit_logs TO authenticated;
GRANT ALL ON SEQUENCE public.habit_logs_id_seq TO anon;
GRANT ALL ON SEQUENCE public.habit_logs_id_seq TO authenticated;
