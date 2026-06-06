package types

import "time"

type FileState struct {
	Path    string    `json:"path"`
	ModTime time.Time `json:"mod_time"`
	Size    int64     `json:"size"`
}

type SessionStats struct {
	TotalSteps   int       `json:"total_steps"`
	TotalTokens  int       `json:"total_tokens"`
	TotalCostUSD float64   `json:"total_cost_usd"`
	StartedAt    time.Time `json:"started_at"`
	LastActiveAt time.Time `json:"last_active_at"`
}

type SessionData struct {
	SessionID           string              `json:"session_id"`
	Messages            []Message           `json:"messages"`
	AgentConfigSnapshot map[string]any      `json:"agent_config_snapshot"`
	ToolSchemaHash      string              `json:"tool_schema_hash"`
	FileStateCache      map[string]FileState `json:"file_state_cache"`
	Stats               SessionStats        `json:"stats"`
}
