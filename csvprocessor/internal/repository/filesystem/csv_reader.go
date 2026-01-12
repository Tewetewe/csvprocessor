package filesystem

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"

	"github.com/csvprocessor/internal/domain/entity"
	"github.com/csvprocessor/internal/domain/repository"
)

type csvReader struct{}

// NewCSVReader creates a new CSV file reader
func NewCSVReader() repository.CSVReader {
	return &csvReader{}
}

// ReadFile reads a CSV file and sends records to the channel
func (r *csvReader) ReadFile(ctx context.Context, filePath string, records chan<- entity.CSVRecord) error {
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Allow variable number of fields
	reader.LazyQuotes = true
	reader.TrimLeadingSpace = true

	// Read header
	headers, err := reader.Read()
	if err != nil {
		return fmt.Errorf("failed to read headers from %s: %w", filePath, err)
	}

	fileName := filepath.Base(filePath)
	lineNumber := 1

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		row, err := reader.Read()
		if err != nil {
			if err.Error() == "EOF" {
				break
			}
			// Log error but continue processing
			continue
		}

		lineNumber++

		// Create record with data mapped to headers
		record := entity.CSVRecord{
			FileName:   fileName,
			LineNumber: lineNumber,
			Headers:    headers,
			Data:       make(map[string]string),
		}

		for i, header := range headers {
			if i < len(row) {
				record.Data[header] = row[i]
			}
		}

		// Send record to channel
		select {
		case records <- record:
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return nil
}

// FindFiles returns all CSV files in the given directory
func (r *csvReader) FindFiles(directory string) ([]string, error) {
	var files []string

	err := filepath.Walk(directory, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && filepath.Ext(path) == ".csv" {
			files = append(files, path)
		}
		return nil
	})

	return files, err
}

// GetFileInfo returns metadata about a file
func (r *csvReader) GetFileInfo(filePath string) (*entity.FileInfo, error) {
	info, err := os.Stat(filePath)
	if err != nil {
		return nil, err
	}

	return &entity.FileInfo{
		Path:    filePath,
		Name:    info.Name(),
		Size:    info.Size(),
		ModTime: info.ModTime(),
	}, nil
}
