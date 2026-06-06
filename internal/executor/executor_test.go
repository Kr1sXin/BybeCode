package executor

import (
	"context"
	"testing"
	"time"

	"github.com/xiaoxin/babycode/internal/circuitbreaker"
	"github.com/xiaoxin/babycode/internal/types"
)

type mockRegistry struct {
	tools map[string]types.Tool
}

func (m *mockRegistry) Get(name string) (types.Tool, bool) {
	t, ok := m.tools[name]
	return t, ok
}

func (m *mockRegistry) Execute(name string, params map[string]any) types.ToolResponse {
	t, ok := m.tools[name]
	if !ok {
		return types.NewErrorResponse(types.ErrUnknown, "not found", "")
	}
	return t.Run(params)
}

type slowTool struct {
	types.BaseTool
	name  string
	delay time.Duration
}

func (s *slowTool) Name() string                    { return s.name }
func (s *slowTool) Description() string              { return "" }
func (s *slowTool) Parameters() []types.Parameter    { return nil }
func (s *slowTool) Run(params map[string]any) types.ToolResponse {
	time.Sleep(s.delay)
	return types.NewSuccessResponse(s.name+" done", nil)
}
func (s *slowTool) Validate(params map[string]any) *types.ErrorInfo { return nil }

type fatalTool struct {
	types.BaseTool
	name string
}

func (f *fatalTool) Name() string                    { return f.name }
func (f *fatalTool) Description() string              { return "" }
func (f *fatalTool) Parameters() []types.Parameter    { return nil }
func (f *fatalTool) Run(params map[string]any) types.ToolResponse {
	return types.NewErrorResponse(types.ErrShellInjection, "fatal", "")
}
func (f *fatalTool) Validate(params map[string]any) *types.ErrorInfo { return nil }

type concurrencyUnsafeTool struct {
	types.BaseTool
	name string
}

func (c *concurrencyUnsafeTool) Name() string                    { return c.name }
func (c *concurrencyUnsafeTool) Description() string              { return "" }
func (c *concurrencyUnsafeTool) Parameters() []types.Parameter    { return nil }
func (c *concurrencyUnsafeTool) Run(params map[string]any) types.ToolResponse {
	return types.NewSuccessResponse(c.name+" done", nil)
}
func (c *concurrencyUnsafeTool) Validate(params map[string]any) *types.ErrorInfo { return nil }

func TestExecutorOrderPreserved(t *testing.T) {
	reg := &mockRegistry{tools: map[string]types.Tool{
		"a": &slowTool{name: "a", delay: 200 * time.Millisecond, BaseTool: types.BaseTool{ConcurrencySafe: true}},
		"b": &slowTool{name: "b", delay: 1 * time.Millisecond, BaseTool: types.BaseTool{ConcurrencySafe: true}},
		"c": &slowTool{name: "c", delay: 100 * time.Millisecond, BaseTool: types.BaseTool{ConcurrencySafe: true}},
	}}

	breaker := circuitbreaker.NewBreaker(3, 30)
	exec := NewExecutor(reg, breaker)

	tasks := []Task{
		{ToolName: "a", Params: nil},
		{ToolName: "b", Params: nil},
		{ToolName: "c", Params: nil},
	}

	results := exec.Run(context.Background(), tasks)

	if len(results) != 3 {
		t.Fatalf("len = %d, want 3", len(results))
	}
	if results[0].Text != "a done" {
		t.Errorf("results[0] = %q, want a done", results[0].Text)
	}
	if results[1].Text != "b done" {
		t.Errorf("results[1] = %q, want b done", results[1].Text)
	}
	if results[2].Text != "c done" {
		t.Errorf("results[2] = %q, want c done", results[2].Text)
	}
}

func TestExecutorFatalCascadeCancel(t *testing.T) {
	reg := &mockRegistry{tools: map[string]types.Tool{
		"a": &fatalTool{name: "a"},
		"b": &slowTool{name: "b", delay: 500 * time.Millisecond, BaseTool: types.BaseTool{ConcurrencySafe: true}},
	}}

	breaker := circuitbreaker.NewBreaker(3, 30)
	exec := NewExecutor(reg, breaker)

	tasks := []Task{
		{ToolName: "a", Params: nil},
		{ToolName: "b", Params: nil},
	}

	start := time.Now()
	results := exec.Run(context.Background(), tasks)
	elapsed := time.Since(start)

	if len(results) != 2 {
		t.Fatalf("len = %d, want 2", len(results))
	}
	if results[0].Status != types.ToolError {
		t.Errorf("results[0].Status = %s, want ERROR", results[0].Status)
	}
	if elapsed > 300*time.Millisecond {
		t.Errorf("took %v, expected < 300ms (cascading cancel)", elapsed)
	}
}
