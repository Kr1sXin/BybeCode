package memory

import (
	"github.com/xiaoxin/babycode/internal/types"
)

type HistoryManager struct {
	messages   []types.Message
	counter    *TokenCounter
	threshold  float64
	windowSize int
}

func NewHistoryManager(counter *TokenCounter, windowSize int, threshold float64) *HistoryManager {
	return &HistoryManager{
		messages:   make([]types.Message, 0),
		counter:    counter,
		threshold:  threshold,
		windowSize: windowSize,
	}
}

func (h *HistoryManager) Add(msg types.Message) {
	msg.TokenCount = h.counter.Add(msg)
	h.messages = append(h.messages, msg)
}

func (h *HistoryManager) GetMessages() []types.Message {
	result := make([]types.Message, len(h.messages))
	copy(result, h.messages)
	return result
}

func (h *HistoryManager) Len() int {
	return len(h.messages)
}

func (h *HistoryManager) TotalTokens() int {
	return h.counter.Total()
}

func (h *HistoryManager) NeedsCompression() bool {
	if h.windowSize == 0 {
		return false
	}
	return float64(h.counter.Total()) > float64(h.windowSize)*h.threshold
}

func (h *HistoryManager) Clear() {
	h.messages = h.messages[:0]
	h.counter.Reset()
}
