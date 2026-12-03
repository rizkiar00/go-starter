-- Public Test DB: guests may read, create and edit; quotas are counted in
-- usage_events; Redis data (token blacklist, counters) moves to PostgreSQL.
-- Safe to run more than once.

-- 1. Test DB description: required, trimmed, at most 255 characters.
--    Existing rows are fixed first so the new constraints can be added.
UPDATE public.test_table
SET desc_test = '(empty)'
WHERE desc_test IS NULL OR btrim(desc_test) = '';

UPDATE public.test_table
SET desc_test = left(btrim(desc_test), 255)
WHERE char_length(desc_test) > 255 OR desc_test <> btrim(desc_test);

ALTER TABLE public.test_table
	ALTER COLUMN desc_test TYPE varchar(255),
	ALTER COLUMN desc_test SET NOT NULL;

ALTER TABLE public.test_table DROP CONSTRAINT IF EXISTS test_table_desc_test_not_blank;
ALTER TABLE public.test_table
	ADD CONSTRAINT test_table_desc_test_not_blank CHECK (btrim(desc_test) <> '');

-- Listing filters by owner ("my data") and the cleanup deletes old guest rows.
CREATE INDEX IF NOT EXISTS test_table_created_by_idx
	ON public.test_table (created_by);
CREATE INDEX IF NOT EXISTS test_table_active_created_at_idx
	ON public.test_table (is_active, created_at);

-- 2. Usage events: one row per counted action (Test DB change, sent email,
--    failed login). Quotas count rows inside a time window. The daily cleanup
--    removes rows older than two days.
CREATE TABLE IF NOT EXISTS public.usage_events (
	event_id bigserial NOT NULL,
	event_type varchar(50) NOT NULL,
	actor_type varchar(20) NOT NULL,
	actor_key varchar(100) NOT NULL,
	created_at timestamptz NOT NULL DEFAULT now(),
	CONSTRAINT usage_events_pk PRIMARY KEY (event_id)
);

CREATE INDEX IF NOT EXISTS usage_events_type_created_idx
	ON public.usage_events (event_type, created_at);
CREATE INDEX IF NOT EXISTS usage_events_type_actor_created_idx
	ON public.usage_events (event_type, actor_key, created_at);

-- 3. Logged-out tokens, kept until they expire (replaces the Redis blacklist).
CREATE TABLE IF NOT EXISTS public.revoked_tokens (
	jti varchar(64) NOT NULL,
	expires_at timestamptz NOT NULL,
	CONSTRAINT revoked_tokens_pk PRIMARY KEY (jti)
);

CREATE INDEX IF NOT EXISTS revoked_tokens_expires_at_idx
	ON public.revoked_tokens (expires_at);

-- 4. Last run time of periodic jobs started by ordinary requests.
CREATE TABLE IF NOT EXISTS public.app_jobs (
	job_name varchar(100) NOT NULL,
	last_run_at timestamptz NOT NULL,
	CONSTRAINT app_jobs_pk PRIMARY KEY (job_name)
);
