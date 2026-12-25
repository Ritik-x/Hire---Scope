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
	jobRepo := repository.NewJobRepository(db)
	companyRepo := repository.NewCompanyRepository(db)


	// Connectors
	greenhouseConnector := connectors.NewGreenhouseConnector()
	leverConnector := connectors.NewLeverConnector()

	// Provider pipelines
	greenhousePipeline := pipeline.NewGreenhousePipeline(
		greenhouseConnector,
		jobRepo,
	)

	leverPipeline := pipeline.NewLeverPipeline(
		leverConnector,
		jobRepo,
	)

	// Unified orchestrator
	snapshotRepo := repository.NewSnapshotRepository(db)

orchestrator := pipeline.NewIngestionOrchestrator(
    companyRepo,
    greenhousePipeline,
    leverPipeline,
    snapshotRepo,
)
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Minute,
	)
	defer cancel()

	log.Println("Starting HireScope ingestion...")

	count, err := orchestrator.IngestAll(ctx)
	if err != nil {
		log.Printf("Ingestion finished with errors after processing %d jobs: %v", count, err)
		return
	}

	log.Printf("Ingestion completed successfully. Processed %d jobs.", count)
}
