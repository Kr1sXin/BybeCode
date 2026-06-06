package permission

import (
	"path/filepath"
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type Mode string

const (
	ModeDefault          Mode = "default"
	ModeAcceptEdits      Mode = "acceptEdits"
	ModeBypassPermissions Mode = "bypassPermissions"
	ModePlan             Mode = "plan"
)

type Checker struct {
	mode        Mode
	alwaysAllow []string
	alwaysDeny  []string
}

func NewChecker(mode Mode, alwaysAllow, alwaysDeny []string) *Checker {
	return &Checker{
		mode:        mode,
		alwaysAllow: alwaysAllow,
		alwaysDeny:  alwaysDeny,
	}
}

type CheckResult struct {
	Allowed     bool
	NeedConfirm bool
	Reason      string
}

func (c *Checker) Check(tool types.Tool, params map[string]any) CheckResult {
	if c.mode == ModeBypassPermissions {
		return CheckResult{Allowed: true}
	}

	toolName := tool.Name()

	for _, deny := range c.alwaysDeny {
		if matchRule(deny, toolName) {
			return CheckResult{Allowed: false, Reason: "工具被 always_deny 规则禁止"}
		}
	}

	if c.mode == ModePlan {
		if !tool.IsReadOnly() {
			return CheckResult{Allowed: false, Reason: "plan 模式只允许只读工具"}
		}
	}

	for _, allow := range c.alwaysAllow {
		if matchRule(allow, toolName) {
			return CheckResult{Allowed: true}
		}
	}

	if errInfo := tool.Validate(params); errInfo != nil {
		return CheckResult{Allowed: false, Reason: errInfo.Message}
	}

	if c.mode == ModeAcceptEdits && toolName == "Edit" {
		return CheckResult{Allowed: true}
	}

	if tool.IsDestructive() {
		return CheckResult{Allowed: true, NeedConfirm: true, Reason: "此操作不可逆，需要确认"}
	}

	return CheckResult{Allowed: true}
}

func matchRule(rule, toolName string) bool {
	if strings.HasPrefix(rule, "mcp__") {
		return strings.HasPrefix(toolName, rule)
	}
	if idx := strings.Index(rule, "("); idx != -1 {
		return strings.HasPrefix(toolName, rule[:idx])
	}
	matched, _ := filepath.Match(rule, toolName)
	return matched
}
