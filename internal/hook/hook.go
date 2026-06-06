package hook

import (
	"sync"
	"time"
)

type Event string

const (
	AgentStart    Event = "agent.start"
	AgentFinish   Event = "agent.finish"
	AgentError    Event = "agent.error"
	StepStart     Event = "step.start"
	StepFinish    Event = "step.finish"
	LLMStart      Event = "llm.start"
	LLMChunk      Event = "llm.chunk"
	LLMFinish     Event = "llm.finish"
	ToolPreUse    Event = "tool.pre_use"
	ToolPostUse   Event = "tool.post_use"
	ToolUseFailed Event = "tool.use_failed"
	CompactPre    Event = "compact.pre"
	CompactPost   Event = "compact.post"
	SessionStart  Event = "session.start"
	SessionEnd    Event = "session.end"
	SubAgentStart Event = "subagent.start"
	SubAgentStop  Event = "subagent.stop"
)

type EventData map[string]any

type Callback func(event Event, data EventData)

type Manager struct {
	mu       sync.RWMutex
	handlers map[Event][]Callback
	timeout  time.Duration
}

func NewManager(timeoutSec int) *Manager {
	return &Manager{
		handlers: make(map[Event][]Callback),
		timeout:  time.Duration(timeoutSec) * time.Second,
	}
}

func (m *Manager) On(event Event, cb Callback) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.handlers[event] = append(m.handlers[event], cb)
}

func (m *Manager) Emit(event Event, data EventData) {
	m.mu.RLock()
	handlers := make([]Callback, len(m.handlers[event]))
	copy(handlers, m.handlers[event])
	m.mu.RUnlock()

	for _, handler := range handlers {
		go func(h Callback) {
			done := make(chan struct{})
			go func() {
				defer func() {
					if r := recover(); r != nil {
					}
				}()
				h(event, data)
				close(done)
			}()

			select {
			case <-done:
			case <-time.After(m.timeout):
			}
		}(handler)
	}
}
