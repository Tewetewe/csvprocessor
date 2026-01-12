package repository

import (
	"context"

	"github.com/csvprocessor/internal/domain/entity"
)

// CSVReader defines the interface for reading CSV files
type CSVReader interface {
	// ReadFile reads a CSV file and sends records to the channel
	ReadFile(ctx context.Context, filePath string, records chan<- entity.CSVRecord) error

	// FindFiles returns all CSV files in the given directory
	FindFiles(directory string) ([]string, error)

	// GetFileInfo returns metadata about a file
	GetFileInfo(filePath string) (*entity.FileInfo, error)
}

// CSVWriter defines the interface for writing processed CSV records
type CSVWriter interface {
	// WriteRecords writes processed records to the output directory
	WriteRecords(ctx context.Context, records []entity.ProcessedRecord) error

	// WriteRecord writes a single processed record
	WriteRecord(ctx context.Context, record entity.ProcessedRecord) error

	// Flush ensures all buffered data is written
	Flush() error
}

// ProgressReporter defines the interface for progress reporting
type ProgressReporter interface {
	// UpdateProgress updates the current processing progress
	UpdateProgress(progress entity.ProcessingProgress)

	// ReportError reports a processing error
	ReportError(err error)

	// Complete marks processing as complete with final result
	Complete(result entity.ProcessingResult)
}
