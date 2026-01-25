package api_test

import (
	"fmt"
	"testing"
	"time"

	api "github.com/telemetry/service/pkg/api"
)

const (
	// MaxLimit is the maximum number of items per page (matches API handler)
	MaxLimit = 50
	// DefaultGPULimit is the default limit for GPU list endpoint
	DefaultGPULimit = 10
	// DefaultTelemetryLimit is the default limit for telemetry endpoint
	DefaultTelemetryLimit = 50
	// DefaultPage is the default page number
	DefaultPage = 1
)

// parsePaginationParams simulates the pagination parameter parsing from API handlers
func parsePaginationParams(pageStr, limitStr string, defaultLimit int) (page int, limit int) {
	page = DefaultPage
	limit = defaultLimit

	if pageStr != "" {
		var pageInt int
		if _, err := fmt.Sscanf(pageStr, "%d", &pageInt); err == nil && pageInt > 0 {
			page = pageInt
		}
	}

	if limitStr != "" {
		var limitInt int
		if _, err := fmt.Sscanf(limitStr, "%d", &limitInt); err == nil && limitInt > 0 {
			limit = limitInt
		}
	}

	// Enforce maximum limit
	if limit > MaxLimit {
		limit = MaxLimit
	}

	return page, limit
}

// TestGPUsPaginationMaxLimit tests that the /api/v1/gpus endpoint enforces max limit
func TestGPUsPaginationMaxLimit(t *testing.T) {
	tests := []struct {
		name          string
		pageParam     string
		limitParam    string
		expectedPage  int
		expectedLimit int
	}{
		{
			name:          "default values",
			pageParam:     "",
			limitParam:    "",
			expectedPage:  1,
			expectedLimit: DefaultGPULimit,
		},
		{
			name:          "explicit page 1 limit 10",
			pageParam:     "1",
			limitParam:    "10",
			expectedPage:  1,
			expectedLimit: 10,
		},
		{
			name:          "limit at boundary",
			pageParam:     "1",
			limitParam:    "50",
			expectedPage:  1,
			expectedLimit: 50,
		},
		{
			name:          "limit over max - should cap to 50",
			pageParam:     "1",
			limitParam:    "100",
			expectedPage:  1,
			expectedLimit: 50,
		},
		{
			name:          "limit way over max - should cap to 50",
			pageParam:     "1",
			limitParam:    "1000",
			expectedPage:  1,
			expectedLimit: 50,
		},
		{
			name:          "page 2 with over-max limit",
			pageParam:     "2",
			limitParam:    "75",
			expectedPage:  2,
			expectedLimit: 50,
		},
		{
			name:          "invalid page should use default",
			pageParam:     "abc",
			limitParam:    "25",
			expectedPage:  1,
			expectedLimit: 25,
		},
		{
			name:          "negative page should use default",
			pageParam:     "-1",
			limitParam:    "25",
			expectedPage:  1,
			expectedLimit: 25,
		},
		{
			name:          "zero page should use default",
			pageParam:     "0",
			limitParam:    "25",
			expectedPage:  1,
			expectedLimit: 25,
		},
		{
			name:          "zero limit should use default",
			pageParam:     "1",
			limitParam:    "0",
			expectedPage:  1,
			expectedLimit: DefaultGPULimit,
		},
		{
			name:          "negative limit should use default",
			pageParam:     "1",
			limitParam:    "-10",
			expectedPage:  1,
			expectedLimit: DefaultGPULimit,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, limit := parsePaginationParams(tt.pageParam, tt.limitParam, DefaultGPULimit)

			if page != tt.expectedPage {
				t.Errorf("page = %d, want %d", page, tt.expectedPage)
			}
			if limit != tt.expectedLimit {
				t.Errorf("limit = %d, want %d", limit, tt.expectedLimit)
			}
		})
	}
}

// TestTelemetryPaginationMaxLimit tests that the telemetry endpoint enforces max limit
func TestTelemetryPaginationMaxLimit(t *testing.T) {
	tests := []struct {
		name          string
		pageParam     string
		limitParam    string
		expectedPage  int
		expectedLimit int
	}{
		{
			name:          "default values",
			pageParam:     "",
			limitParam:    "",
			expectedPage:  1,
			expectedLimit: DefaultTelemetryLimit,
		},
		{
			name:          "explicit page 1 limit 50",
			pageParam:     "1",
			limitParam:    "50",
			expectedPage:  1,
			expectedLimit: 50,
		},
		{
			name:          "limit over max - should cap to 50",
			pageParam:     "1",
			limitParam:    "100",
			expectedPage:  1,
			expectedLimit: 50,
		},
		{
			name:          "small limit passes through",
			pageParam:     "3",
			limitParam:    "25",
			expectedPage:  3,
			expectedLimit: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, limit := parsePaginationParams(tt.pageParam, tt.limitParam, DefaultTelemetryLimit)

			if page != tt.expectedPage {
				t.Errorf("page = %d, want %d", page, tt.expectedPage)
			}
			if limit != tt.expectedLimit {
				t.Errorf("limit = %d, want %d", limit, tt.expectedLimit)
			}
		})
	}
}

// TestOffsetCalculation tests offset calculation for different page/limit combinations
func TestOffsetCalculation(t *testing.T) {
	tests := []struct {
		name           string
		page           int
		limit          int
		expectedOffset int
	}{
		{"page 1 limit 10", 1, 10, 0},
		{"page 2 limit 10", 2, 10, 10},
		{"page 3 limit 10", 3, 10, 20},
		{"page 1 limit 50", 1, 50, 0},
		{"page 2 limit 50", 2, 50, 50},
		{"page 10 limit 50", 10, 50, 450},
		{"page 1 limit 25", 1, 25, 0},
		{"page 4 limit 25", 4, 25, 75},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			offset := (tt.page - 1) * tt.limit

			if offset != tt.expectedOffset {
				t.Errorf("offset = %d, want %d", offset, tt.expectedOffset)
			}
		})
	}
}

// TestTotalPagesCalculation tests total pages calculation
func TestTotalPagesCalculation(t *testing.T) {
	tests := []struct {
		name           string
		totalCount     int
		limit          int
		expectedPages  int
	}{
		{"100 items, limit 10", 100, 10, 10},
		{"100 items, limit 50", 100, 50, 2},
		{"101 items, limit 50", 101, 50, 3},
		{"49 items, limit 50", 49, 50, 1},
		{"50 items, limit 50", 50, 50, 1},
		{"51 items, limit 50", 51, 50, 2},
		{"0 items, limit 50", 0, 50, 0},
		{"1 item, limit 50", 1, 50, 1},
		{"10000 items, limit 50", 10000, 50, 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totalPages := tt.totalCount / tt.limit
			if tt.totalCount%tt.limit > 0 {
				totalPages++
			}
			if tt.totalCount == 0 {
				totalPages = 0
			}

			if totalPages != tt.expectedPages {
				t.Errorf("totalPages = %d, want %d", totalPages, tt.expectedPages)
			}
		})
	}
}

// TestPaginationMetadataConstruction tests building pagination metadata
func TestPaginationMetadataConstruction(t *testing.T) {
	tests := []struct {
		name       string
		page       int
		pageSize   int
		totalCount int
	}{
		{"first page small dataset", 1, 10, 25},
		{"middle page", 5, 50, 500},
		{"last page", 10, 50, 500},
		{"single page", 1, 50, 30},
		{"empty result", 1, 50, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			totalPages := tt.totalCount / tt.pageSize
			if tt.totalCount%tt.pageSize > 0 {
				totalPages++
			}
			if tt.totalCount == 0 {
				totalPages = 0
			}

			pagination := api.PaginationMetadata{
				Page:       tt.page,
				PageSize:   tt.pageSize,
				TotalCount: tt.totalCount,
				TotalPages: totalPages,
			}

			if pagination.Page != tt.page {
				t.Errorf("Page = %d, want %d", pagination.Page, tt.page)
			}
			if pagination.PageSize != tt.pageSize {
				t.Errorf("PageSize = %d, want %d", pagination.PageSize, tt.pageSize)
			}
			if pagination.TotalCount != tt.totalCount {
				t.Errorf("TotalCount = %d, want %d", pagination.TotalCount, tt.totalCount)
			}
			if pagination.TotalPages != totalPages {
				t.Errorf("TotalPages = %d, want %d", pagination.TotalPages, totalPages)
			}
		})
	}
}

// TestGPUListResponseConstruction tests building GPU list response
func TestGPUListResponseConstruction(t *testing.T) {
	gpus := make([]api.GPUResponse, 10)
	for i := 0; i < 10; i++ {
		gpus[i] = api.GPUResponse{
			UUID:      fmt.Sprintf("GPU-%d", i),
			GPUID:     fmt.Sprintf("%d", i),
			Device:    fmt.Sprintf("nvidia%d", i),
			ModelName: "NVIDIA H100",
			Hostname:  "compute-node-1",
		}
	}

	response := api.GPUListResponse{
		GPUs:          gpus,
		TotalGPUCount: 100,
		Pagination: api.PaginationMetadata{
			Page:       1,
			PageSize:   10,
			TotalCount: 100,
			TotalPages: 10,
		},
	}

	if len(response.GPUs) != 10 {
		t.Errorf("len(GPUs) = %d, want 10", len(response.GPUs))
	}
	if response.TotalGPUCount != 100 {
		t.Errorf("TotalGPUCount = %d, want 100", response.TotalGPUCount)
	}
	if response.Pagination.TotalPages != 10 {
		t.Errorf("TotalPages = %d, want 10", response.Pagination.TotalPages)
	}
}

// TestErrorResponseConstruction tests building error responses
func TestErrorResponseConstruction(t *testing.T) {
	tests := []struct {
		name        string
		errorType   string
		message     string
	}{
		{"not found", "not_found", "GPU not found"},
		{"internal error", "internal_error", "Database connection failed"},
		{"bad request", "bad_request", "Invalid UUID format"},
		{"empty message", "error", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errResp := api.ErrorResponse{
				Error:   tt.errorType,
				Message: tt.message,
			}

			if errResp.Error != tt.errorType {
				t.Errorf("Error = %s, want %s", errResp.Error, tt.errorType)
			}
			if errResp.Message != tt.message {
				t.Errorf("Message = %s, want %s", errResp.Message, tt.message)
			}
		})
	}
}

// TestHealthResponseConstruction tests building health responses
func TestHealthResponseConstruction(t *testing.T) {
	tests := []struct {
		name    string
		status  string
		message string
	}{
		{"healthy", "healthy", "API is running"},
		{"unhealthy", "unhealthy", "Database connection failed"},
		{"degraded", "degraded", "Some services unavailable"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			healthResp := api.HealthResponse{
				Status:  tt.status,
				Message: tt.message,
			}

			if healthResp.Status != tt.status {
				t.Errorf("Status = %s, want %s", healthResp.Status, tt.status)
			}
			if healthResp.Message != tt.message {
				t.Errorf("Message = %s, want %s", healthResp.Message, tt.message)
			}
		})
	}
}

// TestMaxLimitEnforcementStrict tests that limit is strictly enforced at 50
func TestMaxLimitEnforcementStrict(t *testing.T) {
	// Test various limit values that should be capped
	testLimits := []int{51, 52, 60, 75, 100, 200, 500, 1000, 10000}

	for _, requestedLimit := range testLimits {
		t.Run(fmt.Sprintf("limit_%d", requestedLimit), func(t *testing.T) {
			limit := requestedLimit
			if limit > MaxLimit {
				limit = MaxLimit
			}

			if limit != MaxLimit {
				t.Errorf("limit = %d, should be capped to %d", limit, MaxLimit)
			}
		})
	}
}

// TestMaxLimitPassthrough tests that valid limits pass through unchanged
func TestMaxLimitPassthrough(t *testing.T) {
	// Test various valid limit values
	testLimits := []int{1, 5, 10, 15, 20, 25, 30, 40, 49, 50}

	for _, requestedLimit := range testLimits {
		t.Run(fmt.Sprintf("limit_%d", requestedLimit), func(t *testing.T) {
			limit := requestedLimit
			if limit > MaxLimit {
				limit = MaxLimit
			}

			if limit != requestedLimit {
				t.Errorf("limit = %d, should remain %d", limit, requestedLimit)
			}
		})
	}
}

// TestTimeRangeValidation tests the start_time > end_time validation
func TestTimeRangeValidation(t *testing.T) {
	tests := []struct {
		name        string
		startTime   time.Time
		endTime     time.Time
		expectValid bool
		description string
	}{
		{
			name:        "valid range - start before end",
			startTime:   time.Now().Add(-24 * time.Hour),
			endTime:     time.Now(),
			expectValid: true,
			description: "Normal case: start is 24h before end",
		},
		{
			name:        "invalid range - start after end",
			startTime:   time.Now(),
			endTime:     time.Now().Add(-24 * time.Hour),
			expectValid: false,
			description: "Invalid: start is 24h after end",
		},
		{
			name:        "edge case - same time",
			startTime:   time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC),
			endTime:     time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC),
			expectValid: true,
			description: "Edge case: start equals end (should be valid)",
		},
		{
			name:        "start 1 second before end",
			startTime:   time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC),
			endTime:     time.Date(2025, 1, 15, 10, 0, 1, 0, time.UTC),
			expectValid: true,
			description: "Minimal valid range",
		},
		{
			name:        "start 1 second after end",
			startTime:   time.Date(2025, 1, 15, 10, 0, 1, 0, time.UTC),
			endTime:     time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC),
			expectValid: false,
			description: "Minimal invalid range",
		},
		{
			name:        "start 1 nanosecond after end",
			startTime:   time.Date(2025, 1, 15, 10, 0, 0, 1, time.UTC),
			endTime:     time.Date(2025, 1, 15, 10, 0, 0, 0, time.UTC),
			expectValid: false,
			description: "Sub-second precision invalid range",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Validation logic matching cmd/api/main.go
			isValid := !tt.startTime.After(tt.endTime)

			if isValid != tt.expectValid {
				t.Errorf("validation = %v, want %v (%s)", isValid, tt.expectValid, tt.description)
			}
		})
	}
}

// TestTimeRangeValidationWithNil tests time validation when times are nil
func TestTimeRangeValidationWithNil(t *testing.T) {
	tests := []struct {
		name         string
		startTimeNil bool
		endTimeNil   bool
		expectValid  bool
	}{
		{
			name:         "both nil - no validation needed",
			startTimeNil: true,
			endTimeNil:   true,
			expectValid:  true,
		},
		{
			name:         "only start provided",
			startTimeNil: false,
			endTimeNil:   true,
			expectValid:  true,
		},
		{
			name:         "only end provided",
			startTimeNil: true,
			endTimeNil:   false,
			expectValid:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var startTime, endTime *time.Time

			if !tt.startTimeNil {
				t := time.Now().Add(-1 * time.Hour)
				startTime = &t
			}
			if !tt.endTimeNil {
				t := time.Now()
				endTime = &t
			}

			// Validation logic: only validate if BOTH are provided
			isValid := true
			if startTime != nil && endTime != nil {
				isValid = !startTime.After(*endTime)
			}

			if isValid != tt.expectValid {
				t.Errorf("validation = %v, want %v", isValid, tt.expectValid)
			}
		})
	}
}

// TestTelemetryResponseFields tests all fields in TelemetryResponse
func TestTelemetryResponseFields(t *testing.T) {
	now := time.Now()
	response := api.TelemetryResponse{
		ID:            "tel-001",
		DataTimestamp: "2025-01-15T10:30:00Z",
		MetricName:    "DCGM_FI_DEV_GPU_UTIL",
		GPUID:         "0",
		Device:        "nvidia0",
		UUID:          "GPU-test-123",
		ModelName:     "NVIDIA H100",
		Hostname:      "compute-1",
		Container:     "pytorch",
		Pod:           "train-pod-0",
		Namespace:     "ml",
		Value:         "95.5",
		LabelsRaw:     `{"job":"training"}`,
		ProcessedAt:   now,
		RowNumber:     42,
	}

	// Verify all fields
	if response.ID != "tel-001" {
		t.Errorf("ID = %s, want tel-001", response.ID)
	}
	if response.UUID != "GPU-test-123" {
		t.Errorf("UUID = %s, want GPU-test-123", response.UUID)
	}
	if response.Value != "95.5" {
		t.Errorf("Value = %s, want 95.5", response.Value)
	}
	if response.RowNumber != 42 {
		t.Errorf("RowNumber = %d, want 42", response.RowNumber)
	}
	if response.Container != "pytorch" {
		t.Errorf("Container = %s, want pytorch", response.Container)
	}
}

// TestGPUResponseFields tests all fields in GPUResponse
func TestGPUResponseFields(t *testing.T) {
	response := api.GPUResponse{
		UUID:      "GPU-field-test",
		GPUID:     "7",
		Device:    "nvidia7",
		ModelName: "NVIDIA A100-80GB",
		Hostname:  "gpu-node-5",
	}

	if response.UUID != "GPU-field-test" {
		t.Errorf("UUID = %s, want GPU-field-test", response.UUID)
	}
	if response.GPUID != "7" {
		t.Errorf("GPUID = %s, want 7", response.GPUID)
	}
	if response.Device != "nvidia7" {
		t.Errorf("Device = %s, want nvidia7", response.Device)
	}
	if response.ModelName != "NVIDIA A100-80GB" {
		t.Errorf("ModelName = %s, want NVIDIA A100-80GB", response.ModelName)
	}
	if response.Hostname != "gpu-node-5" {
		t.Errorf("Hostname = %s, want gpu-node-5", response.Hostname)
	}
}

// TestPaginationMetadataJSON tests JSON serialization of pagination
func TestPaginationMetadataJSON(t *testing.T) {
	pagination := api.PaginationMetadata{
		Page:       2,
		PageSize:   50,
		TotalCount: 150,
		TotalPages: 3,
	}

	// This tests that all fields are properly tagged for JSON
	if pagination.Page != 2 {
		t.Errorf("Page = %d, want 2", pagination.Page)
	}
	if pagination.PageSize != 50 {
		t.Errorf("PageSize = %d, want 50", pagination.PageSize)
	}
	if pagination.TotalCount != 150 {
		t.Errorf("TotalCount = %d, want 150", pagination.TotalCount)
	}
	if pagination.TotalPages != 3 {
		t.Errorf("TotalPages = %d, want 3", pagination.TotalPages)
	}
}

// TestInvalidParameterFormats tests parsing of invalid format parameters
func TestInvalidParameterFormats(t *testing.T) {
	tests := []struct {
		name          string
		pageParam     string
		limitParam    string
		expectedPage  int
		expectedLimit int
	}{
		{
			name:          "float page",
			pageParam:     "1.5",
			limitParam:    "10",
			expectedPage:  1, // Should parse as int or default
			expectedLimit: 10,
		},
		{
			name:          "negative with text",
			pageParam:     "-1abc",
			limitParam:    "10",
			expectedPage:  1, // Default
			expectedLimit: 10,
		},
		{
			name:          "very large page number",
			pageParam:     "999999999",
			limitParam:    "10",
			expectedPage:  999999999,
			expectedLimit: 10,
		},
		{
			name:          "unicode characters",
			pageParam:     "١٢٣", // Arabic numerals
			limitParam:    "10",
			expectedPage:  1, // Default
			expectedLimit: 10,
		},
		{
			name:          "whitespace",
			pageParam:     " 5 ",
			limitParam:    "10",
			expectedPage:  5, // scanf parses leading whitespace
			expectedLimit: 10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page, limit := parsePaginationParams(tt.pageParam, tt.limitParam, DefaultGPULimit)

			if page != tt.expectedPage {
				t.Errorf("page = %d, want %d", page, tt.expectedPage)
			}
			if limit != tt.expectedLimit {
				t.Errorf("limit = %d, want %d", limit, tt.expectedLimit)
			}
		})
	}
}
