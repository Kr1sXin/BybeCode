package coordinator

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/xiaoxin/babycode/internal/types"
)

type Decision struct {
	Action string `json:"action"`
	Reason string `json:"reason"`
}

type LLMInvoker interface {
	Invoke(ctx context.Context, messages []types.Message) (types.Message, error)
}

type AgentLike interface {
	Run(input string, opts *types.RunOptions) (types.RunResult, error)
}

type Coordinator struct {
	llm     LLMInvoker
	workers map[string]AgentLike
	mu      sync.RWMutex
}

func NewCoordinator(llm LLMInvoker) *Coordinator {
	return &Coordinator{
		llm:     llm,
		workers: make(map[string]AgentLike),
	}
}

func (c *Coordinator) RegisterWorker(name string, agent AgentLike) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.workers[name] = agent
}

func (c *Coordinator) Decide(currentContext string, subTask string) (Decision, error) {
	prompt := fmt.Sprintf(`判断子任务应该复用现有上下文还是启动新 Agent。

当前上下文摘要: %s
子任务: %s

返回 JSON: {"action":"continue","reason":"理由"} 或 {"action":"spawn","reason":"理由"}

规则：
- 上下文重叠度高 + 污染度低 → continue
- 上下文重叠度低 → spawn
- 有冲突信息 → spawn
- 上次方案完全失败 → spawn

只返回 JSON。`, currentContext, subTask)

	resp, err := c.llm.Invoke(context.Background(), []types.Message{types.NewUserMessage(prompt)})
	if err != nil {
		return Decision{Action: "spawn", Reason: "llm error, defaulting to spawn"}, nil
	}

	jsonStr := extractJSONStr(resp.Content)
	var decision Decision
	if json.Unmarshal([]byte(jsonStr), &decision) != nil {
		return Decision{Action: "spawn", Reason: "parse error, defaulting to spawn"}, nil
	}

	return decision, nil
}

func (c *Coordinator) Delegate(workerName string, task string) (string, error) {
	c.mu.RLock()
	worker, ok := c.workers[workerName]
	c.mu.RUnlock()

	if !ok {
		return "", fmt.Errorf("worker %s not found", workerName)
	}

	result, err := worker.Run(task, &types.RunOptions{MaxSteps: 10})
	if err != nil {
		return "", err
	}

	return result.Output, nil
}

func (c *Coordinator) Execute(task string, maxWorkers int) (string, error) {
	planPrompt := fmt.Sprintf("将以下任务分解为 %d 个子任务，每行一个:\n%s", maxWorkers, task)
	resp, err := c.llm.Invoke(context.Background(), []types.Message{types.NewUserMessage(planPrompt)})
	if err != nil {
		return "", err
	}

	subTasks := strings.Split(strings.TrimSpace(resp.Content), "\n")
	var results []string

	var wg sync.WaitGroup
	var mu sync.Mutex

	for i, st := range subTasks {
		if st = strings.TrimSpace(st); st == "" {
			continue
		}

		wg.Add(1)
		go func(idx int, subtask string) {
			defer wg.Done()

			c.mu.RLock()
			var worker AgentLike
			for _, w := range c.workers {
				worker = w
				break
			}
			c.mu.RUnlock()

			if worker == nil {
				return
			}

			result, err := worker.Run(subtask, &types.RunOptions{MaxSteps: 5})
			mu.Lock()
			if err != nil {
				results = append(results, fmt.Sprintf("[子任务 %d] 错误: %v", idx+1, err))
			} else {
				results = append(results, fmt.Sprintf("[子任务 %d] %s", idx+1, result.Output))
			}
			mu.Unlock()
		}(i, st)
	}

	wg.Wait()
	return strings.Join(results, "\n"), nil
}

func extractJSONStr(s string) string {
	start := strings.Index(s, "{")
	end := strings.LastIndex(s, "}")
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}
