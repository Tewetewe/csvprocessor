package entity

import "time"

// CSVRecord represents a single CSV record with metadata
type CSVRecord struct {
	FileName   string
	LineNumber int
	Headers    []string
	Data       map[string]string
}

// ProcessedRecord represents the output after processing
type ProcessedRecord struct {
	OriginalRecord CSVRecord
	ProcessedAt    time.Time
	Data           map[string]interface{}
	Error          error
}

// ProcessingResult holds the final processing statistics
type ProcessingResult struct {
	TotalFiles     int
	FilesProcessed int
	FilesFailed    int
	TotalRecords   int64
	RecordsSuccess int64
	RecordsFailed  int64
	Errors         []string
	StartTime      time.Time
	EndTime        time.Time
}

// Duration returns the total processing duration
func (r *ProcessingResult) Duration() time.Duration {
	return r.EndTime.Sub(r.StartTime)
}

// Throughput returns records processed per second
func (r *ProcessingResult) Throughput() float64 {
	seconds := r.Duration().Seconds()
	if seconds == 0 {
		return 0
	}
	return float64(r.RecordsSuccess) / seconds
}

// ProcessingProgress represents real-time progress information
type ProcessingProgress struct {
	CurrentFile      string
	FilesCompleted   int
	TotalFiles       int
	RecordsRead      int64
	RecordsProcessed int64
	RecordsFailed    int64
	ElapsedTime      time.Duration
}

// ProcessorConfig holds the processor configuration
type ProcessorConfig struct {
	WorkerCount int
	BufferSize  int
	OutputDir   string
	InputDir    string
}

// FileInfo contains metadata about a CSV file
type FileInfo struct {
	Path        string
	Name        string
	Size        int64
	ModTime     time.Time
	RecordCount int
}
