package pipeline

import (
	"context"
	"fmt"

	"github.com/Ritik-x/HireScope/internal/ingestion/connectors"
	"github.com/Ritik-x/HireScope/internal/ingestion/normalizer"
	"github.com/Ritik-x/HireScope/internal/models"
)

type JobStore interface {
	Upsert(ctx context.Context, job models.Job) error
}

type GreenhousePipeline struct {
	connector *connectors.GreenhouseConnector
	repo      JobStore
}

func NewGreenhousePipeline(
	connector *connectors.GreenhouseConnector,
	repo JobStore,
) *GreenhousePipeline {
	return &GreenhousePipeline{
		connector: connector,
		repo:      repo,
	}
}

func (p *GreenhousePipeline) Ingest(
	ctx context.Context,
	boardToken string,
	companyName string,
) (int, error) {

	rawJobs, err := p.connector.FetchJobs(ctx, boardToken)
	if err != nil {
		return 0, fmt.Errorf("fetch greenhouse jobs: %w", err)
	}

	processed := 0

	for _, rawJob := range rawJobs {
		job, err := normalizer.NormalizeGreenhouseJob(
			rawJob,
			companyName,
		)
		if err != nil {
			return processed, fmt.Errorf(
				"normalize greenhouse job %d: %w",
				rawJob.ID,
				err,
			)
		}

		if err := p.repo.Upsert(ctx, job); err != nil {
			return processed, fmt.Errorf(
				"save greenhouse job %s: %w",
				job.ExternalID,
				err,
			)
		}

		processed++
	}

	return processed, nil
}
