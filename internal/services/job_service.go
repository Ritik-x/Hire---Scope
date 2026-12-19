package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/Ritik-x/HireScope/internal/models"
	"github.com/Ritik-x/HireScope/internal/repository"
)

type JobService struct {
	repo *repository.JobRepository
}

func NewJobService(repo *repository.JobRepository) *JobService {
	return &JobService{
		repo: repo,
	}
}

func (s *JobService) GetAllJobs(ctx context.Context) ([]models.Job, error) {
	jobs, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("get all jobs: %w", err)
	}

	return jobs, nil
}

func (s *JobService) GetJobByID(ctx context.Context, id int64) (*models.Job, error) {
	if id <= 0 {
		return nil, fmt.Errorf("invalid job ID")
	}

	job, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get job by ID: %w", err)
	}

	return job, nil
}

func (s *JobService) CreateJob(ctx context.Context, job models.Job) (*models.Job, error) {
	if strings.TrimSpace(job.ExternalID) == "" {
		return nil, fmt.Errorf("external ID is required")
	}
	if strings.TrimSpace(job.Source) == "" {
		return nil, fmt.Errorf("source is required")
	}
	if strings.TrimSpace(job.Company) == "" {
		return nil, fmt.Errorf("company is required")
	}
	if strings.TrimSpace(job.Title) == "" {
		return nil, fmt.Errorf("title is required")
	}
	if strings.TrimSpace(job.JobURL) == "" {
		return nil, fmt.Errorf("job URL is required")
	}

	job.ExternalID = strings.TrimSpace(job.ExternalID)
	job.Source = strings.ToLower(strings.TrimSpace(job.Source))
	job.Company = strings.TrimSpace(job.Company)
	job.Title = strings.TrimSpace(job.Title)
	job.Location = strings.TrimSpace(job.Location)
	job.JobURL = strings.TrimSpace(job.JobURL)

	created, err := s.repo.Create(ctx, job)
	if err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}

	return created, nil
}
