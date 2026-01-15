package review

import (
	"context"
	"fmt"
	"testing"
)

func BenchmarkOrchestratorReviewParallel(b *testing.B) {
	registry := NewRegistry()

	// Register 10 mock agents
	for i := 0; i < 10; i++ {
		registry.Register(&mockAgent{
			name:     fmt.Sprintf("mock-agent-%d", i),
			findings: 1,
			severity: SeverityMedium,
		})
	}

	orchestrator := NewOrchestrator(registry)
	config := &OrchestratorConfig{
		Agents:    []string{},
		Parallel:  true,
		Recursive: false,
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := orchestrator.Review(context.Background(), "benchmark-change", config)
		if err != nil {
			b.Fatalf("unexpected error: %v", err)
		}
	}
}