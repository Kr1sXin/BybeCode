package circuitbreaker

import (
	"fmt"
	"sync"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

type Breaker struct {
	mu            sync.Mutex
	failures      map[string]int
	states        map[string]State
	openedAt      map[string]time.Time
	maxFailures   int
	resetInterval time.Duration
}

func NewBreaker(maxFailures int, resetSec int) *Breaker {
	return &Breaker{
		failures:      make(map[string]int),
		states:        make(map[string]State),
		openedAt:      make(map[string]time.Time),
		maxFailures:   maxFailures,
		resetInterval: time.Duration(resetSec) * time.Second,
	}
}

func (b *Breaker) Allow(toolName string) *types.ToolResponse {
	b.mu.Lock()
	defer b.mu.Unlock()

	state := b.states[toolName]

	switch state {
	case StateClosed:
		return nil
	case StateOpen:
		opened := b.openedAt[toolName]
		elapsed := time.Since(opened)
		if elapsed >= b.resetInterval {
			b.states[toolName] = StateHalfOpen
			return nil
		}
		remaining := b.resetInterval - elapsed
		return &types.ToolResponse{
			Status: types.ToolError,
			Text:   fmt.Sprintf("熔断器已断开: %s，预计 %.0f 秒后恢复", toolName, remaining.Seconds()),
			ErrorInfo: &types.ErrorInfo{
				Code:    types.ErrCircuitOpen,
				Message: fmt.Sprintf("circuit breaker open for %s, retry in %.0fs", toolName, remaining.Seconds()),
			},
		}
	case StateHalfOpen:
		return nil
	default:
		return nil
	}
}

func (b *Breaker) RecordSuccess(toolName string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.failures[toolName] = 0
	b.states[toolName] = StateClosed
}

func (b *Breaker) RecordFailure(toolName string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.failures[toolName]++

	if b.states[toolName] == StateHalfOpen {
		b.states[toolName] = StateOpen
		b.openedAt[toolName] = time.Now()
		return
	}

	if b.failures[toolName] >= b.maxFailures {
		b.states[toolName] = StateOpen
		b.openedAt[toolName] = time.Now()
	}
}

func (b *Breaker) State(toolName string) State {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.states[toolName]
}

func (b *Breaker) Reset(toolName string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.failures[toolName] = 0
	b.states[toolName] = StateClosed
}
