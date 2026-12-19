package main

import (
	"context"
	"log"
	"os"
	"strings"
	"time"

	"github.com/Ritik-x/HireScope/internal/config"
	"github.com/Ritik-x/HireScope/internal/database"
	"github.com/Ritik-x/HireScope/internal/ingestion/connectors"
	"github.com/Ritik-x/HireScope/internal/ingestion/pipeline"
	"github.com/Ritik-x/HireScope/internal/repository"
)

func main() {
	cfg := config.Load()

	boardToken := strings.TrimSpace(os.Getenv("GREENHOUSE_BOARD_TOKEN"))
	companyName := strings.TrimSpace(os.Getenv("GREENHOUSE_COMPANY_NAME"))

	if boardToken == "" || companyName == "" {
		log.Fatal("GREENHOUSE_BOARD_TOKEN and GREENHOUSE_COMPANY_NAME are required")
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	connector := connectors.NewGreenhouseConnector()
	jobRepo := repository.NewJobRepository(db)
	jobPipeline := pipeline.NewGreenhousePipeline(connector, jobRepo)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	log.Printf("Starting Greenhouse ingestion for %s", companyName)

	count, err := jobPipeline.Ingest(ctx, boardToken, companyName)
	if err != nil {
		log.Fatalf("ingestion failed after %d jobs: %v", count, err)
	}

	log.Printf("Ingestion completed. Successfully processed %d jobs.", count)
}
