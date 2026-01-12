package cli

import (
	"fmt"
	"sync"
	"time"

	"github.com/csvprocessor/internal/domain/entity"
	"github.com/csvprocessor/internal/domain/repository"
)

// ConsoleReporter implements ProgressReporter for console output
type ConsoleReporter struct {
	startTime time.Time
	mu        sync.Mutex
	ticker    *time.Ticker
	done      chan struct{}
	lastProg  entity.ProcessingProgress
}

// NewConsoleReporter creates a new console progress reporter
func NewConsoleReporter() repository.ProgressReporter {
	return &ConsoleReporter{
		startTime: time.Now(),
		done:      make(chan struct{}),
	}
}

// Start begins periodic progress reporting
func (r *ConsoleReporter) Start(interval time.Duration) {
	r.ticker = time.NewTicker(interval)
	go func() {
		for {
			select {
			case <-r.done:
				return
			case <-r.ticker.C:
				r.printProgress()
			}
		}
	}()
}

// Stop stops periodic progress reporting
func (r *ConsoleReporter) Stop() {
	if r.ticker != nil {
		r.ticker.Stop()
	}
	close(r.done)
}

// UpdateProgress updates the current processing progress
func (r *ConsoleReporter) UpdateProgress(progress entity.ProcessingProgress) {
	r.mu.Lock()
	r.lastProg = progress
	r.mu.Unlock()
}

// ReportError reports a processing error
func (r *ConsoleReporter) ReportError(err error) {
	// Errors are collected and shown at the end
}

// Complete marks processing as complete with final result
func (r *ConsoleReporter) Complete(result entity.ProcessingResult) {
	r.printProgress() // Final progress update
	fmt.Println()     // New line after progress bar
}

// printProgress prints the current progress to console
func (r *ConsoleReporter) printProgress() {
	r.mu.Lock()
	prog := r.lastProg
	r.mu.Unlock()

	elapsed := time.Since(r.startTime).Round(time.Millisecond)

	// Calculate throughput
	throughput := float64(0)
	if elapsed.Seconds() > 0 {
		throughput = float64(prog.RecordsProcessed) / elapsed.Seconds()
	}

	// Calculate percentage
	progress := float64(0)
	if prog.TotalFiles > 0 {
		progress = float64(prog.FilesCompleted) / float64(prog.TotalFiles) * 100
	}

	fmt.Printf("\r⏳ Progress: [%d/%d files] %.1f%% | 📖 Read: %d | ✅ Processed: %d | ❌ Failed: %d | ⚡ %.0f rec/s | 📄 %s     ",
		prog.FilesCompleted, prog.TotalFiles, progress,
		prog.RecordsRead, prog.RecordsProcessed, prog.RecordsFailed,
		throughput, prog.CurrentFile)
}

// PrintHeader prints the application header
func PrintHeader() {
	fmt.Println("╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║         Concurrent CSV File Processor                      ║")
	fmt.Println("║              (Clean Architecture)                          ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")
}

// PrintConfig prints the configuration
func PrintConfig(config entity.ProcessorConfig, fileCount int) {
	fmt.Printf("\n📁 Input Directory:  %s\n", config.InputDir)
	fmt.Printf("📂 Output Directory: %s\n", config.OutputDir)
	fmt.Printf("👷 Workers:          %d\n", config.WorkerCount)
	fmt.Printf("📦 Buffer Size:      %d\n", config.BufferSize)
	fmt.Printf("📄 Files Found:      %d\n\n", fileCount)
}

// PrintResult prints the processing result
func PrintResult(result *entity.ProcessingResult) {
	fmt.Println("\n╔════════════════════════════════════════════════════════════╗")
	fmt.Println("║                    Processing Complete                     ║")
	fmt.Println("╚════════════════════════════════════════════════════════════╝")

	fmt.Printf("\n📊 Summary:\n")
	fmt.Printf("   ├─ Total Files:      %d\n", result.TotalFiles)
	fmt.Printf("   ├─ Files Processed:  %d\n", result.FilesProcessed)
	fmt.Printf("   ├─ Files Failed:     %d\n", result.FilesFailed)
	fmt.Printf("   ├─ Total Records:    %d\n", result.TotalRecords)
	fmt.Printf("   ├─ Records Success:  %d\n", result.RecordsSuccess)
	fmt.Printf("   ├─ Records Failed:   %d\n", result.RecordsFailed)
	fmt.Printf("   └─ Duration:         %s\n", result.Duration().Round(time.Millisecond))

	if len(result.Errors) > 0 {
		fmt.Printf("\n⚠️  Errors encountered:\n")
		for i, e := range result.Errors {
			if i >= 10 {
				fmt.Printf("   ... and %d more errors\n", len(result.Errors)-10)
				break
			}
			fmt.Printf("   ├─ %s\n", e)
		}
	}

	// Print throughput
	if result.Duration().Seconds() > 0 {
		fmt.Printf("\n⚡ Throughput: %.2f records/second\n", result.Throughput())
	}
}

// PrintNoFilesMessage prints a message when no files are found
func PrintNoFilesMessage() {
	fmt.Println("⚠️  No CSV files found in the input directory")
	fmt.Println("\n💡 Run 'go run ./cmd/csvprocessor/generate' to create sample data")
}
