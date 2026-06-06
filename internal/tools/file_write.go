package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type FileWrite struct {
	types.BaseTool
	WorkDir   string
	BackupDir string
}

func NewFileWrite(workDir string, backupDir string) *FileWrite {
	return &FileWrite{
		BaseTool: types.BaseTool{
			ConcurrencySafe: false,
			ReadOnly:        false,
			Destructive:     false,
		},
		WorkDir:   workDir,
		BackupDir: backupDir,
	}
}

func (f *FileWrite) Name() string        { return "FileWrite" }
func (f *FileWrite) Description() string { return "写入或创建文件。使用原子写入保证数据安全。" }

func (f *FileWrite) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "path", Type: types.ParamString, Description: "文件路径", Required: true},
		{Name: "content", Type: types.ParamString, Description: "写入内容", Required: true},
	}
}

func (f *FileWrite) Validate(params map[string]any) *types.ErrorInfo {
	path, ok := params["path"].(string)
	if !ok || path == "" {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "path is required"}
	}
	if _, ok := params["content"].(string); !ok {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "content is required"}
	}
	if strings.Contains(path, "..") {
		return &types.ErrorInfo{Code: types.ErrPermissionDenied, Message: "path traversal detected"}
	}
	return nil
}

func (f *FileWrite) Run(params map[string]any) types.ToolResponse {
	path := params["path"].(string)
	content := params["content"].(string)

	absPath := filepath.Join(f.WorkDir, path)
	absPath = filepath.Clean(absPath)

	if existing, err := os.Stat(absPath); err == nil && !existing.IsDir() {
		if err := os.MkdirAll(f.BackupDir, 0755); err != nil {
			return types.NewErrorResponse(types.ErrPermissionDenied, "cannot create backup dir", err.Error())
		}
		backupPath := filepath.Join(f.BackupDir, fmt.Sprintf("%s.%d.bak", filepath.Base(path), time.Now().Unix()))
		data, _ := os.ReadFile(absPath)
		if err := os.WriteFile(backupPath, data, 0644); err != nil {
			return types.NewErrorResponse(types.ErrPermissionDenied, "backup failed", err.Error())
		}
	}

	dir := filepath.Dir(absPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return types.NewErrorResponse(types.ErrPermissionDenied, "cannot create directory", err.Error())
	}

	tmpPath := absPath + ".tmp"
	if err := os.WriteFile(tmpPath, []byte(content), 0644); err != nil {
		return types.NewErrorResponse(types.ErrPermissionDenied, "write failed", err.Error())
	}
	if err := os.Rename(tmpPath, absPath); err != nil {
		os.Remove(tmpPath)
		return types.NewErrorResponse(types.ErrPermissionDenied, "atomic rename failed", err.Error())
	}

	return types.NewSuccessResponse(
		fmt.Sprintf("文件写入成功: %s (%d bytes)", absPath, len(content)),
		nil,
	)
}
