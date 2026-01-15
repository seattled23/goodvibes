package review

import (
	"context"
	"fmt"
	"sync"
)

// ReviewAgent defines the interface that all review agents must implement
type ReviewAgent interface {
	// Name returns the unique identifier for this agent
	Name() string

	// Description returns a human-readable description of what this agent does
	Description() string

	// InstructionFile returns the path to the instruction file for this agent
	InstructionFile() string

	// Review performs the review and returns a report
	Review(ctx context.Context, changeID string) (*Report, error)
}

// AgentMetadata holds metadata about a registered agent
type AgentMetadata struct {
	Name            string
	Description     string
	InstructionFile string
	Agent           ReviewAgent
}

// Registry manages available review agents
type Registry struct {
	mu     sync.RWMutex
	agents map[string]*AgentMetadata
}

// NewRegistry creates a new agent registry
func NewRegistry() *Registry {
	return &Registry{
		agents: make(map[string]*AgentMetadata),
	}
}

// Register registers a new review agent
func (r *Registry) Register(agent ReviewAgent) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	name := agent.Name()
	if name == "" {
		return fmt.Errorf("agent name cannot be empty")
	}

	if _, exists := r.agents[name]; exists {
		return fmt.Errorf("agent %s is already registered", name)
	}

	r.agents[name] = &AgentMetadata{
		Name:            name,
		Description:     agent.Description(),
		InstructionFile: agent.InstructionFile(),
		Agent:           agent,
	}

	return nil
}

// Get retrieves an agent by name
func (r *Registry) Get(name string) (ReviewAgent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	metadata, exists := r.agents[name]
	if !exists {
		return nil, fmt.Errorf("agent %s not found", name)
	}
	
	return metadata.Agent, nil
}

// List returns all registered agents
func (r *Registry) List() []*AgentMetadata {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	agents := make([]*AgentMetadata, 0, len(r.agents))
	for _, metadata := range r.agents {
		agents = append(agents, metadata)
	}
	
	return agents
}

// Has checks if an agent is registered
func (r *Registry) Has(name string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	_, exists := r.agents[name]
	return exists
}

// Names returns all registered agent names
func (r *Registry) Names() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	names := make([]string, 0, len(r.agents))
	for name := range r.agents {
		names = append(names, name)
	}
	
	return names
}

// Global registry instance
var globalRegistry = NewRegistry()

// GlobalRegistry returns the global registry instance
func GlobalRegistry() *Registry {
	return globalRegistry
}

// Register registers an agent in the global registry
func Register(agent ReviewAgent) error {
	return globalRegistry.Register(agent)
}

// Get retrieves an agent from the global registry
func Get(name string) (ReviewAgent, error) {
	return globalRegistry.Get(name)
}

// List returns all agents from the global registry
func List() []*AgentMetadata {
	return globalRegistry.List()
}

// Has checks if an agent exists in the global registry
func Has(name string) bool {
	return globalRegistry.Has(name)
}

// Names returns all agent names from the global registry
func Names() []string {
	return globalRegistry.Names()
}
