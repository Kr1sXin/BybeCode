package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Agent.MaxSteps != 25 {
		t.Errorf("default MaxSteps = %d, want 25", cfg.Agent.MaxSteps)
	}
	if cfg.LLM.TimeoutSec != 60 {
		t.Errorf("default TimeoutSec = %d, want 60", cfg.LLM.TimeoutSec)
	}
}

func TestLoadOverrides(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	yaml := `
llm:
  model: gpt-4
  base_url: https://api.openai.com
  max_tokens: 4096
agent:
  max_steps: 10
`
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LLM.Model != "gpt-4" {
		t.Errorf("Model = %q, want gpt-4", cfg.LLM.Model)
	}
	if cfg.Agent.MaxSteps != 10 {
		t.Errorf("MaxSteps = %d, want 10", cfg.Agent.MaxSteps)
	}
	if cfg.LLM.Temperature != 0.7 {
		t.Errorf("Temperature = %f, want 0.7", cfg.LLM.Temperature)
	}
}

func TestLoadEnvAPIKey(t *testing.T) {
	os.Setenv("BABYCODE_API_KEY", "env-key-123")
	defer os.Unsetenv("BABYCODE_API_KEY")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(""), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LLM.APIKey != "env-key-123" {
		t.Errorf("APIKey = %q, want env-key-123", cfg.LLM.APIKey)
	}
}

func TestLoadFileKeyPriority(t *testing.T) {
	os.Setenv("BABYCODE_API_KEY", "env-key")
	defer os.Unsetenv("BABYCODE_API_KEY")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	yaml := `llm: {api_key: "file-key"}`
	if err := os.WriteFile(path, []byte(yaml), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.LLM.APIKey != "file-key" {
		t.Errorf("APIKey = %q, want file-key (file should override env)", cfg.LLM.APIKey)
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("/nonexistent/path/config.yaml")
	if err == nil {
		t.Error("expected error for missing file")
	}
}
