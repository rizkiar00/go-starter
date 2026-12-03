DROP TABLE IF EXISTS public.app_jobs;
DROP TABLE IF EXISTS public.revoked_tokens;
DROP TABLE IF EXISTS public.usage_events;

DROP INDEX IF EXISTS public.test_table_active_created_at_idx;
DROP INDEX IF EXISTS public.test_table_created_by_idx;

ALTER TABLE public.test_table DROP CONSTRAINT IF EXISTS test_table_desc_test_not_blank;
ALTER TABLE public.test_table
	ALTER COLUMN desc_test DROP NOT NULL,
	ALTER COLUMN desc_test TYPE varchar;
