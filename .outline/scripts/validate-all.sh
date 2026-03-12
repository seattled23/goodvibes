#!/bin/bash
# Goodvibes: Outline-Strong 5-Layer Validation Pipeline
#
# Executes all validation layers in sequence.
# Exit on first failure.

set -e
set -o pipefail

# Color codes for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Project root
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
cd "$PROJECT_ROOT"

# Logging functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[✅]${NC} $1"
}

log_error() {
    echo -e "${RED}[❌]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[⚠️]${NC} $1"
}

# Validation summary
LAYER_RESULTS=()

# ==============================================================================
# Layer 0: Static Verification (Go Compile-Time)
# ==============================================================================

validate_layer0() {
    log_info "Layer 0/5: Static Verification (Go Type System)..."

    # Check if Go files exist
    if [ ! -d "pkg" ] && [ ! -d "cmd" ]; then
        log_warning "No Go source files found yet. Skipping Layer 0."
        LAYER_RESULTS+=("Layer 0: SKIPPED (no source files)")
        return 0
    fi

    # Build all packages
    log_info "  → Building all packages..."
    if ! go build ./...; then
        log_error "Layer 0: Go build failed"
        LAYER_RESULTS+=("Layer 0: FAILED (build errors)")
        return 10
    fi

    # Run static analysis
    log_info "  → Running staticcheck..."
    if command -v staticcheck &> /dev/null; then
        if ! staticcheck ./...; then
            log_error "Layer 0: staticcheck found issues"
            LAYER_RESULTS+=("Layer 0: FAILED (staticcheck)")
            return 10
        fi
    else
        log_warning "staticcheck not installed, skipping"
    fi

    # Run go vet
    log_info "  → Running go vet..."
    if ! go vet ./...; then
        log_error "Layer 0: go vet found issues"
        LAYER_RESULTS+=("Layer 0: FAILED (go vet)")
        return 10
    fi

    log_success "Layer 0: Static verification passed"
    LAYER_RESULTS+=("Layer 0: ✅ PASSED")
    return 0
}

# ==============================================================================
# Layer 1: Idris 2 Type Verification
# ==============================================================================

validate_layer1() {
    log_info "Layer 1/5: Idris 2 Type Verification..."

    # Check if Idris proofs exist
    if [ ! -d ".outline/proofs/idris/src" ]; then
        log_warning "No Idris proofs found yet. Skipping Layer 1."
        LAYER_RESULTS+=("Layer 1: SKIPPED (no proofs)")
        return 0
    fi

    # Check if Idris 2 is installed
    if ! command -v idris2 &> /dev/null; then
        log_error "Idris 2 not installed. Install from: https://idris-lang.org/"
        LAYER_RESULTS+=("Layer 1: FAILED (idris2 not installed)")
        return 11
    fi

    # Type-check all Idris files (run from src directory for correct module paths)
    log_info "  → Type-checking Orchestration/Graph.idr..."
    if ! (cd .outline/proofs/idris/src && idris2 --check Orchestration/Graph.idr); then
        log_error "Layer 1: Orchestration/Graph.idr type check failed"
        LAYER_RESULTS+=("Layer 1: FAILED (Graph.idr)")
        return 11
    fi

    log_info "  → Type-checking Atomics/Context.idr..."
    if ! (cd .outline/proofs/idris/src && idris2 --check Atomics/Context.idr); then
        log_error "Layer 1: Atomics/Context.idr type check failed"
        LAYER_RESULTS+=("Layer 1: FAILED (Context.idr)")
        return 11
    fi

    log_success "Layer 1: Idris 2 verification passed"
    LAYER_RESULTS+=("Layer 1: ✅ PASSED")
    return 0
}

# ==============================================================================
# Layer 2: Quint Specification Verification
# ==============================================================================

validate_layer2() {
    log_info "Layer 2/5: Quint Specification Verification..."

    # Check if Quint specs exist
    if [ ! -d ".outline/specs" ]; then
        log_warning "No Quint specs found yet. Skipping Layer 2."
        LAYER_RESULTS+=("Layer 2: SKIPPED (no specs)")
        return 0
    fi

    # Check if Quint is installed
    if ! command -v quint &> /dev/null; then
        log_error "Quint not installed. Install: npm install -g @informalsystems/quint"
        LAYER_RESULTS+=("Layer 2: FAILED (quint not installed)")
        return 12
    fi

    # Type-check specifications
    log_info "  → Type-checking orchestration.qnt..."
    if ! quint typecheck .outline/specs/orchestration.qnt; then
        log_error "Layer 2: orchestration.qnt type check failed"
        LAYER_RESULTS+=("Layer 2: FAILED (orchestration.qnt typecheck)")
        return 12
    fi

    log_info "  → Type-checking context.qnt..."
    if ! quint typecheck .outline/specs/context.qnt; then
        log_error "Layer 2: context.qnt type check failed"
        LAYER_RESULTS+=("Layer 2: FAILED (context.qnt typecheck)")
        return 12
    fi

    # Verify invariants
    log_info "  → Verifying invariant: inv_acyclic..."
    if ! quint verify --main=orchestration --invariant=inv_acyclic .outline/specs/orchestration.qnt; then
        log_error "Layer 2: inv_acyclic verification failed"
        LAYER_RESULTS+=("Layer 2: FAILED (inv_acyclic)")
        return 12
    fi

    log_info "  → Verifying invariant: inv_agent_assigned..."
    if ! quint verify --main=orchestration --invariant=inv_agent_assigned .outline/specs/orchestration.qnt; then
        log_error "Layer 2: inv_agent_assigned verification failed"
        LAYER_RESULTS+=("Layer 2: FAILED (inv_agent_assigned)")
        return 12
    fi

    log_info "  → Verifying invariant: inv_size_bounds..."
    if ! quint verify --main=context --invariant=inv_size_bounds .outline/specs/context.qnt; then
        log_error "Layer 2: inv_size_bounds verification failed"
        LAYER_RESULTS+=("Layer 2: FAILED (inv_size_bounds)")
        return 12
    fi

    log_info "  → Verifying invariant: inv_overflow..."
    if ! quint verify --main=context --invariant=inv_overflow .outline/specs/context.qnt; then
        log_error "Layer 2: inv_overflow verification failed"
        LAYER_RESULTS+=("Layer 2: FAILED (inv_overflow)")
        return 12
    fi

    log_success "Layer 2: Quint verification passed"
    LAYER_RESULTS+=("Layer 2: ✅ PASSED")
    return 0
}

# ==============================================================================
# Layer 3: Lean 4 Proof Verification
# ==============================================================================

validate_layer3() {
    log_info "Layer 3/5: Lean 4 Proof Verification..."

    # Check if Lean proofs exist
    if [ ! -d ".outline/proofs/lean" ]; then
        log_warning "No Lean proofs found yet. Skipping Layer 3."
        LAYER_RESULTS+=("Layer 3: SKIPPED (no proofs)")
        return 0
    fi

    # Check if Lean 4 is installed
    if ! command -v lake &> /dev/null; then
        log_error "Lean 4 not installed. Install: https://leanprover.github.io/lean4/doc/setup.html"
        LAYER_RESULTS+=("Layer 3: FAILED (lean4 not installed)")
        return 13
    fi

    # Build all Lean proofs
    log_info "  → Building Lean proofs with lake..."
    cd .outline/proofs/lean
    if ! lake build; then
        log_error "Layer 3: Lean proof build failed"
        cd ../../..
        LAYER_RESULTS+=("Layer 3: FAILED (build)")
        return 13
    fi
    cd ../../..

    # Check for unproven theorems (sorry)
    log_info "  → Checking for unproven theorems (sorry)..."
    if command -v rg &> /dev/null; then
        SORRY_COUNT=$(rg "sorry" .outline/proofs/lean --type lean 2>/dev/null | wc -l || echo "0")
        if [ "$SORRY_COUNT" -gt 0 ]; then
            log_error "Layer 3: Found $SORRY_COUNT unproven theorems"
            LAYER_RESULTS+=("Layer 3: FAILED ($SORRY_COUNT sorry)")
            return 13
        fi
    else
        log_warning "ripgrep (rg) not installed, cannot check for 'sorry'"
    fi

    log_success "Layer 3: Lean 4 verification passed"
    LAYER_RESULTS+=("Layer 3: ✅ PASSED")
    return 0
}

# ==============================================================================
# Layer 4: Contract Verification
# ==============================================================================

validate_layer4() {
    log_info "Layer 4/5: Contract Verification..."

    # Check if Go files exist
    if [ ! -d "pkg" ]; then
        log_warning "No Go source files found yet. Skipping Layer 4."
        LAYER_RESULTS+=("Layer 4: SKIPPED (no source files)")
        return 0
    fi

    # Run tests with contract checks enabled
    log_info "  → Running tests with contract verification..."
    if ! go test -v ./... 2>&1 | tee /tmp/contract-test.log; then
        log_error "Layer 4: Tests failed"
        LAYER_RESULTS+=("Layer 4: FAILED (test failures)")
        return 14
    fi

    # Check for contract failures
    if grep -q "CONDITION FAILED" /tmp/contract-test.log; then
        log_error "Layer 4: Contract failures detected"
        grep "CONDITION FAILED" /tmp/contract-test.log
        LAYER_RESULTS+=("Layer 4: FAILED (contract violations)")
        return 14
    fi

    # Run linters
    log_info "  → Running golangci-lint..."
    if command -v golangci-lint &> /dev/null; then
        if ! golangci-lint run --enable=gocritic,staticcheck; then
            log_error "Layer 4: Linter found issues"
            LAYER_RESULTS+=("Layer 4: FAILED (lint)")
            return 14
        fi
    else
        log_warning "golangci-lint not installed, skipping"
    fi

    log_success "Layer 4: Contract verification passed"
    LAYER_RESULTS+=("Layer 4: ✅ PASSED")
    return 0
}

# ==============================================================================
# Layer 5: Test Suite Execution
# ==============================================================================

validate_layer5() {
    log_info "Layer 5/5: Test Suite Execution..."

    # Check if Go files exist
    if [ ! -d "pkg" ]; then
        log_warning "No Go source files found yet. Skipping Layer 5."
        LAYER_RESULTS+=("Layer 5: SKIPPED (no source files)")
        return 0
    fi

    # Run all tests with coverage
    log_info "  → Running test suite with coverage..."
    if ! go test -v -cover -coverprofile=coverage.out ./...; then
        log_error "Layer 5: Tests failed"
        LAYER_RESULTS+=("Layer 5: FAILED (test failures)")
        return 15
    fi

    # Check coverage threshold
    log_info "  → Checking coverage threshold (>= 80%)..."
    if command -v bc &> /dev/null; then
        COVERAGE=$(go tool cover -func=coverage.out | grep total | awk '{print $3}' | sed 's/%//')
        if (( $(echo "$COVERAGE < 80" | bc -l) )); then
            log_error "Layer 5: Coverage $COVERAGE% < 80%"
            LAYER_RESULTS+=("Layer 5: FAILED (coverage ${COVERAGE}%)")
            return 15
        fi
        log_info "  → Coverage: ${COVERAGE}%"
        LAYER_RESULTS+=("Layer 5: ✅ PASSED (coverage ${COVERAGE}%)")
    else
        log_warning "bc not installed, cannot check coverage percentage"
        LAYER_RESULTS+=("Layer 5: ✅ PASSED (coverage not measured)")
    fi

    # Generate coverage report
    log_info "  → Generating coverage HTML report..."
    go tool cover -html=coverage.out -o coverage.html
    log_info "  → Coverage report: coverage.html"

    log_success "Layer 5: Test suite passed"
    return 0
}

# ==============================================================================
# Main Execution
# ==============================================================================

main() {
    echo ""
    echo "==================================================================="
    echo "  Goodvibes: Outline-Strong 5-Layer Validation"
    echo "==================================================================="
    echo ""

    # Track overall status
    OVERALL_SUCCESS=0

    # Execute each layer
    validate_layer0 || OVERALL_SUCCESS=$?
    validate_layer1 || OVERALL_SUCCESS=$?
    validate_layer2 || OVERALL_SUCCESS=$?
    validate_layer3 || OVERALL_SUCCESS=$?
    validate_layer4 || OVERALL_SUCCESS=$?
    validate_layer5 || OVERALL_SUCCESS=$?

    # Print summary
    echo ""
    echo "==================================================================="
    echo "  Validation Summary"
    echo "==================================================================="
    echo ""

    for result in "${LAYER_RESULTS[@]}"; do
        echo "  $result"
    done

    echo ""

    if [ $OVERALL_SUCCESS -eq 0 ]; then
        echo -e "${GREEN}✅ ALL LAYERS VERIFIED${NC}"
        echo ""
        echo "Goodvibes is VERIFIED for production deployment."
        echo ""
        return 0
    else
        echo -e "${RED}❌ VALIDATION FAILED${NC}"
        echo ""
        echo "Exit code: $OVERALL_SUCCESS"
        echo "Review failures above and fix before deployment."
        echo ""
        return $OVERALL_SUCCESS
    fi
}

# Run main function
main
exit $?
