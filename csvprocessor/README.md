# Concurrent CSV File Processor

## 🏗️ Architecture

```
csvprocessor/
├── cmd/
│   └── csvprocessor/
│       ├── main.go                    # CLI entry point
│       └── generate/
│           └── main.go                # Sample data generator
│
├── internal/
│   ├── domain/                        # Enterprise Business Rules
│   │   ├── entity/
│   │   │   ├── csv.go                 # Core entities
│   │   │   └── csv_test.go            # Entity tests
│   │   └── repository/
│   │       └── csv_repository.go      # Repository interfaces
│   │
│   ├── usecase/                       # Application Business Rules
│   │   ├── csv_processor_usecase.go   # Processing logic
│   │   └── csv_processor_usecase_test.go
│   │
│   ├── repository/                    # Interface Adapters (Data)
│   │   └── filesystem/
│   │       ├── csv_reader.go          # File reading implementation
│   │       ├── csv_reader_test.go
│   │       ├── csv_writer.go          # File writing implementation
│   │       └── csv_writer_test.go
│   │
│   └── delivery/                      # Interface Adapters (UI)
│       └── cli/
│           └── csv_processor_cli.go   # Console UI
│
├── Dockerfile
├── Makefile
├── go.mod
└── README.md
```

## 🚀 Quick Start

```bash
# 1. Generate sample CSV data (5 files × 10,000 records = 50,000 records)
make generate

# 2. Process the CSV files
make run

# 3. Or run with custom options
go run ./cmd/csvprocessor -workers=8 -buffer=200 -input=./data/csv -output=./data/output
```

## 📊 Sample Output

```
╔════════════════════════════════════════════════════════════╗
║         Concurrent CSV File Processor                      ║
║              (Clean Architecture)                          ║
╚════════════════════════════════════════════════════════════╝

📁 Input Directory:  ./data/csv
📂 Output Directory: ./data/output
👷 Workers:          4
📦 Buffer Size:      100
📄 Files Found:      5

⏳ Progress: [5/5 files] 100.0% | 📖 Read: 50000 | ✅ Processed: 50000 | ❌ Failed: 0 | ⚡ 18432 rec/s

╔════════════════════════════════════════════════════════════╗
║                    Processing Complete                     ║
╚════════════════════════════════════════════════════════════╝

📊 Summary:
   ├─ Total Files:      5
   ├─ Files Processed:  5
   ├─ Files Failed:     0
   ├─ Total Records:    50000
   ├─ Records Success:  50000
   ├─ Records Failed:   0
   └─ Duration:         2.713s

⚡ Throughput: 18432.45 records/second
```

## 🔧 CLI Options

| Flag | Description | Default |
|------|-------------|---------|
| `-input` | Input directory with CSV files | `./data/csv` |
| `-output` | Output directory for processed files | `./data/output` |
| `-workers` | Number of worker goroutines | `4` |
| `-buffer` | Channel buffer size | `100` |

## 🏛️ Clean Architecture Layers

### Domain Layer (`internal/domain/`)
Core business entities and repository interfaces. No external dependencies.

```go
// Entity
type CSVRecord struct {
    FileName   string
    LineNumber int
    Headers    []string
    Data       map[string]string
}

// Repository Interface
type CSVReader interface {
    ReadFile(ctx context.Context, filePath string, records chan<- CSVRecord) error
    FindFiles(directory string) ([]string, error)
}
```

### Usecase Layer (`internal/usecase/`)
Application business logic with worker pool pattern.

```go
type CSVProcessorUsecase interface {
    ProcessFiles(ctx context.Context, files []string) (*ProcessingResult, error)
    SetRecordProcessor(processor RecordProcessor)
}
```

### Repository Layer (`internal/repository/`)
Concrete implementations for file system operations.

### Delivery Layer (`internal/delivery/`)
CLI presentation with progress reporting.

## ⚡ Concurrency Patterns Used

### 1. Worker Pool
```go
// Multiple workers consuming from shared job channel
for i := 0; i < workerCount; i++ {
    go worker(jobs, results)
}
```

### 2. Fan-Out / Fan-In
```go
// Fan-out: Multiple file readers produce records
for _, file := range files {
    go readFile(file, jobs)
}

// Fan-in: Single results channel collects from all workers
for result := range results {
    collect(result)
}
```

### 3. Backpressure
```go
// Buffered channels prevent memory overflow
jobs := make(chan Record, bufferSize)
```

### 4. Graceful Shutdown
```go
// Context cancellation propagates to all goroutines
ctx, cancel := context.WithCancel(context.Background())
signal.Notify(sigChan, os.Interrupt)
go func() {
    <-sigChan
    cancel()
}()
```

## 🧪 Testing

### Test Coverage

| Package | Coverage |
|---------|----------|
| `internal/domain/entity` | 100% |
| `internal/repository/filesystem` | 88.5% |
| `internal/usecase` | 85.3% |

### Running Tests

```bash
# Run all tests
make test

# Run with verbose output
go test -v ./...

# Run with coverage
make test-cover

# Run benchmarks
make bench
```

### Test Structure

| Test File | Tests | Description |
|-----------|-------|-------------|
| `entity/csv_test.go` | 7 | Entity validation, Duration, Throughput |
| `filesystem/csv_reader_test.go` | 9 | File reading, FindFiles, cancellation |
| `filesystem/csv_writer_test.go` | 6 | Writing records, batching, multi-file |
| `usecase/csv_processor_usecase_test.go` | 7 | Worker pool, processing, custom processors |

## 🐳 Docker

```bash
# Build image
make docker-build

# Run container
make docker-run
```

## 📝 Customizing Record Processing

Edit `cmd/csvprocessor/main.go` to implement custom business logic:

```go
func processRecord(record entity.CSVRecord) (entity.ProcessedRecord, error) {
    // Your custom processing logic here:
    // - Data transformation
    // - Validation
    // - Calculations
    // - External API calls
    
    processed := entity.ProcessedRecord{
        OriginalRecord: record,
        ProcessedAt:    time.Now(),
        Data:           make(map[string]interface{}),
    }
    
    // Example: Calculate total from quantity and price
    qty, _ := strconv.Atoi(record.Data["quantity"])
    price, _ := strconv.ParseFloat(record.Data["unit_price"], 64)
    processed.Data["calculated_total"] = float64(qty) * price
    
    return processed, nil
}
```

## 📋 Available Make Commands

```bash
make help         # Show all commands
make build        # Build binaries
make run          # Run the processor
make generate     # Generate sample CSV data
make test         # Run tests
make test-cover   # Run tests with coverage report
make bench        # Run benchmarks
make clean        # Clean build artifacts
make docker-build # Build Docker image
make docker-run   # Run in Docker
```