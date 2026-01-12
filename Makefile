# SSOT System - Open Source Single Source of Truth for AI Agents

.PHONY: all build test coverage lint fmt clean poc help

# Default target
all: fmt lint test build

# Build the CLI
build:
	@echo "Building SSOT CLI..."
	@mkdir -p bin
	go build -o bin/ssot ./cmd/ssot

# Build with debug symbols
build-debug:
	@echo "Building with debug symbols..."
	@mkdir -p bin
	go build -gcflags="all=-N -l" -o bin/ssot-debug ./cmd/ssot

# Run all tests
test:
	@echo "Running tests..."
	go test ./...

# Run tests with coverage
coverage:
	@echo "Running tests with coverage..."
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# Run linters
lint:
	@echo "Running linters..."
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint not installed. Run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; exit 1; }
	golangci-lint run

# Format code
fmt:
	@echo "Formatting code..."
	go fmt ./...
	gofmt -s -w .

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -rf bin/
	rm -f coverage.out coverage.html
	rm -f *.db *.db-shm *.db-wal
	find . -name '*.test' -delete

# Run proof-of-concept (Phase 5)
poc:
	@echo "Running proof-of-concept..."
	@echo "POC not yet implemented (Phase 5)"
	@echo "Current phase: Phase 1 (Extract OpenSpec Core)"

# Install development dependencies
dev-deps:
	@echo "Installing development dependencies..."
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/go-delve/delve/cmd/dlv@latest

# Run specific phase tests
test-phase1:
	@echo "Running Phase 1 (Orchestration) tests..."
	go test ./pkg/orchestration/...

test-phase2:
	@echo "Running Phase 2 (SSOT) tests..."
	go test ./pkg/ssot/...

test-phase3:
	@echo "Running Phase 3 (Adapters) tests..."
	go test ./pkg/ssot/adapters/...

# Help
help:
	@echo "SSOT System - Makefile targets:"
	@echo ""
	@echo "  make all         - Format, lint, test, and build (default)"
	@echo "  make build       - Build the SSOT CLI"
	@echo "  make build-debug - Build with debug symbols for delve"
	@echo "  make test        - Run all tests"
	@echo "  make coverage    - Generate test coverage report"
	@echo "  make lint        - Run golangci-lint"
	@echo "  make fmt         - Format code with gofmt"
	@echo "  make clean       - Remove build artifacts"
	@echo "  make poc         - Run proof-of-concept (Phase 5)"
	@echo "  make dev-deps    - Install development dependencies"
	@echo "  make test-phase1 - Run Phase 1 tests only"
	@echo "  make test-phase2 - Run Phase 2 tests only"
	@echo "  make test-phase3 - Run Phase 3 tests only"
	@echo "  make help        - Show this help message"
	@echo ""
	@echo "Project Phases:"
	@echo "  Phase 1: Extract OpenSpec Core (pkg/orchestration) - IN PROGRESS"
	@echo "  Phase 2: Build SSOT Schema (pkg/ssot)"
	@echo "  Phase 3: Wire Validation Adapters (pkg/ssot/adapters)"
	@echo "  Phase 4: Agent Task Generation (cmd/ssot)"
	@echo "  Phase 5: Proof of Concept (examples/poc)"
