package main

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"
	"unicode"

	"github.com/Ritik-x/HireScope/internal/config"
	"github.com/Ritik-x/HireScope/internal/database"
	"github.com/Ritik-x/HireScope/internal/discovery"
	"github.com/Ritik-x/HireScope/internal/models"
	"github.com/Ritik-x/HireScope/internal/repository"
)

func main() {
	cfg := config.Load()

	ctx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Minute,
	)
	defer cancel()

	client := discovery.NewFirecrawlClient(cfg.FirecrawlAPIKey)
	validator := discovery.NewATSValidator()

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

	fmt.Printf("\nDiscovered %d unique boards\n", len(boards))

	fmt.Println("\nValidating ATS boards...")

	results := validator.ValidateAll(ctx, boards)

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()

	companyRepo := repository.NewCompanyRepository(db)

	registered := 0
	existing := 0
	invalid := 0

	fmt.Println("\nRegistering verified companies...")

	for _, result := range results {
		if !result.Valid {
			invalid++
			fmt.Printf(
				"[REJECTED] %s: %s\n",
				result.Board.BoardToken,
				result.Error,
			)
			continue
		}

		company := models.Company{
			Name:        humanizeToken(result.Board.BoardToken),
			ATSProvider: result.Board.Provider,
			BoardToken:  result.Board.BoardToken,
			Website:     "",
			IsActive:    true,
		}

		id, created, err := companyRepo.RegisterDiscovered(
			ctx,
			company,
		)

		if err != nil {
			log.Printf(
				"Registration failed for %s: %v",
				result.Board.BoardToken,
				err,
			)
			continue
		}

		if created {
			registered++
			fmt.Printf(
				"[REGISTERED] ID: %d | %s | %s | Jobs: %d\n",
				id,
				company.Name,
				company.ATSProvider,
				result.JobCount,
			)
		} else {
			existing++
			fmt.Printf(
				"[EXISTS] ID: %d | %s\n",
				id,
				company.BoardToken,
			)
		}
	}

	fmt.Println("\n========== DISCOVERY SUMMARY ==========")
	fmt.Printf("Discovered boards:  %d\n", len(boards))
	fmt.Printf("Valid boards:       %d\n", len(results)-invalid)
	fmt.Printf("Newly registered:   %d\n", registered)
	fmt.Printf("Already registered: %d\n", existing)
	fmt.Printf("Invalid boards:     %d\n", invalid)
}

func humanizeToken(token string) string {
	parts := strings.FieldsFunc(token, func(r rune) bool {
		return r == '-' || r == '_' || r == ' '
	})

	for i, part := range parts {
		runes := []rune(part)
		if len(runes) == 0 {
			continue
		}

		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}

	return strings.Join(parts, " ")
}
