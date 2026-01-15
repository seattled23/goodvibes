// Context Package State Machine Specification
// Goodvibes Context Size Management

module context {
    // ============================================================================
    // Type Definitions
    // ============================================================================

    /// Context validation status
    type ContextStatus = Valid | Overflow | Pending

    /// Model type with associated token limits
    type Model = Opus | Sonnet | Haiku | Gemini

    /// Context package structure
    type ContextPackage = {
        taskID: str,
        sizeBytes: int,
        maxTokens: int,
        status: ContextStatus,
        model: Model
    }

    // ============================================================================
    // Constants
    // ============================================================================

    /// Token limits for each model
    pure val MaxTokensHaiku = 200000
    pure val MaxTokensSonnet = 200000
    pure val MaxTokensOpus = 400000
    pure val MaxTokensGemini = 1000000

    /// Get token limit for model
    pure def getTokenLimit(model: Model): int = {
        match model {
            | Opus => MaxTokensOpus
            | Sonnet => MaxTokensSonnet
            | Haiku => MaxTokensHaiku
            | Gemini => MaxTokensGemini
        }
    }

    // ============================================================================
    // Global State
    // ============================================================================

    /// Map of task ID to context package
    var contexts: str -> ContextPackage

    // ============================================================================
    // State Initialization
    // ============================================================================

    action init = {
        contexts' = Map()
    }

    // ============================================================================
    // Actions
    // ============================================================================

    /// Create a new context package
    ///
    /// Preconditions:
    /// - Task ID must not already have a context
    /// - Size and limit must be non-negative
    ///
    /// Postconditions:
    /// - Context is created with appropriate status
    /// - Status is Valid if size <= limit, Overflow otherwise
    action createContext(
        taskID: str,
        size: int,
        model: Model
    ) = all {
        // PRE: No existing context for this task
        not(contexts.has(taskID)),

        // PRE: Size and limit are non-negative
        size >= 0,

        // Calculate limit based on model
        val limit = getTokenLimit(model),

        // Determine status based on size
        val status = if (size <= limit) Valid else Overflow,

        // Create context package
        val ctx = {
            taskID: taskID,
            sizeBytes: size,
            maxTokens: limit,
            status: status,
            model: model
        },
        contexts' = contexts.put(taskID, ctx),

        // POST: Context was created
        contexts'.has(taskID),

        // POST: Status is correct
        if (size <= limit) {
            contexts'.get(taskID).status == Valid
        } else {
            contexts'.get(taskID).status == Overflow
        }
    }

    /// Update context size (e.g., after adding dependencies)
    ///
    /// Preconditions:
    /// - Context must exist
    /// - New size must be non-negative
    ///
    /// Postconditions:
    /// - Size is updated
    /// - Status is recomputed based on new size
    action updateContextSize(taskID: str, newSize: int) = all {
        // PRE: Context exists
        contexts.has(taskID),

        // PRE: New size is valid
        newSize >= 0,

        // Get existing context
        val ctx = contexts.get(taskID),

        // Recompute status
        val newStatus = if (newSize <= ctx.maxTokens) Valid else Overflow,

        // Update context
        val updatedCtx = { ...ctx, sizeBytes: newSize, status: newStatus },
        contexts' = contexts.put(taskID, updatedCtx),

        // POST: Size was updated
        contexts'.get(taskID).sizeBytes == newSize,

        // POST: Status is correct
        if (newSize <= ctx.maxTokens) {
            contexts'.get(taskID).status == Valid
        } else {
            contexts'.get(taskID).status == Overflow
        }
    }

    /// Merge two contexts (for combining dependencies)
    ///
    /// Preconditions:
    /// - Both contexts must exist
    /// - Contexts must be for the same model
    /// - Result task ID must not already exist
    ///
    /// Postconditions:
    /// - New context created with combined size
    /// - Status reflects whether combined size fits within limits
    action mergeContexts(
        taskID1: str,
        taskID2: str,
        resultTaskID: str
    ) = all {
        // PRE: Both contexts exist
        contexts.has(taskID1),
        contexts.has(taskID2),

        // PRE: Result doesn't exist yet
        not(contexts.has(resultTaskID)),

        // Get contexts
        val ctx1 = contexts.get(taskID1),
        val ctx2 = contexts.get(taskID2),

        // PRE: Same model (can only merge contexts for same model)
        ctx1.model == ctx2.model,

        // Calculate combined size
        val combinedSize = ctx1.sizeBytes + ctx2.sizeBytes,

        // Determine status
        val status = if (combinedSize <= ctx1.maxTokens) Valid else Overflow,

        // Create merged context
        val mergedCtx = {
            taskID: resultTaskID,
            sizeBytes: combinedSize,
            maxTokens: ctx1.maxTokens,
            status: status,
            model: ctx1.model
        },
        contexts' = contexts.put(resultTaskID, mergedCtx),

        // POST: Merged context created
        contexts'.has(resultTaskID),

        // POST: Size is sum of inputs
        contexts'.get(resultTaskID).sizeBytes == ctx1.sizeBytes + ctx2.sizeBytes,

        // POST: Status is correct
        if (combinedSize <= ctx1.maxTokens) {
            contexts'.get(resultTaskID).status == Valid
        } else {
            contexts'.get(resultTaskID).status == Overflow
        }
    }

    /// Validate context package (marks as Pending if not yet validated)
    action validateContext(taskID: str) = all {
        // PRE: Context exists
        contexts.has(taskID),

        val ctx = contexts.get(taskID),

        // Revalidate status
        val validatedStatus = if (ctx.sizeBytes <= ctx.maxTokens) Valid else Overflow,

        val updatedCtx = { ...ctx, status: validatedStatus },
        contexts' = contexts.put(taskID, updatedCtx),

        // POST: Status is definitive (not Pending)
        contexts'.get(taskID).status != Pending
    }

    // ============================================================================
    // Invariants
    // ============================================================================

    /// INVARIANT: Valid contexts never exceed their token limits
    val inv_size_bounds = contexts.values().forall(ctx =>
        ctx.status == Valid implies ctx.sizeBytes <= ctx.maxTokens
    )

    /// INVARIANT: Overflow contexts always exceed their limits
    val inv_overflow = contexts.values().forall(ctx =>
        ctx.status == Overflow implies ctx.sizeBytes > ctx.maxTokens
    )

    /// INVARIANT: All sizes and limits are non-negative
    val inv_non_negative = contexts.values().forall(ctx =>
        ctx.sizeBytes >= 0 and ctx.maxTokens >= 0
    )

    /// INVARIANT: Token limits match model specifications
    val inv_token_limits = contexts.values().forall(ctx =>
        ctx.maxTokens == getTokenLimit(ctx.model)
    )

    /// INVARIANT: Status is always consistent with size vs limit
    val inv_status_consistent = contexts.values().forall(ctx =>
        (ctx.sizeBytes <= ctx.maxTokens) == (ctx.status == Valid or ctx.status == Pending)
    )

    // ============================================================================
    // Safety Properties
    // ============================================================================

    /// SAFETY: No context can transition from Valid to Overflow without size increase
    val safe_no_spurious_overflow = {
        contexts.values().forall(ctx =>
            ctx.status == Valid implies
            always(
                contexts.has(ctx.taskID) and
                contexts.get(ctx.taskID).sizeBytes == ctx.sizeBytes
                implies
                contexts.get(ctx.taskID).status == Valid
            )
        )
    }

    /// SAFETY: Overflow contexts remain overflow unless size decreases
    val safe_overflow_stable = {
        contexts.values().forall(ctx =>
            ctx.status == Overflow implies
            always(
                contexts.has(ctx.taskID) and
                contexts.get(ctx.taskID).sizeBytes >= ctx.sizeBytes
                implies
                contexts.get(ctx.taskID).status == Overflow
            )
        )
    }

    // ============================================================================
    // Liveness Properties
    // ============================================================================

    /// LIVENESS: Every pending context is eventually validated
    temporal eventually_validated = {
        contexts.values().forall(ctx =>
            ctx.status == Pending implies
            eventually(
                contexts.has(ctx.taskID) and
                contexts.get(ctx.taskID).status != Pending
            )
        )
    }
}
