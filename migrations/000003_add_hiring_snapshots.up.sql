
-- Link existing jobs to the company registry.
ALTER TABLE jobs
ADD COLUMN company_id BIGINT REFERENCES companies(id) ON DELETE SET NULL;

-- Backfill company IDs for existing jobs.
UPDATE jobs j
SET company_id = c.id
FROM companies c
WHERE LOWER(TRIM(j.company)) = LOWER(TRIM(c.name))
  AND LOWER(j.source) = LOWER(c.ats_provider);

CREATE INDEX idx_jobs_company_id ON jobs(company_id);

-- Store historical company-level hiring counts.
CREATE TABLE company_hiring_snapshots (
    id BIGSERIAL PRIMARY KEY,
    company_id BIGINT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    snapshot_date DATE NOT NULL DEFAULT CURRENT_DATE,
    open_jobs_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (company_id, snapshot_date)
);

CREATE INDEX idx_company_snapshots_date
ON company_hiring_snapshots(snapshot_date);

CREATE INDEX idx_company_snapshots_company_date
ON company_hiring_snapshots(company_id, snapshot_date);

-- Store which jobs were present in each daily snapshot.
CREATE TABLE job_snapshots (
    id BIGSERIAL PRIMARY KEY,
    job_id BIGINT NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    company_id BIGINT NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    snapshot_date DATE NOT NULL DEFAULT CURRENT_DATE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (job_id, snapshot_date)
);

CREATE INDEX idx_job_snapshots_company_date
ON job_snapshots(company_id, snapshot_date);
