#!/bin/bash
# Security Verification Script for AutoCode-Real
# Ensures no Silent Drift IP leaks before publication

set -e

COLOR_RED='\033[0;31m'
COLOR_GREEN='\033[0;32m'
COLOR_YELLOW='\033[1;33m'
COLOR_NC='\033[0m' # No Color

FAIL_COUNT=0
WARN_COUNT=0

echo "================================================="
echo "AutoCode-Real Security Verification"
echo "================================================="
echo ""

# Function to check for patterns
check_pattern() {
    local pattern=$1
    local description=$2
    local severity=$3  # FAIL or WARN

    echo -n "Checking: $description... "

    if rg -i "$pattern" . --type md --type go 2>/dev/null | grep -v "verify-security.sh" | grep -v "SEPARATION-AND-ATTRIBUTION-PLAN.md" > /dev/null; then
        if [ "$severity" = "FAIL" ]; then
            echo -e "${COLOR_RED}FAIL${COLOR_NC}"
            echo "  Found prohibited content:"
            rg -i "$pattern" . --type md --type go -n | grep -v "verify-security.sh" | grep -v "SEPARATION-AND-ATTRIBUTION-PLAN.md" | head -5
            FAIL_COUNT=$((FAIL_COUNT + 1))
        else
            echo -e "${COLOR_YELLOW}WARN${COLOR_NC}"
            echo "  Found potentially sensitive content:"
            rg -i "$pattern" . --type md --type go -n | grep -v "verify-security.sh" | grep -v "SEPARATION-AND-ATTRIBUTION-PLAN.md" | head -5
            WARN_COUNT=$((WARN_COUNT + 1))
        fi
    else
        echo -e "${COLOR_GREEN}PASS${COLOR_NC}"
    fi
}

# Function to check for file patterns
check_files() {
    local pattern=$1
    local description=$2

    echo -n "Checking: $description... "

    if fd "$pattern" 2>/dev/null | grep -v ".git" > /dev/null; then
        echo -e "${COLOR_RED}FAIL${COLOR_NC}"
        echo "  Found prohibited files:"
        fd "$pattern" | grep -v ".git" | head -5
        FAIL_COUNT=$((FAIL_COUNT + 1))
    else
        echo -e "${COLOR_GREEN}PASS${COLOR_NC}"
    fi
}

echo "=== Phase 1: Silent Drift References ==="
check_pattern "silent.?drift|drift.?guard|driftguard" "Silent Drift product names" "FAIL"
check_pattern "IP-RULE-0[1-5]" "IP compliance rules" "FAIL"
check_pattern "hasher\.go|drift.*detector|structure.*hash" "Proprietary algorithms" "FAIL"
check_pattern "auto.?rollback.?agent" "Silent Drift agent specs" "WARN"
echo ""

echo "=== Phase 2: Business/Legal Content ==="
check_pattern "patent.*application|patent.*filing" "Patent content" "FAIL"
check_pattern "\bNDA\b|non.?disclosure.?agreement" "NDA documents" "FAIL"
check_pattern "funding.*strategy|investor.*pitch" "Business plans" "FAIL"
check_pattern "enterprise.*tier|customer.*name" "Business terms" "WARN"
echo ""

echo "=== Phase 3: File Paths and Dependencies ==="
check_pattern "/home/swarm/silent-drift(?!/autocode-real)" "Silent Drift paths" "FAIL"
check_pattern "github\.com/seattled23/silent-drift(?!/autocode-real)" "Silent Drift repo refs" "FAIL"
check_files "openapi.yaml" "API specifications"
check_files "docker-compose.yml" "Docker configs"
check_files "*.db" "Database files"
echo ""

echo "=== Phase 4: Directory Structure ==="
check_files ".outline" "Outline directories"
check_files ".tracking" "Tracking directories"
check_files "docs/business" "Business docs"
check_files "docs/legal" "Legal docs"
check_files "docs/marketing" "Marketing docs"
echo ""

echo "=== Phase 5: Attribution Files ==="
echo -n "Checking: ATTRIBUTION.md exists... "
if [ -f "ATTRIBUTION.md" ]; then
    echo -e "${COLOR_GREEN}PASS${COLOR_NC}"
else
    echo -e "${COLOR_RED}FAIL${COLOR_NC}"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

echo -n "Checking: UPSTREAM-CONTRIBUTIONS.md exists... "
if [ -f "UPSTREAM-CONTRIBUTIONS.md" ]; then
    echo -e "${COLOR_GREEN}PASS${COLOR_NC}"
else
    echo -e "${COLOR_RED}FAIL${COLOR_NC}"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi

echo -n "Checking: LICENSE is MIT... "
if [ -f "LICENSE" ] && grep -q "MIT License" LICENSE; then
    echo -e "${COLOR_GREEN}PASS${COLOR_NC}"
else
    echo -e "${COLOR_RED}FAIL${COLOR_NC}"
    FAIL_COUNT=$((FAIL_COUNT + 1))
fi
echo ""

echo "=== Phase 6: Go Module Dependencies ==="
if [ -f "go.mod" ]; then
    echo -n "Checking: go.mod for private dependencies... "
    if grep "github.com/seattled23/silent-drift[^/]" go.mod > /dev/null 2>&1; then
        echo -e "${COLOR_RED}FAIL${COLOR_NC}"
        echo "  Remove silent-drift dependency from go.mod"
        FAIL_COUNT=$((FAIL_COUNT + 1))
    else
        echo -e "${COLOR_GREEN}PASS${COLOR_NC}"
    fi
else
    echo -e "${COLOR_YELLOW}WARN${COLOR_NC}: go.mod not found"
    WARN_COUNT=$((WARN_COUNT + 1))
fi
echo ""

echo "================================================="
echo "Verification Results"
echo "================================================="
echo "Failures: $FAIL_COUNT"
echo "Warnings: $WARN_COUNT"
echo ""

if [ $FAIL_COUNT -gt 0 ]; then
    echo -e "${COLOR_RED}❌ VERIFICATION FAILED${COLOR_NC}"
    echo "Do NOT publish until all failures are resolved."
    exit 1
elif [ $WARN_COUNT -gt 0 ]; then
    echo -e "${COLOR_YELLOW}⚠️  VERIFICATION PASSED WITH WARNINGS${COLOR_NC}"
    echo "Review warnings before publication."
    exit 0
else
    echo -e "${COLOR_GREEN}✅ VERIFICATION PASSED${COLOR_NC}"
    echo "Safe to proceed with publication."
    exit 0
fi
