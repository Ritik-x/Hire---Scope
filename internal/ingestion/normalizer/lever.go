package normalizer

import (
	"fmt"
	"strings"
	"time"

	"github.com/Ritik-x/HireScope/internal/ingestion/connectors"
	"github.com/Ritik-x/HireScope/internal/models"
)

func NormalizeLeverJob(
	raw connectors.LeverJob,
	companyName string,
) (models.Job, error) {

	raw.ID = strings.TrimSpace(raw.ID)
	companyName = strings.TrimSpace(companyName)

	if raw.ID == "" || companyName == "" ||
		strings.TrimSpace(raw.Text) == "" ||
		strings.TrimSpace(raw.HostedURL) == "" {
		return models.Job{}, fmt.Errorf("invalid lever job data")
	}

	var postedAt *time.Time

	if raw.CreatedAt > 0 {
		t := time.UnixMilli(raw.CreatedAt).UTC()
		postedAt = &t
	}

	return models.Job{
		ExternalID:      raw.ID,
		Source:          "lever",
		Company:         companyName,
		Title:           strings.TrimSpace(raw.Text),
		Location:        strings.TrimSpace(raw.Categories.Location),
		Description:     strings.TrimSpace(raw.Description),
		JobURL:          strings.TrimSpace(raw.HostedURL),
		EmploymentType:  strings.TrimSpace(raw.Categories.Commitment),
		ExperienceLevel: strings.TrimSpace(raw.Categories.Team),
		PostedAt:        postedAt,
		Status:          "active",
	}, nil
}
