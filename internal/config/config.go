package config

import (
	"os"

	"gopkg.in/yaml.v3"

	"github.com/xiaoxin/babycode/internal/types"
)

func Load(path string) (*types.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := defaults()
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	if cfg.LLM.APIKey == "" {
		cfg.LLM.APIKey = os.Getenv("BABYCODE_API_KEY")
	}

	return cfg, nil
}

func defaults() *types.Config {
	return &types.Config{
		LLM: types.LLMConfig{
			Provider:    "openai",
			MaxTokens:   8192,
			Temperature: 0.7,
			TopP:        1.0,
			TimeoutSec:  60,
			MaxRetries:  3,
		},
		Agent: types.AgentConfig{
			MaxSteps:      25,
			MaxCostUSD:    5.0,
			ContextWindow: 65536,
			DefaultAgent:  "simple",
		},
		Memory: types.MemoryConfig{
			L1Enabled:   true,
			L1Threshold: 0.8,
			L2Enabled:   false,
			SessionDir:  "./sessions",
			L3Enabled:   false,
			TodoDir:     "./memory/todos",
			L4Enabled:   false,
			DevLogDir:   "./memory/devlogs",
			L6Enabled:   false,
			TraceDir:    "./traces",
		},
		Compression: types.CompressionConfig{
			L3Enabled:  true,
			L4Enabled:  false,
			L5Enabled:  false,
			MaxRetries: 3,
			L4Model:    "",
		},
		Tools: types.ToolsConfig{
			DeferThreshold: 15,
			MaxResultChars: 100000,
			BackupDir:      "./.backups",
			CircuitBreaker: types.CircuitBreakerConfig{
				Enabled:     true,
				MaxFailures: 3,
				ResetSec:    30,
			},
		},
		MCP: types.MCPConfig{
			Enabled: false,
			Servers: []types.MCPServer{},
		},
		Plugin: types.PluginConfig{
			Enabled: false,
			Dir:     "./plugins",
		},
		Cron: types.CronConfig{
			Enabled: false,
		},
		Hook: types.HookConfig{
			Enabled:    false,
			TimeoutSec: 5,
		},
		Permission: types.PermissionConfig{
			Mode: "default",
		},
	}
}
