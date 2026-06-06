package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/tools"
	"github.com/xiaoxin/babycode/internal/types"
)

// SimpleAgent implements a single-turn conversation + tool calling loop.
type SimpleAgent struct {
	adapter  *llm.Adapter
	registry *tools.ToolRegistry
	history  *memory.HistoryManager
	cfg      types.AgentConfig
	llmCfg   types.LLMConfig
}

// NewSimpleAgent creates a new SimpleAgent.
func NewSimpleAgent(
	adapter *llm.Adapter,
	registry *tools.ToolRegistry,
	history *memory.HistoryManager,
	cfg types.AgentConfig,
	llmCfg types.LLMConfig,
) *SimpleAgent {
	return &SimpleAgent{
		adapter:  adapter,
		registry: registry,
		history:  history,
		cfg:      cfg,
		llmCfg:   llmCfg,
	}
}

// Run processes the input in a loop, invoking tools when requested.
func (a *SimpleAgent) Run(input string, opts *types.RunOptions) (types.RunResult, error) {
	maxSteps := a.cfg.MaxSteps
	if opts != nil && opts.MaxSteps > 0 {
		maxSteps = opts.MaxSteps
	}

	a.history.Add(types.NewUserMessage(input))
	ctx := context.Background()

	result := types.RunResult{}

	for step := 0; step < maxSteps; step++ {
		messages := a.history.GetMessages()

		systemMsg := types.Message{
			Role:      types.RoleSystem,
			Content:   systemPrompt,
			Timestamp: time.Now(),
		}

		fullMessages := append([]types.Message{systemMsg}, messages...)

		toolSchemas := a.registry.ToEinoSchema()
		if len(toolSchemas) == 0 {
			resp, err := a.adapter.Invoke(ctx, fullMessages)
			if err != nil {
				return result, fmt.Errorf("llm invoke: %w", err)
			}
			a.history.Add(resp)
			result.Output = resp.Content
			result.Steps = step + 1
			result.TotalTokens = a.history.TotalTokens()
			return result, nil
		}

		resp, err := a.adapter.InvokeWithTools(ctx, fullMessages, toolSchemas)
		if err != nil {
			return result, fmt.Errorf("llm invoke with tools: %w", err)
		}

		a.history.Add(resp)

		if len(resp.ToolCalls) == 0 {
			result.Output = resp.Content
			result.Steps = step + 1
			result.TotalTokens = a.history.TotalTokens()
			return result, nil
		}

		for _, tc := range resp.ToolCalls {
			toolResp := a.registry.Execute(tc.Name, tc.Arguments)
			toolMsg := types.NewToolResultMessage(tc.ID, tc.Name, toolResp.Text)
			a.history.Add(toolMsg)
		}
	}

	result.Output = "已达到最大步数限制"
	result.Steps = maxSteps
	result.TotalTokens = a.history.TotalTokens()
	return result, nil
}

// RunStream returns an error — streaming requires the SSE module (Phase 2).
func (a *SimpleAgent) RunStream(_ string, _ *types.RunOptions) (<-chan types.StreamEvent, error) {
	return nil, fmt.Errorf("stream not available: requires SSE module (Phase 2)")
}

// AddMessage adds a message to the agent's history.
func (a *SimpleAgent) AddMessage(msg types.Message) {
	a.history.Add(msg)
}

// GetHistory returns the agent's message history.
func (a *SimpleAgent) GetHistory() []types.Message {
	return a.history.GetMessages()
}

// SaveSession returns an error — session persistence requires L2 memory.
func (a *SimpleAgent) SaveSession(_ string) (string, error) {
	return "", fmt.Errorf("session save not available: add session_dir to config.yaml memory.l2_enabled")
}

// LoadSession returns an error — session loading requires L2 memory.
func (a *SimpleAgent) LoadSession(_ string, _ bool) error {
	return fmt.Errorf("session load not available: add session_dir to config.yaml memory.l2_enabled")
}

// RunAsSubAgent returns an error — sub-agent delegation requires the coordinator (Phase 3).
func (a *SimpleAgent) RunAsSubAgent(_ string, _ int) (types.SubAgentResult, error) {
	return types.SubAgentResult{}, fmt.Errorf("sub agent not available: requires coordinator module (Phase 3)")
}

var systemPrompt = `你是一个文件操作助手。你可以使用以下工具：
- FileRead: 读取文件内容
- FileWrite: 写入文件内容

当用户要求读取或写入文件时，请使用相应的工具执行操作。
如果用户只是聊天，直接回复即可。`
