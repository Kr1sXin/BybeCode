package memory

import (
	"fmt"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type round struct {
	messages   []types.Message
	toolCalls  int
	totalChars int
}

type Compressor struct {
	keepRounds int
}

func NewCompressor(keepRounds int) *Compressor {
	if keepRounds < 1 {
		keepRounds = 3
	}
	return &Compressor{keepRounds: keepRounds}
}

func (c *Compressor) Compress(history *HistoryManager) {
	messages := history.GetMessages()
	if len(messages) == 0 {
		return
	}

	var rounds []round
	current := round{}

	for _, msg := range messages {
		if msg.Role == types.RoleUser && len(current.messages) > 0 {
			rounds = append(rounds, current)
			current = round{}
		}
		current.messages = append(current.messages, msg)
		if len(msg.ToolCalls) > 0 {
			current.toolCalls += len(msg.ToolCalls)
		}
		current.totalChars += len(msg.Content)
	}
	if len(current.messages) > 0 {
		rounds = append(rounds, current)
	}

	if len(rounds) <= c.keepRounds {
		return
	}

	oldRounds := rounds[:len(rounds)-c.keepRounds]
	totalToolCalls := 0
	totalChars := 0
	for _, r := range oldRounds {
		totalToolCalls += r.toolCalls
		totalChars += r.totalChars
	}

	summary := fmt.Sprintf(
		"[会话摘要] 之前 %d 轮对话已压缩。共 %d 条消息，%d 次工具调用，约 %d 字符。",
		len(oldRounds),
		countMessages(oldRounds),
		totalToolCalls,
		totalChars,
	)

	summaryMsg := types.Message{
		Role:         types.RoleUser,
		Content:      summary,
		Timestamp:    time.Now(),
		IsCompressed: true,
		TokenCount:   len([]rune(summary)) / 4,
	}

	preserved := rounds[len(rounds)-c.keepRounds:]
	var newMessages []types.Message
	newMessages = append(newMessages, summaryMsg)
	for _, r := range preserved {
		newMessages = append(newMessages, r.messages...)
	}

	history.Clear()
	for _, msg := range newMessages {
		history.Add(msg)
	}
}

func countMessages(rounds []round) int {
	count := 0
	for _, r := range rounds {
		count += len(r.messages)
	}
	return count
}
