package circuitbreaker

import (
	"testing"
	"time"

	"github.com/xiaoxin/babycode/internal/types"
)

func TestClosedAllows(t *testing.T) {
	b := NewBreaker(3, 10)
	if resp := b.Allow("test"); resp != nil {
		t.Errorf("expected nil, got error: %v", resp.ErrorInfo)
	}
}

func TestOpensAfterMaxFailures(t *testing.T) {
	b := NewBreaker(3, 10)
	for i := 0; i < 3; i++ {
		b.RecordFailure("test")
	}

	resp := b.Allow("test")
	if resp == nil {
		t.Fatal("expected blocked request")
	}
	if resp.ErrorInfo.Code != types.ErrCircuitOpen {
		t.Errorf("Code = %s, want CIRCUIT_OPEN", resp.ErrorInfo.Code)
	}
}

func TestHalfOpenAfterReset(t *testing.T) {
	b := NewBreaker(3, 1)
	for i := 0; i < 3; i++ {
		b.RecordFailure("test")
	}

	time.Sleep(1100 * time.Millisecond)

	resp := b.Allow("test")
	if resp != nil {
		t.Fatalf("expected nil after reset, got error: %v", resp.ErrorInfo)
	}
	if b.State("test") != StateHalfOpen {
		t.Errorf("state = %d, want HalfOpen", b.State("test"))
	}
}

func TestHalfOpenSuccessCloses(t *testing.T) {
	b := NewBreaker(3, 1)
	for i := 0; i < 3; i++ {
		b.RecordFailure("test")
	}
	time.Sleep(1100 * time.Millisecond)

	b.Allow("test")
	b.RecordSuccess("test")

	if b.State("test") != StateClosed {
		t.Errorf("state = %d, want Closed", b.State("test"))
	}
}

func TestHalfOpenFailureReopens(t *testing.T) {
	b := NewBreaker(3, 1)
	for i := 0; i < 3; i++ {
		b.RecordFailure("test")
	}
	time.Sleep(1100 * time.Millisecond)

	b.Allow("test")
	b.RecordFailure("test")

	if b.State("test") != StateOpen {
		t.Errorf("state = %d, want Open", b.State("test"))
	}
}

func TestIndependentTools(t *testing.T) {
	b := NewBreaker(3, 10)
	for i := 0; i < 3; i++ {
		b.RecordFailure("tool_a")
	}

	if resp := b.Allow("tool_b"); resp != nil {
		t.Errorf("tool_b should be allowed independently, got error: %v", resp.ErrorInfo)
	}
}
