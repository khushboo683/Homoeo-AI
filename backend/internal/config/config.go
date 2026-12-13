package config

import (
	"os"
	"time"
)

// Config holds runtime configuration, loaded from environment variables.
type Config struct {
	Addr            string
	DatabaseURL     string
	CORSOrigin      string
	ShutdownTimeout time.Duration
}

func Load() Config {
	return Config{
		Addr:            env("ADDR", ":8080"),
		DatabaseURL:     env("DATABASE_URL", "postgres://homoeo:homoeo@localhost:5432/homoeo?sslmode=disable"),
		CORSOrigin:      env("CORS_ORIGIN", "http://localhost:3000"),
		ShutdownTimeout: 10 * time.Second,
	}
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
