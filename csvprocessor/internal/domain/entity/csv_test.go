package entity

import (
	"testing"
	"time"
)

func TestProcessingResultDuration(t *testing.T) {
	start := time.Now()
	end := start.Add(5 * time.Second)

	result := ProcessingResult{
		StartTime: start,
		EndTime:   end,
	}

	duration := result.Duration()
	if duration != 5*time.Second {
		t.Errorf("Duration = %v, want 5s", duration)
	}
}

func TestProcessingResultThroughput(t *testing.T) {
	tests := []struct {
		name           string
		recordsSuccess int64
		duration       time.Duration
		wantThroughput float64
	}{
		{
			name:           "normal throughput",
			recordsSuccess: 1000,
			duration:       2 * time.Second,
			wantThroughput: 500.0,
		},
		{
			name:           "zero duration",
			recordsSuccess: 1000,
			duration:       0,
			wantThroughput: 0,
		},
		{
			name:           "zero records",
			recordsSuccess: 0,
			duration:       5 * time.Second,
			wantThroughput: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			start := time.Now()
			result := ProcessingResult{
				RecordsSuccess: tt.recordsSuccess,
				StartTime:      start,
				EndTime:        start.Add(tt.duration),
			}

			throughput := result.Throughput()
			if throughput != tt.wantThroughput {
				t.Errorf("Throughput = %v, want %v", throughput, tt.wantThroughput)
			}
		})
	}
}

func TestCSVRecordFields(t *testing.T) {
	record := CSVRecord{
		FileName:   "test.csv",
		LineNumber: 10,
		Headers:    []string{"id", "name", "value"},
		Data: map[string]string{
			"id":    "123",
			"name":  "Test",
			"value": "456",
		},
	}

	if record.FileName != "test.csv" {
		t.Errorf("FileName = %s, want test.csv", record.FileName)
	}

	if record.LineNumber != 10 {
		t.Errorf("LineNumber = %d, want 10", record.LineNumber)
	}

	if len(record.Headers) != 3 {
		t.Errorf("Headers length = %d, want 3", len(record.Headers))
	}

	if record.Data["id"] != "123" {
		t.Errorf("Data[id] = %s, want 123", record.Data["id"])
	}
}

func TestProcessedRecordFields(t *testing.T) {
	originalRecord := CSVRecord{
		FileName: "input.csv",
	}

	processedAt := time.Now()
	processed := ProcessedRecord{
		OriginalRecord: originalRecord,
		ProcessedAt:    processedAt,
		Data: map[string]interface{}{
			"computed": 100,
			"flag":     true,
		},
		Error: nil,
	}

	if processed.OriginalRecord.FileName != "input.csv" {
		t.Errorf("OriginalRecord.FileName = %s, want input.csv", processed.OriginalRecord.FileName)
	}

	if processed.ProcessedAt != processedAt {
		t.Error("ProcessedAt mismatch")
	}

	if processed.Data["computed"] != 100 {
		t.Errorf("Data[computed] = %v, want 100", processed.Data["computed"])
	}

	if processed.Error != nil {
		t.Error("Error should be nil")
	}
}

func TestProcessorConfigDefaults(t *testing.T) {
	config := ProcessorConfig{}

	// Default values should be zero
	if config.WorkerCount != 0 {
		t.Errorf("Default WorkerCount = %d, want 0", config.WorkerCount)
	}

	if config.BufferSize != 0 {
		t.Errorf("Default BufferSize = %d, want 0", config.BufferSize)
	}

	if config.InputDir != "" {
		t.Errorf("Default InputDir = %s, want empty", config.InputDir)
	}

	if config.OutputDir != "" {
		t.Errorf("Default OutputDir = %s, want empty", config.OutputDir)
	}
}

func TestProcessingProgress(t *testing.T) {
	progress := ProcessingProgress{
		CurrentFile:      "processing.csv",
		FilesCompleted:   5,
		TotalFiles:       10,
		RecordsRead:      5000,
		RecordsProcessed: 4800,
		RecordsFailed:    200,
		ElapsedTime:      30 * time.Second,
	}

	if progress.CurrentFile != "processing.csv" {
		t.Errorf("CurrentFile = %s, want processing.csv", progress.CurrentFile)
	}

	if progress.FilesCompleted != 5 {
		t.Errorf("FilesCompleted = %d, want 5", progress.FilesCompleted)
	}

	if progress.RecordsRead != 5000 {
		t.Errorf("RecordsRead = %d, want 5000", progress.RecordsRead)
	}

	// Verify counts
	totalProcessed := progress.RecordsProcessed + progress.RecordsFailed
	if totalProcessed != 5000 {
		t.Errorf("RecordsProcessed + RecordsFailed = %d, want 5000", totalProcessed)
	}
}

func TestFileInfo(t *testing.T) {
	now := time.Now()
	info := FileInfo{
		Path:        "/path/to/file.csv",
		Name:        "file.csv",
		Size:        1024,
		ModTime:     now,
		RecordCount: 100,
	}

	if info.Path != "/path/to/file.csv" {
		t.Errorf("Path = %s, want /path/to/file.csv", info.Path)
	}

	if info.Name != "file.csv" {
		t.Errorf("Name = %s, want file.csv", info.Name)
	}

	if info.Size != 1024 {
		t.Errorf("Size = %d, want 1024", info.Size)
	}

	if info.RecordCount != 100 {
		t.Errorf("RecordCount = %d, want 100", info.RecordCount)
	}
}
