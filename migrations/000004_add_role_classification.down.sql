DROP INDEX IF EXISTS idx_jobs_role_category;

ALTER TABLE jobs
DROP COLUMN IF EXISTS role_category;