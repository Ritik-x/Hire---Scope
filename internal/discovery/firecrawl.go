package discovery

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const firecrawlSearchURL = "https://api.firecrawl.dev/v2/search"

type FirecrawlClient struct {
	apiKey     string
	httpClient *http.Client
}

type SearchResult struct {
	URL         string `json:"url"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type FirecrawlSearchResponse struct {
	Success bool `json:"success"`
	Data    struct {
		Web []SearchResult `json:"web"`
	} `json:"data"`
}

func NewFirecrawlClient(apiKey string) *FirecrawlClient {
	return &FirecrawlClient{
		apiKey: strings.TrimSpace(apiKey),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (f *FirecrawlClient) Search(
	ctx context.Context,
	query string,
	limit int,
) ([]SearchResult, error) {

	if f.apiKey == "" {
		return nil, fmt.Errorf("FIRECRAWL_API_KEY is not configured")
	}

	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("search query cannot be empty")
	}

	if limit < 1 || limit > 100 {
		limit = 10
	}

	payload := struct {
		Query string `json:"query"`
		Limit int    `json:"limit"`
	}{
		Query: query,
		Limit: limit,
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal search request: %w", err)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		firecrawlSearchURL,
		bytes.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("create search request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+f.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("firecrawl request failed: %w", err)
	}
	defer resp.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
	if err != nil {
		return nil, fmt.Errorf("read firecrawl response: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf(
			"firecrawl returned status %d: %s",
			resp.StatusCode,
			string(responseBody),
		)
	}

	var result FirecrawlSearchResponse

	if err := json.Unmarshal(responseBody, &result); err != nil {
		return nil, fmt.Errorf("decode firecrawl response: %w", err)
	}

	if !result.Success {
		return nil, fmt.Errorf("firecrawl search was unsuccessful")
	}

	return result.Data.Web, nil
}
