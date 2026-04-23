package cli

import (
	"testing"
	"github.com/innomon/mcp-pdf-processor/internal/operations"
)

type mockOp struct {
	operations.Operation
	called bool
	args   []string
}

func (m *mockOp) Run(args []string) error {
	m.called = true
	m.args = args
	return nil
}

func (m *mockOp) Description() string { return "mock" }
func (m *mockOp) Name() string        { return "mock" }

func TestRegistry(t *testing.T) {
	r := NewRegistry()
	m := &mockOp{}
	r.Register("mock", m)

	if _, ok := r.commands["mock"]; !ok {
		t.Errorf("Command 'mock' not registered")
	}
}
