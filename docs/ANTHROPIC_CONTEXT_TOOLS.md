# Anthropic Context Management Tools Reference

**Created:** 2026-01-12
**Purpose:** Comprehensive reference for Anthropic's context management capabilities

---

## Overview

Anthropic provides multiple tools and techniques for managing context in long-running agent sessions. This document consolidates all available options and their integration strategies.

---

## 1. Claude Agent SDK (Primary Harness)

**Official Documentation:** [Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)

### Core Features

#### 1.1 Compact Feature
- **Purpose:** Automatic summarization when context limit approaches
- **Trigger:** Configurable threshold (recommended: 80% of context capacity)
- **Behavior:** Summarizes completed work, removes redundant details, preserves critical context

**Use Case:** Long-running development sessions that would otherwise exceed context limits

#### 1.2 Context Editing
- **Purpose:** Automatic removal of stale tool calls and results
- **Behavior:** Clears outdated tool invocations that are no longer relevant
- **Benefit:** Prevents context pollution from old tool results

**Use Case:** Multi-step workflows where early tool calls become irrelevant

#### 1.3 Memory Tool
- **Purpose:** File-based persistent storage across sessions
- **Storage:** Dedicated memory directory (`.autocode/memory/`)
- **Operations:** Create, read, update, delete files
- **Persistence:** Survives session restarts, enables knowledge accumulation

**Use Case:** Session resume after interruption, cross-session knowledge base

### Integration Strategy

```go
// Example: Compact feature integration
type ContextManager struct {
    ssot             *SSOT
    compactThreshold int    // 80% capacity trigger
    memoryDir        string  // ".autocode/memory"
}

func (cm *ContextManager) ManageContext(sessionID string, currentTokens, maxTokens int) error {
    // Check if compaction needed
    if currentTokens > (maxTokens * cm.compactThreshold / 100) {
        return cm.CompactContext(sessionID)
    }
    return nil
}

func (cm *ContextManager) CompactContext(sessionID string) error {
    // 1. Summarize completed tasks
    completed := cm.ssot.GetCompletedTasks(sessionID)
    summary := cm.summarizeTasks(completed)

    // 2. Clear stale tool results
    cm.ssot.ClearStaleToolResults(sessionID)

    // 3. Store detailed history in memory files
    memoryPath := filepath.Join(cm.memoryDir, sessionID, "completed_tasks.json")
    cm.writeMemoryFile(memoryPath, completed)

    // 4. Update context with compact summary
    return cm.ssot.UpdateContextSummary(sessionID, summary)
}
```

---

## 2. Prompt Caching

**Official Documentation:**
- [Prompt Caching Announcement](https://www.anthropic.com/news/prompt-caching)
- [Prompt Caching Technical Docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)

### Benefits

- **90% cost reduction** for cached tokens (10% of base input token price)
- **85% latency reduction** for long prompts
- **Incremental cache growth** as conversation progresses

### Cache Duration

- **Standard:** 5-minute TTL (Time To Live)
- **Premium:** 1-hour TTL (additional cost)

### Cache Behavior

- **Cache Hit Requirement:** 100% identical prompt segments up to cache control marker
- **Cache Refresh:** TTL resets on each successful cache hit
- **Cache Growth:** Turn 1 (5K tokens) → Turn 5 (15K tokens) → Turn 10 (20K tokens at 10% cost)

### Best Practices

#### 2.1 Cache Breakpoint Placement

**Optimal Structure:**
```
1. System Prompt [CACHE] ← Most stable, always cached
2. Feature Specification [CACHE] ← Stable per feature
3. Architecture Plan ← Stable per feature
4. Conversation History ← Incremental growth
5. Latest User Message ← Never cached (changes every turn)
```

**Implementation:**
```go
type Message struct {
    Role         string
    Content      string
    CacheControl string // "ephemeral" = cache this block
}

func BuildCachedPrompt(feature Feature, conversation []Message) []Message {
    return []Message{
        // Most stable: system prompt
        {Role: "system", Content: systemPrompt, CacheControl: "ephemeral"},

        // Stable per feature: specification
        {Role: "user", Content: feature.PRD, CacheControl: "ephemeral"},

        // Stable per feature: architecture
        {Role: "assistant", Content: feature.ArchitecturePlan},

        // Dynamic: conversation turns (no cache control)
        conversation...,

        // Current: latest message (no cache control)
        {Role: "user", Content: latestMessage},
    }
}
```

#### 2.2 Multi-Turn Optimization

**Strategy:** Place cache breakpoints at natural boundaries

- **System prompt:** Always cached (static across all features)
- **Feature specification:** Cached once per feature (static after initial turn)
- **Architecture plan:** Cached after planning phase completes
- **Completed task summaries:** Cached incrementally as tasks finish

**Cost Savings Example:**
- Turn 1: 5K tokens cached (50 tokens cost for writing to cache)
- Turns 2-10: 5K tokens cached (50 tokens cost for reading from cache per turn)
- Total savings: 450 tokens saved vs. 5K tokens per turn × 10 turns = 50K tokens
- **Savings: 90% reduction** (4,550 tokens cost vs. 50,000 tokens)

#### 2.3 Cache Management for Long Conversations

**Problem:** Cache becomes stale as conversation evolves

**Solution:** Strategic cache invalidation
```go
type CacheManager struct {
    cacheVersion map[string]int // Track cache versions per entity
}

func (cm *CacheManager) InvalidateCache(entityID string) {
    // Force cache miss by incrementing version
    cm.cacheVersion[entityID]++
}

func (cm *CacheManager) BuildPromptWithVersion(entityID string, content string) string {
    version := cm.cacheVersion[entityID]
    return fmt.Sprintf("%s\n<!-- cache-version: %d -->", content, version)
}
```

---

## 3. Context Windows

**Official Documentation:** [Context Windows](https://platform.claude.com/docs/en/build-with-claude/context-windows)

### Context Window Sizes (2026)

| Model | Context Window | Use Case |
|-------|----------------|----------|
| Claude Opus 4.5 | 200K (API) / 1M (experimental) | Planning, architecture review |
| Claude Sonnet 4.5 | 200K (API) / 400K (experimental) | Orchestration, atomic tasks |
| Claude Haiku 4.0 | 200K | Code generation, single-file tasks |
| Gemini 1.5 Pro | 1M+ | Full codebase debugging |

### Extended Context Features (2026)

- **Infinite-length conversations:** Automatic summarization when approaching limit
- **Context overflow prevention:** Length limit errors significantly reduced
- **Automatic summarization:** Earlier messages summarized when chat approaches limit

### Integration Strategy

**Agent-Specific Context Allocation:**
```go
type AgentTierConfig struct {
    Tier         AgentTier
    Model        Model
    ContextLimit int
    UsagePattern string
}

var AgentConfigs = []AgentTierConfig{
    {
        Tier:         Planning,
        Model:        Opus,
        ContextLimit: 400_000,
        UsagePattern: "Full PRD + architecture + design docs",
    },
    {
        Tier:         Orchestration,
        Model:        Sonnet,
        ContextLimit: 200_000,
        UsagePattern: "Feature spec + task graph + dependencies",
    },
    {
        Tier:         Execution,
        Model:        Haiku,
        ContextLimit: 20_000, // Intentionally small for atomic tasks
        UsagePattern: "Single file + interface contracts + examples",
    },
    {
        Tier:         Debugging,
        Model:        Gemini,
        ContextLimit: 1_000_000,
        UsagePattern: "Full codebase + logs + stack traces",
    },
}
```

---

## 4. Advanced Tool Use

**Official Documentation:** [Advanced Tool Use](https://www.anthropic.com/engineering/advanced-tool-use)

### Key Features

#### 4.1 Tool Search Tool
- **Purpose:** Access thousands of tools without consuming context window
- **Mechanism:** Dynamic tool discovery based on query
- **Benefit:** Only selected tool descriptions enter context

**Example:**
```go
type ValidationToolRegistry struct {
    tools map[string]ValidationTool // 10,000+ tools
}

// Claude queries: "find validation tools for JSON schemas"
// Registry returns: 3 matching tools
// Context consumption: ~500 tokens (instead of 50K+ for all tools)
func (vtr *ValidationToolRegistry) SearchTools(query string) []ValidationTool {
    matches := vtr.fuzzySearch(query)
    return matches[:min(5, len(matches))] // Return top 5 matches
}
```

#### 4.2 Programmatic Tool Calling
- **Purpose:** Read/modify large files without loading entire content into context
- **Example:** Claude for Excel handles spreadsheets with thousands of rows
- **Mechanism:** Streaming APIs, chunked processing

**Implementation:**
```go
type FileOperationTool struct {
    chunkSize int // e.g., 1000 lines
}

// Process large file without loading entire content
func (fot *FileOperationTool) ProcessLargeFile(path string, operation func(chunk []byte) error) error {
    file, _ := os.Open(path)
    defer file.Close()

    scanner := bufio.NewScanner(file)
    var chunk []byte
    lineCount := 0

    for scanner.Scan() {
        chunk = append(chunk, scanner.Bytes()...)
        lineCount++

        if lineCount >= fot.chunkSize {
            if err := operation(chunk); err != nil {
                return err
            }
            chunk = nil
            lineCount = 0
        }
    }

    // Process remaining chunk
    if len(chunk) > 0 {
        return operation(chunk)
    }

    return nil
}
```

---

## 5. Context Management Best Practices (Anthropic)

**Official Documentation:** [Managing Context](https://www.anthropic.com/news/context-management)

### Principle 1: Place Stable Content First
- System prompts at the beginning (always cached)
- Feature specifications next (cached once per feature)
- Dynamic content last (never cached)

### Principle 2: Strategic Cache Breakpoints
- Set cache control at natural boundaries
- End of system instructions
- End of feature specifications
- After architecture plans
- Before conversation turns

### Principle 3: Context Overflow Prevention
- Atomic task decomposition (primary strategy)
- Automatic summarization (compact feature)
- Memory tool for persistent storage
- Context editing for stale tool removal

### Principle 4: Token Estimation
```go
// Rough estimation: 1 token ≈ 4 characters for English text
func estimateTokens(text string) int {
    return len(text) / 4
}

// More accurate: Use tokenizer library
func estimateTokensAccurate(text string) int {
    // Use Anthropic's tokenizer or tiktoken
    return tokenizer.Encode(text).Length()
}
```

### Principle 5: Context Budget Allocation
```go
type ContextBudget struct {
    Total            int // e.g., 200K tokens
    SystemPrompt     int // 2K tokens
    FeatureSpec      int // 5K tokens
    Architecture     int // 3K tokens
    ConversationHist int // 10K tokens
    Reserved         int // 180K tokens (for future messages)
}

func (cb *ContextBudget) RemainingCapacity() int {
    used := cb.SystemPrompt + cb.FeatureSpec + cb.Architecture + cb.ConversationHist
    return cb.Total - used
}

func (cb *ContextBudget) ShouldCompact() bool {
    remaining := cb.RemainingCapacity()
    return remaining < (cb.Total / 5) // Compact at 20% remaining
}
```

---

## 6. Implementation Roadmap

### Phase 1: Foundation (MVP)
- [x] Atomic task decomposition (context overflow prevention)
- [x] Basic prompt caching (system prompts + feature specs)
- [x] Memory tool integration (persistent storage)

### Phase 2: Optimization
- [ ] Compact feature (automatic summarization)
- [ ] Context editing (stale tool removal)
- [ ] Advanced caching strategies (multi-level cache breakpoints)
- [ ] Tool Search Tool integration

### Phase 3: Enterprise
- [ ] 1-hour cache TTL (premium feature)
- [ ] Multi-session context sharing
- [ ] Distributed memory tool (team collaboration)
- [ ] Context analytics (usage patterns, optimization recommendations)

---

## 7. Success Metrics

### Context Management KPIs

| Metric | Target | Measurement |
|--------|--------|-------------|
| Context overflow rate | <0.1% | Failed tasks due to context overflow |
| Cache hit rate | >90% | System prompts cached across sessions |
| Token cost reduction | >80% | Cost savings from caching |
| Latency reduction | >70% | Response time improvement from caching |
| Session resume success | >99% | Successful restoration of interrupted sessions |
| Memory tool usage | >80% | Features using persistent memory storage |
| Compaction effectiveness | >95% | Context reduction after compaction |

---

## 8. Troubleshooting

### Problem 1: Cache Misses
**Symptom:** Cache hit rate <50%
**Diagnosis:** Prompt structure changing between turns
**Solution:** Ensure cache breakpoints are at stable boundaries

### Problem 2: Context Overflow Despite Atomic Tasks
**Symptom:** Tasks still exceeding context limits
**Diagnosis:** Context package too large (dependencies, examples)
**Solution:** Further decompose task or reduce context package size

### Problem 3: Memory Tool Not Persisting
**Symptom:** Session resume fails to restore context
**Diagnosis:** Memory files not being written or corrupted
**Solution:** Verify memory directory permissions, add write verification

### Problem 4: Compact Feature Not Triggering
**Symptom:** Context growing unbounded
**Diagnosis:** Threshold too high or token counting incorrect
**Solution:** Lower threshold to 70%, use accurate token estimation

---

## 9. References

### Official Anthropic Documentation
- [Prompt Caching with Claude](https://www.anthropic.com/news/prompt-caching)
- [Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)
- [Context Windows](https://platform.claude.com/docs/en/build-with-claude/context-windows)
- [Advanced Tool Use](https://www.anthropic.com/engineering/advanced-tool-use)
- [Managing Context on Claude Developer Platform](https://www.anthropic.com/news/context-management)
- [Prompt Caching Technical Docs](https://platform.claude.com/docs/en/build-with-claude/prompt-caching)

### Research Papers & Blog Posts
- [Don't Break the Cache: An Evaluation of Prompt Caching for Long-Horizon Agentic Tasks](https://arxiv.org/html/2601.06007)
- [Prompt Caching: 10x Cheaper LLM Tokens](https://ngrok.com/blog/prompt-caching/)
- [Unlocking Efficiency: A Practical Guide to Claude Prompt Caching](https://medium.com/@mcraddock/unlocking-efficiency-a-practical-guide-to-claude-prompt-caching-3185805c0eef)

### Third-Party Integrations
- [Spring AI Anthropic Prompt Caching](https://spring.io/blog/2025/10/27/spring-ai-anthropic-prompt-caching-blog/)
- [Vellum: How to Use Prompt Caching](https://www.vellum.ai/llm-parameters/prompt-caching)
- [Firecrawl: Using Prompt Caching with Anthropic Models](https://www.firecrawl.dev/blog/using-prompt-caching-with-anthropic)

### Code Examples
- [Anthropic Cookbook: Prompt Caching](https://github.com/anthropics/anthropic-cookbook/blob/main/misc/prompt_caching.ipynb)

---

**Last Updated:** 2026-01-12
**Next Review:** After Phase 1 implementation completion
