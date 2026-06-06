package tools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xiaoxin/babycode/internal/types"
)

func TestFileReadSuccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")
	os.WriteFile(path, []byte("hello world"), 0644)

	fr := NewFileRead(dir, 1000)
	resp := fr.Run(map[string]any{"path": "test.txt"})

	if resp.Status != types.ToolSuccess {
		t.Fatalf("Status = %s, want SUCCESS", resp.Status)
	}
	if resp.Data != "hello world" {
		t.Errorf("Data = %q, want hello world", resp.Data)
	}
}

func TestFileReadNotFound(t *testing.T) {
	dir := t.TempDir()
	fr := NewFileRead(dir, 1000)
	resp := fr.Run(map[string]any{"path": "nonexistent.txt"})

	if resp.Status != types.ToolError {
		t.Fatalf("Status = %s, want ERROR", resp.Status)
	}
	if resp.ErrorInfo.Code != types.ErrFileNotFound {
		t.Errorf("Code = %s, want FILE_NOT_FOUND", resp.ErrorInfo.Code)
	}
}

func TestFileReadPartial(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "big.txt")
	os.WriteFile(path, []byte("1234567890"), 0644)

	fr := NewFileRead(dir, 5)
	resp := fr.Run(map[string]any{"path": "big.txt"})

	if resp.Status != types.ToolPartial {
		t.Fatalf("Status = %s, want PARTIAL", resp.Status)
	}
}

func TestFileReadValidateDir(t *testing.T) {
	dir := t.TempDir()
	fr := NewFileRead(dir, 1000)
	errInfo := fr.Validate(map[string]any{"path": "."})

	if errInfo == nil {
		t.Error("expected error for directory path")
	}
}

func TestFileReadValidateMissingPath(t *testing.T) {
	fr := NewFileRead(".", 1000)
	errInfo := fr.Validate(map[string]any{})

	if errInfo == nil {
		t.Error("expected error for missing path")
	}
	if errInfo.Code != types.ErrInvalidParam {
		t.Errorf("Code = %s, want INVALID_PARAM", errInfo.Code)
	}
}
