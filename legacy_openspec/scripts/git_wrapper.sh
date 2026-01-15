#!/bin/bash
# Smart Git Wrapper - Auto-recovery on failures
# This wraps git commands and automatically fixes issues when they fail

set +e  # Don't exit on error - we want to handle failures

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
AUTO_SYNC_SCRIPT="$SCRIPT_DIR/auto_sync.sh"

# Function to clean git state
quick_fix() {
    echo -e "\n${YELLOW}🔧 Auto-fixing git state...${NC}"
    
    # Clean up broken state
    if [ -f .git/MERGE_HEAD ]; then
        git merge --abort 2>/dev/null
    fi
    if [ -f .git/REBASE_HEAD ]; then
        git rebase --abort 2>/dev/null
    fi
    
    # Remove lock files
    find .git -name "*.lock" -delete 2>/dev/null
    
    # Try to unstage if needed
    git reset --mixed HEAD 2>/dev/null
    
    echo -e "${GREEN}✓ Git state cleaned${NC}"
}

# Function to handle failed push
handle_push_failure() {
    echo -e "\n${YELLOW}Push failed. Attempting auto-recovery...${NC}"
    
    # Try pulling with rebase first
    echo -e "${BLUE}Pulling latest changes...${NC}"
    if git pull --rebase origin $(git branch --show-current) 2>&1; then
        echo -e "${GREEN}✓ Successfully synced with remote${NC}"
        
        # Retry the push
        echo -e "${BLUE}Retrying push...${NC}"
        if git push "$@"; then
            echo -e "${GREEN}✅ Push successful after auto-recovery!${NC}"
            return 0
        fi
    fi
    
    # If that didn't work, try the full auto-sync
    echo -e "${YELLOW}Running full auto-sync...${NC}"
    if [ -x "$AUTO_SYNC_SCRIPT" ]; then
        "$AUTO_SYNC_SCRIPT"
        return $?
    fi
    
    return 1
}

# Function to handle failed pull
handle_pull_failure() {
    echo -e "\n${YELLOW}Pull failed. Attempting auto-recovery...${NC}"
    
    quick_fix
    
    # Try again with rebase
    echo -e "${BLUE}Retrying pull with rebase...${NC}"
    if git pull --rebase "$@"; then
        echo -e "${GREEN}✅ Pull successful after auto-recovery!${NC}"
        return 0
    fi
    
    # If still failing, might be conflicts
    echo -e "${RED}Pull still failing. You may have conflicts to resolve.${NC}"
    git status
    return 1
}

# Function to handle failed commit
handle_commit_failure() {
    local exit_code=$1
    
    # If it's just "nothing to commit", that's not really a failure
    if [ $exit_code -eq 1 ]; then
        return 1
    fi
    
    echo -e "\n${YELLOW}Commit failed. Attempting auto-recovery...${NC}"
    
    quick_fix
    
    # Check if there are actually changes
    if git diff-index --quiet HEAD -- 2>/dev/null; then
        echo -e "${YELLOW}No changes to commit${NC}"
        return 1
    fi
    
    echo -e "${BLUE}Retrying commit...${NC}"
    if git commit "$@"; then
        echo -e "${GREEN}✅ Commit successful after auto-recovery!${NC}"
        return 0
    fi
    
    return 1
}

# Main wrapper logic
main() {
    local cmd="$1"
    shift
    
    # Execute the git command
    case "$cmd" in
        push)
            if ! git push "$@"; then
                local exit_code=$?
                handle_push_failure "$@"
                exit $?
            fi
            ;;
        pull)
            if ! git pull "$@"; then
                local exit_code=$?
                handle_pull_failure "$@"
                exit $?
            fi
            ;;
        commit)
            if ! git commit "$@"; then
                local exit_code=$?
                handle_commit_failure $exit_code "$@"
                exit $?
            fi
            ;;
        sync)
            # Custom command for full sync
            if [ -x "$AUTO_SYNC_SCRIPT" ]; then
                "$AUTO_SYNC_SCRIPT"
            else
                echo -e "${RED}Auto-sync script not found or not executable${NC}"
                exit 1
            fi
            ;;
        *)
            # For all other git commands, just pass through
            git "$cmd" "$@"
            ;;
    esac
}

# Check if we're in a git repository
if ! git rev-parse --git-dir > /dev/null 2>&1; then
    # Not in a git repo, just pass through to git
    git "$@"
    exit $?
fi

main "$@"
