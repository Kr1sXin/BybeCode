package types

import "time"

type MemoryType string

const (
	MemDecision    MemoryType = "decision"
	MemProgress    MemoryType = "progress"
	MemIssue       MemoryType = "issue"
	MemSolution    MemoryType = "solution"
	MemRefactor    MemoryType = "refactor"
	MemPerformance MemoryType = "performance"
	MemTest        MemoryType = "test"
)

type MemoryEntry struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	Description     string     `json:"description"`
	Type            MemoryType `json:"type"`
	Tags            []string   `json:"tags"`
	Content         string     `json:"content"`
	CreatedAt       time.Time  `json:"created_at"`
	ModifiedAt      time.Time  `json:"modified_at"`
	SourceSessionID string     `json:"source_session_id"`
}
