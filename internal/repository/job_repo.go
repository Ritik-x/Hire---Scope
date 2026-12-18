package repository

import (
	"context"
	"fmt"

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