package repl

import (
	"fmt"
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type REPL struct {
	tools map[string]types.Tool
}

func NewREPL() *REPL {
	return &REPL{tools: make(map[string]types.Tool)}
}

func (r *REPL) RegisterTool(name string, tool types.Tool) {
	r.tools[name] = tool
}

func (r *REPL) Execute(input string) types.ToolResponse {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return types.NewErrorResponse(types.ErrInvalidParam, "empty command", "")
	}

	toolName := parts[0]
	tool, ok := r.tools[toolName]
	if !ok {
		return types.NewErrorResponse(types.ErrUnknown, fmt.Sprintf("repl tool not found: %s", toolName), "")
	}

	params := make(map[string]any)
	for _, part := range parts[1:] {
		kv := strings.SplitN(part, "=", 2)
		if len(kv) == 2 {
			params[kv[0]] = kv[1]
		}
	}

	return tool.Run(params)
}
