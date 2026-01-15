#!/usr/bin/env bash
set -euo pipefail

# Ensure Go binaries are in PATH
export PATH="$PATH:$(go env GOPATH)/bin"

PKG=${1:-./pkg/review}
TEST_OUTPUT_FILE="${PWD}/TEST_RESULTS/test_output.log"

mkdir -p "${PWD}/TEST_RESULTS"

echo "Running unit tests with coverage for $PKG, outputting to $TEST_OUTPUT_FILE..."

# Redirect all output to the log file
exec > >(tee -a "$TEST_OUTPUT_FILE") 2>&1

if command -v gotestsum >/dev/null 2>&1; then
  echo "Running tests with gotestsum..."
  gotestsum --format short-verbose -- -count=1 -coverprofile=coverage.out "$PKG"
else
  echo "Running tests with default 'go test'..."
  go test "$PKG" -count=1 -coverprofile=coverage.out
fi
echo "\nCoverage summary:"
go tool cover -func=coverage.out | grep -i total || true

echo "\nTip: install gotestsum for better output:"
echo "  go install gotest.tools/gotestsum@latest"
echo "Then run:"
echo "  gotestsum --format short-verbose -- -count=1 -coverprofile=coverage.out $PKG"

echo "\nLinting (golangci-lint) if installed:"
if command -v golangci-lint >/dev/null 2>&1; then
  golangci-lint run "$PKG"
else
  echo "golangci-lint not found. Install with:"
  echo "  go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
fi
