package sse

import (
	"encoding/json"
	"fmt"
	"sync"

	"github.com/xiaoxin/babycode/internal/types"
)

type StreamWriter struct {
	mu      sync.Mutex
	channel chan types.StreamEvent
	closed  bool
}

func NewStreamWriter(bufferSize int) *StreamWriter {
	return &StreamWriter{
		channel: make(chan types.StreamEvent, bufferSize),
	}
}

func (s *StreamWriter) Write(event types.StreamEvent) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return fmt.Errorf("stream closed")
	}

	select {
	case s.channel <- event:
		return nil
	default:
		return fmt.Errorf("buffer full, event dropped")
	}
}

func (s *StreamWriter) Chan() <-chan types.StreamEvent {
	return s.channel
}

func (s *StreamWriter) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.channel)
	}
}

func FormatSSE(event types.StreamEvent) string {
	jsonData, _ := json.Marshal(event.Data)
	return fmt.Sprintf("event: %s\ndata: %s\n\n", event.Type, string(jsonData))
}
