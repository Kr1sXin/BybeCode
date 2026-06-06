package agent

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/types"
)

type ReflectionAgent struct {
	adapter *llm.Adapter
	history *memory.HistoryManager
	cfg     types.AgentConfig
}

func NewReflectionAgent(adapter *llm.Adapter, history *memory.HistoryManager, cfg types.AgentConfig) *ReflectionAgent {
	return &ReflectionAgent{adapter: adapter, history: history, cfg: cfg}
}

const (
	reflectionGeneratePrompt = `你是一个代码生成器。根据用户的需求生成代码。只输出代码，不解释。`
	reflectionCriticPrompt   = `你是一个代码审查者。批判性地审视以下代码，列出具体问题和改进建议。

如果代码已经足够好，回复 "无需改进"。

代码:
%s`
	reflectionRefinePrompt = `根据以下批评意见改进代码。只输出改进后的代码，不解释。

原代码:
%s

批评意见:
%s`
)

func (r *ReflectionAgent) Run(input string, opts *types.RunOptions) (types.RunResult, error) {
	maxSteps := r.cfg.MaxSteps
	if opts != nil && opts.MaxSteps > 0 {
		maxSteps = opts.MaxSteps
	}

	r.history.Add(types.NewUserMessage(input))

	genMsg := types.Message{
		Role:      types.RoleSystem,
		Content:   reflectionGeneratePrompt,
		Timestamp: time.Now(),
	}
	resp, err := r.adapter.Invoke(context.Background(), []types.Message{genMsg, types.NewUserMessage(input)})
	if err != nil {
		return types.RunResult{}, fmt.Errorf("generate: %w", err)
	}
	generated := resp.Content
	r.history.Add(types.NewAssistantMessage(generated))

	for iteration := 0; iteration < maxSteps; iteration++ {
		criticPrompt := fmt.Sprintf(reflectionCriticPrompt, generated)
		criticResp, err := r.adapter.Invoke(context.Background(), []types.Message{types.NewUserMessage(criticPrompt)})
		if err != nil {
			return types.RunResult{Output: generated, Steps: iteration + 1, TotalTokens: r.history.TotalTokens()}, nil
		}

		feedback := criticResp.Content

		if strings.Contains(feedback, "无需改进") || strings.Contains(feedback, "no improvement") {
			return types.RunResult{Output: generated, Steps: iteration + 1, TotalTokens: r.history.TotalTokens()}, nil
		}

		refinePrompt := fmt.Sprintf(reflectionRefinePrompt, generated, feedback)
		refineResp, err := r.adapter.Invoke(context.Background(), []types.Message{types.NewUserMessage(refinePrompt)})
		if err != nil {
			return types.RunResult{Output: generated, Steps: iteration + 1, TotalTokens: r.history.TotalTokens()}, nil
		}

		generated = refineResp.Content
	}

	return types.RunResult{Output: generated, Steps: maxSteps, TotalTokens: r.history.TotalTokens()}, nil
}

func (r *ReflectionAgent) RunStream(input string, opts *types.RunOptions) (<-chan types.StreamEvent, error) {
	return nil, fmt.Errorf("stream not available")
}

func (r *ReflectionAgent) AddMessage(msg types.Message) {
	r.history.Add(msg)
}

func (r *ReflectionAgent) GetHistory() []types.Message {
	return r.history.GetMessages()
}

func (r *ReflectionAgent) SaveSession(name string) (string, error) {
	return "", fmt.Errorf("not available")
}

func (r *ReflectionAgent) LoadSession(path string, check bool) error {
	return fmt.Errorf("not available")
}

func (r *ReflectionAgent) RunAsSubAgent(task string, maxSteps int) (types.SubAgentResult, error) {
	return types.SubAgentResult{}, fmt.Errorf("not available")
}
