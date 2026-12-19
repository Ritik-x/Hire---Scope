package discovery

import (
	"fmt"
	"net/url"
	"strings"
)

type ATSBoard struct {
	Provider  string `json:"provider"`
	BoardToken string `json:"board_token"`
	BoardURL  string `json:"board_url"`
}

func DetectATSBoard(rawURL string) (*ATSBoard, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}

	host := strings.ToLower(parsed.Hostname())
	path := strings.Trim(parsed.Path, "/")

	parts := strings.Split(path, "/")
	if len(parts) == 0 || parts[0] == "" {
		return nil, fmt.Errorf("missing board identifier")
	}

	switch host {
	case "boards.greenhouse.io", "job-boards.greenhouse.io":
		token := parts[0]

		if token == "embed" || token == "jobs" {
			return nil, fmt.Errorf("not a valid Greenhouse board URL")
		}

		return &ATSBoard{
			Provider:   "greenhouse",
			BoardToken: token,
			BoardURL:   "https://boards.greenhouse.io/" + token,
		}, nil

	case "jobs.lever.co", "jobs.eu.lever.co":
		token := parts[0]

		return &ATSBoard{
			Provider:   "lever",
			BoardToken: token,
			BoardURL:   "https://" + host + "/" + token,
		}, nil

	default:
		return nil, fmt.Errorf("unsupported ATS host: %s", host)
	}
}

func ExtractATSBoards(results []SearchResult) []ATSBoard {
	boards := make([]ATSBoard, 0)
	seen := make(map[string]bool)

	for _, result := range results {
		board, err := DetectATSBoard(result.URL)
		if err != nil {
			continue
		}

		key := board.Provider + ":" + strings.ToLower(board.BoardToken)

		if seen[key] {
			continue
		}

		seen[key] = true
		boards = append(boards, *board)
	}

	return boards
}
