package main

import (
	"context"
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/csvprocessor/internal/delivery/cli"
	"github.com/csvprocessor/internal/domain/entity"
	"github.com/csvprocessor/internal/repository/filesystem"
	"github.com/csvprocessor/internal/usecase"
)

func main() {
	// Parse command line flags
	inputDir := flag.String("input", "./data/csv", "Directory containing CSV files")
	outputDir := flag.String("output", "./data/output", "Directory for processed output")
	workers := flag.Int("workers", 4, "Number of worker goroutines")
	bufferSize := flag.Int("buffer", 100, "Channel buffer size")
	flag.Parse()

	// Print header
	cli.PrintHeader()

	// Create output directory if it doesn't exist
	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		printError("Failed to create output directory", err)
		os.Exit(1)
	}

	// Configuration (Domain Layer)
	config := entity.ProcessorConfig{
		WorkerCount: *workers,
		BufferSize:  *bufferSize,
		OutputDir:   *outputDir,
		InputDir:    *inputDir,
	}

	// Repository Layer - File System implementations
	csvReader := filesystem.NewCSVReader()
	csvWriter := filesystem.NewCSVWriter(*outputDir)

	// Delivery Layer - Console reporter
	reporter := cli.NewConsoleReporter().(*cli.ConsoleReporter)

	// Find all CSV files
	files, err := csvReader.FindFiles(*inputDir)
	if err != nil {
		printError("Failed to find CSV files", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		cli.PrintNoFilesMessage()
		os.Exit(0)
	}

	// Print configuration
	cli.PrintConfig(config, len(files))

	// Create context with cancellation for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Handle OS signals for graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	go func() {
		<-sigChan
		printWarning("\nReceived shutdown signal, stopping gracefully...")
		cancel()
	}()

	// Usecase Layer - Business logic
	processorUsecase := usecase.NewCSVProcessorUsecase(
		csvReader,
		csvWriter,
		reporter,
		config,
	)

	// Set custom record processor (business logic)
	processorUsecase.SetRecordProcessor(processRecord)

	// Start progress reporting
	reporter.Start(500 * time.Millisecond)
	defer reporter.Stop()

	// Process all files
	result, err := processorUsecase.ProcessFiles(ctx, files)
	if err != nil {
		printError("Processing failed", err)
	}

	// Print final result
	cli.PrintResult(result)
}

// processRecord is the custom business logic for processing each record
func processRecord(record entity.CSVRecord) (entity.ProcessedRecord, error) {
	// This is where you implement your business logic
	// Examples:
	// - Data transformation
	// - Validation
	// - Calculations
	// - API calls
	// - Database operations

	processed := entity.ProcessedRecord{
		OriginalRecord: record,
		ProcessedAt:    time.Now(),
		Data:           make(map[string]interface{}),
	}

	// Copy original data
	for key, value := range record.Data {
		processed.Data[key] = value
	}

	// Add computed fields
	processed.Data["_processed"] = true
	processed.Data["_record_id"] = record.LineNumber

	return processed, nil
}

func printError(message string, err error) {
	if err != nil {
		os.Stderr.WriteString("❌ " + message + ": " + err.Error() + "\n")
	} else {
		os.Stderr.WriteString("❌ " + message + "\n")
	}
}

func printWarning(message string) {
	os.Stderr.WriteString("⚠️  " + message + "\n")
}
