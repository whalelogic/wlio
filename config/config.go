// Package config loads configuration for the reusable database module.
package config

import (
	"fmt"
	"os"
)

type Config struct {
	DatabaseURL string
}

// LoadDatabase returns the database configuration from the environment.
func LoadDatabase() (Config, error) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL environment variable is required")
	}

	return Config{
		DatabaseURL: databaseURL,
	}, nil
}
