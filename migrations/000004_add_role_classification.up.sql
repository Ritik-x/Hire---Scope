ALTER TABLE jobs
ADD COLUMN role_category VARCHAR(100) NOT NULL DEFAULT 'Other';

UPDATE jobs
SET role_category = CASE
    WHEN title ILIKE '%machine learning%'
      OR title ILIKE '%artificial intelligence%'
      OR title ILIKE '%AI engineer%'
      OR title ILIKE '%deep learning%'
        THEN 'AI / Machine Learning'

    WHEN title ILIKE '%data engineer%'
      OR title ILIKE '%data scientist%'
      OR title ILIKE '%analytics engineer%'
        THEN 'Data Engineering / Science'

    WHEN title ILIKE '%backend%'
      OR title ILIKE '%back-end%'
        THEN 'Backend Engineering'

    WHEN title ILIKE '%frontend%'
      OR title ILIKE '%front-end%'
        THEN 'Frontend Engineering'

    WHEN title ILIKE '%full stack%'
      OR title ILIKE '%full-stack%'
        THEN 'Full Stack Engineering'

    WHEN title ILIKE '%devops%'
      OR title ILIKE '%site reliability%'
      OR title ILIKE '%platform engineer%'
      OR title ILIKE '%cloud engineer%'
        THEN 'DevOps / Cloud / Platform'

    WHEN title ILIKE '%security engineer%'
      OR title ILIKE '%application security%'
        THEN 'Cybersecurity'

    WHEN title ILIKE '%embedded%'
      OR title ILIKE '%firmware%'
        THEN 'Embedded Engineering'

    WHEN title ILIKE '%mechanical engineer%'
      OR title ILIKE '%electrical engineer%'
      OR title ILIKE '%hardware engineer%'
        THEN 'Hardware Engineering'

    WHEN title ILIKE '%software engineer%'
      OR title ILIKE '%software developer%'
        THEN 'Software Engineering'

    ELSE 'Other'
END;

CREATE INDEX idx_jobs_role_category
ON jobs(role_category);