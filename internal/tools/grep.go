package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type Grep struct {
	types.BaseTool
	WorkDir  string
	MaxChars int
}

func NewGrep(workDir string, maxChars int) *Grep {
	return &Grep{
		BaseTool: types.BaseTool{
			ReadOnly:         true,
			ConcurrencySafe:  true,
			MaxResultCharCnt: maxChars,
		},
		WorkDir:  workDir,
		MaxChars: maxChars,
	}
}

func (g *Grep) Name() string        { return "Grep" }
func (g *Grep) Description() string { return "在文件内容中搜索正则表达式。返回匹配行和行号。" }

func (g *Grep) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "pattern", Type: types.ParamString, Description: "正则表达式", Required: true},
		{Name: "path", Type: types.ParamString, Description: "搜索路径（文件或目录）", Required: false, Default: "."},
		{Name: "include", Type: types.ParamString, Description: "文件名 glob 过滤", Required: false, Default: "*"},
	}
}

func (g *Grep) Validate(params map[string]any) *types.ErrorInfo {
	pattern, ok := params["pattern"].(string)
	if !ok || pattern == "" {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "pattern is required"}
	}
	_, err := regexp.Compile(pattern)
	if err != nil {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: fmt.Sprintf("invalid regex: %v", err)}
	}
	if p, ok := params["path"].(string); ok && strings.Contains(p, "..") {
		return &types.ErrorInfo{Code: types.ErrPermissionDenied, Message: "path traversal detected"}
	}
	return nil
}

func (g *Grep) Run(params map[string]any) types.ToolResponse {
	pattern := params["pattern"].(string)
	searchPath := "."
	if p, ok := params["path"].(string); ok && p != "" {
		searchPath = p
	}
	include := "*"
	if inc, ok := params["include"].(string); ok && inc != "" {
		include = inc
	}

	absPath := filepath.Join(g.WorkDir, searchPath)
	absPath = filepath.Clean(absPath)

	re, _ := regexp.Compile(pattern)

	var results []string
	totalChars := 0
	truncated := false

	filepath.Walk(absPath, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}

		matched, _ := filepath.Match(include, filepath.Base(path))
		if !matched {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}

		relPath, _ := filepath.Rel(g.WorkDir, path)
		lines := strings.Split(string(data), "\n")
		for i, line := range lines {
			if re.MatchString(line) {
				entry := fmt.Sprintf("%s:%d: %s", relPath, i+1, line)
				results = append(results, entry)
				totalChars += len(entry) + 1
				if totalChars > g.MaxChars {
					truncated = true
					return filepath.SkipAll
				}
			}
		}
		return nil
	})

	output := strings.Join(results, "\n")
	if len(results) == 0 {
		output = "未找到匹配结果"
	}

	if truncated {
		return types.ToolResponse{
			Status: types.ToolPartial,
			Text:   fmt.Sprintf("搜索结果超过 %d 字符，已截断:\n\n%s", g.MaxChars, output),
		}
	}

	return types.NewSuccessResponse(output, results)
}
