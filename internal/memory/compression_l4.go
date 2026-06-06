package memory

import (
	"context"
	"fmt"

	"github.com/xiaoxin/babycode/internal/types"
)

type CompressionLevel int

const (
	LevelL3 CompressionLevel = 3
	LevelL4 CompressionLevel = 4
	LevelL5 CompressionLevel = 5
)

type LLMCompressor struct {
	keeper     int
	maxRetries  int
	failCount   int
	circuitOpen bool
}

func NewLLMCompressor(keepRounds, maxRetries int) *LLMCompressor {
	return &LLMCompressor{
		keeper:    keepRounds,
		maxRetries: maxRetries,
	}
}

type LLMInvoker interface {
	Invoke(ctx context.Context, messages []types.Message) (types.Message, error)
}

func (c *LLMCompressor) CompressL4(ctx context.Context, history *HistoryManager, invoker LLMInvoker) error {
	if c.circuitOpen {
		return fmt.Errorf("compression circuit open")
	}

	messages := history.GetMessages()
	if len(messages) == 0 {
		return nil
	}

	prompt := fmt.Sprintf(
		`总结以下对话历史。返回 JSON:
{"task_goal":"任务目标","key_decisions":["关键决策1"],"completed_work":["已完成工作"],"pending_items":["待处理"],"important_findings":["重要发现"]}

对话共 %d 条消息。`, len(messages),
	)

	summaryMsg := types.NewUserMessage(prompt)
	resp, err := invoker.Invoke(ctx, append([]types.Message{summaryMsg}, messages...))
	if err != nil {
		c.failCount++
		if c.failCount >= c.maxRetries {
			c.circuitOpen = true
		}
		return fmt.Errorf("L4 compress failed: %w", err)
	}

	c.failCount = 0

	compressed := types.Message{
		Role:         types.RoleUser,
		Content:      fmt.Sprintf("[L4 智能摘要]\n%s", resp.Content),
		IsCompressed: true,
		TokenCount:   len([]rune(resp.Content)) / 4,
	}

	history.Clear()
	history.Add(compressed)
	for i := len(messages) - c.keeper; i < len(messages); i++ {
		if i >= 0 {
			history.Add(messages[i])
		}
	}

	return nil
}

func (c *LLMCompressor) CompressL5(ctx context.Context, history *HistoryManager, invoker LLMInvoker) error {
	if c.circuitOpen {
		return fmt.Errorf("compression circuit open")
	}

	messages := history.GetMessages()
	if len(messages) == 0 {
		return nil
	}

	prompt := "将整个对话浓缩为一句话摘要，保留最重要的信息。"
	summaryMsg := types.NewUserMessage(prompt)
	resp, err := invoker.Invoke(ctx, append([]types.Message{summaryMsg}, messages...))
	if err != nil {
		c.failCount++
		if c.failCount >= c.maxRetries {
			c.circuitOpen = true
		}
		return fmt.Errorf("L5 compress failed: %w", err)
	}

	c.failCount = 0

	compressed := types.Message{
		Role:         types.RoleUser,
		Content:      fmt.Sprintf("[L5 完全压缩摘要]\n%s", resp.Content),
		IsCompressed: true,
		TokenCount:   len([]rune(resp.Content)) / 4,
	}

	history.Clear()
	history.Add(compressed)

	return nil
}

func (c *LLMCompressor) IsCircuitOpen() bool {
	return c.circuitOpen
}

func (c *LLMCompressor) Reset() {
	c.failCount = 0
	c.circuitOpen = false
}
