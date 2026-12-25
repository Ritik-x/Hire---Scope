package pipeline

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/Ritik-x/HireScope/internal/models"
)

type CompanyStore interface {
	ListActive(ctx context.Context) ([]models.Company, error)
}
type SnapshotStore interface {
	RecordSuccessfulRun(
		ctx context.Context,
		companyID int64,
		startedAt time.Time,
	) error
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
	snapshots   SnapshotStore
}

func NewIngestionOrchestrator(
	companyRepo CompanyStore,
	greenhouse IngestionPipeline,
	lever IngestionPipeline,
	snapshots SnapshotStore,
) *IngestionOrchestrator {
	return &IngestionOrchestrator{
		companyRepo: companyRepo,
		greenhouse:  greenhouse,
		lever:       lever,
		snapshots:   snapshots,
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

		startedAt := time.Now()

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
    continue
}

if o.snapshots == nil {
    ingestionErrors = append(
        ingestionErrors,
        "snapshot repository is not configured",
    )
    continue
}

err = o.snapshots.RecordSuccessfulRun(
    ctx,
    company.ID,
    startedAt,
)

if err != nil {
    ingestionErrors = append(
        ingestionErrors,
        fmt.Sprintf("%s snapshot: %v", company.Name, err),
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
