package tools

import (
	"fmt"
	"os/exec"
	"regexp"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type Bash struct {
	types.BaseTool
	WorkDir    string
	MaxChars   int
	TimeoutSec int
}

func NewBash(workDir string, maxChars int, timeoutSec int) *Bash {
	return &Bash{
		BaseTool: types.BaseTool{
			ConcurrencySafe: false,
			Destructive:     true,
		},
		WorkDir:    workDir,
		MaxChars:   maxChars,
		TimeoutSec: timeoutSec,
	}
}

func (b *Bash) Name() string        { return "Bash" }
func (b *Bash) Description() string { return "执行 shell 命令。命令经过安全检查，危险操作会被阻止。" }

func (b *Bash) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "command", Type: types.ParamString, Description: "要执行的命令", Required: true},
	}
}

var dangerousPatterns = []struct {
	pattern *regexp.Regexp
	threat  string
	fatal   bool
}{
	{regexp.MustCompile(`rm\s+-rf\s+/`), "递归删除根目录", true},
	{regexp.MustCompile(`rm\s+-rf\s+~`), "递归删除 home 目录", true},
	{regexp.MustCompile(`curl.*\|\s*(?:ba)?sh`), "远程代码执行 (curl|sh)", true},
	{regexp.MustCompile(`wget.*\|\s*(?:ba)?sh`), "远程代码执行 (wget|sh)", true},
	{regexp.MustCompile(`>\s*/dev/sd[a-z]`), "破坏文件系统", true},
	{regexp.MustCompile(`^mkfs\.`), "格式化文件系统", true},
	{regexp.MustCompile(`dd\s+if=`), "磁盘直接读写", true},
	{regexp.MustCompile(`:\(\)\s*\{.*:\|:&.*\};:`), "Fork 炸弹", true},
	{regexp.MustCompile(`chmod\s+777`), "过度放宽权限", false},
	{regexp.MustCompile(`git\s+push\s+--force.*(?:main|master)`), "强制推送主分支", false},
}

func (b *Bash) Validate(params map[string]any) *types.ErrorInfo {
	command, ok := params["command"].(string)
	if !ok || command == "" {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "command is required"}
	}

	if len(command) > 100000 {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "command too long (max 100000 chars)"}
	}

	for _, dp := range dangerousPatterns {
		if dp.pattern.MatchString(command) {
			if dp.fatal {
				return &types.ErrorInfo{Code: types.ErrShellInjection, Message: fmt.Sprintf("危险命令被阻止: %s", dp.threat)}
			}
		}
	}

	if detectQuoteBypass(command) {
		return &types.ErrorInfo{Code: types.ErrShellInjection, Message: "检测到 shell 转义绕过尝试"}
	}

	return nil
}

func (b *Bash) Run(params map[string]any) types.ToolResponse {
	command := params["command"].(string)

	cmd := exec.Command("cmd", "/C", command)
	if b.WorkDir != "" {
		cmd.Dir = b.WorkDir
	}

	start := time.Now()
	output, err := cmd.CombinedOutput()
	duration := time.Since(start)

	if err != nil {
		return types.ToolResponse{
			Status: types.ToolError,
			Text:   fmt.Sprintf("命令执行失败:\n%s\n错误: %v", string(output), err),
			ErrorInfo: &types.ErrorInfo{
				Code:    types.ErrUnknown,
				Message: err.Error(),
				Detail:  string(output),
			},
			Stats: &types.ToolStats{DurationMs: duration.Milliseconds()},
		}
	}

	result := string(output)
	if len(result) > b.MaxChars {
		result = result[:b.MaxChars]
		return types.ToolResponse{
			Status: types.ToolPartial,
			Text:   fmt.Sprintf("输出超过 %d 字符，已截断:\n\n%s", b.MaxChars, result),
			Stats:  &types.ToolStats{DurationMs: duration.Milliseconds()},
		}
	}

	return types.ToolResponse{
		Status: types.ToolSuccess,
		Text:   result,
		Data:   result,
		Stats:  &types.ToolStats{DurationMs: duration.Milliseconds()},
	}
}

func detectQuoteBypass(command string) bool {
	inSingleQuote := false
	runes := []rune(command)
	for i := 0; i < len(runes); i++ {
		if runes[i] == '\'' {
			inSingleQuote = !inSingleQuote
		}
		if runes[i] == '\\' && inSingleQuote {
			if i+2 < len(runes) && runes[i+1] == '\'' && runes[i+2] == ' ' {
				return true
			}
		}
	}
	return false
}
