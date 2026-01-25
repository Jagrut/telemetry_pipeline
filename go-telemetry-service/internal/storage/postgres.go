package storage

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/telemetry/service/internal/models"
)

// Storage interface for persisting telemetry data
type Storage interface {
	Initialize(ctx context.Context) error
	SaveTelemetry(ctx context.Context, data *models.TelemetryData) error
	SaveBatch(ctx context.Context, data []*models.TelemetryData) error
	GetAllGPUs(ctx context.Context) ([]models.GPU, error)
	GetAllGPUsPaginated(ctx context.Context, limit, offset int) ([]models.GPU, error)
	GetTotalGPUCount(ctx context.Context) (int, error)
	GetTelemetryByGPU(ctx context.Context, query models.TelemetryQuery) ([]models.TelemetryData, error)
	GetTelemetryCount(ctx context.Context, gpuUUID string) (int, error)
	Close() error
}

// PostgresStorage implements Storage using PostgreSQL with TimescaleDB
type PostgresStorage struct {
	db *sql.DB
}

// NewPostgresStorage creates a new PostgreSQL storage with retry logic
func NewPostgresStorage(databaseURL string) (Storage, error) {
	return NewPostgresStorageWithRetry(databaseURL, 30, 2*time.Second)
}

// NewPostgresStorageWithRetry creates a new PostgreSQL storage with configurable retry
func NewPostgresStorageWithRetry(databaseURL string, maxRetries int, retryInterval time.Duration) (Storage, error) {
	var db *sql.DB
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		db, err = sql.Open("postgres", databaseURL)
		if err != nil {
			fmt.Printf("Attempt %d/%d: Failed to open database connection: %v\n", attempt, maxRetries, err)
			time.Sleep(retryInterval)
			continue
		}

		// Test connection
		if err = db.Ping(); err != nil {
			fmt.Printf("Attempt %d/%d: Failed to ping database: %v\n", attempt, maxRetries, err)
			db.Close()
			time.Sleep(retryInterval)
			continue
		}

		// Connection successful
		fmt.Printf("Database connection established on attempt %d\n", attempt)
		break
	}

	if err != nil {
		return nil, fmt.Errorf("failed to connect to database after %d attempts: %w", maxRetries, err)
	}

	// Set connection pool settings
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	return &PostgresStorage{db: db}, nil
}

// Initialize sets up database schema and TimescaleDB hypertable
func (s *PostgresStorage) Initialize(ctx context.Context) error {
	// Create extension if not exists
	_, err := s.db.ExecContext(ctx, `CREATE EXTENSION IF NOT EXISTS timescaledb CASCADE;`)
	if err != nil {
		// TimescaleDB might not be available, continue without it
		fmt.Printf("Warning: Could not enable TimescaleDB extension: %v\n", err)
	}

	// Create telemetry table
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS telemetry (
			id VARCHAR(255) PRIMARY KEY,
			data_timestamp VARCHAR(50) NOT NULL,
			metric_name VARCHAR(100) NOT NULL,
			gpu_id VARCHAR(50) NOT NULL,
			device VARCHAR(50) NOT NULL,
			uuid VARCHAR(255) NOT NULL,
			model_name VARCHAR(100),
			hostname VARCHAR(255),
			container VARCHAR(255),
			pod VARCHAR(255),
			namespace VARCHAR(255),
			value VARCHAR(50),
			labels_raw TEXT,
			processed_at TIMESTAMPTZ NOT NULL,
			row_number BIGINT
		);
	`
	if _, err := s.db.ExecContext(ctx, createTableSQL); err != nil {
		return fmt.Errorf("failed to create telemetry table: %w", err)
	}

	// Try to convert to hypertable (will fail if TimescaleDB not available or already converted)
	_, _ = s.db.ExecContext(ctx, `
		SELECT create_hypertable('telemetry', 'processed_at', 
			if_not_exists => TRUE,
			migrate_data => TRUE
		);
	`)

	// Create indexes
	indexes := []string{
		`CREATE INDEX IF NOT EXISTS idx_telemetry_uuid ON telemetry(uuid);`,
		`CREATE INDEX IF NOT EXISTS idx_telemetry_processed_at ON telemetry(processed_at DESC);`,
		`CREATE INDEX IF NOT EXISTS idx_telemetry_gpu_id ON telemetry(gpu_id);`,
		`CREATE INDEX IF NOT EXISTS idx_telemetry_hostname ON telemetry(hostname);`,
	}

	for _, idx := range indexes {
		if _, err := s.db.ExecContext(ctx, idx); err != nil {
			return fmt.Errorf("failed to create index: %w", err)
		}
	}

	return nil
}

// SaveTelemetry saves a single telemetry entry
func (s *PostgresStorage) SaveTelemetry(ctx context.Context, data *models.TelemetryData) error {
	query := `
		INSERT INTO telemetry (
			id, data_timestamp, metric_name, gpu_id, device, uuid,
			model_name, hostname, container, pod, namespace, value,
			labels_raw, processed_at, row_number
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (id) DO NOTHING
	`

	_, err := s.db.ExecContext(ctx, query,
		data.ID,
		data.DataTimestamp,
		data.MetricName,
		data.GPUID,
		data.Device,
		data.UUID,
		data.ModelName,
		data.Hostname,
		data.Container,
		data.Pod,
		data.Namespace,
		data.Value,
		data.LabelsRaw,
		data.ProcessedAt,
		data.RowNumber,
	)

	return err
}

// SaveBatch saves multiple telemetry entries in a transaction
func (s *PostgresStorage) SaveBatch(ctx context.Context, data []*models.TelemetryData) error {
	if len(data) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, `
		INSERT INTO telemetry (
			id, data_timestamp, metric_name, gpu_id, device, uuid,
			model_name, hostname, container, pod, namespace, value,
			labels_raw, processed_at, row_number
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15)
		ON CONFLICT (id) DO NOTHING
	`)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, d := range data {
		_, err := stmt.ExecContext(ctx,
			d.ID, d.DataTimestamp, d.MetricName, d.GPUID, d.Device,
			d.UUID, d.ModelName, d.Hostname, d.Container, d.Pod,
			d.Namespace, d.Value, d.LabelsRaw, d.ProcessedAt, d.RowNumber,
		)
		if err != nil {
			return fmt.Errorf("failed to insert telemetry: %w", err)
		}
	}

	return tx.Commit()
}

// GetAllGPUs returns unique GPUs in the database with pagination support
func (s *PostgresStorage) GetAllGPUs(ctx context.Context) ([]models.GPU, error) {
	return s.GetAllGPUsPaginated(ctx, 0, 0)
}

// GetAllGPUsPaginated returns unique GPUs with optional limit and offset
func (s *PostgresStorage) GetAllGPUsPaginated(ctx context.Context, limit, offset int) ([]models.GPU, error) {
	query := `
		SELECT DISTINCT uuid, gpu_id, device, model_name, hostname
		FROM telemetry
		ORDER BY hostname, gpu_id
	`

	args := []interface{}{}
	argCount := 0

	if limit > 0 {
		argCount++
		query += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, limit)
	}

	if offset > 0 {
		argCount++
		query += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query GPUs: %w", err)
	}
	defer rows.Close()

	var gpus []models.GPU
	for rows.Next() {
		var gpu models.GPU
		if err := rows.Scan(&gpu.UUID, &gpu.GPUID, &gpu.Device, &gpu.ModelName, &gpu.Hostname); err != nil {
			return nil, fmt.Errorf("failed to scan GPU: %w", err)
		}
		gpus = append(gpus, gpu)
	}

	return gpus, rows.Err()
}

// GetTotalGPUCount returns the total count of unique GPUs
func (s *PostgresStorage) GetTotalGPUCount(ctx context.Context) (int, error) {
	query := `SELECT COUNT(DISTINCT uuid) FROM telemetry`

	var count int
	err := s.db.QueryRowContext(ctx, query).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count GPUs: %w", err)
	}

	return count, nil
}

// GetTelemetryCount returns the total count of telemetry entries for a specific GPU
func (s *PostgresStorage) GetTelemetryCount(ctx context.Context, gpuUUID string) (int, error) {
	query := `SELECT COUNT(*) FROM telemetry WHERE uuid = $1`

	var count int
	err := s.db.QueryRowContext(ctx, query, gpuUUID).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count telemetry: %w", err)
	}

	return count, nil
}

// GetTelemetryByGPU retrieves telemetry data for a specific GPU
func (s *PostgresStorage) GetTelemetryByGPU(ctx context.Context, query models.TelemetryQuery) ([]models.TelemetryData, error) {
	sqlQuery := `
		SELECT id, data_timestamp, metric_name, gpu_id, device, uuid,
		       model_name, hostname, container, pod, namespace, value,
		       labels_raw, processed_at, row_number
		FROM telemetry
		WHERE uuid = $1
	`

	args := []interface{}{query.GPUUUID}
	argCount := 1

	if query.StartTime != nil {
		argCount++
		sqlQuery += fmt.Sprintf(" AND processed_at >= $%d", argCount)
		args = append(args, *query.StartTime)
	}

	if query.EndTime != nil {
		argCount++
		sqlQuery += fmt.Sprintf(" AND processed_at <= $%d", argCount)
		args = append(args, *query.EndTime)
	}

	sqlQuery += " ORDER BY processed_at DESC"

	if query.Limit > 0 {
		argCount++
		sqlQuery += fmt.Sprintf(" LIMIT $%d", argCount)
		args = append(args, query.Limit)
	}

	if query.Offset > 0 {
		argCount++
		sqlQuery += fmt.Sprintf(" OFFSET $%d", argCount)
		args = append(args, query.Offset)
	}

	rows, err := s.db.QueryContext(ctx, sqlQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query telemetry: %w", err)
	}
	defer rows.Close()

	var results []models.TelemetryData
	for rows.Next() {
		var data models.TelemetryData
		if err := rows.Scan(
			&data.ID, &data.DataTimestamp, &data.MetricName, &data.GPUID,
			&data.Device, &data.UUID, &data.ModelName, &data.Hostname,
			&data.Container, &data.Pod, &data.Namespace, &data.Value,
			&data.LabelsRaw, &data.ProcessedAt, &data.RowNumber,
		); err != nil {
			return nil, fmt.Errorf("failed to scan telemetry: %w", err)
		}
		results = append(results, data)
	}

	return results, rows.Err()
}

// Close closes the database connection
func (s *PostgresStorage) Close() error {
	return s.db.Close()
}