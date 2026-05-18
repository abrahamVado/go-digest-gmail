package config

import (
	"errors"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	AppEnv                string
	AppPort               string
	DatabaseURL           string
	IngestAPIKey          string
	WorkerAPIKey          string
	WorkerClaimTTLMinutes int
	ReadHeaderTimeout     int
	ReadTimeoutSeconds    int
	WriteTimeoutSeconds   int
	IdleTimeoutSeconds    int
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		AppEnv:                getEnv("APP_ENV", "development"),
		AppPort:               getEnv("APP_PORT", "8080"),
		DatabaseURL:           os.Getenv("DATABASE_URL"),
		IngestAPIKey:          os.Getenv("INGEST_API_KEY"),
		WorkerAPIKey:          os.Getenv("WORKER_API_KEY"),
		WorkerClaimTTLMinutes: getEnvInt("WORKER_CLAIM_TTL_MINUTES", 30),
		ReadHeaderTimeout:     getEnvInt("READ_HEADER_TIMEOUT_SECONDS", 5),
		ReadTimeoutSeconds:    getEnvInt("READ_TIMEOUT_SECONDS", 15),
		WriteTimeoutSeconds:   getEnvInt("WRITE_TIMEOUT_SECONDS", 30),
		IdleTimeoutSeconds:    getEnvInt("IDLE_TIMEOUT_SECONDS", 60),
	}

	if cfg.DatabaseURL == "" {
		return cfg, errors.New("DATABASE_URL is required")
	}
	if cfg.IngestAPIKey == "" {
		return cfg, errors.New("INGEST_API_KEY is required")
	}
	if cfg.WorkerAPIKey == "" {
		return cfg, errors.New("WORKER_API_KEY is required")
	}
	if cfg.WorkerClaimTTLMinutes <= 0 {
		return cfg, errors.New("WORKER_CLAIM_TTL_MINUTES must be greater than 0")
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	return value
}

func getEnvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
