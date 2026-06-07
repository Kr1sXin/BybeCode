package agent

import (
	"context"
	"fmt"
	"time"

	"github.com/xiaoxin/babycode/internal/circuitbreaker"
	"github.com/xiaoxin/babycode/internal/executor"
	"github.com/xiaoxin/babycode/internal/llm"
	"github.com/xiaoxin/babycode/internal/memory"
	"github.com/xiaoxin/babycode/internal/permission"
	"github.com/xiaoxin/babycode/internal/session"
	"github.com/xiaoxin/babycode/internal/tools"
	"github.com/xiaoxin/babycode/internal/trace"
	"github.com/xiaoxin/babycode/internal/types"
)

type ThoughtTool struct {
	types.BaseTool
}

func (t *ThoughtTool) Name() string        { return "Thought" }
func (t *ThoughtTool) Description() string { return "记录你的推理过程。在采取行动前，用此工具记录你的思考。" }
func (t *ThoughtTool) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "reasoning", Type: types.ParamString, Description: "你的推理过程", Required: true},
	}
}
func (t *ThoughtTool) Run(params map[string]any) types.ToolResponse {
	reasoning, _ := params["reasoning"].(string)
	return types.NewSuccessResponse(reasoning, reasoning)
}
func (t *ThoughtTool) Validate(params map[string]any) *types.ErrorInfo {
	if _, ok := params["reasoning"].(string); !ok {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "reasoning is required"}
	}
	return nil
}

type FinishTool struct {
	types.BaseTool
}

func (f *FinishTool) Name() string        { return "Finish" }
func (f *FinishTool) Description() string { return "完成任务并返回最终结果。当你准备好给出最终答案时使用。" }
func (f *FinishTool) Parameters() []types.Parameter {
	return []types.Parameter{
		{Name: "output", Type: types.ParamString, Description: "最终输出内容", Required: true},
	}
}
func (f *FinishTool) Run(params map[string]any) types.ToolResponse {
	output, _ := params["output"].(string)
	return types.NewSuccessResponse(output, output)
}
func (f *FinishTool) Validate(params map[string]any) *types.ErrorInfo {
	if _, ok := params["output"].(string); !ok {
		return &types.ErrorInfo{Code: types.ErrInvalidParam, Message: "output is required"}
	}
	return nil
}

type filteredTask struct {
	task    executor.Task
	callIdx int
}

type ReActAgent struct {
	adapter      *llm.Adapter
	registry     *tools.ToolRegistry
	history      *memory.HistoryManager
	compressor   *memory.Compressor
	breaker      *circuitbreaker.Breaker
	executor     *executor.Executor
	checker      *permission.Checker
	tracer       *trace.Logger
	sessionStore *session.Store
	cfg          types.AgentConfig
	llmCfg       types.LLMConfig
	memCfg       types.MemoryConfig
}

func NewReActAgent(
	adapter *llm.Adapter,
	registry *tools.ToolRegistry,
	history *memory.HistoryManager,
	compressor *memory.Compressor,
	breaker *circuitbreaker.Breaker,
	exec *executor.Executor,
	checker *permission.Checker,
	tracer *trace.Logger,
	sessionStore *session.Store,
	cfg types.AgentConfig,
	llmCfg types.LLMConfig,
	memCfg types.MemoryConfig,
) *ReActAgent {
	registry.Register(&ThoughtTool{BaseTool: types.BaseTool{ReadOnly: true}})
	registry.Register(&FinishTool{BaseTool: types.BaseTool{ReadOnly: true}})

	return &ReActAgent{
		adapter:      adapter,
		registry:     registry,
		history:      history,
		compressor:   compressor,
		breaker:      breaker,
		executor:     exec,
		checker:      checker,
		tracer:       tracer,
		sessionStore: sessionStore,
		cfg:          cfg,
		llmCfg:       llmCfg,
		memCfg:       memCfg,
	}
}

func (a *ReActAgent) Run(input string, opts *types.RunOptions) (types.RunResult, error) {
	maxSteps := a.cfg.MaxSteps
	if opts != nil && opts.MaxSteps > 0 {
		maxSteps = opts.MaxSteps
	}

	a.tracer.Log(trace.Event{Type: trace.EventAgentStart, Data: map[string]any{"input": input}})
	a.history.Add(types.NewUserMessage(input))

	result := types.RunResult{}

	for step := 0; step < maxSteps; step++ {
		a.tracer.Log(trace.Event{Type: trace.EventStepStart, Step: step + 1})

		if a.memCfg.L1Enabled && a.history.NeedsCompression() {
			a.compressor.Compress(a.history)
		}

		messages := a.history.GetMessages()

		systemMsg := types.Message{
			Role:      types.RoleSystem,
			Content:   reactSystemPrompt,
			Timestamp: time.Now(),
		}

		fullMessages := append([]types.Message{systemMsg}, messages...)

		toolSchemas := a.registry.ToEinoSchema()

		a.tracer.Log(trace.Event{Type: trace.EventLLMStart, Step: step + 1, Data: map[string]any{"tools": len(toolSchemas)}})

		resp, err := a.adapter.InvokeWithTools(context.Background(), fullMessages, toolSchemas)
		if err != nil {
			a.tracer.Log(trace.Event{Type: trace.EventAgentError, Data: map[string]any{"error": err.Error()}})
			return result, fmt.Errorf("llm invoke: %w", err)
		}

		a.history.Add(resp)
		result.TotalTokens = a.history.TotalTokens()

		if len(resp.ToolCalls) == 0 {
			result.Output = resp.Content
			result.Steps = step + 1
			a.tracer.Log(trace.Event{Type: trace.EventAgentFinish, Step: step + 1, Data: map[string]any{"output": result.Output}})
			return result, nil
		}

		// 权限检查：只允许通过检查的工具执行
		var filtered []filteredTask
		for i, tc := range resp.ToolCalls {
			tool, ok := a.registry.Get(tc.Name)
			if !ok {
				continue
			}
			checkResult := a.checker.Check(tool, tc.Arguments)
			if !checkResult.Allowed {
				a.history.Add(types.NewToolResultMessage(tc.ID, tc.Name, fmt.Sprintf("权限拒绝: %s", checkResult.Reason)))
				continue
			}
			filtered = append(filtered, filteredTask{
				task:    executor.Task{ToolName: tc.Name, Params: tc.Arguments},
				callIdx: i,
			})
		}

		if len(filtered) == 0 {
			continue
		}

		tasks := make([]executor.Task, len(filtered))
		for i, ft := range filtered {
			tasks[i] = ft.task
		}

		a.tracer.Log(trace.Event{Type: trace.EventToolPreUse, Step: step + 1, Data: map[string]any{"tasks": len(tasks)}})

		results := a.executor.Run(context.Background(), tasks)

		finished := false
		for i, toolResp := range results {
			tc := resp.ToolCalls[filtered[i].callIdx]
			toolMsg := types.NewToolResultMessage(tc.ID, tc.Name, toolResp.Text)
			a.history.Add(toolMsg)

			a.tracer.Log(trace.Event{
				Type: trace.EventToolPostUse,
				Step: step + 1,
				Data: map[string]any{"tool": tc.Name, "status": string(toolResp.Status)},
			})

			if tc.Name == "Finish" && toolResp.Status == types.ToolSuccess {
				if output, ok := toolResp.Data.(string); ok {
					result.Output = output
				} else {
					result.Output = toolResp.Text
				}
				result.Steps = step + 1
				finished = true
			}
		}

		if finished {
			a.tracer.Log(trace.Event{Type: trace.EventAgentFinish, Step: step + 1})
			return result, nil
		}
	}

	result.Output = "已达到最大步数限制"
	result.Steps = maxSteps
	result.TotalTokens = a.history.TotalTokens()
	a.tracer.Log(trace.Event{Type: trace.EventAgentFinish, Step: maxSteps, Data: map[string]any{"reason": "max_steps"}})
	return result, nil
}

func (a *ReActAgent) RunStream(_ string, _ *types.RunOptions) (<-chan types.StreamEvent, error) {
	return nil, fmt.Errorf("stream not available: requires SSE module (Phase 3)")
}

func (a *ReActAgent) AddMessage(msg types.Message) {
	a.history.Add(msg)
}

func (a *ReActAgent) GetHistory() []types.Message {
	return a.history.GetMessages()
}

func (a *ReActAgent) SaveSession(name string) (string, error) {
	if a.sessionStore == nil {
		return "", fmt.Errorf("session store not configured")
	}

	messages := a.history.GetMessages()
	configSnapshot := map[string]any{
		"model":     a.llmCfg.Model,
		"max_steps": float64(a.cfg.MaxSteps),
	}

	toolsList := a.registry.List()
	toolHash := session.ComputeToolHash(toolsList)

	return a.sessionStore.Save(name, messages, configSnapshot, toolHash, nil)
}

func (a *ReActAgent) LoadSession(path string, checkConsistency bool) error {
	if a.sessionStore == nil {
		return fmt.Errorf("session store not configured")
	}

	sessionData, result, err := a.sessionStore.Load(
		path, checkConsistency,
		a.llmCfg.Model, a.cfg.MaxSteps,
		session.ComputeToolHash(a.registry.List()),
	)
	if err != nil {
		return err
	}

	if result != nil && len(result.Warnings) > 0 {
		for _, w := range result.Warnings {
			fmt.Printf("[session] 警告: %s\n", w)
		}
	}

	a.history.Clear()
	for _, msg := range sessionData.Messages {
		a.history.Add(msg)
	}

	return nil
}

func (a *ReActAgent) RunAsSubAgent(_ string, _ int) (types.SubAgentResult, error) {
	return types.SubAgentResult{}, fmt.Errorf("sub agent not available: requires coordinator module (Phase 3)")
}

var reactSystemPrompt = `你是一个 AI 编程助手。你可以使用工具来完成任务。

工作方式：
1. 使用 Thought 工具记录你的推理过程
2. 使用其他工具读取文件、搜索代码、执行命令、编辑文件
3. 使用 Finish 工具返回最终结果

重要规则：
- 在采取行动前，先用 Thought 记录你的思考
- 完成任务后用 Finish 返回结果，不要只是描述结果
- 如果工具执行失败，分析原因并尝试替代方案`
