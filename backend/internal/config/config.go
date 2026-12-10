package config

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Config struct {
	AppPort        string
	DatabaseURL    string
	JWTSecret      string
	JWTExpiration  string
	DemoMode       bool
}

// loadEnvFile loads environment variables from .env file
func loadEnvFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return nil // .env is optional
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		line = strings.TrimSpace(line)

		// Skip comments and empty lines
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse KEY=VALUE
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		// Only set if not already set in environment
		if os.Getenv(key) == "" {
			os.Setenv(key, value)
		}
	}

	return scanner.Err()
}

func Load() (*Config, error) {
	// Load .env file first
	loadEnvFile(".env")

	demoMode := os.Getenv("DEMO_MODE") == "true"

	cfg := &Config{
		AppPort:        os.Getenv("APP_PORT"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTExpiration:  os.Getenv("JWT_EXPIRATION"),
		DemoMode:       demoMode,
	}

	if cfg.AppPort == "" {
		cfg.AppPort = "8080"
	}

	if cfg.JWTExpiration == "" {
		cfg.JWTExpiration = "24h"
	}

	// In demo mode, database URL is optional
	if !demoMode {
		if cfg.DatabaseURL == "" {
			return nil, fmt.Errorf("DATABASE_URL is required (or set DEMO_MODE=true)")
		}
	}

	if cfg.JWTSecret == "" {
		cfg.JWTSecret = "demo-secret-key-change-in-production"
	}

	return cfg, nil
}
