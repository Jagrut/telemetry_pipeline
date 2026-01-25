package csv_test

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/telemetry/service/internal/csv"
)

func TestNewCSVReader(t *testing.T) {
	tests := []struct {
		name      string
		content   string
		wantErr   bool
		wantRows  int64
	}{
		{
			name: "valid CSV",
			content: `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,H100,host1,c1,p1,ns1,100,labels1
2024-01-02,metric2,1,nvidia1,uuid2,H100,host2,c2,p2,ns2,200,labels2`,
			wantErr:  false,
			wantRows: 2,
		},
		{
			name:     "empty file",
			content:  "",
			wantErr:  true,
			wantRows: 0,
		},
		{
			name:     "header only",
			content:  "timestamp,metric,gpu_id",
			wantErr:  false,
			wantRows: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpFile := filepath.Join(t.TempDir(), "test.csv")
			if err := os.WriteFile(tmpFile, []byte(tt.content), 0644); err != nil {
				t.Fatalf("Failed to create temp file: %v", err)
			}

			reader, err := csv.NewCSVReader(tmpFile)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewCSVReader() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if reader == nil {
					t.Error("Expected non-nil reader")
					return
				}
				defer reader.Close()

				if got := reader.GetTotalRows(); got != tt.wantRows {
					t.Errorf("GetTotalRows() = %v, want %v", got, tt.wantRows)
				}
			}
		})
	}
}

func TestCSVReaderGetRow(t *testing.T) {
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,DCGM_FI_DEV_GPU_UTIL,0,nvidia0,uuid-123,H100,host1,c1,p1,ns1,100,labels1
2024-01-02,DCGM_FI_DEV_GPU_UTIL,1,nvidia1,uuid-456,H100,host2,c2,p2,ns2,200,labels2`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	tests := []struct {
		name    string
		rowNum  int64
		wantErr bool
		wantGPU string
	}{
		{
			name:    "first row",
			rowNum:  0,
			wantErr: false,
			wantGPU: "0",
		},
		{
			name:    "second row",
			rowNum:  1,
			wantErr: false,
			wantGPU: "1",
		},
		{
			name:    "out of bounds",
			rowNum:  10,
			wantErr: true,
		},
		{
			name:    "negative index",
			rowNum:  -1,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := reader.GetRow(tt.rowNum)
			if (err != nil) != tt.wantErr {
				t.Errorf("GetRow() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if data.GPUID != tt.wantGPU {
					t.Errorf("GetRow() GPUID = %v, want %v", data.GPUID, tt.wantGPU)
				}
				if data.RowNumber != tt.rowNum {
					t.Errorf("GetRow() RowNumber = %v, want %v", data.RowNumber, tt.rowNum)
				}
			}
		})
	}
}

func TestCSVReaderClose(t *testing.T) {
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,H100,host1,c1,p1,ns1,100,labels1`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}

	if err := reader.Close(); err != nil {
		t.Errorf("Close() error = %v", err)
	}

	_, err = reader.GetRow(0)
	if err == nil {
		t.Error("Expected error when reading from closed reader")
	}
}

func TestCSVReaderConcurrency(t *testing.T) {
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,H100,host1,c1,p1,ns1,100,labels1
2024-01-02,metric2,1,nvidia1,uuid2,H100,host2,c2,p2,ns2,200,labels2`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			_, err := reader.GetRow(0)
			if err != nil && err != io.EOF {
				t.Errorf("Concurrent GetRow() error = %v", err)
			}
			done <- true
		}()
	}

	for i := 0; i < 10; i++ {
		<-done
	}
}

func TestCSVReaderFileNotFound(t *testing.T) {
	_, err := csv.NewCSVReader("/nonexistent/path/to/file.csv")
	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestCSVReaderShortRow(t *testing.T) {
	// Test with a CSV that has rows with fewer columns - Go's CSV parser with default settings
	// requires all rows to have same number of columns, so this test validates proper error handling
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err := csv.NewCSVReader(tmpFile)
	// Should fail during CSV parsing as row has different field count than header
	if err == nil {
		t.Error("Expected error for malformed CSV with inconsistent columns")
	}
}

func TestCSVReaderTelemetryDataFields(t *testing.T) {
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01T12:00:00Z,DCGM_FI_DEV_GPU_UTIL,0,nvidia0,GPU-12345,NVIDIA-H100,host-prod-1,container-ai,pod-train,ml-namespace,98.5,label1=val1`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	data, err := reader.GetRow(0)
	if err != nil {
		t.Fatalf("GetRow() error = %v", err)
	}

	// Validate all fields
	if data.DataTimestamp != "2024-01-01T12:00:00Z" {
		t.Errorf("DataTimestamp = %v, want 2024-01-01T12:00:00Z", data.DataTimestamp)
	}
	if data.MetricName != "DCGM_FI_DEV_GPU_UTIL" {
		t.Errorf("MetricName = %v, want DCGM_FI_DEV_GPU_UTIL", data.MetricName)
	}
	if data.GPUID != "0" {
		t.Errorf("GPUID = %v, want 0", data.GPUID)
	}
	if data.Device != "nvidia0" {
		t.Errorf("Device = %v, want nvidia0", data.Device)
	}
	if data.UUID != "GPU-12345" {
		t.Errorf("UUID = %v, want GPU-12345", data.UUID)
	}
	if data.ModelName != "NVIDIA-H100" {
		t.Errorf("ModelName = %v, want NVIDIA-H100", data.ModelName)
	}
	if data.Hostname != "host-prod-1" {
		t.Errorf("Hostname = %v, want host-prod-1", data.Hostname)
	}
	if data.Container != "container-ai" {
		t.Errorf("Container = %v, want container-ai", data.Container)
	}
	if data.Pod != "pod-train" {
		t.Errorf("Pod = %v, want pod-train", data.Pod)
	}
	if data.Namespace != "ml-namespace" {
		t.Errorf("Namespace = %v, want ml-namespace", data.Namespace)
	}
	if data.Value != "98.5" {
		t.Errorf("Value = %v, want 98.5", data.Value)
	}
	if data.LabelsRaw != "label1=val1" {
		t.Errorf("LabelsRaw = %v, want label1=val1", data.LabelsRaw)
	}
	if data.RowNumber != 0 {
		t.Errorf("RowNumber = %v, want 0", data.RowNumber)
	}
}

// TestCSVReaderEmptyFields tests CSV with empty/missing field values
func TestCSVReaderEmptyFields(t *testing.T) {
	// CSV with empty fields (valid CSV with some empty columns)
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,H100,host1,,,,100,`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	data, err := reader.GetRow(0)
	if err != nil {
		t.Fatalf("GetRow() error = %v", err)
	}

	// These fields should be empty strings
	if data.Container != "" {
		t.Errorf("Container = %q, want empty string", data.Container)
	}
	if data.Pod != "" {
		t.Errorf("Pod = %q, want empty string", data.Pod)
	}
	if data.Namespace != "" {
		t.Errorf("Namespace = %q, want empty string", data.Namespace)
	}
	if data.LabelsRaw != "" {
		t.Errorf("LabelsRaw = %q, want empty string", data.LabelsRaw)
	}

	// Required fields should still be populated
	if data.GPUID != "0" {
		t.Errorf("GPUID = %s, want 0", data.GPUID)
	}
	if data.UUID != "uuid1" {
		t.Errorf("UUID = %s, want uuid1", data.UUID)
	}
}

// TestCSVReaderLargeFile tests handling of larger CSV files
func TestCSVReaderLargeFile(t *testing.T) {
	// Create a CSV with 1000 rows
	var content strings.Builder
	content.WriteString("datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw\n")
	for i := 0; i < 1000; i++ {
		content.WriteString(fmt.Sprintf("2024-01-01,metric%d,%d,nvidia%d,uuid-%d,H100,host%d,c%d,p%d,ns%d,%d,labels%d\n",
			i, i%8, i%8, i, i%10, i, i, i, i*10, i))
	}

	tmpFile := filepath.Join(t.TempDir(), "large.csv")
	if err := os.WriteFile(tmpFile, []byte(content.String()), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	if reader.GetTotalRows() != 1000 {
		t.Errorf("GetTotalRows() = %d, want 1000", reader.GetTotalRows())
	}

	// Read first row
	data, err := reader.GetRow(0)
	if err != nil {
		t.Fatalf("GetRow(0) error = %v", err)
	}
	if data.Value != "0" {
		t.Errorf("First row Value = %s, want 0", data.Value)
	}

	// Read last row
	data, err = reader.GetRow(999)
	if err != nil {
		t.Fatalf("GetRow(999) error = %v", err)
	}
	if data.Value != "9990" {
		t.Errorf("Last row Value = %s, want 9990", data.Value)
	}

	// Read middle row
	data, err = reader.GetRow(500)
	if err != nil {
		t.Fatalf("GetRow(500) error = %v", err)
	}
	if data.RowNumber != 500 {
		t.Errorf("Middle row RowNumber = %d, want 500", data.RowNumber)
	}
}

// TestCSVReaderSpecialCharacters tests CSV with special characters in fields
func TestCSVReaderSpecialCharacters(t *testing.T) {
	// CSV with quoted fields containing commas and special chars
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,"H100, 80GB",host1,container,pod,ns,100,"key=""value"", k2=v2"`

	tmpFile := filepath.Join(t.TempDir(), "special.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	data, err := reader.GetRow(0)
	if err != nil {
		t.Fatalf("GetRow() error = %v", err)
	}

	// Check that quoted fields are parsed correctly
	if data.ModelName != "H100, 80GB" {
		t.Errorf("ModelName = %q, want %q", data.ModelName, "H100, 80GB")
	}
	expectedLabels := `key="value", k2=v2`
	if data.LabelsRaw != expectedLabels {
		t.Errorf("LabelsRaw = %q, want %q", data.LabelsRaw, expectedLabels)
	}
}

// TestCSVReaderMultipleReads tests reading same row multiple times
func TestCSVReaderMultipleReads(t *testing.T) {
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,H100,host1,c1,p1,ns1,100,labels1`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}
	defer reader.Close()

	// Read the same row multiple times
	for i := 0; i < 5; i++ {
		data, err := reader.GetRow(0)
		if err != nil {
			t.Fatalf("GetRow() iteration %d error = %v", i, err)
		}
		if data.UUID != "uuid1" {
			t.Errorf("Iteration %d: UUID = %s, want uuid1", i, data.UUID)
		}
	}
}

// TestCSVReaderCloseBeforeRead tests that close prevents further reads
func TestCSVReaderCloseBeforeRead(t *testing.T) {
	content := `datatimestamp,metric_name,gpu_id,device,uuid,modelName,Hostname,container,pod,namespace,value,labels_raw
2024-01-01,metric1,0,nvidia0,uuid1,H100,host1,c1,p1,ns1,100,labels1
2024-01-02,metric2,1,nvidia1,uuid2,H100,host2,c2,p2,ns2,200,labels2`

	tmpFile := filepath.Join(t.TempDir(), "test.csv")
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	reader, err := csv.NewCSVReader(tmpFile)
	if err != nil {
		t.Fatalf("NewCSVReader() error = %v", err)
	}

	// Read once successfully
	_, err = reader.GetRow(0)
	if err != nil {
		t.Fatalf("GetRow() before close error = %v", err)
	}

	// Close the reader
	reader.Close()

	// Read after close should fail
	_, err = reader.GetRow(0)
	if err == nil {
		t.Error("GetRow() after close should return error")
	}

	// GetTotalRows after close should return 0
	if reader.GetTotalRows() != 0 {
		t.Errorf("GetTotalRows() after close = %d, want 0", reader.GetTotalRows())
	}
}