package models

import (
	"time"
)

// TelemetryData represents a single GPU telemetry entry
type TelemetryData struct {
	ID            string    `json:"id"`
	DataTimestamp string    `json:"datatimestamp"`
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

// GPU represents a GPU entity
type GPU struct {
	UUID      string `json:"uuid"`
	GPUID     string `json:"gpu_id"`
	Device    string `json:"device"`
	ModelName string `json:"model_name"`
	Hostname  string `json:"hostname"`
}

// TelemetryQuery represents query parameters for telemetry data
type TelemetryQuery struct {
	GPUUUID   string
	StartTime *time.Time
	EndTime   *time.Time
	Limit     int
	Offset    int
}