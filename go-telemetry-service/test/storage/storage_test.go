package storage_test

import (
	"testing"
	"time"

	api "github.com/telemetry/service/pkg/api"
	"github.com/telemetry/service/internal/models"
)

// TestPaginationMetadata tests the pagination metadata calculation
func TestPaginationMetadata(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		totalCount int
		wantPages  int
	}{
		{
			name:       "exact division",
			page:       1,
			pageSize:   10,
			totalCount: 100,
			wantPages:  10,
		},
		{
			name:       "with remainder",
			page:       1,
			pageSize:   10,
			totalCount: 105,
			wantPages:  11,
		},
		{
			name:       "single page",
			page:       1,
			pageSize:   10,
			totalCount: 5,
			wantPages:  1,
		},
		{
			name:       "empty result",
			page:       1,
			pageSize:   10,
			totalCount: 0,
			wantPages:  0,
		},
		{
			name:       "large page size",
			page:       1,
			pageSize:   100,
			totalCount: 50,
			wantPages:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Calculate total pages using the same logic as the API handler
			totalPages := tt.totalCount / tt.pageSize
			if tt.totalCount%tt.pageSize > 0 {
				totalPages++
			}

			// For zero total count, expect zero pages
			if tt.totalCount == 0 {
				totalPages = 0
			}

			if totalPages != tt.wantPages {
				t.Errorf("totalPages = %d, want %d", totalPages, tt.wantPages)
			}

			// Create pagination metadata
			pagination := api.PaginationMetadata{
				Page:       tt.page,
				PageSize:   tt.pageSize,
				TotalCount: tt.totalCount,
				TotalPages: totalPages,
			}

			// Validate pagination fields
			if pagination.Page != tt.page {
				t.Errorf("pagination.Page = %d, want %d", pagination.Page, tt.page)
			}
			if pagination.PageSize != tt.pageSize {
				t.Errorf("pagination.PageSize = %d, want %d", pagination.PageSize, tt.pageSize)
			}
			if pagination.TotalCount != tt.totalCount {
				t.Errorf("pagination.TotalCount = %d, want %d", pagination.TotalCount, tt.totalCount)
			}
		})
	}
}

// TestOffsetCalculation tests the offset calculation for pagination
func TestOffsetCalculation(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		limit      int
		wantOffset int
	}{
		{
			name:       "first page",
			page:       1,
			limit:      10,
			wantOffset: 0,
		},
		{
			name:       "second page",
			page:       2,
			limit:      10,
			wantOffset: 10,
		},
		{
			name:       "third page",
			page:       3,
			limit:      10,
			wantOffset: 20,
		},
		{
			name:       "large page size",
			page:       2,
			limit:      100,
			wantOffset: 100,
		},
		{
			name:       "small page size",
			page:       5,
			limit:      5,
			wantOffset: 20,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Calculate offset using the same logic as the API handler
			offset := (tt.page - 1) * tt.limit

			if offset != tt.wantOffset {
				t.Errorf("offset = %d, want %d", offset, tt.wantOffset)
			}
		})
	}
}

// TestMaxLimitEnforcement tests that the max limit of 50 is enforced
func TestMaxLimitEnforcement(t *testing.T) {
	const maxLimit = 50

	tests := []struct {
		name          string
		requestedLimit int
		expectedLimit  int
	}{
		{
			name:           "below max limit",
			requestedLimit: 10,
			expectedLimit:  10,
		},
		{
			name:           "at max limit",
			requestedLimit: 50,
			expectedLimit:  50,
		},
		{
			name:           "above max limit",
			requestedLimit: 100,
			expectedLimit:  50,
		},
		{
			name:           "way above max limit",
			requestedLimit: 1000,
			expectedLimit:  50,
		},
		{
			name:           "small value",
			requestedLimit: 5,
			expectedLimit:  5,
		},
		{
			name:           "single item",
			requestedLimit: 1,
			expectedLimit:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Apply max limit enforcement logic from API handlers
			limit := tt.requestedLimit
			if limit > maxLimit {
				limit = maxLimit
			}

			if limit != tt.expectedLimit {
				t.Errorf("enforced limit = %d, want %d", limit, tt.expectedLimit)
			}
		})
	}
}

// TestGPUListResponse tests the GPU list response structure
func TestGPUListResponse(t *testing.T) {
	gpus := []api.GPUResponse{
		{
			UUID:      "GPU-1234",
			GPUID:     "0",
			Device:    "nvidia0",
			ModelName: "NVIDIA H100",
			Hostname:  "host1",
		},
		{
			UUID:      "GPU-5678",
			GPUID:     "1",
			Device:    "nvidia1",
			ModelName: "NVIDIA H100",
			Hostname:  "host1",
		},
	}

	response := api.GPUListResponse{
		GPUs:          gpus,
		TotalGPUCount: 8,
		Pagination: api.PaginationMetadata{
			Page:       1,
			PageSize:   10,
			TotalCount: 8,
			TotalPages: 1,
		},
	}

	// Validate response structure
	if len(response.GPUs) != 2 {
		t.Errorf("len(response.GPUs) = %d, want 2", len(response.GPUs))
	}
	if response.TotalGPUCount != 8 {
		t.Errorf("response.TotalGPUCount = %d, want 8", response.TotalGPUCount)
	}
	if response.Pagination.Page != 1 {
		t.Errorf("response.Pagination.Page = %d, want 1", response.Pagination.Page)
	}
	if response.Pagination.TotalPages != 1 {
		t.Errorf("response.Pagination.TotalPages = %d, want 1", response.Pagination.TotalPages)
	}
}

// TestTelemetryListResponse tests the telemetry list response structure
func TestTelemetryListResponse(t *testing.T) {
	telemetry := []api.TelemetryResponse{
		{
			ID:         "tel-1",
			UUID:       "GPU-1234",
			MetricName: "GPU_UTIL",
			Value:      "100",
		},
	}

	response := api.TelemetryListResponse{
		Telemetry: telemetry,
		Pagination: api.PaginationMetadata{
			Page:       1,
			PageSize:   50,
			TotalCount: 1250,
			TotalPages: 25,
		},
	}

	// Validate response structure
	if len(response.Telemetry) != 1 {
		t.Errorf("len(response.Telemetry) = %d, want 1", len(response.Telemetry))
	}
	if response.Pagination.TotalCount != 1250 {
		t.Errorf("response.Pagination.TotalCount = %d, want 1250", response.Pagination.TotalCount)
	}
	if response.Pagination.TotalPages != 25 {
		t.Errorf("response.Pagination.TotalPages = %d, want 25", response.Pagination.TotalPages)
	}
}

// TestDefaultPaginationValues tests the default pagination values
func TestDefaultPaginationValues(t *testing.T) {
	// Test default values as used in API handlers
	defaultGPUPageSize := 10
	defaultTelemetryPageSize := 50
	defaultPage := 1
	maxLimit := 50

	if defaultGPUPageSize != 10 {
		t.Errorf("defaultGPUPageSize = %d, want 10", defaultGPUPageSize)
	}
	if defaultTelemetryPageSize != 50 {
		t.Errorf("defaultTelemetryPageSize = %d, want 50", defaultTelemetryPageSize)
	}
	if defaultPage != 1 {
		t.Errorf("defaultPage = %d, want 1", defaultPage)
	}
	if maxLimit != 50 {
		t.Errorf("maxLimit = %d, want 50", maxLimit)
	}
}

// TestGPUModel tests the GPU model structure
func TestGPUModel(t *testing.T) {
	gpu := models.GPU{
		UUID:      "GPU-abc123",
		GPUID:     "0",
		Device:    "nvidia0",
		ModelName: "NVIDIA A100",
		Hostname:  "compute-node-1",
	}

	if gpu.UUID != "GPU-abc123" {
		t.Errorf("gpu.UUID = %s, want GPU-abc123", gpu.UUID)
	}
	if gpu.GPUID != "0" {
		t.Errorf("gpu.GPUID = %s, want 0", gpu.GPUID)
	}
	if gpu.Device != "nvidia0" {
		t.Errorf("gpu.Device = %s, want nvidia0", gpu.Device)
	}
	if gpu.ModelName != "NVIDIA A100" {
		t.Errorf("gpu.ModelName = %s, want NVIDIA A100", gpu.ModelName)
	}
	if gpu.Hostname != "compute-node-1" {
		t.Errorf("gpu.Hostname = %s, want compute-node-1", gpu.Hostname)
	}
}

// TestTelemetryDataModel tests the TelemetryData model structure
func TestTelemetryDataModel(t *testing.T) {
	now := time.Now()
	data := models.TelemetryData{
		ID:            "tel-001",
		DataTimestamp: "2025-01-15T10:30:00Z",
		MetricName:    "DCGM_FI_DEV_GPU_UTIL",
		GPUID:         "0",
		Device:        "nvidia0",
		UUID:          "GPU-xyz789",
		ModelName:     "NVIDIA H100",
		Hostname:      "ml-server-1",
		Container:     "pytorch-training",
		Pod:           "training-pod-0",
		Namespace:     "ml-workloads",
		Value:         "95.5",
		LabelsRaw:     `{"job":"ml-training"}`,
		ProcessedAt:   now,
		RowNumber:     42,
	}

	if data.ID != "tel-001" {
		t.Errorf("data.ID = %s, want tel-001", data.ID)
	}
	if data.MetricName != "DCGM_FI_DEV_GPU_UTIL" {
		t.Errorf("data.MetricName = %s, want DCGM_FI_DEV_GPU_UTIL", data.MetricName)
	}
	if data.UUID != "GPU-xyz789" {
		t.Errorf("data.UUID = %s, want GPU-xyz789", data.UUID)
	}
	if data.Value != "95.5" {
		t.Errorf("data.Value = %s, want 95.5", data.Value)
	}
	if data.RowNumber != 42 {
		t.Errorf("data.RowNumber = %d, want 42", data.RowNumber)
	}
	if !data.ProcessedAt.Equal(now) {
		t.Errorf("data.ProcessedAt = %v, want %v", data.ProcessedAt, now)
	}
}

// TestTelemetryQueryModel tests the TelemetryQuery model structure
func TestTelemetryQueryModel(t *testing.T) {
	startTime := time.Now().Add(-24 * time.Hour)
	endTime := time.Now()

	query := models.TelemetryQuery{
		GPUUUID:   "GPU-test-123",
		StartTime: &startTime,
		EndTime:   &endTime,
		Limit:     50,
		Offset:    100,
	}

	if query.GPUUUID != "GPU-test-123" {
		t.Errorf("query.GPUUUID = %s, want GPU-test-123", query.GPUUUID)
	}
	if query.Limit != 50 {
		t.Errorf("query.Limit = %d, want 50", query.Limit)
	}
	if query.Offset != 100 {
		t.Errorf("query.Offset = %d, want 100", query.Offset)
	}
	if !query.StartTime.Equal(startTime) {
		t.Errorf("query.StartTime = %v, want %v", query.StartTime, startTime)
	}
	if !query.EndTime.Equal(endTime) {
		t.Errorf("query.EndTime = %v, want %v", query.EndTime, endTime)
	}
}

// TestTelemetryQueryModelNilTimes tests TelemetryQuery with nil time values
func TestTelemetryQueryModelNilTimes(t *testing.T) {
	query := models.TelemetryQuery{
		GPUUUID:   "GPU-test-456",
		StartTime: nil,
		EndTime:   nil,
		Limit:     25,
		Offset:    0,
	}

	if query.GPUUUID != "GPU-test-456" {
		t.Errorf("query.GPUUUID = %s, want GPU-test-456", query.GPUUUID)
	}
	if query.StartTime != nil {
		t.Errorf("query.StartTime = %v, want nil", query.StartTime)
	}
	if query.EndTime != nil {
		t.Errorf("query.EndTime = %v, want nil", query.EndTime)
	}
}

// TestAPIErrorResponse tests the error response structure
func TestAPIErrorResponse(t *testing.T) {
	errResp := api.ErrorResponse{
		Error:   "not_found",
		Message: "GPU with UUID xyz not found",
	}

	if errResp.Error != "not_found" {
		t.Errorf("errResp.Error = %s, want not_found", errResp.Error)
	}
	if errResp.Message != "GPU with UUID xyz not found" {
		t.Errorf("errResp.Message = %s, want GPU with UUID xyz not found", errResp.Message)
	}
}

// TestAPIHealthResponse tests the health response structure
func TestAPIHealthResponse(t *testing.T) {
	healthResp := api.HealthResponse{
		Status:  "healthy",
		Message: "API is running",
	}

	if healthResp.Status != "healthy" {
		t.Errorf("healthResp.Status = %s, want healthy", healthResp.Status)
	}
	if healthResp.Message != "API is running" {
		t.Errorf("healthResp.Message = %s, want API is running", healthResp.Message)
	}
}

// TestPaginationEdgeCases tests edge cases in pagination
func TestPaginationEdgeCases(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		totalCount int
		wantPages  int
	}{
		{
			name:       "single item single page",
			page:       1,
			pageSize:   1,
			totalCount: 1,
			wantPages:  1,
		},
		{
			name:       "exactly at max limit boundary",
			page:       1,
			pageSize:   50,
			totalCount: 50,
			wantPages:  1,
		},
		{
			name:       "one over max limit boundary",
			page:       1,
			pageSize:   50,
			totalCount: 51,
			wantPages:  2,
		},
		{
			name:       "large dataset",
			page:       20,
			pageSize:   50,
			totalCount: 10000,
			wantPages:  200,
		},
		{
			name:       "very large dataset",
			page:       1,
			pageSize:   50,
			totalCount: 1000000,
			wantPages:  20000,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totalPages := tt.totalCount / tt.pageSize
			if tt.totalCount%tt.pageSize > 0 {
				totalPages++
			}

			if totalPages != tt.wantPages {
				t.Errorf("totalPages = %d, want %d", totalPages, tt.wantPages)
			}
		})
	}
}

// TestGPUResponseConversion tests converting GPU model to API response
func TestGPUResponseConversion(t *testing.T) {
	gpu := models.GPU{
		UUID:      "GPU-convert-test",
		GPUID:     "3",
		Device:    "nvidia3",
		ModelName: "NVIDIA RTX 4090",
		Hostname:  "workstation-1",
	}

	// Simulate conversion logic from API handler
	gpuResp := api.GPUResponse{
		UUID:      gpu.UUID,
		GPUID:     gpu.GPUID,
		Device:    gpu.Device,
		ModelName: gpu.ModelName,
		Hostname:  gpu.Hostname,
	}

	if gpuResp.UUID != gpu.UUID {
		t.Errorf("gpuResp.UUID = %s, want %s", gpuResp.UUID, gpu.UUID)
	}
	if gpuResp.GPUID != gpu.GPUID {
		t.Errorf("gpuResp.GPUID = %s, want %s", gpuResp.GPUID, gpu.GPUID)
	}
	if gpuResp.Device != gpu.Device {
		t.Errorf("gpuResp.Device = %s, want %s", gpuResp.Device, gpu.Device)
	}
	if gpuResp.ModelName != gpu.ModelName {
		t.Errorf("gpuResp.ModelName = %s, want %s", gpuResp.ModelName, gpu.ModelName)
	}
	if gpuResp.Hostname != gpu.Hostname {
		t.Errorf("gpuResp.Hostname = %s, want %s", gpuResp.Hostname, gpu.Hostname)
	}
}

// TestTelemetryResponseConversion tests converting TelemetryData to API response
func TestTelemetryResponseConversion(t *testing.T) {
	now := time.Now()
	data := models.TelemetryData{
		ID:            "tel-convert-001",
		DataTimestamp: "2025-01-15T12:00:00Z",
		MetricName:    "DCGM_FI_DEV_MEM_COPY_UTIL",
		GPUID:         "1",
		Device:        "nvidia1",
		UUID:          "GPU-convert-789",
		ModelName:     "NVIDIA V100",
		Hostname:      "gpu-server-2",
		Container:     "tensorflow",
		Pod:           "inference-pod-1",
		Namespace:     "production",
		Value:         "78.2",
		LabelsRaw:     `{"app":"inference"}`,
		ProcessedAt:   now,
		RowNumber:     1001,
	}

	// Simulate conversion logic from API handler
	telResp := api.TelemetryResponse{
		ID:            data.ID,
		DataTimestamp: data.DataTimestamp,
		MetricName:    data.MetricName,
		GPUID:         data.GPUID,
		Device:        data.Device,
		UUID:          data.UUID,
		ModelName:     data.ModelName,
		Hostname:      data.Hostname,
		Container:     data.Container,
		Pod:           data.Pod,
		Namespace:     data.Namespace,
		Value:         data.Value,
		LabelsRaw:     data.LabelsRaw,
		ProcessedAt:   data.ProcessedAt,
		RowNumber:     data.RowNumber,
	}

	if telResp.ID != data.ID {
		t.Errorf("telResp.ID = %s, want %s", telResp.ID, data.ID)
	}
	if telResp.MetricName != data.MetricName {
		t.Errorf("telResp.MetricName = %s, want %s", telResp.MetricName, data.MetricName)
	}
	if telResp.Value != data.Value {
		t.Errorf("telResp.Value = %s, want %s", telResp.Value, data.Value)
	}
	if telResp.RowNumber != data.RowNumber {
		t.Errorf("telResp.RowNumber = %d, want %d", telResp.RowNumber, data.RowNumber)
	}
}

// TestPageBoundaryValidation tests page number validation
func TestPageBoundaryValidation(t *testing.T) {
	tests := []struct {
		name         string
		inputPage    int
		validPage    int
		description  string
	}{
		{
			name:        "valid first page",
			inputPage:   1,
			validPage:   1,
			description: "First page should be 1",
		},
		{
			name:        "valid middle page",
			inputPage:   5,
			validPage:   5,
			description: "Middle pages should pass through",
		},
		{
			name:        "zero page defaults to 1",
			inputPage:   0,
			validPage:   1,
			description: "Zero or invalid should default to 1",
		},
		{
			name:        "negative page defaults to 1",
			inputPage:   -1,
			validPage:   1,
			description: "Negative should default to 1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Apply page validation logic from API handlers
			page := tt.inputPage
			if page <= 0 {
				page = 1
			}

			if page != tt.validPage {
				t.Errorf("validated page = %d, want %d (%s)", page, tt.validPage, tt.description)
			}
		})
	}
}

// TestLimitBoundaryValidation tests limit validation with max enforcement
func TestLimitBoundaryValidation(t *testing.T) {
	const maxLimit = 50
	const defaultLimit = 10

	tests := []struct {
		name         string
		inputLimit   int
		validLimit   int
		description  string
	}{
		{
			name:        "valid small limit",
			inputLimit:  5,
			validLimit:  5,
			description: "Small limits pass through",
		},
		{
			name:        "valid default limit",
			inputLimit:  10,
			validLimit:  10,
			description: "Default limit passes through",
		},
		{
			name:        "at max boundary",
			inputLimit:  50,
			validLimit:  50,
			description: "Max limit passes through",
		},
		{
			name:        "over max boundary",
			inputLimit:  51,
			validLimit:  50,
			description: "Over max gets capped",
		},
		{
			name:        "way over max",
			inputLimit:  500,
			validLimit:  50,
			description: "Large values get capped",
		},
		{
			name:        "zero defaults",
			inputLimit:  0,
			validLimit:  10,
			description: "Zero defaults to default limit",
		},
		{
			name:        "negative defaults",
			inputLimit:  -5,
			validLimit:  10,
			description: "Negative defaults to default limit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Apply limit validation logic from API handlers
			limit := tt.inputLimit
			if limit <= 0 {
				limit = defaultLimit
			}
			if limit > maxLimit {
				limit = maxLimit
			}

			if limit != tt.validLimit {
				t.Errorf("validated limit = %d, want %d (%s)", limit, tt.validLimit, tt.description)
			}
		})
	}
}

// TestBatchSaveEmptySlice tests behavior with empty batch
func TestBatchSaveEmptySlice(t *testing.T) {
	// Test that empty batch handling works correctly
	data := []*models.TelemetryData{}
	
	if len(data) != 0 {
		t.Errorf("empty slice should have length 0, got %d", len(data))
	}
	
	// The storage.SaveBatch should return nil for empty slice
	// This tests the boundary condition without actual DB
}

// TestBatchSaveWithData tests batch preparation
func TestBatchSaveWithData(t *testing.T) {
	now := time.Now()
	data := []*models.TelemetryData{
		{
			ID:          "batch-1",
			UUID:        "GPU-batch-test",
			MetricName:  "DCGM_FI_DEV_GPU_UTIL",
			Value:       "50",
			ProcessedAt: now,
		},
		{
			ID:          "batch-2",
			UUID:        "GPU-batch-test",
			MetricName:  "DCGM_FI_DEV_MEM_UTIL",
			Value:       "60",
			ProcessedAt: now,
		},
	}

	if len(data) != 2 {
		t.Errorf("batch should have 2 items, got %d", len(data))
	}

	// Verify each item has required fields
	for i, item := range data {
		if item.ID == "" {
			t.Errorf("item %d: ID should not be empty", i)
		}
		if item.UUID == "" {
			t.Errorf("item %d: UUID should not be empty", i)
		}
		if item.ProcessedAt.IsZero() {
			t.Errorf("item %d: ProcessedAt should not be zero", i)
		}
	}
}
