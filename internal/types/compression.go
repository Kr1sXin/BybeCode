package types

import "time"

type CompressedHistory struct {
	Summary            string         `json:"summary"`
	SummaryStructure   map[string]any `json:"summary_structure"`
	PreservedRounds    [][]Message    `json:"preserved_rounds"`
	BoundaryTokenCount int            `json:"boundary_token_count"`
	CompressedRounds   int            `json:"compressed_rounds"`
	CompressedAt       time.Time      `json:"compressed_at"`
}
