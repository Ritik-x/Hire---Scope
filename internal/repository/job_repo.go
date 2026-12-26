package repository

import (
	"context"
	"fmt"

	"github.com/Ritik-x/HireScope/internal/classification"
	"github.com/Ritik-x/HireScope/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type JobRepository struct {
	db *pgxpool.Pool
}

func NewJobRepository(db *pgxpool.Pool) *JobRepository {
	return &JobRepository{
		db: db,
	}
}

func (r *JobRepository) GetAll(ctx context.Context) ([]models.Job, error) {
	query := `
		SELECT
			id, external_id, source, company, title,
			location, description, job_url, employment_type,
			experience_level, posted_at, first_seen_at,
			last_seen_at, status, created_at, updated_at
		FROM jobs
		ORDER BY created_at DESC
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query jobs: %w", err)
	}
	defer rows.Close()

	jobs := make([]models.Job, 0)

	for rows.Next() {
		var job models.Job

		err := rows.Scan(
			&job.ID,
			&job.ExternalID,
			&job.Source,
			&job.Company,
			&job.Title,
			&job.Location,
			&job.Description,
			&job.JobURL,
			&job.EmploymentType,
			&job.ExperienceLevel,
			&job.PostedAt,
			&job.FirstSeenAt,
			&job.LastSeenAt,
			&job.Status,
			&job.CreatedAt,
			&job.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}

		jobs = append(jobs, job)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobs, nil
}

func (r *JobRepository) GetByID(ctx context.Context, id int64) (*models.Job, error) {
	query := `
		SELECT
			id, external_id, source, company, title,
			location, description, job_url, employment_type,
			experience_level, posted_at, first_seen_at,
			last_seen_at, status, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	var job models.Job

	err := r.db.QueryRow(ctx, query, id).Scan(
		&job.ID,
		&job.ExternalID,
		&job.Source,
		&job.Company,
		&job.Title,
		&job.Location,
		&job.Description,
		&job.JobURL,
		&job.EmploymentType,
		&job.ExperienceLevel,
		&job.PostedAt,
		&job.FirstSeenAt,
		&job.LastSeenAt,
		&job.Status,
		&job.CreatedAt,
		&job.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get job %d: %w", id, err)
	}

	return &job, nil
}

func (r *JobRepository) Create(ctx context.Context, job models.Job) (*models.Job, error) {
	query := `
		INSERT INTO jobs (
			external_id, source, company, title,
			location, description, job_url,
			employment_type, experience_level, posted_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		RETURNING
			id, external_id, source, company, title,
			COALESCE(location, ''),
			COALESCE(description, ''),
			job_url,
			COALESCE(employment_type, ''),
			COALESCE(experience_level, ''),
			posted_at, first_seen_at, last_seen_at,
			status, created_at, updated_at
	`

	var created models.Job

	err := r.db.QueryRow(
		ctx,
		query,
		job.ExternalID,
		job.Source,
		job.Company,
		job.Title,
		job.Location,
		job.Description,
		job.JobURL,
		job.EmploymentType,
		job.ExperienceLevel,
		job.PostedAt,
	).Scan(
		&created.ID,
		&created.ExternalID,
		&created.Source,
		&created.Company,
		&created.Title,
		&created.Location,
		&created.Description,
		&created.JobURL,
		&created.EmploymentType,
		&created.ExperienceLevel,
		&created.PostedAt,
		&created.FirstSeenAt,
		&created.LastSeenAt,
		&created.Status,
		&created.CreatedAt,
		&created.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}

	return &created, nil
}

func (r *JobRepository) Upsert(ctx context.Context, job models.Job) error {
	roleCategory := classification.ClassifyRole(job.Title)

	query := `
		INSERT INTO jobs (
			company_id,
			external_id,
			source,
			company,
			title,
			location,
			description,
			job_url,
			employment_type,
			experience_level,
			posted_at,
			role_category,
			status
		)
		VALUES (
			(
				SELECT id
				FROM companies
				WHERE LOWER(TRIM(name)) = LOWER(TRIM($3))
				  AND LOWER(ats_provider) = LOWER($2)
				LIMIT 1
			),
			$1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, 'active'
		)
		ON CONFLICT (source, external_id)
		DO UPDATE SET
			company_id = COALESCE(EXCLUDED.company_id, jobs.company_id),
			company = EXCLUDED.company,
			title = EXCLUDED.title,
			location = EXCLUDED.location,
			description = EXCLUDED.description,
			job_url = EXCLUDED.job_url,
			employment_type = EXCLUDED.employment_type,
			experience_level = EXCLUDED.experience_level,
			posted_at = EXCLUDED.posted_at,
			role_category = EXCLUDED.role_category,
			status = 'active',
			last_seen_at = NOW(),
			updated_at = NOW()
	`

	_, err := r.db.Exec(
		ctx,
		query,
		job.ExternalID,
		job.Source,
		job.Company,
		job.Title,
		job.Location,
		job.Description,
		job.JobURL,
		job.EmploymentType,
		job.ExperienceLevel,
		job.PostedAt,
		roleCategory,
	)

	if err != nil {
		return fmt.Errorf("upsert job %s: %w", job.ExternalID, err)
	}

	return nil
}
