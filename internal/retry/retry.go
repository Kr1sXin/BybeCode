package retry

import (
	"context"
	"fmt"
	"math"
	"time"
)

type Config struct {
	MaxRetries int
	BaseDelay  time.Duration
	MaxDelay   time.Duration
}

type Engine struct {
	cfg Config
}

func NewEngine(cfg Config) *Engine {
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 3
	}
	if cfg.BaseDelay == 0 {
		cfg.BaseDelay = time.Second
	}
	if cfg.MaxDelay == 0 {
		cfg.MaxDelay = 32 * time.Second
	}
	return &Engine{cfg: cfg}
}

type RetryFunc func(ctx context.Context) error

func (e *Engine) Do(ctx context.Context, fn RetryFunc) error {
	var lastErr error

	for attempt := 0; attempt < e.cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			delay := time.Duration(float64(e.cfg.BaseDelay) * math.Pow(2, float64(attempt-1)))
			if delay > e.cfg.MaxDelay {
				delay = e.cfg.MaxDelay
			}

			select {
			case <-ctx.Done():
				return fmt.Errorf("retry cancelled: %w", ctx.Err())
			case <-time.After(delay):
			}
		}

		lastErr = fn(ctx)
		if lastErr == nil {
			return nil
		}
	}

	return fmt.Errorf("retry exhausted after %d attempts: %w", e.cfg.MaxRetries, lastErr)
}
