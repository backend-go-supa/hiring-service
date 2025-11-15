// Package config provides configuration management for the application.
// It loads settings from environment variables and .env files.
package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration
type Config struct {
	App       AppConfig
	Log       LogConfig
	Telemetry TelemetryConfig
	ScyllaDB  ScyllaDBConfig
	Kafka     KafkaConfig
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

// ScyllaDBConfig holds ScyllaDB connection configuration
type ScyllaDBConfig struct {
	Hosts             []string
	Keyspace          string
	Consistency       string
	ReplicationFactor int
	ConnectionTimeout time.Duration
	RequestTimeout    time.Duration
	NumRetries        int
	ReconnectInterval time.Duration
	Username          string
	Password          string
}

// KafkaTopics holds all Kafka topic names
type KafkaTopics struct {
	UserLike    string
	UserComment string
	UserShare   string
	UserView    string
	UserSave    string
	CommentLike string
}

// KafkaConfig holds Kafka consumer configuration
type KafkaConfig struct {
	Enabled           bool
	Brokers           []string
	GroupID           string
	Topics            KafkaTopics
	SessionTimeout    time.Duration
	HeartbeatInterval time.Duration
	RebalanceTimeout  time.Duration
	RetentionTime     time.Duration
	MaxProcessingTime time.Duration
	CommitInterval    time.Duration
	Username          string
	Password          string
	SASLEnabled       bool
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
		ScyllaDB: ScyllaDBConfig{
			Hosts:             getEnvAsSlice("SCYLLA_HOSTS", []string{"localhost:9042"}),
			Keyspace:          getEnv("SCYLLA_KEYSPACE", "engagement"),
			Consistency:       getEnv("SCYLLA_CONSISTENCY", "LOCAL_QUORUM"),
			ReplicationFactor: getEnvAsInt("SCYLLA_REPLICATION_FACTOR", 3),
			ConnectionTimeout: getEnvAsDuration("SCYLLA_CONNECTION_TIMEOUT", 10*time.Second),
			RequestTimeout:    getEnvAsDuration("SCYLLA_REQUEST_TIMEOUT", 1*time.Second),
			NumRetries:        getEnvAsInt("SCYLLA_NUM_RETRIES", 3),
			ReconnectInterval: getEnvAsDuration("SCYLLA_RECONNECT_INTERVAL", 60*time.Second),
			Username:          getEnv("SCYLLA_USERNAME", ""),
			Password:          getEnv("SCYLLA_PASSWORD", ""),
		},
		Kafka: KafkaConfig{
			Enabled:           getEnvAsBool("KAFKA_ENABLED", true),
			Brokers:           getEnvAsSlice("KAFKA_BROKERS", []string{"localhost:9092"}),
			GroupID:           getEnv("KAFKA_GROUP_ID", "engagement-service"),
			SessionTimeout:    getEnvAsDuration("KAFKA_SESSION_TIMEOUT", 10*time.Second),
			HeartbeatInterval: getEnvAsDuration("KAFKA_HEARTBEAT_INTERVAL", 3*time.Second),
			RebalanceTimeout:  getEnvAsDuration("KAFKA_REBALANCE_TIMEOUT", 60*time.Second),
			RetentionTime:     getEnvAsDuration("KAFKA_RETENTION_TIME", 24*time.Hour),
			MaxProcessingTime: getEnvAsDuration("KAFKA_MAX_PROCESSING_TIME", 5*time.Minute),
			CommitInterval:    getEnvAsDuration("KAFKA_COMMIT_INTERVAL", 1*time.Second),
			Username:          getEnv("KAFKA_USERNAME", ""),
			Password:          getEnv("KAFKA_PASSWORD", ""),
			SASLEnabled:       getEnvAsBool("KAFKA_SASL_ENABLED", false),
			Topics: KafkaTopics{
				UserLike:    getEnv("KAFKA_TOPIC_USER_LIKE", "user_like"),
				UserComment: getEnv("KAFKA_TOPIC_USER_COMMENT", "user_comment"),
				UserShare:   getEnv("KAFKA_TOPIC_USER_SHARE", "user_share"),
				UserView:    getEnv("KAFKA_TOPIC_USER_VIEW", "user_view"),
				UserSave:    getEnv("KAFKA_TOPIC_USER_SAVE", "user_save"),
				CommentLike: getEnv("KAFKA_TOPIC_COMMENT_LIKE", "comment_like"),
			},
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

func getEnvAsSlice(key string, defaultValue []string) []string {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	return strings.Split(valueStr, ",")
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if value, err := time.ParseDuration(valueStr); err == nil {
		return value
	}
	return defaultValue
}
