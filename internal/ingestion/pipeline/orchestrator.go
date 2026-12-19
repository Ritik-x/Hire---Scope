package pipeline

import (
	"context"
	"fmt"
	"strings"

	"github.com/Ritik-x/HireScope/internal/models"
)

type CompanyStore interface {
	ListActive(ctx context.Context) ([]models.Company, error)
}

type IngestionPipeline interface {
	Ingest(
		ctx context.Context,
		boardToken string,
		companyName string,
	) (int, error)
}

type IngestionOrchestrator struct {
	companyRepo CompanyStore
	greenhouse  IngestionPipeline
	lever       IngestionPipeline
}

func NewIngestionOrchestrator(
	companyRepo CompanyStore,
	greenhouse IngestionPipeline,
	lever IngestionPipeline,
) *IngestionOrchestrator {
	return &IngestionOrchestrator{
		companyRepo: companyRepo,
		greenhouse:  greenhouse,
		lever:       lever,
	}
}

func (o *IngestionOrchestrator) IngestAll(
	ctx context.Context,
) (int, error) {
	companies, err := o.companyRepo.ListActive(ctx)
	if err != nil {
		return 0, fmt.Errorf("fetch active companies: %w", err)
	}

	totalProcessed := 0
	var ingestionErrors []string

	for _, company := range companies {
		var pipeline IngestionPipeline

		switch strings.ToLower(company.ATSProvider) {
		case "greenhouse":
			pipeline = o.greenhouse

		case "lever":
			pipeline = o.lever

		default:
			ingestionErrors = append(
				ingestionErrors,
				fmt.Sprintf(
					"%s: unsupported ATS provider %q",
					company.Name,
					company.ATSProvider,
				),
			)
			continue
		}

		if pipeline == nil {
			ingestionErrors = append(
				ingestionErrors,
				fmt.Sprintf(
					"%s: %s pipeline is not configured",
					company.Name,
					company.ATSProvider,
				),
			)
			continue
		}

		count, err := pipeline.Ingest(
			ctx,
			company.BoardToken,
			company.Name,
		)

		totalProcessed += count

		if err != nil {
			ingestionErrors = append(
				ingestionErrors,
				fmt.Sprintf("%s: %v", company.Name, err),
			)
		}
	}

	if len(ingestionErrors) > 0 {
		return totalProcessed, fmt.Errorf(
			"ingestion completed with errors: %s",
			strings.Join(ingestionErrors, "; "),
		)
	}

	return totalProcessed, nil
}
