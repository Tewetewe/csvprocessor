package filesystem

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/csvprocessor/internal/domain/entity"
	"github.com/csvprocessor/internal/domain/repository"
)

type csvWriter struct {
	outputDir string
	writers   map[string]*fileWriter
	mu        sync.Mutex
}

type fileWriter struct {
	file    *os.File
	writer  *csv.Writer
	headers []string
}

// NewCSVWriter creates a new CSV file writer
func NewCSVWriter(outputDir string) repository.CSVWriter {
	return &csvWriter{
		outputDir: outputDir,
		writers:   make(map[string]*fileWriter),
	}
}

// WriteRecords writes processed records to the output directory
func (w *csvWriter) WriteRecords(ctx context.Context, records []entity.ProcessedRecord) error {
	for _, record := range records {
		if err := w.WriteRecord(ctx, record); err != nil {
			return err
		}
	}
	return nil
}

// WriteRecord writes a single processed record
func (w *csvWriter) WriteRecord(ctx context.Context, record entity.ProcessedRecord) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	fileName := record.OriginalRecord.FileName
	fw, exists := w.writers[fileName]

	if !exists {
		// Create new file writer
		outputPath := filepath.Join(w.outputDir, "processed_"+fileName)

		file, err := os.OpenFile(outputPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}

		fw = &fileWriter{
			file:    file,
			writer:  csv.NewWriter(file),
			headers: record.OriginalRecord.Headers,
		}

		// Write header
		headers := append(fw.headers, "_processed", "_record_id", "_processed_at")
		if err := fw.writer.Write(headers); err != nil {
			file.Close()
			return fmt.Errorf("failed to write headers: %w", err)
		}

		w.writers[fileName] = fw
	}

	// Build row
	row := make([]string, 0, len(fw.headers)+3)
	for _, h := range fw.headers {
		row = append(row, record.OriginalRecord.Data[h])
	}
	row = append(row,
		"true",
		fmt.Sprintf("%d", record.OriginalRecord.LineNumber),
		record.ProcessedAt.Format(time.RFC3339),
	)

	return fw.writer.Write(row)
}

// Flush ensures all buffered data is written
func (w *csvWriter) Flush() error {
	w.mu.Lock()
	defer w.mu.Unlock()

	for _, fw := range w.writers {
		fw.writer.Flush()
		if err := fw.writer.Error(); err != nil {
			return err
		}
		fw.file.Close()
	}

	w.writers = make(map[string]*fileWriter)
	return nil
}
