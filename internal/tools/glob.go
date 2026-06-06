package tools

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type Glob struct {
	types.BaseTool
	WorkDir  string
	MaxChars int
}

func NewGlob(workDir string, maxChars int) *Glob {
	return &Glob{
		BaseTool: types.BaseTool{
			ReadOnly:         true,
			ConcurrencySafe:  true,
			MaxResultCharCnt: maxChars,
		},
		WorkDir:  workDir,
		MaxChars: maxChars,
	}
}

func (g *Glob) Name() string        { return "Glob" }
func (g *Glob) Description() string { return "文件模式匹配。返回匹配的文件路径列表。" }

func (g *Glob) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "pattern", Type: types.ParamString, Description: "glob 模式，如 **/*.go", Required: true},
		{Name: "path", Type: types.ParamString, Description: "搜索起始目录", Required: false, Default: "."},
	}
}

func (g *Glob) Validate(params map[string]any) *types.ErrorInfo {
	pattern, ok := params["pattern"].(string)
	if !ok || pattern == "" {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "pattern is required"}
	}
	if p, ok := params["path"].(string); ok && strings.Contains(p, "..") {
		return &types.ErrorInfo{Code: types.ErrPermissionDenied, Message: "path traversal detected"}
	}
	return nil
}

func (g *Glob) Run(params map[string]any) types.ToolResponse {
	pattern := params["pattern"].(string)
	basePath := "."
	if p, ok := params["path"].(string); ok && p != "" {
		basePath = p
	}

	absBase := filepath.Join(g.WorkDir, basePath)
	absBase = filepath.Clean(absBase)

	fullPattern := filepath.Join(absBase, pattern)

	matches, err := filepath.Glob(fullPattern)
	if err != nil {
		return types.NewErrorResponse(types.ErrInvalidParam, fmt.Sprintf("glob error: %v", err), err.Error())
	}

	if len(matches) == 0 {
		return types.NewSuccessResponse("未找到匹配文件", []string{})
	}

	var relPaths []string
	for _, m := range matches {
		rel, _ := filepath.Rel(g.WorkDir, m)
		relPaths = append(relPaths, rel)
	}

	output := strings.Join(relPaths, "\n")
	if len(output) > g.MaxChars {
		output = output[:g.MaxChars]
		return types.ToolResponse{
			Status: types.ToolPartial,
			Text:   fmt.Sprintf("结果超过 %d 字符，已截断:\n\n%s", g.MaxChars, output),
		}
	}

	return types.NewSuccessResponse(output, relPaths)
}
