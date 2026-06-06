package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type Edit struct {
	types.BaseTool
	WorkDir   string
	BackupDir string
}

func NewEdit(workDir string, backupDir string) *Edit {
	return &Edit{
		BaseTool: types.BaseTool{
			ConcurrencySafe: false,
		},
		WorkDir:   workDir,
		BackupDir: backupDir,
	}
}

func (e *Edit) Name() string        { return "Edit" }
func (e *Edit) Description() string { return "编辑文件。用 new_string 替换 old_string。old_string 必须在文件中唯一匹配。" }

func (e *Edit) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "path", Type: types.ParamString, Description: "文件路径", Required: true},
		{Name: "old_string", Type: types.ParamString, Description: "要替换的文本", Required: true},
		{Name: "new_string", Type: types.ParamString, Description: "替换后的文本", Required: true},
	}
}

func (e *Edit) Validate(params map[string]any) *types.ErrorInfo {
	path, ok := params["path"].(string)
	if !ok || path == "" {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "path is required"}
	}
	if _, ok := params["old_string"].(string); !ok {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "old_string is required"}
	}
	if _, ok := params["new_string"].(string); !ok {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "new_string is required"}
	}
	if strings.Contains(path, "..") {
		return &types.ErrorInfo{Code: types.ErrPermissionDenied, Message: "path traversal detected"}
	}
	return nil
}

func (e *Edit) Run(params map[string]any) types.ToolResponse {
	path := params["path"].(string)
	oldStr := params["old_string"].(string)
	newStr := params["new_string"].(string)

	absPath := filepath.Join(e.WorkDir, path)
	absPath = filepath.Clean(absPath)

	data, err := os.ReadFile(absPath)
	if err != nil {
		return types.NewErrorResponse(types.ErrFileNotFound, fmt.Sprintf("cannot read file: %s", path), err.Error())
	}

	content := string(data)
	count := strings.Count(content, oldStr)

	if count == 0 {
		return types.NewErrorResponse(types.ErrInvalidParam, fmt.Sprintf("old_string not found in file: %s", path), "")
	}
	if count > 1 {
		return types.NewErrorResponse(types.ErrInvalidParam, fmt.Sprintf("old_string appears %d times, must be unique", count), "")
	}

	if existing, err := os.Stat(absPath); err == nil && !existing.IsDir() {
		if err := os.MkdirAll(e.BackupDir, 0755); err != nil {
			return types.NewErrorResponse(types.ErrPermissionDenied, "cannot create backup dir", err.Error())
		}
		backupPath := filepath.Join(e.BackupDir, fmt.Sprintf("%s.%d.bak", filepath.Base(path), time.Now().Unix()))
		if err := os.WriteFile(backupPath, data, 0644); err != nil {
			return types.NewErrorResponse(types.ErrPermissionDenied, "backup failed", err.Error())
		}
	}

	newContent := strings.Replace(content, oldStr, newStr, 1)

	tmpPath := absPath + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(newContent), 0644); err != nil {
		return types.NewErrorResponse(types.ErrPermissionDenied, "write failed", err.Error())
	}
	if err := os.Rename(tmpPath, absPath); err != nil {
		os.Remove(tmpPath)
		return types.NewErrorResponse(types.ErrPermissionDenied, "atomic rename failed", err.Error())
	}

	return types.NewSuccessResponse(fmt.Sprintf("文件编辑成功: %s", absPath), nil)
}
