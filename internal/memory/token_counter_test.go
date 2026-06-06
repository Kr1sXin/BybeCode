package memory

import (
	"testing"

	"github.com/xiaoxin/babycode/internal/types"
)

func TestTokenCounterEstimate(t *testing.T) {
	tc := NewTokenCounter()
	msg := types.NewUserMessage("hello world")

	c := tc.Count(msg)
	if c <= 0 {
		t.Errorf("count = %d, want > 0", c)
	}
	if c < 1 || c > 5 {
		t.Errorf("count = %d, want 1-5", c)
	}
}

func TestTokenCounterCache(t *testing.T) {
	tc := NewTokenCounter()
	msg := types.NewUserMessage("hello")

	c1 := tc.Count(msg)
	c2 := tc.Count(msg)
	if c1 != c2 {
		t.Errorf("cache miss: %d != %d", c1, c2)
	}
}

func TestTokenCounterTotal(t *testing.T) {
	tc := NewTokenCounter()
	tc.Add(types.NewUserMessage("hello"))
	tc.Add(types.NewUserMessage("world"))

	if tc.Total() <= 0 {
		t.Error("total should be > 0")
	}
}

func TestTokenCounterEmpty(t *testing.T) {
	tc := NewTokenCounter()
	msg := types.NewUserMessage("")
	c := tc.Count(msg)
	if c != 0 {
		t.Errorf("count = %d, want 0", c)
	}
}

func TestHistoryManagerAdd(t *testing.T) {
	tc := NewTokenCounter()
	hm := NewHistoryManager(tc, 10000, 0.8)

	hm.Add(types.NewUserMessage("hello"))
	if hm.Len() != 1 {
		t.Errorf("Len() = %d, want 1", hm.Len())
	}
}

func TestHistoryManagerNeedsCompression(t *testing.T) {
	tc := NewTokenCounter()
	hm := NewHistoryManager(tc, 20, 0.8)

	for i := 0; i < 100; i++ {
		hm.Add(types.NewUserMessage("long message that takes tokens"))
	}

	if !hm.NeedsCompression() {
		t.Error("expected NeedsCompression() = true after many messages")
	}
}

func TestHistoryManagerGetMessagesCopy(t *testing.T) {
	tc := NewTokenCounter()
	hm := NewHistoryManager(tc, 10000, 0.8)
	hm.Add(types.NewUserMessage("hello"))

	msgs := hm.GetMessages()
	msgs[0].Content = "modified"
	if hm.GetMessages()[0].Content != "hello" {
		t.Error("GetMessages should return a copy")
	}
}
