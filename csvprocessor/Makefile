.PHONY: help build run generate test clean docker-build docker-run

# Default target
help:
	@echo "╔════════════════════════════════════════════════════════════╗"
	@echo "║         Concurrent CSV Processor - Commands                ║"
	@echo "╚════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "  make build      - Build the CSV processor"
	@echo "  make run        - Run the CSV processor"
	@echo "  make generate   - Generate sample CSV data"
	@echo "  make test       - Run tests"
	@echo "  make bench      - Run benchmarks"
	@echo "  make clean      - Clean build artifacts"
	@echo "  make docker-build - Build Docker image"
	@echo "  make docker-run   - Run in Docker"
	@echo ""

# Build the CSV processor
build:
	@echo "📦 Building CSV processor..."
	@go build -o bin/csvprocessor ./cmd/csvprocessor
	@go build -o bin/generate ./cmd/csvprocessor/generate
	@echo "✅ Build complete: bin/csvprocessor, bin/generate"

# Run the CSV processor
run:
	@go run ./cmd/csvprocessor

# Run with custom options
run-custom:
	@go run ./cmd/csvprocessor -workers=$(WORKERS) -buffer=$(BUFFER) -input=$(INPUT) -output=$(OUTPUT)

# Generate sample CSV data
generate:
	@echo "📝 Generating sample CSV data..."
	@go run ./cmd/csvprocessor/generate
	@echo "✅ Sample data generated in ./data/csv"

# Generate with custom options
generate-custom:
	@go run ./cmd/csvprocessor/generate -files=$(FILES) -records=$(RECORDS) -output=$(OUTPUT)

# Run tests
test:
	@echo "🧪 Running tests..."
	@go test -v ./...

# Run tests with coverage
test-cover:
	@echo "🧪 Running tests with coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "✅ Coverage report: coverage.html"

# Run benchmarks
bench:
	@echo "⚡ Running benchmarks..."
	@go test -bench=. -benchmem ./...

# Clean build artifacts
clean:
	@echo "🧹 Cleaning..."
	@rm -rf bin/
	@rm -rf data/
	@rm -f coverage.out coverage.html
	@echo "✅ Clean complete"

# Docker commands
docker-build:
	@echo "🐳 Building Docker image..."
	@docker build -t csv-processor .

docker-run:
	@echo "🐳 Running in Docker..."
	@docker run -v $(PWD)/data:/app/data csv-processor

# Tidy modules
tidy:
	@go mod tidy
