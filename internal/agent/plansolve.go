package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/types"
)

type Step struct {
	ID          string   `json:"id"`
	Description string   `json:"description"`
	DependsOn   []string `json:"depends_on,omitempty"`
}

type Plan struct {
	Steps []Step `json:"steps"`
}

type PlanSolveAgent struct {
	adapter  *llm.Adapter
	history  *memory.HistoryManager
	cfg      types.AgentConfig
	executor types.Agent
}

func NewPlanSolveAgent(adapter *llm.Adapter, history *memory.HistoryManager, cfg types.AgentConfig, executor types.Agent) *PlanSolveAgent {
	return &PlanSolveAgent{adapter: adapter, history: history, cfg: cfg, executor: executor}
}

func (p *PlanSolveAgent) Run(input string, opts *types.RunOptions) (types.RunResult, error) {
	p.history.Add(types.NewUserMessage(input))

	planPrompt := fmt.Sprintf(`将以下任务分解为步骤。返回 JSON 格式：
	{"steps": [{"id": "1", "description": "步骤描述", "depends_on": []}, ...]}

任务: %s

只返回 JSON，不要其他内容。`, input)

	resp, err := p.adapter.Invoke(context.Background(), []types.Message{types.NewUserMessage(planPrompt)})
	if err != nil {
		return types.RunResult{}, fmt.Errorf("plan: %w", err)
	}

	jsonStr := extractJSON(resp.Content)
	var plan Plan
	if err := json.Unmarshal([]byte(jsonStr), &plan); err != nil {
		return types.RunResult{}, fmt.Errorf("parse plan: %w (response: %s)", err, resp.Content)
	}

	if len(plan.Steps) == 0 {
		return types.RunResult{Output: "无法分解任务"}, nil
	}

	var results []string
	completed := make(map[string]bool)

	for _, step := range plan.Steps {
		for _, dep := range step.DependsOn {
			if !completed[dep] {
				return types.RunResult{}, fmt.Errorf("步骤 %s 依赖未完成的步骤 %s", step.ID, dep)
			}
		}

		output, err := p.executor.Run(step.Description, &types.RunOptions{MaxSteps: 5})
		if err != nil {
			results = append(results, fmt.Sprintf("[%s] 失败: %v", step.ID, err))
		} else {
			results = append(results, fmt.Sprintf("[%s] %s", step.ID, output.Output))
			completed[step.ID] = true
		}
	}

	return types.RunResult{
		Output:      strings.Join(results, "\n"),
		Steps:       len(plan.Steps),
		TotalTokens: p.history.TotalTokens(),
	}, nil
}

func extractJSON(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func (p *PlanSolveAgent) RunStream(input string, opts *types.RunOptions) (<-chan types.StreamEvent, error) {
	return nil, fmt.Errorf("stream not available")
}

func (p *PlanSolveAgent) AddMessage(msg types.Message) {
	p.history.Add(msg)
}

func (p *PlanSolveAgent) GetHistory() []types.Message {
	return p.history.GetMessages()
}

func (p *PlanSolveAgent) SaveSession(name string) (string, error) {
	return "", fmt.Errorf("not available")
}

func (p *PlanSolveAgent) LoadSession(path string, check bool) error {
	return fmt.Errorf("not available")
}

func (p *PlanSolveAgent) RunAsSubAgent(task string, maxSteps int) (types.SubAgentResult, error) {
	return types.SubAgentResult{}, fmt.Errorf("not available")
}
