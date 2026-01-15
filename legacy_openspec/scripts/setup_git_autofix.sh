#!/bin/bash
# Git Auto-Recovery Setup Script
# Run this to enable automatic git failure recovery

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
WRAPPER_SCRIPT="$SCRIPT_DIR/git_wrapper.sh"

# Colors
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m'

echo -e "${BLUE}🚀 Setting up Git Auto-Recovery${NC}"
echo "=================================="

# Make wrapper executable
chmod +x "$WRAPPER_SCRIPT"
chmod +x "$SCRIPT_DIR/auto_sync.sh"

# Detect shell
SHELL_NAME=$(basename "$SHELL")
SHELL_RC=""

case "$SHELL_NAME" in
    bash)
        SHELL_RC="$HOME/.bashrc"
        ;;
    zsh)
        SHELL_RC="$HOME/.zshrc"
        ;;
    fish)
        SHELL_RC="$HOME/.config/fish/config.fish"
        echo -e "${YELLOW}Fish shell detected. Manual setup required.${NC}"
        echo "Add this to your config.fish:"
        echo "  alias git='$WRAPPER_SCRIPT'"
        exit 0
        ;;
    *)
        echo -e "${YELLOW}Unknown shell: $SHELL_NAME${NC}"
        echo "Manually add this to your shell config:"
        echo "  alias git='$WRAPPER_SCRIPT'"
        exit 0
        ;;
esac

# Create backup of shell config
if [ -f "$SHELL_RC" ]; then
    cp "$SHELL_RC" "${SHELL_RC}.backup.$(date +%Y%m%d_%H%M%S)"
    echo -e "${GREEN}✓ Backed up $SHELL_RC${NC}"
fi

# Check if alias already exists
if grep -q "alias git=" "$SHELL_RC" 2>/dev/null; then
    echo -e "${YELLOW}⚠️  Git alias already exists in $SHELL_RC${NC}"
    read -p "Replace it? (y/n) " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo -e "${YELLOW}Setup cancelled${NC}"
        exit 0
    fi
    
    # Remove old alias
    sed -i.bak '/alias git=/d' "$SHELL_RC"
fi

# Add the alias
cat >> "$SHELL_RC" << EOF

# Git Auto-Recovery (added by setup_git_autofix.sh)
alias git='$WRAPPER_SCRIPT'

# Shortcut for full sync
alias gsync='$WRAPPER_SCRIPT sync'
EOF

echo -e "${GREEN}✅ Setup complete!${NC}"
echo ""
echo -e "${BLUE}What was added to $SHELL_RC:${NC}"
echo "  • Git command wrapper with auto-recovery"
echo "  • 'gsync' alias for full auto-sync"
echo ""
echo -e "${YELLOW}To activate now, run:${NC}"
echo "  source $SHELL_RC"
echo ""
echo -e "${YELLOW}Or just restart your terminal.${NC}"
echo ""
echo -e "${GREEN}From now on:${NC}"
echo "  • 'git push' - Auto-recovers on failure"
echo "  • 'git pull' - Auto-recovers on failure"
echo "  • 'git commit' - Auto-recovers on failure"
echo "  • 'gsync' - Full sync with all checks"
echo ""
echo -e "${BLUE}Test it:${NC}"
echo "  git push   # Will auto-fix if it fails"
echo "  gsync      # Run full auto-sync"
