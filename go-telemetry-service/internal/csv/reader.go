package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/telemetry/service/internal/models"
)

// Reader interface for reading CSV data
type Reader interface {
	GetTotalRows() int64
	GetRow(rowNum int64) (*models.TelemetryData, error)
	Close() error
}

// CSVReader implements Reader for CSV files
type CSVReader struct {
	filePath string
	mu       sync.RWMutex
	rows     [][]string
	headers  []string
	closed   bool
}

// NewCSVReader creates a new CSV reader
func NewCSVReader(filePath string) (Reader, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	csvReader := csv.NewReader(file)
	allRows, err := csvReader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV: %w", err)
	}

	if len(allRows) == 0 {
		return nil, fmt.Errorf("CSV file is empty")
	}

	return &CSVReader{
		filePath: filePath,
		headers:  allRows[0],
		rows:     allRows[1:], // Skip header
		closed:   false,
	}, nil
}

// GetTotalRows returns the total number of data rows (excluding header)
func (r *CSVReader) GetTotalRows() int64 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return int64(len(r.rows))
}

// GetRow returns a specific row as TelemetryData
func (r *CSVReader) GetRow(rowNum int64) (*models.TelemetryData, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if r.closed {
		return nil, fmt.Errorf("reader is closed")
	}

	if rowNum < 0 || rowNum >= int64(len(r.rows)) {
		return nil, io.EOF
	}

	row := r.rows[rowNum]
	if len(row) < 12 {
		return nil, fmt.Errorf("invalid row format at row %d", rowNum)
	}

	return &models.TelemetryData{
		DataTimestamp: getField(row, 0),
		MetricName:    getField(row, 1),
		GPUID:         getField(row, 2),
		Device:        getField(row, 3),
		UUID:          getField(row, 4),
		ModelName:     getField(row, 5),
		Hostname:      getField(row, 6),
		Container:     getField(row, 7),
		Pod:           getField(row, 8),
		Namespace:     getField(row, 9),
		Value:         getField(row, 10),
		LabelsRaw:     getField(row, 11),
		RowNumber:     rowNum,
	}, nil
}

// Close closes the reader
func (r *CSVReader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	r.rows = nil
	return nil
}

func getField(row []string, index int) string {
	if index < len(row) {
		return row[index]
	}
	return ""
}