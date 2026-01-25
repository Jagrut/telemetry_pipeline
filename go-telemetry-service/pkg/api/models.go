package api

import (
	"time"
)

// PaginationMetadata represents pagination information
type PaginationMetadata struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	TotalCount int `json:"total_count"`
	TotalPages int `json:"total_pages"`
}

// GPUResponse represents a GPU in API responses
type GPUResponse struct {
	UUID      string `json:"uuid"`
	GPUID     string `json:"gpu_id"`
	Device    string `json:"device"`
	ModelName string `json:"model_name"`
	Hostname  string `json:"hostname"`
}

// GPUListResponse represents paginated GPU list response
type GPUListResponse struct {
	GPUs          []GPUResponse       `json:"gpus"`
	TotalGPUCount int                 `json:"total_gpu_count"` // Total unique GPUs in system
	Pagination    PaginationMetadata  `json:"pagination"`
}

// TelemetryResponse represents telemetry data in API responses
type TelemetryResponse struct {
	ID            string    `json:"id"`
	DataTimestamp string    `json:"data_timestamp"`
	MetricName    string    `json:"metric_name"`
	GPUID         string    `json:"gpu_id"`
	Device        string    `json:"device"`
	UUID          string    `json:"uuid"`
	ModelName     string    `json:"model_name"`
	Hostname      string    `json:"hostname"`
	Container     string    `json:"container"`
	Pod           string    `json:"pod"`
	Namespace     string    `json:"namespace"`
	Value         string    `json:"value"`
	LabelsRaw     string    `json:"labels_raw"`
	ProcessedAt   time.Time `json:"processed_at"`
	RowNumber     int64     `json:"row_number"`
}

// TelemetryListResponse represents paginated telemetry data
type TelemetryListResponse struct {
	Telemetry  []TelemetryResponse `json:"telemetry"`
	Pagination PaginationMetadata  `json:"pagination"`
}

// ErrorResponse represents an error in API responses
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
}

// HealthResponse represents the health status
type HealthResponse struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}