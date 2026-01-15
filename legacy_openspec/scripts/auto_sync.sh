#!/bin/bash
# Auto-sync script with intelligent error handling and recovery
# This script prevents and fixes common git sync issues

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
MAX_RETRIES=3
RETRY_DELAY=5
MAX_FILE_SIZE_MB=50

echo -e "${GREEN}🔄 Silent Drift Auto-Sync${NC}"
echo "================================"

# Function to check for large files
check_large_files() {
    echo -e "\n${YELLOW}Checking for large files...${NC}"
    local large_files=$(git diff --cached --name-only | while read file; do
        if [ -f "$file" ]; then
            size=$(wc -c < "$file" 2>/dev/null || echo "0")
            size_mb=$((size / 1024 / 1024))
            if [ $size_mb -gt $MAX_FILE_SIZE_MB ]; then
                echo "$file (${size_mb}MB)"
            fi
        fi
    done)
    
    if [ -n "$large_files" ]; then
        echo -e "${RED}⚠️  Large files detected:${NC}"
        echo "$large_files"
        echo -e "${YELLOW}Consider using Git LFS or adding to .gitignore${NC}"
        return 1
    fi
    echo -e "${GREEN}✓ No large files detected${NC}"
    return 0
}

# Function to ensure .gitignore is comprehensive
ensure_gitignore() {
    local gitignore=".gitignore"
    
    # Add common problematic patterns if missing
    local patterns=(
        "*.log"
        "*.tmp"
        "*.swp"
        ".DS_Store"
        "node_modules/"
        "*.db"
        "*.sqlite"
        "dist/"
        "build/"
        "*.env.local"
        ".vscode/*"
        "!.vscode/settings.json"
        "!.vscode/tasks.json"
        "!.vscode/launch.json"
    )
    
    for pattern in "${patterns[@]}"; do
        if ! grep -qF "$pattern" "$gitignore" 2>/dev/null; then
            echo "$pattern" >> "$gitignore"
        fi
    done
}

# Function to clean up git state
cleanup_git_state() {
    echo -e "\n${YELLOW}Cleaning up git state...${NC}"
    
    # Check for unfinished operations
    if [ -f .git/MERGE_HEAD ]; then
        echo -e "${YELLOW}Aborting unfinished merge...${NC}"
        git merge --abort 2>/dev/null || true
    fi
    
    if [ -f .git/REBASE_HEAD ]; then
        echo -e "${YELLOW}Aborting unfinished rebase...${NC}"
        git rebase --abort 2>/dev/null || true
    fi
    
    # Clean up any lock files
    find .git -name "*.lock" -delete 2>/dev/null || true
    
    echo -e "${GREEN}✓ Git state cleaned${NC}"
}

# Function to sync with retry logic
sync_with_retry() {
    local operation=$1
    local attempt=1
    
    while [ $attempt -le $MAX_RETRIES ]; do
        echo -e "\n${YELLOW}Attempt $attempt/$MAX_RETRIES: $operation${NC}"
        
        if [ "$operation" == "pull" ]; then
            if git pull --rebase origin main 2>&1; then
                echo -e "${GREEN}✓ Pull successful${NC}"
                return 0
            fi
        elif [ "$operation" == "push" ]; then
            if git push origin main 2>&1; then
                echo -e "${GREEN}✓ Push successful${NC}"
                return 0
            fi
        fi
        
        echo -e "${RED}✗ $operation failed on attempt $attempt${NC}"
        
        if [ $attempt -lt $MAX_RETRIES ]; then
            echo -e "${YELLOW}Waiting ${RETRY_DELAY}s before retry...${NC}"
            sleep $RETRY_DELAY
        fi
        
        attempt=$((attempt + 1))
    done
    
    return 1
}

# Main sync logic
main() {
    cd "$(git rev-parse --show-toplevel)" || exit 1
    
    # Step 1: Cleanup
    cleanup_git_state
    
    # Step 2: Ensure gitignore is up to date
    ensure_gitignore
    
    # Step 3: Check for uncommitted changes
    if ! git diff-index --quiet HEAD -- 2>/dev/null; then
        echo -e "\n${YELLOW}Uncommitted changes detected${NC}"
        git status --short
        
        read -p "Commit all changes? (y/n) " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            git add -A
            
            # Check for large files before committing
            if ! check_large_files; then
                echo -e "${RED}Please handle large files before continuing${NC}"
                exit 1
            fi
            
            echo -e "\n${YELLOW}Enter commit message:${NC}"
            read commit_msg
            git commit -m "$commit_msg"
        else
            echo -e "${YELLOW}Skipping commit${NC}"
        fi
    fi
    
    # Step 4: Pull with retry
    echo -e "\n${GREEN}Pulling latest changes...${NC}"
    if ! sync_with_retry "pull"; then
        echo -e "${RED}Failed to pull after $MAX_RETRIES attempts${NC}"
        exit 1
    fi
    
    # Step 5: Push with retry
    if git rev-list @{u}.. --count 2>/dev/null | grep -q '^[1-9]'; then
        echo -e "\n${GREEN}Pushing local commits...${NC}"
        if ! sync_with_retry "push"; then
            echo -e "${RED}Failed to push after $MAX_RETRIES attempts${NC}"
            echo -e "${YELLOW}Your local commits are safe. Try again later or check network.${NC}"
            exit 1
        fi
    else
        echo -e "\n${GREEN}✓ No local commits to push${NC}"
    fi
    
    echo -e "\n${GREEN}✅ Sync complete!${NC}"
    git status
}

# Error handler
trap 'echo -e "\n${RED}Error occurred. Check the output above.${NC}"; exit 1' ERR

main "$@"
