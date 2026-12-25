package main

import (
	"context"
	"log"
	"time"

	"github.com/Ritik-x/HireScope/internal/config"
	"github.com/Ritik-x/HireScope/internal/database"
	"github.com/Ritik-x/HireScope/internal/ingestion/connectors"
	"github.com/Ritik-x/HireScope/internal/ingestion/pipeline"
	"github.com/Ritik-x/HireScope/internal/repository"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer db.Close()

	// Repositories
	companyRepo := repository.NewCompanyRepository(db)
	jobRepo := repository.NewJobRepository(db)
	snapshotRepo := repository.NewSnapshotRepository(db)

	// Connectors
	greenhouseConnector := connectors.NewGreenhouseConnector()
	leverConnector := connectors.NewLeverConnector()

	// Pipelines
	greenhousePipeline := pipeline.NewGreenhousePipeline(
		greenhouseConnector,
		jobRepo,
	)

	leverPipeline := pipeline.NewLeverPipeline(
		leverConnector,
		jobRepo,
	)

	// Orchestrator
	orchestrator := pipeline.NewIngestionOrchestrator(
		companyRepo,
		greenhousePipeline,
		leverPipeline,
			snapshotRepo,
		
	)

	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Minute,
	)
	defer cancel()

	log.Println("Starting ingestion for all active companies...")

	totalProcessed, err := orchestrator.IngestAll(ctx)

	log.Printf("Total jobs processed: %d", totalProcessed)

	if err != nil {
		log.Fatalf("Ingestion finished with errors: %v", err)
	}

	log.Println("Ingestion completed successfully for all active companies.")
}
