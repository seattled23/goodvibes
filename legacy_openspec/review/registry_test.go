package review

import (
	"context"
	"testing"
)

type noopAgent struct {
	id              string
	instructionFile string
}

func (n *noopAgent) Name() string        { return n.id }
func (n *noopAgent) Description() string { return "noop" }
func (n *noopAgent) InstructionFile() string { return n.instructionFile }
func (n *noopAgent) Review(_ context.Context, _ string) (*Report, error) { return NewReport(), nil }

func TestRegistryBasic(t *testing.T) {
    t.Parallel()
    reg := NewRegistry()

    a1 := &noopAgent{id: "a1", instructionFile: "testdata/instr_dummy.md"}
    a2 := &noopAgent{id: "a2", instructionFile: "testdata/instr_dummy.md"}

    if err := reg.Register(a1); err != nil { t.Fatalf("register a1: %v", err) }
    if err := reg.Register(a2); err != nil { t.Fatalf("register a2: %v", err) }

    if !reg.Has("a1") || !reg.Has("a2") { t.Fatalf("expected agents to be present") }

    if _, err := reg.Get("a1"); err != nil { t.Fatalf("get a1: %v", err) }

    names := reg.Names()
    if len(names) != 2 { t.Fatalf("expected 2 names, got %d", len(names)) }

    if err := reg.Register(a1); err == nil {
        t.Fatalf("expected error on duplicate registration")
    }
}
