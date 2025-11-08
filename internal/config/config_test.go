package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Test default values
	if cfg.App.Name == "" {
		t.Error("expected app name to be set")
	}

	if cfg.App.Port == 0 {
		t.Error("expected app port to be set")
	}

	if cfg.Database.Host == "" {
		t.Error("expected database host to be set")
	}
}

func TestDatabaseDSN(t *testing.T) {
	cfg := &DatabaseConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "testuser",
		Password: "testpass",
		Name:     "testdb",
		SSLMode:  "disable",
	}

	expected := "host=localhost port=5432 user=testuser password=testpass dbname=testdb sslmode=disable"
	actual := cfg.DSN()

	if actual != expected {
		t.Errorf("expected DSN %q, got %q", expected, actual)
	}
}

func TestGetEnvDefaults(t *testing.T) {
	// Test string default
	if val := getEnv("NONEXISTENT_VAR", "default"); val != "default" {
		t.Errorf("expected 'default', got %q", val)
	}

	// Test int default
	if val := getEnvAsInt("NONEXISTENT_VAR", 42); val != 42 {
		t.Errorf("expected 42, got %d", val)
	}

	// Test bool default
	if val := getEnvAsBool("NONEXISTENT_VAR", true); val != true {
		t.Errorf("expected true, got %v", val)
	}

	// Test duration default
	expected := 5 * time.Second
	if val := getEnvAsDuration("NONEXISTENT_VAR", expected); val != expected {
		t.Errorf("expected %v, got %v", expected, val)
	}

	// Test slice default
	expectedSlice := []string{"a", "b", "c"}
	actualSlice := getEnvAsSlice("NONEXISTENT_VAR", expectedSlice)
	if len(actualSlice) != len(expectedSlice) {
		t.Errorf("expected slice length %d, got %d", len(expectedSlice), len(actualSlice))
	}
}
