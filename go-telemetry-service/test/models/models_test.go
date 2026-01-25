package models_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/telemetry/service/internal/models"
)

// TestTelemetryDataJSONSerialization tests JSON marshaling/unmarshaling
func TestTelemetryDataJSONSerialization(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	original := models.TelemetryData{
		ID:            "test-id-001",
		DataTimestamp: "2025-01-15T10:30:00Z",
		MetricName:    "DCGM_FI_DEV_GPU_UTIL",
		GPUID:         "0",
		Device:        "nvidia0",
		UUID:          "GPU-abc123",
		ModelName:     "NVIDIA H100",
		Hostname:      "compute-node-1",
		Container:     "pytorch",
		Pod:           "training-pod-0",
		Namespace:     "ml-workloads",
		Value:         "95.5",
		LabelsRaw:     `{"job":"training"}`,
		ProcessedAt:   now,
		RowNumber:     42,
	}

	// Marshal to JSON
	jsonBytes, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("Failed to marshal TelemetryData: %v", err)
	}

	// Unmarshal back
	var decoded models.TelemetryData
	if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal TelemetryData: %v", err)
	}

	// Verify fields
	if decoded.ID != original.ID {
		t.Errorf("ID mismatch: got %s, want %s", decoded.ID, original.ID)
	}
	if decoded.MetricName != original.MetricName {
		t.Errorf("MetricName mismatch: got %s, want %s", decoded.MetricName, original.MetricName)
	}
	if decoded.UUID != original.UUID {
		t.Errorf("UUID mismatch: got %s, want %s", decoded.UUID, original.UUID)
	}
	if decoded.Value != original.Value {
		t.Errorf("Value mismatch: got %s, want %s", decoded.Value, original.Value)
	}
	if decoded.RowNumber != original.RowNumber {
		t.Errorf("RowNumber mismatch: got %d, want %d", decoded.RowNumber, original.RowNumber)
	}
}

// TestTelemetryDataFields tests all TelemetryData fields
func TestTelemetryDataFields(t *testing.T) {
	data := models.TelemetryData{}

	// Test zero values
	if data.ID != "" {
		t.Error("ID should be empty by default")
	}
	if data.RowNumber != 0 {
		t.Error("RowNumber should be 0 by default")
	}
	if !data.ProcessedAt.IsZero() {
		t.Error("ProcessedAt should be zero by default")
	}

	// Test field assignment
	data.ID = "test-123"
	data.MetricName = "GPU_UTIL"
	data.Value = "100"
	data.RowNumber = 999

	if data.ID != "test-123" {
		t.Errorf("ID = %s, want test-123", data.ID)
	}
	if data.RowNumber != 999 {
		t.Errorf("RowNumber = %d, want 999", data.RowNumber)
	}
}

// TestGPUModel tests the GPU model structure
func TestGPUModel(t *testing.T) {
	gpu := models.GPU{
		UUID:      "GPU-xyz789",
		GPUID:     "1",
		Device:    "nvidia1",
		ModelName: "NVIDIA A100",
		Hostname:  "gpu-server-1",
	}

	if gpu.UUID != "GPU-xyz789" {
		t.Errorf("UUID = %s, want GPU-xyz789", gpu.UUID)
	}
	if gpu.GPUID != "1" {
		t.Errorf("GPUID = %s, want 1", gpu.GPUID)
	}
	if gpu.Device != "nvidia1" {
		t.Errorf("Device = %s, want nvidia1", gpu.Device)
	}
	if gpu.ModelName != "NVIDIA A100" {
		t.Errorf("ModelName = %s, want NVIDIA A100", gpu.ModelName)
	}
	if gpu.Hostname != "gpu-server-1" {
		t.Errorf("Hostname = %s, want gpu-server-1", gpu.Hostname)
	}
}

// TestGPUJSONSerialization tests GPU JSON marshaling
func TestGPUJSONSerialization(t *testing.T) {
	gpu := models.GPU{
		UUID:      "GPU-test-001",
		GPUID:     "0",
		Device:    "nvidia0",
		ModelName: "NVIDIA V100",
		Hostname:  "host-1",
	}

	jsonBytes, err := json.Marshal(gpu)
	if err != nil {
		t.Fatalf("Failed to marshal GPU: %v", err)
	}

	var decoded models.GPU
	if err := json.Unmarshal(jsonBytes, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal GPU: %v", err)
	}

	if decoded.UUID != gpu.UUID {
		t.Errorf("UUID mismatch: got %s, want %s", decoded.UUID, gpu.UUID)
	}
	if decoded.ModelName != gpu.ModelName {
		t.Errorf("ModelName mismatch: got %s, want %s", decoded.ModelName, gpu.ModelName)
	}
}

// TestTelemetryQueryModel tests the TelemetryQuery structure
func TestTelemetryQueryModel(t *testing.T) {
	// Test with nil time pointers
	query := models.TelemetryQuery{
		GPUUUID:   "GPU-query-test",
		StartTime: nil,
		EndTime:   nil,
		Limit:     50,
		Offset:    100,
	}

	if query.GPUUUID != "GPU-query-test" {
		t.Errorf("GPUUUID = %s, want GPU-query-test", query.GPUUUID)
	}
	if query.StartTime != nil {
		t.Error("StartTime should be nil")
	}
	if query.EndTime != nil {
		t.Error("EndTime should be nil")
	}
	if query.Limit != 50 {
		t.Errorf("Limit = %d, want 50", query.Limit)
	}
	if query.Offset != 100 {
		t.Errorf("Offset = %d, want 100", query.Offset)
	}
}

// TestTelemetryQueryWithTimeRange tests TelemetryQuery with time range
func TestTelemetryQueryWithTimeRange(t *testing.T) {
	startTime := time.Now().Add(-24 * time.Hour)
	endTime := time.Now()

	query := models.TelemetryQuery{
		GPUUUID:   "GPU-time-test",
		StartTime: &startTime,
		EndTime:   &endTime,
		Limit:     25,
		Offset:    0,
	}

	if query.StartTime == nil {
		t.Fatal("StartTime should not be nil")
	}
	if query.EndTime == nil {
		t.Fatal("EndTime should not be nil")
	}
	if !query.StartTime.Equal(startTime) {
		t.Errorf("StartTime mismatch: got %v, want %v", query.StartTime, startTime)
	}
	if !query.EndTime.Equal(endTime) {
		t.Errorf("EndTime mismatch: got %v, want %v", query.EndTime, endTime)
	}
}

// TestTelemetryQueryTimeValidation tests time range validation logic
func TestTelemetryQueryTimeValidation(t *testing.T) {
	tests := []struct {
		name        string
		startTime   time.Time
		endTime     time.Time
		expectValid bool
	}{
		{
			name:        "valid range - start before end",
			startTime:   time.Now().Add(-1 * time.Hour),
			endTime:     time.Now(),
			expectValid: true,
		},
		{
			name:        "invalid range - start after end",
			startTime:   time.Now(),
			endTime:     time.Now().Add(-1 * time.Hour),
			expectValid: false,
		},
		{
			name:        "edge case - same time",
			startTime:   time.Now(),
			endTime:     time.Now(),
			expectValid: true, // Equal times should be valid
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query := models.TelemetryQuery{
				GPUUUID:   "GPU-validation-test",
				StartTime: &tt.startTime,
				EndTime:   &tt.endTime,
			}

			// Validation logic (same as API handler)
			isValid := !query.StartTime.After(*query.EndTime)

			if isValid != tt.expectValid {
				t.Errorf("validation = %v, want %v", isValid, tt.expectValid)
			}
		})
	}
}

// TestMultipleGPUs tests handling multiple GPU instances
func TestMultipleGPUs(t *testing.T) {
	gpus := []models.GPU{
		{UUID: "GPU-001", GPUID: "0", Device: "nvidia0", ModelName: "H100", Hostname: "node1"},
		{UUID: "GPU-002", GPUID: "1", Device: "nvidia1", ModelName: "H100", Hostname: "node1"},
		{UUID: "GPU-003", GPUID: "0", Device: "nvidia0", ModelName: "A100", Hostname: "node2"},
	}

	if len(gpus) != 3 {
		t.Errorf("Expected 3 GPUs, got %d", len(gpus))
	}

	// Test uniqueness
	uuids := make(map[string]bool)
	for _, gpu := range gpus {
		if uuids[gpu.UUID] {
			t.Errorf("Duplicate UUID found: %s", gpu.UUID)
		}
		uuids[gpu.UUID] = true
	}
}

// TestTelemetryDataBatch tests batch operations on telemetry data
func TestTelemetryDataBatch(t *testing.T) {
	now := time.Now()
	batch := make([]*models.TelemetryData, 100)

	for i := 0; i < 100; i++ {
		batch[i] = &models.TelemetryData{
			ID:          "batch-" + string(rune('0'+i%10)),
			UUID:        "GPU-batch-test",
			MetricName:  "DCGM_FI_DEV_GPU_UTIL",
			Value:       "50",
			ProcessedAt: now,
			RowNumber:   int64(i),
		}
	}

	if len(batch) != 100 {
		t.Errorf("Batch size = %d, want 100", len(batch))
	}

	// Verify first and last
	if batch[0].RowNumber != 0 {
		t.Errorf("First item RowNumber = %d, want 0", batch[0].RowNumber)
	}
	if batch[99].RowNumber != 99 {
		t.Errorf("Last item RowNumber = %d, want 99", batch[99].RowNumber)
	}
}

// TestTelemetryDataEmptyFields tests handling of empty/optional fields
func TestTelemetryDataEmptyFields(t *testing.T) {
	// Minimal telemetry data with only required fields
	data := models.TelemetryData{
		ID:          "minimal-001",
		UUID:        "GPU-minimal",
		MetricName:  "TEST_METRIC",
		ProcessedAt: time.Now(),
	}

	// Optional fields should be empty
	if data.Container != "" {
		t.Errorf("Container should be empty, got %s", data.Container)
	}
	if data.Pod != "" {
		t.Errorf("Pod should be empty, got %s", data.Pod)
	}
	if data.Namespace != "" {
		t.Errorf("Namespace should be empty, got %s", data.Namespace)
	}
	if data.LabelsRaw != "" {
		t.Errorf("LabelsRaw should be empty, got %s", data.LabelsRaw)
	}
}

// TestGPUModelVariants tests different GPU model name formats
func TestGPUModelVariants(t *testing.T) {
	modelNames := []string{
		"NVIDIA H100 80GB HBM3",
		"NVIDIA A100-SXM4-40GB",
		"NVIDIA V100-PCIE-16GB",
		"NVIDIA RTX 4090",
		"NVIDIA Tesla T4",
	}

	for _, modelName := range modelNames {
		gpu := models.GPU{
			UUID:      "GPU-test",
			ModelName: modelName,
		}

		if gpu.ModelName != modelName {
			t.Errorf("ModelName = %s, want %s", gpu.ModelName, modelName)
		}
	}
}
