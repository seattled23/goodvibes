# Contributing to SSOT System

Thank you for your interest in contributing! This project aims to solve real problems for developers working with AI agents and documentation systems.

## Philosophy

**Documentation is truth, not an artifact.**

This project treats documentation as the single source of truth. Everything—code, tests, tasks, roadmaps—derives from and flows back to the SSOT database.

## How to Contribute

### 🔍 Finding the Original OpenSpec Authors (High Priority!)

**We need your help!** This project builds on concepts from the original OpenSpec project, but we're working to properly identify and credit all original authors.

**If you know**:
- The original OpenSpec repository URL
- Who created/maintained OpenSpec
- What license OpenSpec used
- Where to find OpenSpec documentation

**Please**:
1. Open an issue titled "OpenSpec Attribution Information"
2. Share any links, names, or details you have
3. We'll update our attribution immediately

### 🐛 Reporting Bugs

1. **Search existing issues** first
2. **Use the bug template** (or create detailed description)
3. **Include**:
   - Go version (`go version`)
   - OS and architecture
   - Steps to reproduce
   - Expected vs actual behavior
   - Error messages/stack traces
   - Minimal reproduction example if possible

### 💡 Suggesting Features

1. **Check discussions** to see if already proposed
2. **Open a discussion** (not an issue) for ideas
3. **Describe**:
   - Problem you're trying to solve
   - How your solution would work
   - Alternative approaches considered
   - Impact on existing functionality

### 🔧 Submitting Pull Requests

#### Before You Code

1. **Discuss first** for significant changes
2. **Check open issues/PRs** to avoid duplication
3. **Understand the architecture** (read `/docs/00-MASTER-PLAN.md`)

#### Development Workflow

```bash
# 1. Fork and clone
git clone https://github.com/YOUR_USERNAME/ssot-system.git
cd ssot-system

# 2. Create feature branch (use descriptive name)
git checkout -b feature/add-postgres-backend

# 3. Install dependencies
go mod download

# 4. Make your changes
# ... code ...

# 5. Run tests
make test

# 6. Run linters
make lint

# 7. Format code
go fmt ./...

# 8. Commit with clear message (see commit guidelines below)
git commit -m "feat: Add PostgreSQL backend adapter"

# 9. Push to your fork
git push origin feature/add-postgres-backend

# 10. Open Pull Request on GitHub
```

#### Commit Message Format

Follow [Conventional Commits](https://www.conventionalcommits.org/):

```
<type>(<scope>): <subject>

<body>

<footer>
```

**Types**:
- `feat`: New feature
- `fix`: Bug fix
- `docs`: Documentation only
- `style`: Formatting, missing semicolons, etc.
- `refactor`: Code restructuring without behavior change
- `perf`: Performance improvement
- `test`: Adding/fixing tests
- `chore`: Maintenance (deps, tooling, etc.)

**Examples**:
```
feat(orchestration): Add cyclic dependency detection to TaskGraph

Implement cycle detection using DFS to prevent infinite loops
when building dependency graphs. Raises error with cycle path.

Closes #42
```

```
fix(ssot): Prevent duplicate artifact registration

Check content hash before inserting to avoid duplicates.
Added test case for idempotency.

Fixes #103
```

#### Code Standards

**Go Style**:
- Follow [Effective Go](https://go.dev/doc/effective_go)
- Use `gofmt` (automatic formatting)
- Run `golangci-lint` (catches common issues)
- Write idiomatic Go (simple, clear, not clever)

**Testing**:
- Write tests for all new code
- Maintain >80% coverage for new packages
- Use table-driven tests where appropriate
- Test both success and error paths

**Documentation**:
- Document all exported functions/types
- Use GoDoc format
- Include examples for complex APIs
- Update `/docs/` guides if architecture changes

**Error Handling**:
- Return errors, don't panic (except for unrecoverable failures)
- Use `fmt.Errorf` with `%w` for error wrapping
- Provide context in error messages

**Patterns**:
```go
// ✅ Good: Clear, testable, idiomatic
func (g *Graph) AddNode(node *Node) error {
    if node == nil {
        return fmt.Errorf("node cannot be nil")
    }
    if _, exists := g.nodes[node.ID]; exists {
        return fmt.Errorf("node %s already exists", node.ID)
    }
    g.nodes[node.ID] = node
    return nil
}

// ❌ Avoid: Panic for recoverable errors
func (g *Graph) AddNode(node *Node) {
    if node == nil {
        panic("node cannot be nil") // Use error return instead
    }
    g.nodes[node.ID] = node
}
```

#### Pull Request Checklist

- [ ] Tests pass locally (`make test`)
- [ ] Linters pass (`make lint`)
- [ ] Code formatted (`go fmt ./...`)
- [ ] Documentation updated (if needed)
- [ ] Commit messages follow convention
- [ ] PR description explains changes
- [ ] Linked to relevant issue
- [ ] Added/updated tests for changes
- [ ] No breaking changes (or documented if unavoidable)

### 📚 Improving Documentation

Documentation is as important as code!

**What to document**:
- **Architecture decisions**: Why we chose X over Y
- **Usage examples**: Show common patterns
- **Troubleshooting**: Solutions to common issues
- **Migration guides**: Upgrading between versions
- **API references**: Explain parameters/returns

**Where to document**:
- **README.md**: Quick start, overview
- **docs/*.md**: Implementation guides
- **Code comments**: GoDoc for exported symbols
- **Examples**: Runnable code in `/examples/`

### 🤝 Community Guidelines

- **Be respectful**: We're all learning
- **Be patient**: Maintainers are volunteers
- **Be constructive**: Criticize ideas, not people
- **Be helpful**: Answer questions, review PRs
- **Be collaborative**: Share knowledge, credit others

### 🔒 Security Issues

**Do NOT open public issues for security vulnerabilities.**

Instead:
1. Email seattled23 directly (address TBD - update when set)
2. Include:
   - Description of vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if you have one)
3. We'll respond within 48 hours
4. We'll coordinate disclosure timeline with you

## Development Setup

### Prerequisites
- Go 1.21+
- SQLite3 (for POC)
- PostgreSQL 14+ (optional, for production testing)
- Make

### Project Structure
```
ssot-system/
├── cmd/                    # CLI applications
│   ├── ssot/              # Main CLI
│   └── ssot/       # Integration with your project
├── pkg/                   # Public libraries
│   ├── orchestration/     # TaskGraph, DecisionEngine (Phase 1)
│   ├── ssot/              # Database layer (Phase 2)
│   └── adapters/          # Validation adapters (Phase 3)
├── internal/              # Private utilities
├── docs/                  # Implementation guides
├── examples/              # Usage examples
├── scripts/               # Build/deploy scripts
└── migrations/            # Database migrations
```

### Build Targets

```bash
# Build everything
make all

# Build CLI only
make build

# Run tests
make test

# Run tests with coverage
make coverage

# Run linters
make lint

# Format code
make fmt

# Run proof-of-concept
make poc

# Clean build artifacts
make clean
```

### Running Tests

```bash
# All tests
go test ./...

# Specific package
go test ./pkg/orchestration

# With coverage
go test -cover ./...

# Verbose output
go test -v ./...

# Run single test
go test -run TestTaskGraph_Sort ./pkg/orchestration
```

### Debugging

```bash
# Build with debug symbols
go build -gcflags="all=-N -l" -o bin/ssot-debug cmd/ssot/main.go

# Run with delve
dlv exec ./bin/ssot-debug -- <args>
```

## Project Phases

We're building incrementally. Current status:

- ✅ **Phase 0**: Documentation and architecture (Complete)
- 🚧 **Phase 1**: Extract OpenSpec core (In Progress)
- ⏳ **Phase 2**: Build SSOT schema
- ⏳ **Phase 3**: Wire validation adapters
- ⏳ **Phase 4**: Agent task generation
- ⏳ **Phase 5**: Proof of concept

**Best time to contribute**:
- **Early**: Help shape architecture (Phase 1-2)
- **Mid**: Implement adapters for your tools (Phase 3)
- **Late**: Add features, improve UX (Phase 4-5)

## Questions?

- **Architecture questions**: See `/docs/00-MASTER-PLAN.md`
- **Implementation questions**: Check phase-specific guides in `/docs/`
- **General questions**: Open a GitHub Discussion
- **Bug reports**: Open a GitHub Issue
- **Security concerns**: Email seattled23 directly

---

## Attribution for Contributors

When you contribute, you'll be credited in:
- **GitHub commit history** (automatically)
- **Release notes** (for significant contributions)
- **AUTHORS file** (coming soon)

You retain copyright on your contributions, but license them under the project's MIT license.

---

## Thank You!

Every contribution—code, docs, bug reports, discussions—makes this project better.

**Special thanks** to:
- Original OpenSpec authors (names TBD - help us find them!)
- Early adopters testing the POC
- Community members improving docs
- Everyone who suggested features

**Built by the community, for the community.**
