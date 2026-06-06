package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xiaoxin/babycode/internal/types"
)

type FileRead struct {
	types.BaseTool
	WorkDir  string
	MaxChars int
}

func NewFileRead(workDir string, maxChars int) *FileRead {
	return &FileRead{
		BaseTool: types.BaseTool{
			ReadOnly:         true,
			ConcurrencySafe:  true,
			MaxResultCharCnt: maxChars,
		},
		WorkDir:  workDir,
		MaxChars: maxChars,
	}
}

func (f *FileRead) Name() string        { return "FileRead" }
func (f *FileRead) Description() string { return "读取文件内容。返回文件全文或截断预览。" }

func (f *FileRead) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "path", Type: types.ParamString, Description: "文件路径（相对或绝对）", Required: true},
	}
}

func (f *FileRead) Validate(params map[string]any) *types.ErrorInfo {
	path, ok := params["path"].(string)
	if !ok || path == "" {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "path is required and must be a string"}
	}

	resolved, err := f.resolvePath(path)
	if err != nil {
		return &types.ErrorInfo{Code: types.ErrPermissionDenied, Message: err.Error()}
	}

	info, err := os.Stat(resolved)
	if err != nil {
		return &types.ErrorInfo{Code: types.ErrFileNotFound, Message: fmt.Sprintf("file not found: %s", path)}
	}
	if info.IsDir() {
		return &types.ErrorInfo{Code: types.ErrFileIsDirectory, Message: fmt.Sprintf("path is a directory: %s", path)}
	}

	return nil
}

func (f *FileRead) Run(params map[string]any) types.ToolResponse {
	path := params["path"].(string)
	resolved, err := f.resolvePath(path)
	if err != nil {
		return types.NewErrorResponse(types.ErrPermissionDenied, err.Error(), "")
	}

	data, err := os.ReadFile(resolved)
	if err != nil {
		return types.NewErrorResponse(types.ErrFileNotFound, fmt.Sprintf("cannot read file: %s", path), err.Error())
	}

	content := string(data)
	if len(content) > f.MaxChars {
		preview := content[:f.MaxChars]
		return types.ToolResponse{
			Status: types.ToolPartial,
			Text:   fmt.Sprintf("文件超过 %d 字符，返回前 %d 字符预览:\n\n%s\n\n完整内容在 %s", f.MaxChars, f.MaxChars, preview, resolved),
			Data:   preview,
		}
	}

	return types.NewSuccessResponse(content, content)
}

func (f *FileRead) resolvePath(userPath string) (string, error) {
	absPath := filepath.Join(f.WorkDir, userPath)
	absPath = filepath.Clean(absPath)

	if strings.Contains(userPath, "..") {
		return "", fmt.Errorf("path traversal detected: %s", userPath)
	}

	return absPath, nil
}
