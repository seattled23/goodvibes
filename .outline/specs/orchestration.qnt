// Orchestration State Machine Specification
// Goodvibes Task Execution Model

module orchestration {
    // ============================================================================
    // Type Definitions
    // ============================================================================

    /// Task execution status
    type Status = Pending | InProgress | Completed | Failed

    /// Agent tier assignment
    type AgentTier = Planning | Orchestration | Execution | Debugging

    /// Model assignment
    type Model = Opus | Sonnet | Haiku | Gemini

    /// Task structure
    type Task = {
        id: str,
        featureID: str,
        status: Status,
        dependencies: Set[str],
        agentTier: AgentTier,
        model: Model,
        assignedAgent: Option[str],
        contextValid: bool
    }

    // ============================================================================
    // Global State
    // ============================================================================

    /// Map of task ID to Task
    var tasks: str -> Task

    /// Dependency graph as set of edges (from, to)
    var dependencyGraph: Set[(str, str)]

    /// Agent registry (agent ID to availability)
    var agents: str -> bool

    // ============================================================================
    // Helper Functions
    // ============================================================================

    /// Check if graph contains a cycle using DFS
    pure def hasCycle(graph: Set[(str, str)]): bool = {
        val allNodes = graph.fold(Set(), (acc, edge) => acc.union(Set(edge._1, edge._2)))
        allNodes.exists(node => canReach(graph, node, node))
    }

    /// Check if target is reachable from source
    pure def canReach(graph: Set[(str, str)], source: str, target: str): bool = {
        // Simplified: In real implementation, would use proper DFS
        graph.exists(edge => edge._1 == source and (edge._2 == target or canReach(graph, edge._2, target)))
    }

    /// Get all dependencies of a task (direct only)
    pure def getDependencies(taskID: str): Set[str] = {
        if (tasks.has(taskID)) tasks.get(taskID).dependencies else Set()
    }

    /// Check if all dependencies are completed
    pure def allDependenciesCompleted(taskID: str): bool = {
        getDependencies(taskID).forall(depID =>
            tasks.has(depID) and tasks.get(depID).status == Completed
        )
    }

    /// Check if an agent is available for the given tier
    pure def hasAvailableAgent(tier: AgentTier): bool = {
        agents.keys().exists(agentID => agents.get(agentID) == true)
    }

    // ============================================================================
    // State Initialization
    // ============================================================================

    action init = all {
        tasks' = Map(),
        dependencyGraph' = Set(),
        agents' = Map()
            .put("agent-opus-1", true)
            .put("agent-sonnet-1", true)
            .put("agent-haiku-1", true)
            .put("agent-gemini-1", true)
    }

    // ============================================================================
    // Actions
    // ============================================================================

    /// Create a new task
    ///
    /// Preconditions:
    /// - Task ID must not already exist
    /// - All declared dependencies must exist
    ///
    /// Postconditions:
    /// - Task is created with Pending status
    /// - Dependency edges are added to graph
    /// - Graph remains acyclic
    action createTask(
        id: str,
        featureID: str,
        deps: Set[str],
        tier: AgentTier,
        model: Model,
        contextValid: bool
    ) = all {
        // PRE: Task doesn't exist
        not(tasks.has(id)),

        // PRE: All dependencies exist
        deps.forall(depID => tasks.has(depID)),

        // PRE: Context is valid
        contextValid == true,

        // Create task
        val newTask = {
            id: id,
            featureID: featureID,
            status: Pending,
            dependencies: deps,
            agentTier: tier,
            model: model,
            assignedAgent: None,
            contextValid: contextValid
        }
        tasks' = tasks.put(id, newTask),

        // Add dependency edges
        val newEdges = deps.map(depID => (depID, id))
        dependencyGraph' = dependencyGraph.union(newEdges),

        // POST: Task was created
        tasks'.has(id),

        // POST: Graph is still acyclic
        not(hasCycle(dependencyGraph')),

        // Agents unchanged
        agents' = agents
    }

    /// Assign an agent to a task
    ///
    /// Preconditions:
    /// - Task exists and is Pending
    /// - Agent is available
    /// - All dependencies are completed
    ///
    /// Postconditions:
    /// - Task status changes to InProgress
    /// - Agent is assigned and marked unavailable
    action assignAgent(taskID: str, agentID: str) = all {
        // PRE: Task exists
        tasks.has(taskID),

        // PRE: Task is pending
        tasks.get(taskID).status == Pending,

        // PRE: Agent exists and is available
        agents.has(agentID),
        agents.get(agentID) == true,

        // PRE: All dependencies completed
        allDependenciesCompleted(taskID),

        // Update task
        val task = tasks.get(taskID)
        val updatedTask = { ...task, status: InProgress, assignedAgent: Some(agentID) }
        tasks' = tasks.put(taskID, updatedTask),

        // Mark agent as busy
        agents' = agents.put(agentID, false),

        // POST: Task is in progress
        tasks'.get(taskID).status == InProgress,

        // POST: Agent is assigned
        tasks'.get(taskID).assignedAgent == Some(agentID),

        // Graph unchanged
        dependencyGraph' = dependencyGraph
    }

    /// Complete a task successfully
    ///
    /// Preconditions:
    /// - Task exists and is InProgress
    /// - Task has assigned agent
    ///
    /// Postconditions:
    /// - Task status changes to Completed
    /// - Agent becomes available again
    action completeTask(taskID: str) = all {
        // PRE: Task exists
        tasks.has(taskID),

        // PRE: Task is in progress
        tasks.get(taskID).status == InProgress,

        // PRE: Task has assigned agent
        val task = tasks.get(taskID)
        task.assignedAgent.isSome(),

        // Update task
        val updatedTask = { ...task, status: Completed }
        tasks' = tasks.put(taskID, updatedTask),

        // Free agent
        val agentID = task.assignedAgent.value()
        agents' = agents.put(agentID, true),

        // POST: Task is completed
        tasks'.get(taskID).status == Completed,

        // POST: Agent is available
        agents'.get(agentID) == true,

        // Graph unchanged
        dependencyGraph' = dependencyGraph
    }

    /// Fail a task (for error handling)
    ///
    /// Preconditions:
    /// - Task exists and is InProgress
    ///
    /// Postconditions:
    /// - Task status changes to Failed
    /// - Agent becomes available for other work
    action failTask(taskID: str) = all {
        // PRE: Task exists and is in progress
        tasks.has(taskID),
        tasks.get(taskID).status == InProgress,

        val task = tasks.get(taskID)
        val updatedTask = { ...task, status: Failed }
        tasks' = tasks.put(taskID, updatedTask),

        // Free agent if assigned
        agents' = if (task.assignedAgent.isSome())
            agents.put(task.assignedAgent.value(), true)
        else
            agents,

        // POST: Task is failed
        tasks'.get(taskID).status == Failed,

        // Graph unchanged
        dependencyGraph' = dependencyGraph
    }

    // ============================================================================
    // Invariants
    // ============================================================================

    /// INVARIANT: Dependency graph is always acyclic
    val inv_acyclic = not(hasCycle(dependencyGraph))

    /// INVARIANT: InProgress tasks must have assigned agents
    val inv_agent_assigned = tasks.values().forall(task =>
        task.status == InProgress implies task.assignedAgent.isSome()
    )

    /// INVARIANT: Completed tasks have all dependencies completed
    val inv_deps_completed = tasks.values().forall(task =>
        task.status == Completed implies
        task.dependencies.forall(depID =>
            tasks.has(depID) and tasks.get(depID).status == Completed
        )
    )

    /// INVARIANT: InProgress tasks have completed dependencies
    val inv_deps_before_start = tasks.values().forall(task =>
        task.status == InProgress implies allDependenciesCompleted(task.id)
    )

    /// INVARIANT: Only valid contexts can be executed
    val inv_context_valid = tasks.values().forall(task =>
        task.status != Pending implies task.contextValid == true
    )

    /// INVARIANT: Each agent works on at most one task
    val inv_agent_single_task = all {
        val busyAgents = tasks.values()
            .filter(t => t.status == InProgress and t.assignedAgent.isSome())
            .map(t => t.assignedAgent.value())
            .toSet()
        busyAgents.size() == tasks.values().filter(t => t.status == InProgress).size()
    }

    // ============================================================================
    // Temporal Properties
    // ============================================================================

    /// TEMPORAL: Every pending task with completed dependencies eventually progresses
    temporal eventually_progresses = {
        tasks.values().forall(task =>
            always(
                task.status == Pending and allDependenciesCompleted(task.id)
            ) implies eventually(task.status != Pending)
        )
    }

    /// TEMPORAL: Every task eventually reaches a terminal state (Completed or Failed)
    temporal eventually_terminal = {
        tasks.values().forall(task =>
            eventually(task.status == Completed or task.status == Failed)
        )
    }
}
