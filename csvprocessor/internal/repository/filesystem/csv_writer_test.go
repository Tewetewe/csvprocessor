package filesystem

import (
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/csvprocessor/internal/domain/entity"
)

func TestNewCSVWriter(t *testing.T) {
	writer := NewCSVWriter("/tmp/test")
	if writer == nil {
		t.Fatal("Expected non-nil writer")
	}
}

func TestWriteRecord(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvwriter_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	writer := NewCSVWriter(tmpDir)
	ctx := context.Background()

	record := entity.ProcessedRecord{
		OriginalRecord: entity.CSVRecord{
			FileName:   "input.csv",
			LineNumber: 1,
			Headers:    []string{"id", "name"},
			Data:       map[string]string{"id": "1", "name": "Alice"},
		},
		ProcessedAt: time.Now(),
		Data:        map[string]interface{}{"processed": true},
	}

	err = writer.WriteRecord(ctx, record)
	if err != nil {
		t.Fatalf("WriteRecord returned error: %v", err)
	}

	err = writer.Flush()
	if err != nil {
		t.Fatalf("Flush returned error: %v", err)
	}

	// Verify output file exists
	outputFile := filepath.Join(tmpDir, "processed_input.csv")
	if _, err := os.Stat(outputFile); os.IsNotExist(err) {
		t.Error("Expected output file to exist")
	}

	// Verify content
	file, _ := os.Open(outputFile)
	defer file.Close()

	csvReader := csv.NewReader(file)
	records, _ := csvReader.ReadAll()

	if len(records) != 2 { // header + 1 data row
		t.Errorf("Expected 2 rows, got %d", len(records))
	}

	// Check header
	if len(records) > 0 {
		header := records[0]
		expectedHeaders := []string{"id", "name", "_processed", "_record_id", "_processed_at"}
		if len(header) != len(expectedHeaders) {
			t.Errorf("Header length = %d, want %d", len(header), len(expectedHeaders))
		}
	}
}

func TestWriteRecords(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvwriter_batch_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	writer := NewCSVWriter(tmpDir)
	ctx := context.Background()

	records := []entity.ProcessedRecord{
		{
			OriginalRecord: entity.CSVRecord{
				FileName:   "batch.csv",
				LineNumber: 1,
				Headers:    []string{"id"},
				Data:       map[string]string{"id": "1"},
			},
			ProcessedAt: time.Now(),
		},
		{
			OriginalRecord: entity.CSVRecord{
				FileName:   "batch.csv",
				LineNumber: 2,
				Headers:    []string{"id"},
				Data:       map[string]string{"id": "2"},
			},
			ProcessedAt: time.Now(),
		},
		{
			OriginalRecord: entity.CSVRecord{
				FileName:   "batch.csv",
				LineNumber: 3,
				Headers:    []string{"id"},
				Data:       map[string]string{"id": "3"},
			},
			ProcessedAt: time.Now(),
		},
	}

	err = writer.WriteRecords(ctx, records)
	if err != nil {
		t.Fatalf("WriteRecords returned error: %v", err)
	}

	err = writer.Flush()
	if err != nil {
		t.Fatalf("Flush returned error: %v", err)
	}

	// Verify output
	outputFile := filepath.Join(tmpDir, "processed_batch.csv")
	file, _ := os.Open(outputFile)
	defer file.Close()

	csvReader := csv.NewReader(file)
	rows, _ := csvReader.ReadAll()

	if len(rows) != 4 { // header + 3 data rows
		t.Errorf("Expected 4 rows, got %d", len(rows))
	}
}

func TestWriteRecordWithCancellation(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvwriter_cancel_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	writer := NewCSVWriter(tmpDir)
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	record := entity.ProcessedRecord{
		OriginalRecord: entity.CSVRecord{
			FileName:   "test.csv",
			LineNumber: 1,
			Headers:    []string{"id"},
			Data:       map[string]string{"id": "1"},
		},
		ProcessedAt: time.Now(),
	}

	err = writer.WriteRecord(ctx, record)
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled error, got %v", err)
	}
}

func TestWriteMultipleFiles(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvwriter_multi_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	writer := NewCSVWriter(tmpDir)
	ctx := context.Background()

	// Write records from different source files
	records := []entity.ProcessedRecord{
		{
			OriginalRecord: entity.CSVRecord{
				FileName: "file1.csv",
				Headers:  []string{"id"},
				Data:     map[string]string{"id": "1"},
			},
			ProcessedAt: time.Now(),
		},
		{
			OriginalRecord: entity.CSVRecord{
				FileName: "file2.csv",
				Headers:  []string{"id"},
				Data:     map[string]string{"id": "2"},
			},
			ProcessedAt: time.Now(),
		},
	}

	for _, record := range records {
		writer.WriteRecord(ctx, record)
	}
	writer.Flush()

	// Verify both output files exist
	if _, err := os.Stat(filepath.Join(tmpDir, "processed_file1.csv")); os.IsNotExist(err) {
		t.Error("Expected processed_file1.csv to exist")
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "processed_file2.csv")); os.IsNotExist(err) {
		t.Error("Expected processed_file2.csv to exist")
	}
}

func TestFlushMultipleTimes(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvwriter_flush_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	writer := NewCSVWriter(tmpDir)

	// Flush without writing anything should work
	err = writer.Flush()
	if err != nil {
		t.Errorf("First Flush returned error: %v", err)
	}

	// Flush again should also work
	err = writer.Flush()
	if err != nil {
		t.Errorf("Second Flush returned error: %v", err)
	}
}
