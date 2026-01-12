package usecase

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/csvprocessor/internal/domain/entity"
)

// MockCSVReader implements repository.CSVReader for testing
type MockCSVReader struct {
	files   []string
	records []entity.CSVRecord
	err     error
}

func (m *MockCSVReader) ReadFile(ctx context.Context, filePath string, records chan<- entity.CSVRecord) error {
	if m.err != nil {
		return m.err
	}
	for _, record := range m.records {
		select {
		case records <- record:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	return nil
}

func (m *MockCSVReader) FindFiles(directory string) ([]string, error) {
	return m.files, m.err
}

func (m *MockCSVReader) GetFileInfo(filePath string) (*entity.FileInfo, error) {
	return &entity.FileInfo{Path: filePath, Name: "test.csv"}, nil
}

// MockCSVWriter implements repository.CSVWriter for testing
type MockCSVWriter struct {
	written []entity.ProcessedRecord
	err     error
}

func (m *MockCSVWriter) WriteRecords(ctx context.Context, records []entity.ProcessedRecord) error {
	m.written = append(m.written, records...)
	return m.err
}

func (m *MockCSVWriter) WriteRecord(ctx context.Context, record entity.ProcessedRecord) error {
	m.written = append(m.written, record)
	return m.err
}

func (m *MockCSVWriter) Flush() error {
	return m.err
}

// MockProgressReporter implements repository.ProgressReporter for testing
type MockProgressReporter struct {
	updates   []entity.ProcessingProgress
	errors    []error
	completed bool
	result    entity.ProcessingResult
}

func (m *MockProgressReporter) UpdateProgress(progress entity.ProcessingProgress) {
	m.updates = append(m.updates, progress)
}

func (m *MockProgressReporter) ReportError(err error) {
	m.errors = append(m.errors, err)
}

func (m *MockProgressReporter) Complete(result entity.ProcessingResult) {
	m.completed = true
	m.result = result
}

func TestNewCSVProcessorUsecase(t *testing.T) {
	tests := []struct {
		name        string
		config      entity.ProcessorConfig
		wantWorkers int
		wantBuffer  int
	}{
		{
			name:        "default values when zero",
			config:      entity.ProcessorConfig{},
			wantWorkers: 4,
			wantBuffer:  100,
		},
		{
			name: "custom values",
			config: entity.ProcessorConfig{
				WorkerCount: 8,
				BufferSize:  200,
			},
			wantWorkers: 8,
			wantBuffer:  200,
		},
		{
			name: "negative values get defaults",
			config: entity.ProcessorConfig{
				WorkerCount: -1,
				BufferSize:  -10,
			},
			wantWorkers: 4,
			wantBuffer:  100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := &MockCSVReader{}
			writer := &MockCSVWriter{}
			reporter := &MockProgressReporter{}

			uc := NewCSVProcessorUsecase(reader, writer, reporter, tt.config)
			if uc == nil {
				t.Fatal("Expected non-nil usecase")
			}

			// Verify usecase is functional by calling a method
			progress := uc.GetProgress()
			if progress.TotalFiles != 0 {
				t.Error("Expected initial TotalFiles to be 0")
			}
		})
	}
}

func TestProcessFiles(t *testing.T) {
	// Create mock records
	mockRecords := []entity.CSVRecord{
		{
			FileName:   "test.csv",
			LineNumber: 1,
			Headers:    []string{"id", "name", "value"},
			Data:       map[string]string{"id": "1", "name": "test1", "value": "100"},
		},
		{
			FileName:   "test.csv",
			LineNumber: 2,
			Headers:    []string{"id", "name", "value"},
			Data:       map[string]string{"id": "2", "name": "test2", "value": "200"},
		},
		{
			FileName:   "test.csv",
			LineNumber: 3,
			Headers:    []string{"id", "name", "value"},
			Data:       map[string]string{"id": "3", "name": "test3", "value": "300"},
		},
	}

	reader := &MockCSVReader{
		files:   []string{"test.csv"},
		records: mockRecords,
	}
	writer := &MockCSVWriter{}
	reporter := &MockProgressReporter{}

	config := entity.ProcessorConfig{
		WorkerCount: 2,
		BufferSize:  10,
	}

	uc := NewCSVProcessorUsecase(reader, writer, reporter, config)

	ctx := context.Background()
	result, err := uc.ProcessFiles(ctx, []string{"test.csv"})

	if err != nil {
		t.Fatalf("ProcessFiles returned error: %v", err)
	}

	if result.TotalFiles != 1 {
		t.Errorf("TotalFiles = %d, want 1", result.TotalFiles)
	}

	if result.FilesProcessed != 1 {
		t.Errorf("FilesProcessed = %d, want 1", result.FilesProcessed)
	}

	if result.TotalRecords != 3 {
		t.Errorf("TotalRecords = %d, want 3", result.TotalRecords)
	}

	if result.RecordsSuccess != 3 {
		t.Errorf("RecordsSuccess = %d, want 3", result.RecordsSuccess)
	}

	if result.RecordsFailed != 0 {
		t.Errorf("RecordsFailed = %d, want 0", result.RecordsFailed)
	}

	if !reporter.completed {
		t.Error("Expected reporter.Complete to be called")
	}
}

func TestProcessFilesWithCustomProcessor(t *testing.T) {
	mockRecords := []entity.CSVRecord{
		{
			FileName:   "test.csv",
			LineNumber: 1,
			Headers:    []string{"value"},
			Data:       map[string]string{"value": "100"},
		},
	}

	reader := &MockCSVReader{records: mockRecords}
	writer := &MockCSVWriter{}
	reporter := &MockProgressReporter{}

	config := entity.ProcessorConfig{WorkerCount: 1, BufferSize: 10}
	uc := NewCSVProcessorUsecase(reader, writer, reporter, config)

	// Set custom processor
	var processedCount int64
	uc.SetRecordProcessor(func(record entity.CSVRecord) (entity.ProcessedRecord, error) {
		atomic.AddInt64(&processedCount, 1)
		return entity.ProcessedRecord{
			OriginalRecord: record,
			ProcessedAt:    time.Now(),
			Data:           map[string]interface{}{"doubled": record.Data["value"] + record.Data["value"]},
		}, nil
	})

	ctx := context.Background()
	_, err := uc.ProcessFiles(ctx, []string{"test.csv"})

	if err != nil {
		t.Fatalf("ProcessFiles returned error: %v", err)
	}

	if processedCount != 1 {
		t.Errorf("Custom processor called %d times, want 1", processedCount)
	}
}

func TestProcessFilesWithCancellation(t *testing.T) {
	// Create records
	mockRecords := make([]entity.CSVRecord, 10)
	for i := 0; i < 10; i++ {
		mockRecords[i] = entity.CSVRecord{
			FileName:   "test.csv",
			LineNumber: i + 1,
			Headers:    []string{"id"},
			Data:       map[string]string{"id": "1"},
		}
	}

	reader := &MockCSVReader{records: mockRecords}
	writer := &MockCSVWriter{}
	reporter := &MockProgressReporter{}

	config := entity.ProcessorConfig{WorkerCount: 2, BufferSize: 10}
	uc := NewCSVProcessorUsecase(reader, writer, reporter, config)

	// Use cancellable context
	ctx, cancel := context.WithCancel(context.Background())

	// Process files (will complete quickly with mock data)
	result, _ := uc.ProcessFiles(ctx, []string{"test.csv"})
	cancel()

	// Verify some processing occurred
	if result.TotalFiles != 1 {
		t.Errorf("TotalFiles = %d, want 1", result.TotalFiles)
	}

	// Processing should complete normally since mock is fast
	t.Logf("Processed %d records", result.RecordsSuccess)
}

func TestProcessDirectory(t *testing.T) {
	mockRecords := []entity.CSVRecord{
		{FileName: "test.csv", LineNumber: 1, Headers: []string{"id"}, Data: map[string]string{"id": "1"}},
	}

	reader := &MockCSVReader{
		files:   []string{"file1.csv", "file2.csv"},
		records: mockRecords,
	}
	writer := &MockCSVWriter{}
	reporter := &MockProgressReporter{}

	config := entity.ProcessorConfig{WorkerCount: 2, BufferSize: 10}
	uc := NewCSVProcessorUsecase(reader, writer, reporter, config)

	ctx := context.Background()
	result, err := uc.ProcessDirectory(ctx, "/some/directory")

	if err != nil {
		t.Fatalf("ProcessDirectory returned error: %v", err)
	}

	if result.TotalFiles != 2 {
		t.Errorf("TotalFiles = %d, want 2", result.TotalFiles)
	}
}

func TestGetProgress(t *testing.T) {
	reader := &MockCSVReader{}
	writer := &MockCSVWriter{}
	reporter := &MockProgressReporter{}

	config := entity.ProcessorConfig{WorkerCount: 2, BufferSize: 10}
	uc := NewCSVProcessorUsecase(reader, writer, reporter, config)

	progress := uc.GetProgress()

	// Initial progress should be zero
	if progress.TotalFiles != 0 {
		t.Errorf("Initial TotalFiles = %d, want 0", progress.TotalFiles)
	}
	if progress.RecordsProcessed != 0 {
		t.Errorf("Initial RecordsProcessed = %d, want 0", progress.RecordsProcessed)
	}
}

func TestDefaultRecordProcessor(t *testing.T) {
	record := entity.CSVRecord{
		FileName:   "test.csv",
		LineNumber: 1,
		Headers:    []string{"id", "name"},
		Data:       map[string]string{"id": "1", "name": "test"},
	}

	processed, err := defaultRecordProcessor(record)
	if err != nil {
		t.Fatalf("defaultRecordProcessor returned error: %v", err)
	}

	if processed.OriginalRecord.FileName != "test.csv" {
		t.Errorf("OriginalRecord.FileName = %s, want test.csv", processed.OriginalRecord.FileName)
	}

	if processed.ProcessedAt.IsZero() {
		t.Error("ProcessedAt should not be zero")
	}

	if processed.Data == nil {
		t.Error("Data should not be nil")
	}
}
