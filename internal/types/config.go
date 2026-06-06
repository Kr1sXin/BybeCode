package types

type LLMConfig struct {
	Provider    string  `yaml:"provider"`
	Model       string  `yaml:"model"`
	APIKey      string  `yaml:"api_key"`
	BaseURL     string  `yaml:"base_url"`
	MaxTokens   int     `yaml:"max_tokens"`
	Temperature float64 `yaml:"temperature"`
	TopP        float64 `yaml:"top_p"`
	TimeoutSec  int     `yaml:"timeout_sec"`
	MaxRetries  int     `yaml:"max_retries"`
}

type AgentConfig struct {
	MaxSteps      int     `yaml:"max_steps"`
	MaxCostUSD    float64 `yaml:"max_cost_usd"`
	ContextWindow int     `yaml:"context_window"`
	DefaultAgent  string  `yaml:"default_agent"`
}

type MemoryConfig struct {
	L1Enabled   bool    `yaml:"l1_enabled"`
	L1Threshold float64 `yaml:"l1_threshold"`
	L2Enabled   bool    `yaml:"l2_enabled"`
	SessionDir  string  `yaml:"session_dir"`
	L3Enabled   bool    `yaml:"l3_enabled"`
	TodoDir     string  `yaml:"todo_dir"`
	L4Enabled   bool    `yaml:"l4_enabled"`
	DevLogDir   string  `yaml:"devlog_dir"`
	L6Enabled   bool    `yaml:"l6_enabled"`
	TraceDir    string  `yaml:"trace_dir"`
}

type CompressionConfig struct {
	L3Enabled  bool   `yaml:"l3_enabled"`
	L4Enabled  bool   `yaml:"l4_enabled"`
	L5Enabled  bool   `yaml:"l5_enabled"`
	MaxRetries int    `yaml:"max_retries"`
	L4Model    string `yaml:"l4_model"`
}

type CircuitBreakerConfig struct {
	Enabled     bool `yaml:"enabled"`
	MaxFailures int  `yaml:"max_failures"`
	ResetSec    int  `yaml:"reset_sec"`
}

type ToolsConfig struct {
	DeferThreshold int                  `yaml:"defer_threshold"`
	MaxResultChars int                  `yaml:"max_result_chars"`
	BackupDir      string               `yaml:"backup_dir"`
	CircuitBreaker CircuitBreakerConfig `yaml:"circuit_breaker"`
}

type MCPServer struct {
	Name    string   `yaml:"name"`
	Command string   `yaml:"command"`
	Args    []string `yaml:"args"`
	URL     string   `yaml:"url"`
	Type    string   `yaml:"type"`
}

type MCPConfig struct {
	Enabled bool        `yaml:"enabled"`
	Servers []MCPServer `yaml:"servers"`
}

type PluginConfig struct {
	Enabled        bool     `yaml:"enabled"`
	Dir            string   `yaml:"dir"`
	BlockedPlugins []string `yaml:"blocked_plugins"`
}

type CronConfig struct {
	Enabled bool `yaml:"enabled"`
}

type HookConfig struct {
	Enabled    bool `yaml:"enabled"`
	TimeoutSec int  `yaml:"timeout_sec"`
}

type PermissionConfig struct {
	Mode        string   `yaml:"mode"`
	AlwaysAllow []string `yaml:"always_allow"`
	AlwaysDeny  []string `yaml:"always_deny"`
}

type Config struct {
	LLM         LLMConfig         `yaml:"llm"`
	Agent       AgentConfig       `yaml:"agent"`
	Memory      MemoryConfig      `yaml:"memory"`
	Compression CompressionConfig `yaml:"compression"`
	Tools       ToolsConfig       `yaml:"tools"`
	MCP         MCPConfig         `yaml:"mcp"`
	Plugin      PluginConfig      `yaml:"plugin"`
	Cron        CronConfig        `yaml:"cron"`
	Hook        HookConfig        `yaml:"hook"`
	Permission  PermissionConfig  `yaml:"permission"`
}
