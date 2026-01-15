package orchestration

import (
	"context"
	"fmt"

	"github.com/seattled23/goodvibes/pkg/contracts"
)

// Decision represents the next action to take for an artifact
type Decision struct {
	Action      ActionType
	ArtifactID  string
	Reason      string
	NextSteps   []string
}

// ActionType defines what to do next
type ActionType string

const (
	ActionValidate  ActionType = "validate"
	ActionImplement ActionType = "implement"
	ActionTest      ActionType = "test"
	ActionDocument  ActionType = "document"
	ActionSkip      ActionType = "skip"
	ActionWait      ActionType = "wait"
	ActionFail      ActionType = "fail"
)

// DecisionEngine determines the next steps for artifacts
type DecisionEngine struct {
	registry Registry
}

// NewDecisionEngine creates a new decision engine
func NewDecisionEngine(reg Registry) *DecisionEngine {
	contracts.Pre(reg != nil, "registry cannot be nil")
	return &DecisionEngine{registry: reg}
}

// Decide determines what to do with an artifact based on its state and dependencies
func (d *DecisionEngine) Decide(ctx context.Context, artifactID string) (*Decision, error) {
	contracts.Pre(artifactID != "", "artifactID cannot be empty")

	artifact, err := d.registry.Get(artifactID)
	if err != nil {
		return nil, fmt.Errorf("artifact not found: %s", artifactID)
	}
	
	// Check dependencies
	deps := artifact.Dependencies()
	for _, depID := range deps {
		dep, err := d.registry.Get(depID)
		if err != nil {
			return &Decision{
				Action:     ActionFail,
				ArtifactID: artifactID,
				Reason:     fmt.Sprintf("dependency missing: %s", depID),
			}, nil
		}
		
		if dep.State() != StateCompleted && dep.State() != StateValidated {
			return &Decision{
				Action:     ActionWait,
				ArtifactID: artifactID,
				Reason:     fmt.Sprintf("waiting for dependency: %s (currently %s)", depID, dep.State()),
			}, nil
		}
	}
	
	// Determine action based on current state
	switch artifact.State() {
	case StatePlanned:
		return &Decision{
			Action:     ActionImplement,
			ArtifactID: artifactID,
			Reason:     "artifact is planned, ready to implement",
		}, nil
		
	case StateInProgress:
		return &Decision{
			Action:     ActionWait,
			ArtifactID: artifactID,
			Reason:     "artifact is currently in progress",
		}, nil

	case StateCompleted:
		return &Decision{
			Action:     ActionValidate,
			ArtifactID: artifactID,
			Reason:     "artifact completed, needs validation",
		}, nil
		
	case StateValidated:
		return &Decision{
			Action:     ActionSkip,
			ArtifactID: artifactID,
			Reason:     "artifact already validated",
		}, nil
		
	case StateFailed:
		return &Decision{
			Action:     ActionFail,
			ArtifactID: artifactID,
			Reason:     "artifact failed previous step",
		}, nil
		
	default:
		return &Decision{
			Action:     ActionWait,
			ArtifactID: artifactID,
			Reason:     fmt.Sprintf("artifact in unknown state: %s", artifact.State()),
		}, nil
	}
}