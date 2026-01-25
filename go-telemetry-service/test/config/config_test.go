package config_test

import (
        "os"
        "testing"
        "time"

        "github.com/telemetry/service/internal/config"
)

func TestLoadConfig(t *testing.T) {
        originalEnv := make(map[string]string)
        envVars := []string{"QUEUE_ADDR", "API_ADDR", "DATABASE_URL", "CSV_FILE_PATH", "PROCESS_INTERVAL", "ACK_TIMEOUT", "BATCH_SIZE", "MAX_RETRIES"}
        for _, key := range envVars {
                originalEnv[key] = os.Getenv(key)
                os.Unsetenv(key)
        }
        defer func() {
                for key, value := range originalEnv {
                        if value != "" {
                                os.Setenv(key, value)
                        } else {
                                os.Unsetenv(key)
                        }
                }
        }()

        cfg := config.LoadConfig()
        if cfg.QueueAddr != "localhost:50051" {
                t.Errorf("Default QueueAddr = %s, want localhost:50051", cfg.QueueAddr)
        }
        if cfg.APIAddr != ":8080" {
                t.Errorf("Default APIAddr = %s, want :8080", cfg.APIAddr)
        }
        if cfg.ProcessInterval != 5*time.Minute {
                t.Errorf("Default ProcessInterval = %v, want 5m", cfg.ProcessInterval)
        }
        if cfg.AckTimeout != 30*time.Second {
                t.Errorf("Default AckTimeout = %v, want 30s", cfg.AckTimeout)
        }
        if cfg.BatchSize != 10 {
                t.Errorf("Default BatchSize = %d, want 10", cfg.BatchSize)
        }
        if cfg.MaxRetries != 3 {
                t.Errorf("Default MaxRetries = %d, want 3", cfg.MaxRetries)
        }
}

func TestLoadConfigWithEnvVars(t *testing.T) {
        os.Setenv("QUEUE_ADDR", "test-queue:9999")
        os.Setenv("PROCESS_INTERVAL", "10s")
        os.Setenv("BATCH_SIZE", "20")
        defer func() {
                os.Unsetenv("QUEUE_ADDR")
                os.Unsetenv("PROCESS_INTERVAL")
                os.Unsetenv("BATCH_SIZE")
        }()

        cfg := config.LoadConfig()
        if cfg.QueueAddr != "test-queue:9999" {
                t.Errorf("QueueAddr = %s, want test-queue:9999", cfg.QueueAddr)
        }
        if cfg.ProcessInterval != 10*time.Second {
                t.Errorf("ProcessInterval = %v, want 10s", cfg.ProcessInterval)
        }
        if cfg.BatchSize != 20 {
                t.Errorf("BatchSize = %d, want 20", cfg.BatchSize)
        }
}

func TestLoadConfigInvalidValues(t *testing.T) {
        os.Setenv("BATCH_SIZE", "invalid")
        os.Setenv("PROCESS_INTERVAL", "invalid")
        defer func() {
                os.Unsetenv("BATCH_SIZE")
                os.Unsetenv("PROCESS_INTERVAL")
        }()

        cfg := config.LoadConfig()
        if cfg.BatchSize != 10 {
                t.Errorf("BatchSize with invalid env = %d, want default 10", cfg.BatchSize)
        }
        if cfg.ProcessInterval != 5*time.Minute {
                t.Errorf("ProcessInterval with invalid env = %v, want default 5m", cfg.ProcessInterval)
        }
}

func TestLoadConfigAllEnvVars(t *testing.T) {
        // Set all environment variables
        os.Setenv("QUEUE_ADDR", "custom-queue:8888")
        os.Setenv("API_ADDR", ":9090")
        os.Setenv("DATABASE_URL", "postgres://test:test@testhost:5432/testdb")
        os.Setenv("CSV_FILE_PATH", "/custom/path/data.csv")
        os.Setenv("PROCESS_INTERVAL", "1m")
        os.Setenv("ACK_TIMEOUT", "15s")
        os.Setenv("BATCH_SIZE", "50")
        os.Setenv("MAX_RETRIES", "5")
        os.Setenv("COMPONENT_ID", "test-component-123")

        defer func() {
                os.Unsetenv("QUEUE_ADDR")
                os.Unsetenv("API_ADDR")
                os.Unsetenv("DATABASE_URL")
                os.Unsetenv("CSV_FILE_PATH")
                os.Unsetenv("PROCESS_INTERVAL")
                os.Unsetenv("ACK_TIMEOUT")
                os.Unsetenv("BATCH_SIZE")
                os.Unsetenv("MAX_RETRIES")
                os.Unsetenv("COMPONENT_ID")
        }()

        cfg := config.LoadConfig()

        if cfg.QueueAddr != "custom-queue:8888" {
                t.Errorf("QueueAddr = %s, want custom-queue:8888", cfg.QueueAddr)
        }
        if cfg.APIAddr != ":9090" {
                t.Errorf("APIAddr = %s, want :9090", cfg.APIAddr)
        }
        if cfg.DatabaseURL != "postgres://test:test@testhost:5432/testdb" {
                t.Errorf("DatabaseURL = %s, want postgres://test:test@testhost:5432/testdb", cfg.DatabaseURL)
        }
        if cfg.CSVFilePath != "/custom/path/data.csv" {
                t.Errorf("CSVFilePath = %s, want /custom/path/data.csv", cfg.CSVFilePath)
        }
        if cfg.ProcessInterval != 1*time.Minute {
                t.Errorf("ProcessInterval = %v, want 1m", cfg.ProcessInterval)
        }
        if cfg.AckTimeout != 15*time.Second {
                t.Errorf("AckTimeout = %v, want 15s", cfg.AckTimeout)
        }
        if cfg.BatchSize != 50 {
                t.Errorf("BatchSize = %d, want 50", cfg.BatchSize)
        }
        if cfg.MaxRetries != 5 {
                t.Errorf("MaxRetries = %d, want 5", cfg.MaxRetries)
        }
        if cfg.ComponentID != "test-component-123" {
                t.Errorf("ComponentID = %s, want test-component-123", cfg.ComponentID)
        }
}

func TestLoadConfigDurationFormats(t *testing.T) {
        tests := []struct {
                name     string
                envValue string
                expected time.Duration
        }{
                {"seconds", "30s", 30 * time.Second},
                {"minutes", "5m", 5 * time.Minute},
                {"hours", "1h", 1 * time.Hour},
                {"mixed", "1h30m", 90 * time.Minute},
                {"milliseconds", "500ms", 500 * time.Millisecond},
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        os.Setenv("PROCESS_INTERVAL", tt.envValue)
                        defer os.Unsetenv("PROCESS_INTERVAL")

                        cfg := config.LoadConfig()
                        if cfg.ProcessInterval != tt.expected {
                                t.Errorf("ProcessInterval = %v, want %v", cfg.ProcessInterval, tt.expected)
                        }
                })
        }
}

func TestLoadConfigIntegerEdgeCases(t *testing.T) {
        tests := []struct {
                name         string
                envValue     string
                expectedSize int
        }{
                {"zero", "0", 0},
                {"negative", "-1", -1}, // Negative values are parsed as valid integers
                {"large", "1000", 1000},
                {"float", "10.5", 10}, // Should use default (invalid)
                {"empty", "", 10},     // Should use default
        }

        for _, tt := range tests {
                t.Run(tt.name, func(t *testing.T) {
                        if tt.envValue != "" {
                                os.Setenv("BATCH_SIZE", tt.envValue)
                        } else {
                                os.Unsetenv("BATCH_SIZE")
                        }
                        defer os.Unsetenv("BATCH_SIZE")

                        cfg := config.LoadConfig()
                        if cfg.BatchSize != tt.expectedSize {
                                t.Errorf("BatchSize = %d, want %d", cfg.BatchSize, tt.expectedSize)
                        }
                })
        }
}

func TestConfigComponentIDGeneration(t *testing.T) {
        // Unset COMPONENT_ID to test auto-generation
        os.Unsetenv("COMPONENT_ID")

        cfg := config.LoadConfig()

        // ComponentID should not be empty
        if cfg.ComponentID == "" {
                t.Error("ComponentID should not be empty when auto-generated")
        }

        // Should contain hostname separator
        if len(cfg.ComponentID) < 2 {
                t.Error("ComponentID should have reasonable length")
        }
}

func TestConfigDatabaseURLDefault(t *testing.T) {
        os.Unsetenv("DATABASE_URL")

        cfg := config.LoadConfig()

        expectedDefault := "postgres://telemetry:telemetry@localhost:5432/telemetry?sslmode=disable"
        if cfg.DatabaseURL != expectedDefault {
                t.Errorf("DatabaseURL = %s, want %s", cfg.DatabaseURL, expectedDefault)
        }
}

func TestConfigCSVFilePathDefault(t *testing.T) {
        os.Unsetenv("CSV_FILE_PATH")

        cfg := config.LoadConfig()

        expectedDefault := "data/dcgm_metrics.csv"
        if cfg.CSVFilePath != expectedDefault {
                t.Errorf("CSVFilePath = %s, want %s", cfg.CSVFilePath, expectedDefault)
        }
}