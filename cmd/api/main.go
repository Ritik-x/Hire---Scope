package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Ritik-x/HireScope/internal/config"
	"github.com/Ritik-x/HireScope/internal/database"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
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

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}