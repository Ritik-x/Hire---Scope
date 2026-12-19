package discovery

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

type ATSValidator struct {
	client *http.Client
}

type ValidationResult struct {
	Board    ATSBoard `json:"board"`
	Valid    bool     `json:"valid"`
	JobCount int      `json:"job_count"`
	Error    string   `json:"error,omitempty"`
}

func NewATSValidator() *ATSValidator {
	return &ATSValidator{
		client: &http.Client{
			Timeout: 20 * time.Second,
		},
	}
}

func (v *ATSValidator) Validate(
	ctx context.Context,
	board ATSBoard,
) ValidationResult {
	result := ValidationResult{
		Board: board,
	}

	token := url.PathEscape(board.BoardToken)

	var endpoint string

	switch board.Provider {
	case "greenhouse":
		endpoint = fmt.Sprintf(
			"https://boards-api.greenhouse.io/v1/boards/%s/jobs",
			token,
		)

	case "lever":
		endpoint = fmt.Sprintf(
			"https://api.lever.co/v0/postings/%s?mode=json",
			token,
		)

	default:
		result.Error = "unsupported ATS provider"
		return result
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		endpoint,
		nil,
	)
	if err != nil {
		result.Error = err.Error()
		return result
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "HireScope/1.0")

	resp, err := v.client.Do(req)
	if err != nil {
		result.Error = err.Error()
		return result
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		result.Error = fmt.Sprintf("ATS API returned HTTP %d", resp.StatusCode)
		return result
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		result.Error = err.Error()
		return result
	}

	switch board.Provider {
	case "greenhouse":
		var data struct {
			Jobs []json.RawMessage `json:"jobs"`
		}

		if err := json.Unmarshal(body, &data); err != nil {
			result.Error = "invalid Greenhouse response"
			return result
		}

		result.JobCount = len(data.Jobs)

	case "lever":
		var jobs []json.RawMessage

		if err := json.Unmarshal(body, &jobs); err != nil {
			result.Error = "invalid Lever response"
			return result
		}

		result.JobCount = len(jobs)
	}

	result.Valid = true
	return result
}

func (v *ATSValidator) ValidateAll(
	ctx context.Context,
	boards []ATSBoard,
) []ValidationResult {
	results := make([]ValidationResult, 0, len(boards))

	for _, board := range boards {
		result := v.Validate(ctx, board)
		results = append(results, result)

		// Avoid sending requests too quickly.
		select {
		case <-ctx.Done():
			return results
		case <-time.After(300 * time.Millisecond):
		}
	}

	return results
}

func IsHiring(result ValidationResult) bool {
	return result.Valid && result.JobCount > 0
}

func NormalizeBoardToken(token string) string {
	return strings.TrimSpace(token)
}