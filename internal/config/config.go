// Package config provides configuration management for the application.
// It loads settings from environment variables and .env files.
package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	App       AppConfig
	Log       LogConfig
	Telemetry TelemetryConfig
}

// AppConfig holds application-level configuration
type AppConfig struct {
	Name            string
	Env             string
	Port            int
	Host            string
	ShutdownTimeout time.Duration
}

// LogConfig holds logging configuration
type LogConfig struct {
	Level  string
	Format string
}

// TelemetryConfig holds OpenTelemetry configuration
type TelemetryConfig struct {
	TracesEnabled  bool
	MetricsEnabled bool
	ServiceName    string
	ServiceVersion string
	Endpoint       string
	BatchSize      int
	ExportInterval time.Duration
}

// Load loads configuration from environment variables
// Loads .env files in order: .env.{APP_ENV}, .env.local, .env
func Load() (*Config, error) {
	// Get environment (check env var first, default to development)
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "development"
	}

	// Load .env files in priority order (last loaded wins for conflicts)
	// 1. .env - base defaults (lowest priority)
	_ = godotenv.Load(".env")

	// 2. .env.local - local overrides (gitignored, for developer-specific settings)
	_ = godotenv.Load(".env.local")

	// 3. .env.{environment} - environment-specific (highest priority)
	_ = godotenv.Load(".env." + env)

	cfg := &Config{
		App: AppConfig{
			Name:            getEnv("APP_NAME", "go-template"),
			Env:             getEnv("APP_ENV", "development"),
			Port:            getEnvAsInt("APP_PORT", 50051),
			Host:            getEnv("APP_HOST", "0.0.0.0"),
			ShutdownTimeout: getEnvAsDuration("SHUTDOWN_TIMEOUT", 30*time.Second),
		},
		Log: LogConfig{
			Level:  getEnv("LOG_LEVEL", "info"),
			Format: getEnv("LOG_FORMAT", "json"),
		},
		Telemetry: TelemetryConfig{
			TracesEnabled:  getEnvAsBool("TELEMETRY_TRACES_ENABLED", false),
			MetricsEnabled: getEnvAsBool("TELEMETRY_METRICS_ENABLED", true),
			ServiceName:    getEnv("TELEMETRY_SERVICE_NAME", getEnv("APP_NAME", "go-template")),
			ServiceVersion: getEnv("TELEMETRY_SERVICE_VERSION", "1.0.0"),
			Endpoint:       getEnv("TELEMETRY_ENDPOINT", "localhost:4317"),
			BatchSize:      getEnvAsInt("TELEMETRY_BATCH_SIZE", 512),
			ExportInterval: getEnvAsDuration("TELEMETRY_EXPORT_INTERVAL", 5*time.Second),
		},
	}

	return cfg, nil
}

// Helper functions to read environment variables
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsBool(key string, defaultValue bool) bool {
	valueStr := os.Getenv(key)
	if value, err := strconv.ParseBool(valueStr); err == nil {
		return value
	}
	return defaultValue
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if value, err := time.ParseDuration(valueStr); err == nil {
		return value
	}
	return defaultValue
}
