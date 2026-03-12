#!/bin/bash
set -e

echo "=== Phase 0 Bootstrap Validation ==="
echo ""

# Check Go version
echo "1. Checking Go version..."
go version
echo "✅ Go installed"
echo ""

# Check dependencies
echo "2. Checking dependencies..."
# Determine if we're in goodvibes directory or parent
if [ ! -f "go.mod" ]; then
    cd goodvibes
fi
go mod verify
echo "✅ Dependencies verified"
echo ""

# Run tests
echo "3. Running unit tests..."
go test ./pkg/ssot/...
go test ./internal/testutil/...
echo "✅ All tests passed"
echo ""

# Build CLI
echo "4. Building CLI..."
go build -o bin/ssot ./cmd/ssot
echo "✅ CLI built successfully"
echo ""

# Test CLI commands
echo "5. Testing CLI commands..."
./bin/ssot --help > /dev/null
./bin/ssot version
./bin/ssot init --help > /dev/null
echo "✅ CLI commands functional"
echo ""

# Test database creation
echo "6. Testing database initialization..."
rm -f test-bootstrap.db
./bin/ssot init --db=test-bootstrap.db
test -f test-bootstrap.db || (echo "❌ Database file not created"; exit 1)
# We assume if init passed, the DB is valid (sqlite3 binary might not be present)
rm test-bootstrap.db
echo "✅ Database initialization works"
echo ""

echo "========================================="
echo "✅ Phase 0 Bootstrap Validation PASSED"
echo "========================================="
# Run Audit Checks
if [ -f ../.outline/scripts/audit-check.sh ]; then
    ../.outline/scripts/audit-check.sh
else
    echo 'ℹ️  Audit script not found (skipping)'
fi
