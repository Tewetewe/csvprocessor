# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod ./
RUN go mod download

# Copy source code
COPY . .

# Build the CSV processor
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o csvprocessor ./cmd/csvprocessor

# Build the data generator
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o generate ./cmd/csvprocessor/generate

# Final stage
FROM alpine:latest

WORKDIR /app

# Install ca-certificates
RUN apk --no-cache add ca-certificates tzdata

# Copy binaries from builder
COPY --from=builder /app/csvprocessor .
COPY --from=builder /app/generate .

# Create data directories
RUN mkdir -p /app/data/csv /app/data/output

# Default command
CMD ["./csvprocessor", "-input=/app/data/csv", "-output=/app/data/output"]
