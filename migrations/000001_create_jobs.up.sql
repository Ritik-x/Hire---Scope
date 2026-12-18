
CREATE TABLE jobs (
    id BIGSERIAL PRIMARY KEY,

    external_id VARCHAR(255) NOT NULL,
    source VARCHAR(50) NOT NULL,

    company VARCHAR(255) NOT NULL,
    title VARCHAR(500) NOT NULL,

    location VARCHAR(255),
    description TEXT,

    job_url TEXT NOT NULL,

    employment_type VARCHAR(100),
    experience_level VARCHAR(100),

    posted_at TIMESTAMPTZ,

    first_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    status VARCHAR(30) NOT NULL DEFAULT 'active',

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT unique_source_job UNIQUE (source, external_id)
);

CREATE INDEX idx_jobs_company ON jobs(company);
CREATE INDEX idx_jobs_title ON jobs(title);
CREATE INDEX idx_jobs_location ON jobs(location);
CREATE INDEX idx_jobs_status ON jobs(status);
CREATE INDEX idx_jobs_last_seen ON jobs(last_seen_at);
