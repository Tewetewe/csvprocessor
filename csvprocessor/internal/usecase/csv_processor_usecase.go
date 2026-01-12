package usecase

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/csvprocessor/internal/domain/entity"
	"github.com/csvprocessor/internal/domain/repository"
)

// RecordProcessor is the function signature for custom record processing
type RecordProcessor func(entity.CSVRecord) (entity.ProcessedRecord, error)

// CSVProcessorUsecase defines the interface for CSV processing business logic
type CSVProcessorUsecase interface {
	// ProcessFiles processes all CSV files in the given list
	ProcessFiles(ctx context.Context, files []string) (*entity.ProcessingResult, error)

	// ProcessDirectory processes all CSV files in a directory
	ProcessDirectory(ctx context.Context, directory string) (*entity.ProcessingResult, error)

	// SetRecordProcessor sets the custom record processing function
	SetRecordProcessor(processor RecordProcessor)

	// GetProgress returns the current processing progress
	GetProgress() entity.ProcessingProgress
}

type csvProcessorUsecase struct {
	reader          repository.CSVReader
	writer          repository.CSVWriter
	reporter        repository.ProgressReporter
	config          entity.ProcessorConfig
	recordProcessor RecordProcessor

	// Progress tracking
	progress    entity.ProcessingProgress
	progressMu  sync.RWMutex
	recordsRead int64
	recordsProc int64
	recordsFail int64
}

// NewCSVProcessorUsecase creates a new CSV processor usecase
func NewCSVProcessorUsecase(
	reader repository.CSVReader,
	writer repository.CSVWriter,
	reporter repository.ProgressReporter,
	config entity.ProcessorConfig,
) CSVProcessorUsecase {
	// Apply defaults
	if config.WorkerCount <= 0 {
		config.WorkerCount = 4
	}
	if config.BufferSize <= 0 {
		config.BufferSize = 100
	}

	return &csvProcessorUsecase{
		reader:          reader,
		writer:          writer,
		reporter:        reporter,
		config:          config,
		recordProcessor: defaultRecordProcessor,
	}
}

// SetRecordProcessor sets the custom record processing function
func (u *csvProcessorUsecase) SetRecordProcessor(processor RecordProcessor) {
	u.recordProcessor = processor
}

// GetProgress returns the current processing progress
func (u *csvProcessorUsecase) GetProgress() entity.ProcessingProgress {
	u.progressMu.RLock()
	defer u.progressMu.RUnlock()
	return u.progress
}

// ProcessDirectory processes all CSV files in a directory
func (u *csvProcessorUsecase) ProcessDirectory(ctx context.Context, directory string) (*entity.ProcessingResult, error) {
	files, err := u.reader.FindFiles(directory)
	if err != nil {
		return nil, err
	}
	return u.ProcessFiles(ctx, files)
}

// ProcessFiles processes all given CSV files concurrently
func (u *csvProcessorUsecase) ProcessFiles(ctx context.Context, files []string) (*entity.ProcessingResult, error) {
	result := &entity.ProcessingResult{
		TotalFiles: len(files),
		StartTime:  time.Now(),
	}

	u.progress.TotalFiles = len(files)

	// Channels for the worker pool pattern
	jobs := make(chan entity.CSVRecord, u.config.BufferSize)
	results := make(chan entity.ProcessedRecord, u.config.BufferSize)
	fileErrors := make(chan error, len(files))

	// WaitGroups for synchronization
	var readersWg sync.WaitGroup
	var workersWg sync.WaitGroup
	var writerWg sync.WaitGroup

	// Error collection
	var errorsMu sync.Mutex
	var errors []string

	// Start workers (consumer goroutines)
	for i := 0; i < u.config.WorkerCount; i++ {
		workersWg.Add(1)
		go u.worker(ctx, jobs, results, &workersWg)
	}

	// Start result writer
	writerWg.Add(1)
	go u.resultCollector(ctx, results, &writerWg)

	// Start file readers (producer goroutines)
	for _, file := range files {
		readersWg.Add(1)
		go u.readFile(ctx, file, jobs, fileErrors, &readersWg)
	}

	// Wait for all readers to complete, then close jobs channel
	go func() {
		readersWg.Wait()
		close(jobs)
	}()

	// Wait for all workers to complete, then close results channel
	go func() {
		workersWg.Wait()
		close(results)
	}()

	// Collect file reading errors
	go func() {
		for err := range fileErrors {
			errorsMu.Lock()
			errors = append(errors, err.Error())
			result.FilesFailed++
			errorsMu.Unlock()

			if u.reporter != nil {
				u.reporter.ReportError(err)
			}
		}
	}()

	// Wait for writer to complete
	writerWg.Wait()

	// Close file errors channel
	close(fileErrors)

	// Finalize result
	result.EndTime = time.Now()
	result.TotalRecords = atomic.LoadInt64(&u.recordsRead)
	result.RecordsSuccess = atomic.LoadInt64(&u.recordsProc)
	result.RecordsFailed = atomic.LoadInt64(&u.recordsFail)
	result.FilesProcessed = result.TotalFiles - result.FilesFailed
	result.Errors = errors

	// Report completion
	if u.reporter != nil {
		u.reporter.Complete(*result)
	}

	// Flush any remaining data
	if u.writer != nil {
		u.writer.Flush()
	}

	return result, nil
}

// readFile reads a CSV file and sends records to the jobs channel
func (u *csvProcessorUsecase) readFile(ctx context.Context, filePath string, jobs chan<- entity.CSVRecord, errors chan<- error, wg *sync.WaitGroup) {
	defer wg.Done()

	// Create a channel to receive records from reader
	records := make(chan entity.CSVRecord, u.config.BufferSize)

	// Read file in goroutine
	go func() {
		err := u.reader.ReadFile(ctx, filePath, records)
		if err != nil {
			select {
			case errors <- err:
			case <-ctx.Done():
			}
		}
		close(records)
	}()

	// Forward records to jobs channel
	for record := range records {
		atomic.AddInt64(&u.recordsRead, 1)

		select {
		case jobs <- record:
		case <-ctx.Done():
			return
		}
	}

	// Update progress
	u.progressMu.Lock()
	u.progress.FilesCompleted++
	u.progressMu.Unlock()
}

// worker processes records from the jobs channel
func (u *csvProcessorUsecase) worker(ctx context.Context, jobs <-chan entity.CSVRecord, results chan<- entity.ProcessedRecord, wg *sync.WaitGroup) {
	defer wg.Done()

	for {
		select {
		case <-ctx.Done():
			return
		case record, ok := <-jobs:
			if !ok {
				return // Channel closed
			}

			// Process the record using the configured processing function
			processed, err := u.recordProcessor(record)
			if err != nil {
				processed.Error = err
				atomic.AddInt64(&u.recordsFail, 1)
			} else {
				atomic.AddInt64(&u.recordsProc, 1)
			}

			// Send result
			select {
			case results <- processed:
			case <-ctx.Done():
				return
			}

			// Update progress
			u.updateProgress()
		}
	}
}

// resultCollector collects processed results
func (u *csvProcessorUsecase) resultCollector(ctx context.Context, results <-chan entity.ProcessedRecord, wg *sync.WaitGroup) {
	defer wg.Done()

	batch := make([]entity.ProcessedRecord, 0, 100)

	for {
		select {
		case <-ctx.Done():
			return
		case processed, ok := <-results:
			if !ok {
				// Channel closed, write remaining batch
				if len(batch) > 0 && u.writer != nil {
					u.writer.WriteRecords(ctx, batch)
				}
				return
			}

			if u.writer != nil {
				batch = append(batch, processed)
				if len(batch) >= 100 {
					u.writer.WriteRecords(ctx, batch)
					batch = batch[:0]
				}
			}
		}
	}
}

// updateProgress updates and reports current progress
func (u *csvProcessorUsecase) updateProgress() {
	u.progressMu.Lock()
	u.progress.RecordsRead = atomic.LoadInt64(&u.recordsRead)
	u.progress.RecordsProcessed = atomic.LoadInt64(&u.recordsProc)
	u.progress.RecordsFailed = atomic.LoadInt64(&u.recordsFail)
	progress := u.progress
	u.progressMu.Unlock()

	if u.reporter != nil {
		u.reporter.UpdateProgress(progress)
	}
}

// defaultRecordProcessor is the default processing function
func defaultRecordProcessor(record entity.CSVRecord) (entity.ProcessedRecord, error) {
	return entity.ProcessedRecord{
		OriginalRecord: record,
		ProcessedAt:    time.Now(),
		Data:           make(map[string]interface{}),
	}, nil
}
