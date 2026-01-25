package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the telemetry service
type Config struct {
	QueueAddr        string
	APIAddr          string
	DatabaseURL      string
	CSVFilePath      string
	ProcessInterval  time.Duration
	AckTimeout       time.Duration
	BatchSize        int
	MaxRetries       int
	ComponentID      string
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	return &Config{
		QueueAddr:       getEnv("QUEUE_ADDR", "localhost:50051"),
		APIAddr:         getEnv("API_ADDR", ":8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://telemetry:telemetry@localhost:5432/telemetry?sslmode=disable"),
		CSVFilePath:     getEnv("CSV_FILE_PATH", "data/dcgm_metrics.csv"),
		ProcessInterval: getDurationEnv("PROCESS_INTERVAL", 5*time.Minute),
		AckTimeout:      getDurationEnv("ACK_TIMEOUT", 30*time.Second),
		BatchSize:       getIntEnv("BATCH_SIZE", 10),
		MaxRetries:      getIntEnv("MAX_RETRIES", 3),
		ComponentID:     getEnv("COMPONENT_ID", generateID()),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}

func getDurationEnv(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}

func generateID() string {
	hostname, _ := os.Hostname()
	if hostname == "" {
		hostname = "unknown"
	}
	return hostname + "-" + strconv.FormatInt(time.Now().UnixNano(), 36)
}