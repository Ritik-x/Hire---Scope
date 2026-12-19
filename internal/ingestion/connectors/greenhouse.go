package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type GreenhouseResponse struct {
	Jobs []GreenhouseJob `json:"jobs"`
	Meta struct {
		Total int `json:"total"`
	} `json:"meta"`
}

type GreenhouseJob struct {
	ID             int64  `json:"id"`
	Title          string `json:"title"`
	UpdatedAt      string `json:"updated_at"`
	AbsoluteURL    string `json:"absolute_url"`
	Content        string `json:"content"`
	FirstPublished string `json:"first_published"`
	Location       struct {
		Name string `json:"name"`
	} `json:"location"`
}

type GreenhouseConnector struct {
	client *http.Client
}

func NewGreenhouseConnector() *GreenhouseConnector {
	return &GreenhouseConnector{
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (g *GreenhouseConnector) FetchJobs(
	ctx context.Context,
	boardToken string,
) ([]GreenhouseJob, error) {

	if boardToken == "" {
		return nil, fmt.Errorf("greenhouse board token is required")
	}

	endpoint := fmt.Sprintf(
		"https://boards-api.greenhouse.io/v1/boards/%s/jobs?content=true",
		url.PathEscape(boardToken),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create greenhouse request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "HireScope/1.0")

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch greenhouse jobs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"greenhouse returned HTTP status %d",
			resp.StatusCode,
		)
	}

	var result GreenhouseResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode greenhouse response: %w", err)
	}

	return result.Jobs, nil
}
