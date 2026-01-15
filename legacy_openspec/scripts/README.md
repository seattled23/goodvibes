# Git Auto-Sync Solution

This directory contains scripts to automatically fix and prevent git sync issues.

## 🚀 Quick Start

### Option 1: Automatic Recovery (RECOMMENDED) 🔥
Set up git to automatically fix failures:
```bash
./scripts/setup_git_autofix.sh
```

After setup, **all git commands will automatically recover from failures**:
- `git push` - Auto-recovers if it fails
- `git pull` - Auto-recovers if it fails  
- `git commit` - Auto-recovers if it fails
- `gsync` - Full sync with all checks

**This is set-it-and-forget-it!** Just use git normally and failures will be fixed automatically.

### Option 2: Manual Auto-Sync Script
```bash
./scripts/auto_sync.sh
```

This script will:
- ✅ Clean up any broken git state
- ✅ Check for large files (>50MB)
- ✅ Automatically commit changes (with prompt)
- ✅ Pull with automatic retry on failure
- ✅ Push with automatic retry on failure
- ✅ Handle network timeouts gracefully

### Option 3: Use VS Code Task
1. Press `Ctrl+Shift+P` (or `Cmd+Shift+P` on Mac)
2. Type "Run Task"
3. Select "Auto-Sync Git"

## 🔧 What Was Fixed

### The Problem
Git sync was failing repeatedly due to:
1. **Large files** causing timeout during push
2. **Broken git state** from interrupted operations
3. **Network timeouts** with no retry logic
4. **No automation** requiring manual intervention

### The Solution

#### 1. **Pre-Push Hook** (`.git/hooks/pre-push`)
- Automatically checks for files >50MB before push
- Prevents large files from being committed
- Runs automatically on every `git push`

#### 2. **Auto-Sync Script** (`scripts/auto_sync.sh`)
- Cleans up broken git state (aborted merges/rebases)
- Removes stale lock files
- Implements retry logic (3 attempts with 5s delay)
- Checks for large files before committing
- Provides clear, colored output
- Interactive prompts for commits

#### 3. **Enhanced .gitignore**
- Added common problematic file patterns
- Prevents accidental commits of:
  - Build artifacts (dist/, build/)
  - Database files (*.db, *.sqlite)
  - Temporary files (*.tmp, *.swp)
  - OS-specific files (.DS_Store)
  - Large binaries

#### 4. **VS Code Integration**
- Added tasks for one-click sync
- Available in Command Palette

#### 5. **Git Wrapper with Auto-Recovery** 🔥
- Intercepts git commands (push, pull, commit)
- Automatically runs recovery on failure
- No manual intervention needed
- Seamless - just use git normally!
- **Setup once, never worry again**

## 📋 Common Issues & Solutions

### Issue: "Repository not found" or authentication errors
**Solution:** Check your GitHub credentials:
```bash
git config --global user.name "Your Name"
git config --global user.email "your.email@example.com"
```

### Issue: "Failed to push"
**Solution:** The auto-sync script handles this with retry logic. If it still fails:
```bash
# Check network connection
ping github.com

# Force sync (use with caution)
git push --force-with-lease origin main
```

### Issue: Large files detected
**Solution:** 
1. Add the file to `.gitignore`
2. Remove from git cache: `git rm --cached <file>`
3. Consider using Git LFS for necessary large files

### Issue: Merge conflicts
**Solution:**
```bash
# Option 1: Keep your changes
git checkout --ours <file>

# Option 2: Keep remote changes  
git checkout --theirs <file>

# Then complete the merge
git add <file>
git commit
```

## 🎯 Best Practices

1. **Set up auto-recovery** - Run `./scripts/setup_git_autofix.sh` once and forget about it
2. **Commit frequently** - Small, focused commits are easier to sync
3. **Use `gsync`** - Quick shortcut for full sync with all checks
4. **Avoid large files** - Use Git LFS for files >50MB
5. **Write good commit messages** - Helps track changes

## 🔄 How to Use Daily

### With Auto-Recovery (Recommended)
Just use git normally! Everything auto-fixes:
```bash
git add .
git commit -m "Your message"
git push  # Auto-recovers if it fails!
```

Or use the quick sync:
```bash
gsync  # Full auto-sync in one command
```

### Without Auto-Recovery (Manual)
```bash
./scripts/auto_sync.sh  # Get latest changes and push
```

## 💻 VS Code Deep Integration

The auto-recovery system is deeply integrated into VS Code to provide a seamless experience.

### Configuration
The wrapper is automatically configured as the default git executable in `.vscode/settings.json`:
```json
{
    "git.path": "/home/swarm/silent-drift/scripts/git_wrapper.sh"
}
```
This ensures **all** VS Code git operations (SCM view, diffs, syncs) benefit from auto-recovery.

### Available Tasks
Press `Ctrl+Shift+P` -> "Run Task" to access:

- **Auto-Fix Git Issues**: Interactive tool for complex state recovery
- **Run Full Sync**: One-click comprehensive sync with auto-recovery
- **Validate Commit**: Manually run pre-commit validation checks
- **Quick Git Sync**: Fast rebase and push sequence

### Automatic Failure Detection
VS Code will automatically attempt recovery when operations fail. You'll see:
- "Git operation succeeded" notification if recovery worked
- Detailed error logs in the "Git" output channel if it failed completely

## 🛠️ Advanced Configuration

### Change retry settings
Edit `scripts/auto_sync.sh`:
```bash
MAX_RETRIES=3      # Number of retry attempts
RETRY_DELAY=5      # Seconds between retries
MAX_FILE_SIZE_MB=50  # Max file size in MB
```

### Add custom pre-push checks
Edit `.git/hooks/pre-push` to add your own validation

## ❓ Still Having Issues?

If sync continues to fail:

1. Check git status:
   ```bash
   git status
   git log --oneline -5
   ```

2. Check for large files:
   ```bash
   find . -type f -size +50M
   ```

3. Clean and retry:
   ```bash
   git clean -fdx  # ⚠️  Removes untracked files!
   git reset --hard origin/main  # ⚠️  Discards local changes!
   ./scripts/auto_sync.sh
   ```

4. If all else fails, check network:
   ```bash
   git config --global http.postBuffer 524288000  # Increase buffer
   git config --global http.lowSpeedLimit 0
   git config --global http.lowSpeedTime 999999
   ```

## 📚 Additional Resources

- [Git Documentation](https://git-scm.com/doc)
- [GitHub Guides](https://guides.github.com/)
- [Git Large File Storage (LFS)](https://git-lfs.github.com/)
