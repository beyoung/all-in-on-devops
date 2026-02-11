package config

import "os"

// Config holds the application configuration.
type Config struct {
	DatabaseURL  string
	RedisURL     string
	OTLPEndpoint string
	FastAPIURL   string
	ServiceName  string
	Port         string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		DatabaseURL:  getEnv("DATABASE_URL", "postgresql://demo:demo123@postgres:5432/tasks_db"),
		RedisURL:     getEnv("REDIS_URL", "redis://redis:6379/0"),
		OTLPEndpoint: getEnv("OTLP_ENDPOINT", "victoriatraces:4317"),
		FastAPIURL:   getEnv("FASTAPI_URL", "http://fastapi-app:8000"),
		ServiceName:  getEnv("SERVICE_NAME", "fiber-app"),
		Port:         getEnv("PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}
