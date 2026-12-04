package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/Sam44556/ticket-booking/backend/internal/config"
	"github.com/Sam44556/ticket-booking/backend/internal/infrastructure/database"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load environment variables from .env.
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found; using system environment variables")
	}

	// Load application configuration.
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	// Connect to PostgreSQL.
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	log.Println("Successfully connected to PostgreSQL")

	// Start HTTP server.
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":   "ok",
			"database": "connected",
		})
	})

	log.Println("Server running on port " + cfg.AppPort)

	return router.Run(":" + cfg.AppPort)
}
