package connectors

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type LeverJob struct {
	ID          string `json:"id"`
	Text        string `json:"text"`
	HostedURL   string `json:"hostedUrl"`
	Description string `json:"descriptionPlain"`

	Categories struct {
		Location   string `json:"location"`
		Commitment string `json:"commitment"`
		Team       string `json:"team"`
		Department string `json:"department"`
	} `json:"categories"`

	CreatedAt int64 `json:"createdAt"`
}

type LeverConnector struct {
	client *http.Client
}

func NewLeverConnector() *LeverConnector {
	return &LeverConnector{
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (l *LeverConnector) FetchJobs(
	ctx context.Context,
	site string,
) ([]LeverJob, error) {

	site = strings.TrimSpace(site)

	if site == "" {
		return nil, fmt.Errorf("lever site identifier is required")
	}

	endpoint := fmt.Sprintf(
		"https://api.lever.co/v0/postings/%s?mode=json",
		url.PathEscape(site),
	)

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("create lever request: %w", err)
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "HireScope/1.0")

	resp, err := l.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch lever jobs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"lever returned HTTP status %d",
			resp.StatusCode,
		)
	}

	var jobs []LeverJob

	decoder := json.NewDecoder(io.LimitReader(resp.Body, 20<<20))

	if err := decoder.Decode(&jobs); err != nil {
		return nil, fmt.Errorf("decode lever response: %w", err)
	}

	return jobs, nil
}
