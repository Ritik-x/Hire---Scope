package pipeline

import (
	"context"
	"fmt"

	"github.com/Ritik-x/HireScope/internal/ingestion/connectors"
	"github.com/Ritik-x/HireScope/internal/ingestion/normalizer"
)

type LeverPipeline struct {
	connector *connectors.LeverConnector
	repo      JobStore
}

func NewLeverPipeline(
	connector *connectors.LeverConnector,
	repo JobStore,
) *LeverPipeline {
	return &LeverPipeline{
		connector: connector,
		repo:      repo,
	}
}

func (p *LeverPipeline) Ingest(
	ctx context.Context,
	site string,
	companyName string,
) (int, error) {

	rawJobs, err := p.connector.FetchJobs(ctx, site)
	if err != nil {
		return 0, fmt.Errorf("fetch lever jobs: %w", err)
	}

	processed := 0

	for _, rawJob := range rawJobs {
		job, err := normalizer.NormalizeLeverJob(rawJob, companyName)
		if err != nil {
			return processed, fmt.Errorf(
				"normalize lever job %s: %w",
				rawJob.ID,
				err,
			)
		}

		if err := p.repo.Upsert(ctx, job); err != nil {
			return processed, fmt.Errorf(
				"save lever job %s: %w",
				job.ExternalID,
				err,
			)
		}

		processed++
	}

	return processed, nil
}
