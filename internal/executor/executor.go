package executor

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xiaoxin/babycode/internal/circuitbreaker"
	"github.com/xiaoxin/babycode/internal/types"
)

type Task struct {
	ToolName string
	Params   map[string]any
}

type Executor struct {
	registry ToolRunner
	breaker  *circuitbreaker.Breaker
}

type ToolRunner interface {
	Get(name string) (types.Tool, bool)
	Execute(name string, params map[string]any) types.ToolResponse
}

func NewExecutor(registry ToolRunner, breaker *circuitbreaker.Breaker) *Executor {
	return &Executor{registry: registry, breaker: breaker}
}

func (e *Executor) Run(ctx context.Context, tasks []Task) []types.ToolResponse {
	if len(tasks) == 0 {
		return nil
	}

	results := make([]types.ToolResponse, len(tasks))
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var mu sync.Mutex
	var wg sync.WaitGroup
	var fatalOccurred atomic.Bool

	for i, task := range tasks {
		if fatalOccurred.Load() {
			results[i] = types.NewErrorResponse(
				types.ErrUnknown,
				"已取消：其他工具发生致命错误",
				"",
			)
			continue
		}

		tool, ok := e.registry.Get(task.ToolName)
		if !ok {
			results[i] = types.NewErrorResponse(
				types.ErrUnknown,
				"unknown tool: "+task.ToolName,
				"",
			)
			continue
		}

		if i > 0 {
			prevTool, _ := e.registry.Get(tasks[i-1].ToolName)
			if prevTool != nil && !prevTool.IsConcurrencySafe() {
				wg.Wait()
				if fatalOccurred.Load() {
					results[i] = types.NewErrorResponse(
						types.ErrUnknown,
						"已取消：其他工具发生致命错误",
						"",
					)
					continue
				}
			}
		}

		idx := i
		tt := tool
		task := task

		wg.Add(1)
		go func() {
			defer wg.Done()

			if blocked := e.breaker.Allow(task.ToolName); blocked != nil {
				mu.Lock()
				results[idx] = *blocked
				if results[idx].Context == nil {
					results[idx].Context = &types.ToolContext{Timestamp: time.Now()}
				}
				results[idx].Context.ToolName = task.ToolName
				mu.Unlock()
				return
			}

			resp := tt.Run(task.Params)
			if resp.Context == nil {
				resp.Context = &types.ToolContext{Timestamp: time.Now()}
			}
			resp.Context.ToolName = task.ToolName

			if resp.ErrorInfo != nil {
				e.breaker.RecordFailure(task.ToolName)
				if isFatal(resp.ErrorInfo.Code) {
					fatalOccurred.Store(true)
					cancel()
				}
			} else {
				e.breaker.RecordSuccess(task.ToolName)
			}

			mu.Lock()
			results[idx] = resp
			mu.Unlock()
		}()
	}

	wg.Wait()
	return results
}

func isFatal(code types.ErrorCode) bool {
	switch code {
	case types.ErrShellInjection, types.ErrAuthError, types.ErrPermissionDenied:
		return true
	default:
		return false
	}
}
