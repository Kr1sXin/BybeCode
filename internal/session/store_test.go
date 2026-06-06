package session

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xiaoxin/babycode/internal/types"
)

func TestSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)

	messages := []types.Message{
		{Role: types.RoleUser, Content: "hello"},
	}
	configSnapshot := map[string]any{
		"model":     "deepseek-v4",
		"max_steps": float64(25),
	}
	toolHash := "abc123"

	path, err := s.Save("test-session", messages, configSnapshot, toolHash, nil)
	if err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	session, result, err := s.Load(path, true, "deepseek-v4", 25, "abc123")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if session.SessionID != "test-session" {
		t.Errorf("SessionID = %q, want test-session", session.SessionID)
	}
	if len(session.Messages) != 1 {
		t.Errorf("len(Messages) = %d, want 1", len(session.Messages))
	}
	if len(result.Warnings) != 0 {
		t.Errorf("Warnings = %v, want empty", result.Warnings)
	}
}

func TestConsistencyWarnings(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)

	messages := []types.Message{}
	configSnapshot := map[string]any{
		"model":     "old-model",
		"max_steps": float64(10),
	}
	toolHash := "old-hash"

	path, err := s.Save("test", messages, configSnapshot, toolHash, nil)
	if err != nil {
		t.Fatal(err)
	}

	_, result, err := s.Load(path, true, "new-model", 20, "new-hash")
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Warnings) == 0 {
		t.Error("expected warnings for changed config")
	}
}

func TestAtomicWrite(t *testing.T) {
	dir := t.TempDir()
	s := NewStore(dir)

	messages := []types.Message{}
	_, err := s.Save("atomic", messages, nil, "", nil)
	if err != nil {
		t.Fatal(err)
	}

	files, _ := os.ReadDir(dir)
	for _, f := range files {
		if filepath.Ext(f.Name()) == ".tmp" {
			t.Errorf("found leftover tmp file: %s", f.Name())
		}
	}
}
