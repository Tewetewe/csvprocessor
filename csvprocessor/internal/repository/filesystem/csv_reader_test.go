package filesystem

import (
	"context"
	"encoding/csv"
	"os"
	"path/filepath"
	"testing"

	"github.com/csvprocessor/internal/domain/entity"
)

func TestNewCSVReader(t *testing.T) {
	reader := NewCSVReader()
	if reader == nil {
		t.Fatal("Expected non-nil reader")
	}
}

func TestReadFile(t *testing.T) {
	// Create temp directory and file
	tmpDir, err := os.MkdirTemp("", "csvreader_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test CSV file
	testFile := filepath.Join(tmpDir, "test.csv")
	if err := createTestCSV(testFile, [][]string{
		{"id", "name", "value"},
		{"1", "Alice", "100"},
		{"2", "Bob", "200"},
		{"3", "Charlie", "300"},
	}); err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	reader := NewCSVReader()
	records := make(chan entity.CSVRecord, 10)

	ctx := context.Background()
	go func() {
		err := reader.ReadFile(ctx, testFile, records)
		if err != nil {
			t.Errorf("ReadFile returned error: %v", err)
		}
		close(records)
	}()

	var collected []entity.CSVRecord
	for record := range records {
		collected = append(collected, record)
	}

	if len(collected) != 3 {
		t.Errorf("Expected 3 records, got %d", len(collected))
	}

	// Verify first record
	if len(collected) > 0 {
		first := collected[0]
		if first.Data["id"] != "1" {
			t.Errorf("First record id = %s, want 1", first.Data["id"])
		}
		if first.Data["name"] != "Alice" {
			t.Errorf("First record name = %s, want Alice", first.Data["name"])
		}
		if first.FileName != "test.csv" {
			t.Errorf("FileName = %s, want test.csv", first.FileName)
		}
		if first.LineNumber != 2 { // Line 1 is header
			t.Errorf("LineNumber = %d, want 2", first.LineNumber)
		}
	}
}

func TestReadFileWithCancellation(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvreader_cancel_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create large test CSV file
	testFile := filepath.Join(tmpDir, "large.csv")
	rows := [][]string{{"id", "name"}}
	for i := 0; i < 1000; i++ {
		rows = append(rows, []string{"1", "test"})
	}
	if err := createTestCSV(testFile, rows); err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	reader := NewCSVReader()
	records := make(chan entity.CSVRecord, 5) // Small buffer

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		reader.ReadFile(ctx, testFile, records)
		close(records)
	}()

	// Read a few records then cancel
	count := 0
	for range records {
		count++
		if count >= 10 {
			cancel()
			break
		}
	}

	// Drain remaining records
	for range records {
	}

	if count < 10 {
		t.Errorf("Expected at least 10 records before cancel, got %d", count)
	}
}

func TestReadFileNotFound(t *testing.T) {
	reader := NewCSVReader()
	records := make(chan entity.CSVRecord, 10)

	ctx := context.Background()
	err := reader.ReadFile(ctx, "/nonexistent/file.csv", records)

	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

func TestFindFiles(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvreader_find_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create test files
	testFiles := []string{"file1.csv", "file2.csv", "file3.csv"}
	for _, name := range testFiles {
		path := filepath.Join(tmpDir, name)
		if err := createTestCSV(path, [][]string{{"header"}, {"value"}}); err != nil {
			t.Fatalf("Failed to create %s: %v", name, err)
		}
	}

	// Create a non-CSV file (should be ignored)
	txtFile := filepath.Join(tmpDir, "readme.txt")
	os.WriteFile(txtFile, []byte("hello"), 0644)

	reader := NewCSVReader()
	files, err := reader.FindFiles(tmpDir)

	if err != nil {
		t.Fatalf("FindFiles returned error: %v", err)
	}

	if len(files) != 3 {
		t.Errorf("Expected 3 CSV files, got %d", len(files))
	}
}

func TestFindFilesNested(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvreader_nested_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	// Create nested directory structure
	subDir := filepath.Join(tmpDir, "subdir")
	os.MkdirAll(subDir, 0755)

	// Create files in root and subdirectory
	createTestCSV(filepath.Join(tmpDir, "root.csv"), [][]string{{"h"}, {"v"}})
	createTestCSV(filepath.Join(subDir, "nested.csv"), [][]string{{"h"}, {"v"}})

	reader := NewCSVReader()
	files, err := reader.FindFiles(tmpDir)

	if err != nil {
		t.Fatalf("FindFiles returned error: %v", err)
	}

	if len(files) != 2 {
		t.Errorf("Expected 2 CSV files (including nested), got %d", len(files))
	}
}

func TestFindFilesEmptyDir(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvreader_empty_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	reader := NewCSVReader()
	files, err := reader.FindFiles(tmpDir)

	if err != nil {
		t.Fatalf("FindFiles returned error: %v", err)
	}

	if len(files) != 0 {
		t.Errorf("Expected 0 files in empty dir, got %d", len(files))
	}
}

func TestGetFileInfo(t *testing.T) {
	tmpDir, err := os.MkdirTemp("", "csvreader_info_test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tmpDir)

	testFile := filepath.Join(tmpDir, "test.csv")
	if err := createTestCSV(testFile, [][]string{{"header"}, {"value"}}); err != nil {
		t.Fatalf("Failed to create test CSV: %v", err)
	}

	reader := NewCSVReader()
	info, err := reader.GetFileInfo(testFile)

	if err != nil {
		t.Fatalf("GetFileInfo returned error: %v", err)
	}

	if info.Name != "test.csv" {
		t.Errorf("Name = %s, want test.csv", info.Name)
	}

	if info.Path != testFile {
		t.Errorf("Path = %s, want %s", info.Path, testFile)
	}

	if info.Size <= 0 {
		t.Error("Size should be greater than 0")
	}
}

func TestGetFileInfoNotFound(t *testing.T) {
	reader := NewCSVReader()
	_, err := reader.GetFileInfo("/nonexistent/file.csv")

	if err == nil {
		t.Error("Expected error for non-existent file")
	}
}

// Helper function to create test CSV files
func createTestCSV(path string, rows [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	for _, row := range rows {
		if err := writer.Write(row); err != nil {
			return err
		}
	}

	return nil
}
