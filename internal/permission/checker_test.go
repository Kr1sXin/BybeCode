package permission

import (
	"testing"

	"github.com/xiaoxin/babycode/internal/types"
)

type fakeTool struct {
	types.BaseTool
	name string
}

func (f *fakeTool) Name() string                          { return f.name }
func (f *fakeTool) Description() string                   { return "" }
func (f *fakeTool) Parameters() []types.Parameter         { return nil }
func (f *fakeTool) Run(params map[string]any) types.ToolResponse {
	return types.NewSuccessResponse("ok", nil)
}
func (f *fakeTool) Validate(params map[string]any) *types.ErrorInfo { return nil }

func TestCheckerDefaultAllowsReadOnly(t *testing.T) {
	c := NewChecker(ModeDefault, nil, nil)
	tool := &fakeTool{BaseTool: types.BaseTool{ReadOnly: true}, name: "FileRead"}

	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected allowed for read-only tool in default mode")
	}
}

func TestCheckerAlwaysDeny(t *testing.T) {
	c := NewChecker(ModeDefault, nil, []string{"Bash"})
	tool := &fakeTool{name: "Bash"}

	result := c.Check(tool, nil)
	if result.Allowed {
		t.Errorf("expected denied for tool in always_deny")
	}
}

func TestCheckerAlwaysAllow(t *testing.T) {
	c := NewChecker(ModeDefault, []string{"FileRead"}, nil)
	tool := &fakeTool{name: "FileRead"}

	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected allowed for tool in always_allow")
	}
}

func TestCheckerPlanModeDeniesWrite(t *testing.T) {
	c := NewChecker(ModePlan, nil, nil)
	tool := &fakeTool{name: "FileWrite", BaseTool: types.BaseTool{ReadOnly: false}}

	result := c.Check(tool, nil)
	if result.Allowed {
		t.Errorf("expected denied for non-read-only tool in plan mode")
	}
}

func TestCheckerPlanModeAllowsRead(t *testing.T) {
	c := NewChecker(ModePlan, nil, nil)
	tool := &fakeTool{BaseTool: types.BaseTool{ReadOnly: true}, name: "FileRead"}

	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected allowed for read-only tool in plan mode")
	}
}

func TestCheckerBypassMode(t *testing.T) {
	c := NewChecker(ModeBypassPermissions, nil, nil)
	tool := &fakeTool{BaseTool: types.BaseTool{Destructive: true}, name: "Bash"}

	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected allowed in bypass mode")
	}
}

func TestCheckerAcceptEditsAutoAcceptsEdit(t *testing.T) {
	c := NewChecker(ModeAcceptEdits, nil, nil)
	tool := &fakeTool{name: "Edit"}

	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected auto-accept Edit in acceptEdits mode")
	}
}

func TestCheckerDestructiveNeedsConfirm(t *testing.T) {
	c := NewChecker(ModeDefault, nil, nil)
	tool := &fakeTool{BaseTool: types.BaseTool{Destructive: true}, name: "Bash"}

	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected allowed with confirmation")
	}
	if !result.NeedConfirm {
		t.Errorf("expected NeedConfirm for destructive tool")
	}
}

func TestCheckerWildcardMatch(t *testing.T) {
	c := NewChecker(ModeDefault, []string{"File*"}, nil)

	tool := &fakeTool{name: "FileRead"}
	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected FileRead to match File*")
	}
}

func TestCheckerMCPPrefixMatch(t *testing.T) {
	c := NewChecker(ModeDefault, []string{"mcp__github"}, nil)

	tool := &fakeTool{name: "mcp__github__search_code"}
	result := c.Check(tool, nil)
	if !result.Allowed {
		t.Errorf("expected mcp__github to match mcp__github__search_code")
	}
}
