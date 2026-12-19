package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Ritik-x/HireScope/internal/config"
	"github.com/Ritik-x/HireScope/internal/database"
	"github.com/Ritik-x/HireScope/internal/handlers"
	"github.com/Ritik-x/HireScope/internal/repository"
	"github.com/Ritik-x/HireScope/internal/services"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	router := gin.Default()

	jobRepo := repository.NewJobRepository(db)
	jobService := services.NewJobService(jobRepo)
	jobHandler := handlers.NewJobHandler(jobService)

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"service": "HireScope API",
		})
	})

	router.GET("/health/db", func(c *gin.Context) {
		if err := db.Ping(c.Request.Context()); err != nil {
			c.JSON(503, gin.H{"database": "unhealthy"})
			return
		}

		c.JSON(200, gin.H{"database": "connected"})
	})
	api := router.Group("/api/v1")
	{
		api.GET("/jobs", jobHandler.GetAllJobs)
		api.GET("/jobs/:id", jobHandler.GetJobByID)
		api.POST("/jobs", jobHandler.CreateJob)
	}

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
