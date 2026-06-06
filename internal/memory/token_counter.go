package memory

import (
	"crypto/sha256"
	"fmt"
	"unicode/utf8"

	"github.com/xiaoxin/babycode/internal/types"
)

type TokenCounter struct {
	cache                 map[string]int
	total                 int
	fallbackCharsPerToken int
}

func NewTokenCounter() *TokenCounter {
	return &TokenCounter{
		cache:                 make(map[string]int),
		fallbackCharsPerToken: 4,
	}
}

func (tc *TokenCounter) key(msg types.Message) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%s", msg.Role, msg.Content)))
	return fmt.Sprintf("%x", h)
}

func (tc *TokenCounter) Count(msg types.Message) int {
	k := tc.key(msg)
	if c, ok := tc.cache[k]; ok {
		return c
	}

	c := tc.estimate(msg.Content)
	tc.cache[k] = c
	return c
}

func (tc *TokenCounter) Add(msg types.Message) int {
	c := tc.Count(msg)
	tc.total += c
	return c
}

func (tc *TokenCounter) Total() int {
	return tc.total
}

func (tc *TokenCounter) estimate(text string) int {
	charCount := utf8.RuneCountInString(text)
	if charCount == 0 {
		return 0
	}
	return charCount / tc.fallbackCharsPerToken
}

func (tc *TokenCounter) Reset() {
	tc.cache = make(map[string]int)
	tc.total = 0
}
