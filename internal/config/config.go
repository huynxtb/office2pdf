// Package config reads the service configuration from environment variables.
package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

// Config holds the entire service configuration, read from environment
// variables. See the "Configuration (env)" table in README.md.
type Config struct {
	APIKey         string        // API_KEY — required, used for the X-API-KEY header
	Port           string        // PORT — HTTP port, defaults to 8080
	Concurrency    int           // LO_CONCURRENCY — number of parallel soffice processes
	ConvertTimeout time.Duration // CONVERT_TIMEOUT_SECONDS — timeout per conversion
	MaxUploadBytes int64         // MAX_UPLOAD_MB — upload size limit
	WorkDir        string        // WORK_DIR — temporary job directory
}

// Load reads environment variables. A missing API_KEY aborts the program.
func Load() Config {
	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("API_KEY environment variable is required")
	}

	return Config{
		APIKey:         apiKey,
		Port:           envOr("PORT", "8080"),
		Concurrency:    envIntOr("LO_CONCURRENCY", 2),
		ConvertTimeout: time.Duration(envIntOr("CONVERT_TIMEOUT_SECONDS", 120)) * time.Second,
		MaxUploadBytes: int64(envIntOr("MAX_UPLOAD_MB", 50)) << 20, // MB → bytes
		WorkDir:        envOr("WORK_DIR", os.TempDir()),
	}
}

// envOr returns the env value, or def if it is not set.
func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// envIntOr returns the env value as a positive integer, or def if not set.
// An invalid value aborts the program (fail early rather than run wrong).
func envIntOr(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
		log.Fatalf("invalid %s=%q, want positive integer", key, v)
	}
	return def
}
