package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/Ritik-x/HireScope/internal/config"
	"github.com/Ritik-x/HireScope/internal/discovery"
)

func main() {
	cfg := config.Load()

	client := discovery.NewFirecrawlClient(cfg.FirecrawlAPIKey)
	validator := discovery.NewATSValidator()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		3*time.Minute,
	)
	defer cancel()

	queries := []string{
		`site:boards.greenhouse.io software engineer careers`,
		`site:job-boards.greenhouse.io software engineer careers`,
		`site:jobs.lever.co software engineer careers`,
	}

	allResults := make([]discovery.SearchResult, 0)

	for _, query := range queries {
		fmt.Println("\nSearching:", query)

		results, err := client.Search(ctx, query, 10)
		if err != nil {
			log.Printf("Search failed: %v", err)
			continue
		}

		allResults = append(allResults, results...)
	}

	boards := discovery.ExtractATSBoards(allResults)

	fmt.Printf("\nDiscovered %d unique ATS boards\n", len(boards))
	fmt.Println("\nValidating boards against public ATS APIs...")

	results := validator.ValidateAll(ctx, boards)

	validCount := 0
	hiringCount := 0

	for _, result := range results {
		if result.Valid {
			validCount++

			if discovery.IsHiring(result) {
				hiringCount++
			}

			fmt.Printf(
				"[VALID] %-12s %-22s Jobs: %d\n",
				result.Board.Provider,
				result.Board.BoardToken,
				result.JobCount,
			)
		} else {
			fmt.Printf(
				"[INVALID] %-12s %-22s Error: %s\n",
				result.Board.Provider,
				result.Board.BoardToken,
				result.Error,
			)
		}
	}

	fmt.Println("\n========== DISCOVERY SUMMARY ==========")
	fmt.Printf("Discovered boards: %d\n", len(boards))
	fmt.Printf("Valid boards:      %d\n", validCount)
	fmt.Printf("Currently hiring:  %d\n", hiringCount)
	fmt.Printf("Invalid boards:    %d\n", len(results)-validCount)
}
