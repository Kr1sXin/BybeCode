package tools

import (
	"testing"

	"github.com/xiaoxin/babycode/internal/types"
)

type testTool struct {
	types.BaseTool
	name        string
	description string
	params      []types.Parameter
}

func (t *testTool) Name() string                 { return t.name }
func (t *testTool) Description() string          { return t.description }
func (t *testTool) Parameters() []types.Parameter { return t.params }
func (t *testTool) Run(params map[string]any) types.ToolResponse {
	return types.NewSuccessResponse("ok", nil)
}
func (t *testTool) Validate(params map[string]any) *types.ErrorInfo {
	if v, ok := params["fail"]; ok && v == true {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "fail requested"}
	}
	return nil
}

func TestRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	tool := &testTool{name: "test_tool"}

	if err := r.Register(tool); err != nil {
		t.Fatalf("Register() error = %v", err)
	}

	got, ok := r.Get("test_tool")
	if !ok {
		t.Fatal("Get() returned false")
	}
	if got.Name() != "test_tool" {
		t.Errorf("Name() = %q, want test_tool", got.Name())
	}
}

func TestRegisterDuplicate(t *testing.T) {
	r := NewRegistry()
	r.Register(&testTool{name: "dup"})
	err := r.Register(&testTool{name: "dup"})
	if err == nil {
		t.Error("expected error for duplicate registration")
	}
}

func TestExecuteUnknown(t *testing.T) {
	r := NewRegistry()
	resp := r.Execute("nonexistent", nil)
	if resp.Status != types.ToolError {
		t.Errorf("Status = %s, want ERROR", resp.Status)
	}
}

func TestExecuteValidationFail(t *testing.T) {
	r := NewRegistry()
	r.Register(&testTool{name: "v"})
	resp := r.Execute("v", map[string]any{"fail": true})
	if resp.Status != types.ToolError {
		t.Errorf("Status = %s, want ERROR", resp.Status)
	}
}

func TestExecuteSuccess(t *testing.T) {
	r := NewRegistry()
	r.Register(&testTool{name: "v"})
	resp := r.Execute("v", nil)
	if resp.Status != types.ToolSuccess {
		t.Errorf("Status = %s, want SUCCESS", resp.Status)
	}
}

func TestListSorted(t *testing.T) {
	r := NewRegistry()
	r.Register(&testTool{name: "ccc"})
	r.Register(&testTool{name: "aaa"})
	r.Register(&testTool{name: "bbb"})

	list := r.List()
	if len(list) != 3 {
		t.Fatalf("len = %d, want 3", len(list))
	}
	if list[0].Name() != "aaa" || list[1].Name() != "bbb" || list[2].Name() != "ccc" {
		t.Errorf("not sorted: %v", []string{list[0].Name(), list[1].Name(), list[2].Name()})
	}
}
