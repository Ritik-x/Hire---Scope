package normalizer

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Ritik-x/HireScope/internal/ingestion/connectors"
	"github.com/Ritik-x/HireScope/internal/models"
)

func NormalizeGreenhouseJob(
	raw connectors.GreenhouseJob,
	companyName string,
) (models.Job, error) {

	externalID := strconv.FormatInt(raw.ID, 10)
	companyName = strings.TrimSpace(companyName)

	title := strings.TrimSpace(raw.Title)
	jobURL := strings.TrimSpace(raw.AbsoluteURL)

	if raw.ID <= 0 {
		return models.Job{}, fmt.Errorf("invalid greenhouse job ID")
	}

	if companyName == "" || title == "" || jobURL == "" {
		return models.Job{}, fmt.Errorf(
			"missing required job information for ID %s",
			externalID,
		)
	}

	var postedAt *time.Time

	if raw.FirstPublished != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw.FirstPublished)
		if err == nil {
			postedAt = &parsed
		}
	}

	return models.Job{
		ExternalID:  externalID,
		Source:      "greenhouse",
		Company:     companyName,
		Title:       title,
		Location:    strings.TrimSpace(raw.Location.Name),
		Description: strings.TrimSpace(raw.Content),
		JobURL:      jobURL,
		PostedAt:    postedAt,
		Status:      "active",
	}, nil
}
